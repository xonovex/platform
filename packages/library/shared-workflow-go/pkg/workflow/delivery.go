package workflow

// CommitMessage is one Workflow Commit Message of a work item; the body is
// the message. Follows is the message whose commit applies directly before
// this one, empty on the first. Paths are the paths that this commit takes,
// empty on the last, which commits the rest of the worktree.
type CommitMessage struct {
	Meta
	Work    ConceptID
	Branch  string
	Follows ConceptID
	Paths   []string
}

func addCommitMessage(m *Model, meta Meta, f fields) {
	m.CommitMessages = append(m.CommitMessages, CommitMessage{
		Meta:    meta,
		Work:    f.id("work"),
		Branch:  f.text("branch"),
		Follows: f.id("follows"),
		Paths:   f.texts("paths"),
	})
}

// PullRequest is the Workflow Pull Request Description of a work item; the
// header title is the pull request title. Verdict is empty when the
// description cites no verdict.
type PullRequest struct {
	Meta
	Work           ConceptID
	Base           string
	Head           string
	Verdict        ConceptID
	VerdictMatches bool
}

func addPullRequest(m *Model, meta Meta, f fields) {
	verdict := f.id("verdict")
	if verdict == "none" {
		verdict = ""
	}
	m.PullRequests = append(m.PullRequests, PullRequest{
		Meta:           meta,
		Work:           f.id("work"),
		Base:           f.text("base"),
		Head:           f.text("head"),
		Verdict:        verdict,
		VerdictMatches: f.flag("verdict_matches"),
	})
}

// Side is the side of a diff an inline comment belongs to.
type Side string

const (
	// Left is the old side of a diff.
	Left Side = "left"
	// Right is the new side of a diff.
	Right Side = "right"
)

// Label tells what an inline comment explains.
type Label string

const (
	// DecisionLabel marks a comment that explains a decision.
	DecisionLabel Label = "decision"
	// NoteLabel marks any other comment.
	NoteLabel Label = "note"
)

// InlineComment is a Workflow Inline Comment for one line of a diff. Decision
// is empty unless the label is DecisionLabel.
type InlineComment struct {
	Meta
	Work     ConceptID
	FilePath string
	Line     int
	Side     Side
	Marker   string
	Label    Label
	Decision ConceptID
}

func addInlineComment(m *Model, meta Meta, f fields) {
	m.InlineComments = append(m.InlineComments, InlineComment{
		Meta:     meta,
		Work:     f.id("work"),
		FilePath: f.text("path"),
		Line:     f.integer("line"),
		Side:     Side(f.text("side")),
		Marker:   f.text("marker"),
		Label:    Label(f.text("label")),
		Decision: f.id("decision"),
	})
}
