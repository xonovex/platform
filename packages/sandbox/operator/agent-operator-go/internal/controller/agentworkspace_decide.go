package controller

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"

	agentv1alpha1 "github.com/xonovex/platform/packages/sandbox/operator/agent-operator-go/api/v1alpha1"
	wsshared "github.com/xonovex/platform/packages/sandbox/operator/agent-operator-go/internal/workspace/shared"
)

const agentWorkspaceKind = "AgentWorkspace"

// workspaceSettled reports whether a workspace needs no reconcile: it is being
// deleted or reached a terminal phase.
func workspaceSettled(workspace *agentv1alpha1.AgentWorkspace) bool {
	if !workspace.DeletionTimestamp.IsZero() {
		return true
	}
	return workspace.Status.Phase == agentv1alpha1.AgentWorkspacePhaseReady ||
		workspace.Status.Phase == agentv1alpha1.AgentWorkspacePhaseFailed
}

func workspacePVCName(workspace *agentv1alpha1.AgentWorkspace) string {
	return workspace.Name + "-ws"
}

// workspaceClaims preserves the PVC names already recorded by the workspace.
func workspaceClaims(workspace *agentv1alpha1.AgentWorkspace) ([]*corev1.PersistentVolumeClaim, agentv1alpha1.AgentWorkspaceStatus) {
	status := *workspace.Status.DeepCopy()
	if status.WorkspacePVC == "" {
		status.WorkspacePVC = workspacePVCName(workspace)
	}
	claims := []*corev1.PersistentVolumeClaim{wsshared.BuildWorkspacePVC(status.WorkspacePVC, workspace)}
	if status.SharedVolumePVCs == nil {
		status.SharedVolumePVCs = map[string]string{}
	}
	for _, volume := range workspace.Spec.SharedVolumes {
		name := status.SharedVolumePVCs[volume.Name]
		if name == "" {
			digest := sha256.Sum256([]byte(workspace.Name + "\x00" + volume.Name))
			prefix := strings.TrimRight(workspace.Name[:min(30, len(workspace.Name))], "-.")
			name = fmt.Sprintf("%s-shared-%x", prefix, digest[:12])
			status.SharedVolumePVCs[volume.Name] = name
		}
		claims = append(claims, wsshared.BuildSharedVolumePVC(name, workspace, volume))
	}
	return claims, status
}

// withWorkspacePhase sets the phase of a workspace status; a non-empty message
// adds a condition of the same name.
func withWorkspacePhase(status agentv1alpha1.AgentWorkspaceStatus, phase agentv1alpha1.AgentWorkspacePhase, message string, now time.Time) agentv1alpha1.AgentWorkspaceStatus {
	status.Phase = phase
	if message != "" {
		status.Conditions = append(status.Conditions, phaseCondition(string(phase), message, now))
	}
	return status
}

// workspaceObservation is the status, event and requeue the init Job of a
// workspace decides. write reports whether the status changed.
type workspaceObservation struct {
	status agentv1alpha1.AgentWorkspaceStatus
	events []event
	result ctrl.Result
	write  bool
}

// observeInitJob maps the init Job of a workspace to the workspace status.
func observeInitJob(workspace *agentv1alpha1.AgentWorkspace, job *batchv1.Job, now time.Time) workspaceObservation {
	outcome := jobOutcome(job)
	switch {
	case outcome == nil:
		return workspaceObservation{status: workspace.Status, result: ctrl.Result{RequeueAfter: pendingRequeue}}
	case outcome.Type == batchv1.JobComplete:
		return workspaceObservation{
			status: withWorkspacePhase(*workspace.Status.DeepCopy(), agentv1alpha1.AgentWorkspacePhaseReady, "", now),
			events: []event{normalEvent("WorkspaceReady", "Repository cloned successfully, workspace is ready")},
			write:  true,
		}
	default:
		return workspaceObservation{
			status: withWorkspacePhase(*workspace.Status.DeepCopy(), agentv1alpha1.AgentWorkspacePhaseFailed, outcome.Message, now),
			events: []event{warningEvent("WorkspaceFailed", "Init Job failed: "+outcome.Message)},
			write:  true,
		}
	}
}
