package check

import (
	"regexp"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-contract-go/pkg/findings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/okf"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/pointer"
)

// CommitMessage is the type of a commit message of a delivery.
const CommitMessage = "Workflow Commit Message"

var commitDirectory = regexp.MustCompile(`^deliveries/([^/]+)/commit-messages$`)

// commitMessagesIn returns the commit messages of one directory in concept ID
// order.
func commitMessagesIn(bundle okf.Bundle, directory string) []okf.Document {
	var out []okf.Document
	for _, id := range bundle.SortedIDs() {
		if d := bundle.Concepts[id]; d.Data != nil && d.Directory == directory && d.Type() == CommitMessage {
			out = append(out, d)
		}
	}
	return out
}

// commitChain orders the commit messages of one directory by follows. The
// order is a single chain: one message without follows applies first, and
// each other message follows a different message of the same directory. A
// broken chain gives no order. A follows that names this file itself or no
// file is left to the relation and schema rules that report it.
func commitChain(bundle okf.Bundle, directory string) ([]okf.Document, []findings.Finding) {
	messages := commitMessagesIn(bundle, directory)
	if len(messages) == 0 {
		return nil, nil
	}
	var out []findings.Finding
	var heads []okf.Document
	successor := map[string]okf.Document{}
	var nodes []string
	edges := map[string][]string{}
	broken := false
	for _, d := range messages {
		nodes = append(nodes, d.ID)
		follows, named := d.Data["follows"].(string)
		if !named {
			heads = append(heads, d)
			continue
		}
		target, known := bundle.Concepts[follows]
		switch {
		case !known || target.Data == nil || follows == d.ID:
			broken = true
		case target.Type() != CommitMessage:
			out = append(out, fail(d, "/follows", "follows does not resolve to a "+CommitMessage+": "+follows))
			broken = true
		case target.Directory != directory:
			out = append(out, fail(d, "/follows", "follows names a commit message of another delivery: "+follows))
			broken = true
		default:
			if earlier, taken := successor[follows]; taken {
				out = append(out, fail(d, "/follows", "follows "+follows+", which "+earlier.ID+" already follows"))
				broken = true
				continue
			}
			successor[follows] = d
			edges[d.ID] = []string{follows}
		}
	}
	if len(heads) == 0 {
		out = append(out, fail(messages[0], "/follows", "every commit message in "+directory+" names follows, so none applies first"))
	}
	for _, d := range heads[min(1, len(heads)):] {
		out = append(out, fail(d, "/type", "follows is missing, but "+heads[0].ID+" already applies first"))
	}
	for _, cycle := range cycles(nodes, edges) {
		out = append(out, fail(bundle.Concepts[cycle[0]], "/follows", "follows forms a cycle: "+strings.Join(cycle, ", ")))
	}
	if broken || len(out) > 0 {
		return nil, out
	}
	chain := []okf.Document{heads[0]}
	for next, more := successor[heads[0].ID]; more; next, more = successor[next.ID] {
		chain = append(chain, next)
	}
	return chain, nil
}

// commitPathsFindings checks that each commit but the last names its paths
// and that the last commits the rest of the worktree, which is the content
// the verdict checked.
func commitPathsFindings(chain []okf.Document) []findings.Finding {
	var out []findings.Finding
	seen := map[string]string{}
	for position, d := range chain {
		paths, listed := d.Data["paths"].([]any)
		if position == len(chain)-1 {
			if d.Data["paths"] != nil {
				out = append(out, fail(d, "/paths", "paths is set on the last commit message, which commits the rest of the worktree"))
			}
			continue
		}
		if !listed || len(paths) == 0 {
			out = append(out, fail(d, "/type", "paths is missing; each commit message except the last names the paths of its commit"))
			continue
		}
		for i, item := range paths {
			path, ok := item.(string)
			if !ok {
				continue
			}
			if earlier, repeated := seen[path]; repeated {
				out = append(out, fail(d, pointer.Index("/paths", i), "path "+path+" is already in the commit of "+earlier))
			}
		}
		for _, item := range paths {
			if path, ok := item.(string); ok {
				if _, repeated := seen[path]; !repeated {
					seen[path] = d.ID
				}
			}
		}
	}
	return out
}

// commitWorkFindings checks that a commit message names the work item of
// its delivery directory, so the order of a directory is the order of one
// work item.
func commitWorkFindings(d okf.Document) []findings.Finding {
	match := commitDirectory.FindStringSubmatch(d.Directory)
	work, named := d.Data["work"].(string)
	if match == nil || !named || work == "work/"+match[1] {
		return nil
	}
	return []findings.Finding{fail(d, "/work", "work must name work/"+match[1]+", the work item of its delivery directory: "+work)}
}

// commitOrderFindings checks the chain and the paths of the commit messages of
// every directory.
func commitOrderFindings(bundle okf.Bundle) []findings.Finding {
	var out []findings.Finding
	for _, directory := range bundle.Directories {
		chain, found := commitChain(bundle, directory)
		out = append(out, found...)
		out = append(out, commitPathsFindings(chain)...)
	}
	return out
}
