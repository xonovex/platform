package controller

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	batchv1 "k8s.io/api/batch/v1"
	networkingv1 "k8s.io/api/networking/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/log"

	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/providers"
	agentv1alpha1 "github.com/xonovex/platform/packages/sandbox/operator/agent-operator-go/api/v1alpha1"
	isoshared "github.com/xonovex/platform/packages/sandbox/operator/agent-operator-go/internal/isolation/shared"
	"github.com/xonovex/platform/packages/sandbox/operator/agent-operator-go/internal/launch"
	"github.com/xonovex/platform/packages/sandbox/operator/agent-operator-go/internal/provider"
	"github.com/xonovex/platform/packages/sandbox/operator/agent-operator-go/internal/resolver"
)

// AgentRunDependencies are the ports and settings of the AgentRun reconciler.
type AgentRunDependencies struct {
	Store      RunStore
	Toolchains ToolchainResolver
	Harnesses  launch.Harnesses
	Sandboxes  launch.Sandboxes
	VCS        VCSResolver
	Events     EventRecorder
	Clock      Clock
	JobPolicy  isoshared.JobPolicy
	// Presets are the portable providers a presetRef names; the zero catalog
	// defines none.
	Presets providers.Catalog
}

// AgentRunReconciler reconciles an AgentRun object
type AgentRunReconciler struct {
	deps AgentRunDependencies
}

// NewAgentRunReconciler returns an AgentRun reconciler over its ports.
func NewAgentRunReconciler(deps AgentRunDependencies) *AgentRunReconciler {
	return &AgentRunReconciler{deps: deps}
}

// +kubebuilder:rbac:groups=agent.xonovex.com,resources=agentruns,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=agent.xonovex.com,resources=agentruns/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=agent.xonovex.com,resources=agentruns/finalizers,verbs=update
// +kubebuilder:rbac:groups=agent.xonovex.com,resources=agentworkspaces,verbs=get;list;watch
// +kubebuilder:rbac:groups=agent.xonovex.com,resources=agentharnesses,verbs=get;list;watch
// +kubebuilder:rbac:groups=agent.xonovex.com,resources=agenttoolchains,verbs=get;list;watch
// +kubebuilder:rbac:groups=batch,resources=jobs,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=pods,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=serviceaccounts,verbs=get;list;watch;create
// +kubebuilder:rbac:groups="",resources=persistentvolumeclaims,verbs=get;list;watch;create;delete
// +kubebuilder:rbac:groups="",resources=secrets,verbs=get;list;watch
// +kubebuilder:rbac:groups=networking.k8s.io,resources=networkpolicies,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=events,verbs=create;patch

func (r *AgentRunReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	run, err := r.deps.Store.GetAgentRun(ctx, req.NamespacedName)
	if err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}
	if !run.DeletionTimestamp.IsZero() {
		return ctrl.Result{}, nil
	}
	if runFinished(run) {
		return ctrl.Result{}, r.enableJobCleanup(ctx, run)
	}
	if run.Status.JobName != "" {
		return r.reconcileStarted(ctx, run)
	}
	// A Job can outlive a failed status write. Recover it before resolving
	// launch inputs, which may have changed since the Job was created.
	if run.Status.WorkspacePVC != "" {
		job, err := r.deps.Store.GetJob(ctx, keyOf(run))
		if err != nil && !apierrors.IsNotFound(err) {
			return ctrl.Result{}, fmt.Errorf("read unrecorded Job %q: %w", run.Name, err)
		}
		if err == nil && metav1.IsControlledBy(job, run) {
			if _, deferred := job.Annotations[isoshared.RunJobTTLAnnotation]; deferred {
				return r.recordAndObserveJob(ctx, run, job.Name)
			}
		}
	}
	if run.Spec.WorkspaceRef != "" {
		return r.reconcileWithWorkspace(ctx, run)
	}
	return r.reconcileStandalone(ctx, run)
}

func (r *AgentRunReconciler) reconcileStandalone(ctx context.Context, run *agentv1alpha1.AgentRun) (ctrl.Result, error) {
	execution, err := r.resolveExecution(ctx, run)
	if err != nil {
		return r.handleExecutionResolutionError(ctx, run, err)
	}

	volume := standaloneVolume(run)
	newClaim := run.Status.WorkspacePVC == ""
	if newClaim {
		err = ensureClaim(ctx, r.deps.Store, volume.claim)
	} else {
		err = verifyClaim(ctx, r.deps.Store, volume.claim)
	}
	if result, err := r.observeWorkspaceStorage(ctx, run, err); err != nil || result.RequeueAfter > 0 {
		return result, err
	}
	if newClaim {
		run.Status.WorkspacePVC = volume.pvcName
		if _, err := r.setPhase(ctx, run, agentv1alpha1.AgentRunPhaseInitializing, ""); err != nil {
			return ctrl.Result{}, err
		}
	}
	return r.reconcileExecution(ctx, run, execution, volume)
}

func (r *AgentRunReconciler) reconcileWithWorkspace(ctx context.Context, run *agentv1alpha1.AgentRun) (ctrl.Result, error) {
	logger := log.FromContext(ctx).WithValues("agentRun", run.Name, "namespace", run.Namespace)

	workspace, err := r.deps.Store.GetAgentWorkspace(ctx, types.NamespacedName{Namespace: run.Namespace, Name: run.Spec.WorkspaceRef})
	if apierrors.IsNotFound(err) {
		logger.Error(err, "failed to resolve workspace", "workspaceRef", run.Spec.WorkspaceRef)
		return r.setPhase(ctx, run, agentv1alpha1.AgentRunPhaseFailed,
			fmt.Sprintf("WorkspaceResolutionFailed: failed to get workspace %s: %v", run.Spec.WorkspaceRef, err))
	}
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("read workspace %q: %w", run.Spec.WorkspaceRef, err)
	}
	if workspace.Status.Phase == agentv1alpha1.AgentWorkspacePhaseFailed {
		message := fmt.Sprintf("WorkspaceResolutionFailed: workspace %s failed", workspace.Name)
		if condition := meta.FindStatusCondition(workspace.Status.Conditions, string(agentv1alpha1.AgentWorkspacePhaseFailed)); condition != nil && condition.Message != "" {
			message += ": " + condition.Message
		}
		return r.setPhase(ctx, run, agentv1alpha1.AgentRunPhaseFailed, message)
	}
	if workspace.Status.Phase != agentv1alpha1.AgentWorkspacePhaseReady {
		logger.Info("workspace not ready, requeuing", "workspace", workspace.Name, "phase", workspace.Status.Phase)
		return ctrl.Result{RequeueAfter: pendingRequeue}, nil
	}
	claimErr := verifyWorkspaceClaims(ctx, r.deps.Store, workspace)
	if result, err := r.observeWorkspaceStorage(ctx, run, claimErr); err != nil || result.RequeueAfter > 0 {
		return result, err
	}
	if run.Status.WorkspacePVC == "" {
		run.Status.WorkspacePVC = workspace.Status.WorkspacePVC
		if _, err := r.setPhase(ctx, run, agentv1alpha1.AgentRunPhaseInitializing, ""); err != nil {
			return ctrl.Result{}, err
		}
	}

	execution, err := r.resolveExecution(ctx, run)
	if err != nil {
		return r.handleExecutionResolutionError(ctx, run, err)
	}
	return r.reconcileExecution(ctx, run, execution, sharedWorkspaceVolume(run, workspace))
}

func (r *AgentRunReconciler) observeWorkspaceStorage(ctx context.Context, run *agentv1alpha1.AgentRun, claimErr error) (ctrl.Result, error) {
	blocked, changed := updateWorkspaceStorageCondition(&run.Status.Conditions, run.Generation, r.deps.Clock.Now(), claimErr)
	if changed {
		if err := r.deps.Store.UpdateAgentRunStatus(ctx, run); err != nil {
			return ctrl.Result{}, err
		}
	}
	if blocked {
		return ctrl.Result{RequeueAfter: pendingRequeue}, nil
	}
	return ctrl.Result{}, claimErr
}

func (r *AgentRunReconciler) handleExecutionResolutionError(ctx context.Context, run *agentv1alpha1.AgentRun, err error) (ctrl.Result, error) {
	if _, readFailed := errors.AsType[*resolver.ReferenceReadError](err); readFailed && !apierrors.IsNotFound(err) {
		return ctrl.Result{}, err
	}
	log.FromContext(ctx).Error(err, "failed to resolve execution inputs", "agentRun", run.Name, "namespace", run.Namespace)
	return r.setPhase(ctx, run, agentv1alpha1.AgentRunPhaseFailed, err.Error())
}

// resolveExecution reads the harness, provider and toolchain a run names and
// plans its execution. The error message starts with the failed resolution.
func (r *AgentRunReconciler) resolveExecution(ctx context.Context, run *agentv1alpha1.AgentRun) (*runExecution, error) {
	harness, err := resolver.ResolveHarness(ctx, r.deps.Store, run.Namespace, run.Spec.HarnessRef, run.Spec.Harness)
	if err != nil {
		return nil, fmt.Errorf("HarnessResolutionFailed: %w", err)
	}
	defaultProvider := ""
	if harness != nil {
		defaultProvider = harness.Spec.DefaultProvider
	}
	route, err := provider.ResolveProvider(ctx, r.deps.Store, r.deps.Presets, run, defaultProvider)
	if err != nil {
		return nil, fmt.Errorf("ProviderResolutionFailed: %w", err)
	}
	toolchain, err := resolver.ResolveToolchain(ctx, r.deps.Store, run.Namespace, run.Spec.ToolchainRef, run.Spec.Toolchain)
	if err != nil {
		return nil, fmt.Errorf("ToolchainResolutionFailed: %w", err)
	}
	execution, err := planExecution(run, harness, route, r.deps.Toolchains.ResolveToolchain(toolchain))
	if err != nil {
		return nil, err
	}
	// Admission evaluated the guarantees of the run against the AgentPolicy of
	// its namespace, so the controller plans with no approved runtime class and
	// reads only the process of the plan.
	spec, err := launch.Plan(r.deps.Sandboxes.Sandbox(nil), r.deps.Harnesses, run, launch.Execution{
		AgentType: execution.agentType,
		Image:     execution.image,
		Provider:  route.Provider,
	})
	if err != nil {
		return nil, fmt.Errorf("ExecutionPlanFailed: %w", err)
	}
	execution.spec = spec
	return execution, nil
}

func (r *AgentRunReconciler) reconcileExecution(ctx context.Context, run *agentv1alpha1.AgentRun, execution *runExecution, volume runVolume) (ctrl.Result, error) {
	logger := log.FromContext(ctx).WithValues("agentRun", run.Name, "namespace", run.Namespace)

	if err := r.ensureRunNetworkPolicy(ctx, run, execution.defaults.NetworkPolicy); err != nil {
		return ctrl.Result{}, err
	}
	if err := ensureAgentServiceAccount(ctx, r.deps.Store, run.Namespace); err != nil {
		return ctrl.Result{}, err
	}
	job, err := r.buildJob(run, execution, volume)
	if err != nil {
		logger.Error(err, "failed to build agent Job")
		return r.setPhase(ctx, run, agentv1alpha1.AgentRunPhaseFailed, fmt.Sprintf("JobBuildFailed: %v", err))
	}
	created, err := ensureJob(ctx, r.deps.Store, run, agentRunKind, job)
	if err != nil {
		return ctrl.Result{}, err
	}
	if created {
		logger.Info("created Job", "jobName", job.Name, "agentType", execution.agentType,
			"runtimeClass", ptrOrEmpty(run.Spec.RuntimeClassName))
		r.record(run, normalEvent("AgentRunStarted", fmt.Sprintf(
			"Created Job %s (agent=%s, provider=%s, runtimeClass=%s)", job.Name, execution.agentType, run.Spec.ProviderRef, ptrOrEmpty(run.Spec.RuntimeClassName))))
	}
	return r.recordAndObserveJob(ctx, run, job.Name)
}

func (r *AgentRunReconciler) recordAndObserveJob(ctx context.Context, run *agentv1alpha1.AgentRun, name string) (ctrl.Result, error) {
	run.Status.JobName = name
	if err := r.deps.Store.UpdateAgentRunStatus(ctx, run); err != nil {
		return ctrl.Result{}, err
	}
	return r.observeJob(ctx, run)
}

func (r *AgentRunReconciler) reconcileStarted(ctx context.Context, run *agentv1alpha1.AgentRun) (ctrl.Result, error) {
	result, err := r.observeJob(ctx, run)
	if err != nil || result.RequeueAfter == 0 {
		return result, err
	}
	spec := run.Spec.NetworkPolicy
	if spec == nil {
		harness, err := resolver.ResolveHarness(ctx, r.deps.Store, run.Namespace, run.Spec.HarnessRef, run.Spec.Harness)
		if apierrors.IsNotFound(err) {
			// A run with an older unresolved reference can still report its
			// Job's state, but it no longer has the settings to repair its policy.
			return result, nil
		}
		if err != nil {
			return ctrl.Result{}, err
		}
		if harness != nil {
			spec = harness.Spec.DefaultNetworkPolicy
		}
	}
	return result, r.ensureRunNetworkPolicy(ctx, run, spec)
}

func (r *AgentRunReconciler) ensureRunNetworkPolicy(ctx context.Context, run *agentv1alpha1.AgentRun, spec *agentv1alpha1.AgentNetworkPolicy) error {
	policy, err := runNetworkPolicy(run, spec)
	if err != nil || policy == nil {
		return err
	}
	created, err := ensureNetworkPolicy(ctx, r.deps.Store, run, agentRunKind, policy)
	if err != nil {
		return err
	}
	if created {
		r.record(run, normalEvent("NetworkPolicyCreated", "Created NetworkPolicy "+policy.Name))
	}
	return nil
}

func (r *AgentRunReconciler) observeJob(ctx context.Context, run *agentv1alpha1.AgentRun) (ctrl.Result, error) {
	job, err := r.deps.Store.GetJob(ctx, types.NamespacedName{Namespace: run.Namespace, Name: run.Status.JobName})
	if err != nil && !apierrors.IsNotFound(err) {
		return ctrl.Result{}, err
	}
	if apierrors.IsNotFound(err) || !metav1.IsControlledBy(job, run) {
		message := fmt.Sprintf("JobMissing: Agent Job %q no longer exists for this run", run.Status.JobName)
		stamp := metav1.NewTime(r.deps.Clock.Now())
		run.Status.CompletionTime = &stamp
		result, err := r.setPhase(ctx, run, agentv1alpha1.AgentRunPhaseFailed, message)
		if err == nil {
			r.record(run, warningEvent("AgentRunFailed", message))
		}
		return result, err
	}
	pods, err := r.deps.Store.ListJobPods(ctx, job.Namespace, job.Name)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("list pods for Job %q: %w", job.Name, err)
	}
	observation := observeRunJob(run, job, pods, r.deps.Clock.Now())
	if observation.write {
		run.Status = observation.status
		if err := r.deps.Store.UpdateAgentRunStatus(ctx, run); err != nil {
			return ctrl.Result{}, err
		}
	}
	for _, e := range observation.events {
		r.record(run, e)
	}
	return observation.result, nil
}

// enableJobCleanup runs on a persisted terminal AgentRun so the TTL controller
// cannot delete its Job before the outcome is recorded.
func (r *AgentRunReconciler) enableJobCleanup(ctx context.Context, run *agentv1alpha1.AgentRun) error {
	if run.Status.JobName == "" {
		return nil
	}
	job, err := r.deps.Store.GetJob(ctx, types.NamespacedName{Namespace: run.Namespace, Name: run.Status.JobName})
	if apierrors.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	ttl, deferred := job.Annotations[isoshared.RunJobTTLAnnotation]
	if !deferred || job.Spec.TTLSecondsAfterFinished != nil || !metav1.IsControlledBy(job, run) || jobOutcome(job) == nil {
		return nil
	}
	seconds, err := strconv.ParseInt(ttl, 10, 32)
	if err != nil {
		return fmt.Errorf("read cleanup TTL for Job %q: %w", job.Name, err)
	}
	err = r.deps.Store.SetJobTTL(ctx, job, int32(seconds))
	if apierrors.IsNotFound(err) {
		return nil
	}
	return err
}

// buildJob resolves the VCS leaf of the run and builds its Job from the plan.
func (r *AgentRunReconciler) buildJob(run *agentv1alpha1.AgentRun, execution *runExecution, volume runVolume) (*batchv1.Job, error) {
	vcs, err := r.deps.VCS.ResolveVCSStrategy(volume.workspaceType)
	if err != nil {
		return nil, fmt.Errorf("resolve VCS strategy for workspace type %q: %w", volume.workspaceType, err)
	}
	job, err := isoshared.BuildJob(run, isoshared.RunJob{
		Spec:        execution.spec,
		ProviderEnv: provider.Environment(execution.spec.Agent, execution.route),
		PVCName:     volume.pvcName,
		Timeout:     execution.defaults.Timeout,
		VCS:         vcs,
		TTL:         execution.defaults.TTL,
		Workspace:   volume.binding,
	}, r.deps.JobPolicy)
	if err != nil {
		return nil, err
	}
	setController(run, agentRunKind, job)
	return job, nil
}

func (r *AgentRunReconciler) setPhase(ctx context.Context, run *agentv1alpha1.AgentRun, phase agentv1alpha1.AgentRunPhase, message string) (ctrl.Result, error) {
	run.Status = withRunPhase(run.Status, phase, message, r.deps.Clock.Now())
	return ctrl.Result{}, r.deps.Store.UpdateAgentRunStatus(ctx, run)
}

func (r *AgentRunReconciler) record(run *agentv1alpha1.AgentRun, e event) {
	r.deps.Events.Record(run, e.eventType, e.reason, e.message)
}

// SetupWithManager registers the reconciler with the manager.
func (r *AgentRunReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&agentv1alpha1.AgentRun{}).
		Owns(&batchv1.Job{}).
		Owns(&networkingv1.NetworkPolicy{}).
		Complete(r)
}
