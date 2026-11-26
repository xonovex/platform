package baseline

import (
	"math"

	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/model"
)

// Z is the normal quantile of the score intervals. A two-sided 90 percent
// interval has a one-sided 95 percent lower bound.
const Z = 1.6448536

// Rate is the share of trials that passed. It is zero when there is no trial.
func Rate(t model.Trials) float64 {
	if t.Total == 0 {
		return 0
	}
	return float64(t.Passed) / float64(t.Total)
}

// Wilson returns the Wilson score interval of the pass rate at z. It needs at
// least one trial.
func Wilson(t model.Trials, z float64) (lower, upper float64) {
	n := float64(t.Total)
	p := Rate(t)
	z2 := z * z
	denominator := 1 + z2/n
	center := (p + z2/(2*n)) / denominator
	half := z * math.Sqrt(p*(1-p)/n+z2/(4*n*n)) / denominator
	return math.Max(0, center-half), math.Min(1, center+half)
}

// LowerBound returns the lower bound of the Newcombe hybrid score interval
// (Newcombe 1998, method 10) of the current minus the baseline pass rate at z.
// Each side needs at least one trial.
func LowerBound(current, base model.Trials, z float64) float64 {
	p1, p0 := Rate(current), Rate(base)
	l1, _ := Wilson(current, z)
	_, u0 := Wilson(base, z)
	return (p1 - p0) - math.Sqrt((p1-l1)*(p1-l1)+(u0-p0)*(u0-p0))
}
