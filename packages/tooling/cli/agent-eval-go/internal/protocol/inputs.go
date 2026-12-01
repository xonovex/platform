package protocol

import (
	"fmt"
	"strconv"

	"github.com/xonovex/platform/packages/tooling/cli/agent-eval-go/internal/model"
)

// AppendPredicateInputs records predicate values as separate digest parts so
// optional values and field boundaries survive loading the document again.
func AppendPredicateInputs(inputs []string, predicates []model.Predicate) []string {
	inputs = append(inputs, strconv.Itoa(len(predicates)))
	for _, p := range predicates {
		inputs = append(inputs, p.Kind, p.Path, p.Check, p.Value, p.Event, p.Match,
			optionalNumber(p.Min), optionalNumber(p.Max), p.Criterion, optionalNumber(p.Threshold))
	}
	return inputs
}

func optionalNumber[T int | float64](value *T) string {
	if value == nil {
		return ""
	}
	return fmt.Sprint(*value)
}
