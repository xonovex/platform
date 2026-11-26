package check

import (
	"sort"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
)

// cycles finds the cycles of a dependency graph with Tarjan's algorithm. Each
// cycle is a strongly connected component of more than one node, its names in
// byte order. A self-reference and an edge to a name outside nodes are left to
// the rule that reports them. nodes fixes the order of the walk and edges
// holds the names each node depends on.
func cycles(nodes []string, edges map[string][]string) [][]string {
	isNode := make(map[string]bool, len(nodes))
	for _, node := range nodes {
		isNode[node] = true
	}
	type mark struct{ index, low int }
	marks := map[string]*mark{}
	onStack := map[string]bool{}
	var stack []string
	var found [][]string
	var visit func(node string)
	visit = func(node string) {
		m := &mark{len(marks), len(marks)}
		marks[node] = m
		stack = append(stack, node)
		onStack[node] = true
		for _, target := range edges[node] {
			if !isNode[target] || target == node {
				continue
			}
			if known := marks[target]; known == nil {
				visit(target)
				m.low = min(m.low, marks[target].low)
			} else if onStack[target] {
				m.low = min(m.low, known.index)
			}
		}
		if m.low != m.index {
			return
		}
		var component []string
		for {
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			onStack[top] = false
			component = append(component, top)
			if top == node {
				break
			}
		}
		if len(component) > 1 {
			sort.Slice(component, func(i, j int) bool { return ecma.Less(component[i], component[j]) })
			found = append(found, component)
		}
	}
	for _, node := range nodes {
		if marks[node] == nil {
			visit(node)
		}
	}
	return found
}
