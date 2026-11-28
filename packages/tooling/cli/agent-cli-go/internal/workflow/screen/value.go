package screen

import (
	"time"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/markdown"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/screen/graph"
)

// Tone is what a status word asks of the reader. The word always carries the
// meaning; the HTML adapter gives each tone the color that supports it.
type Tone string

const (
	// Neutral asks nothing: a fact, or a state that waits on something else.
	Neutral Tone = "neutral"
	// Positive is a state that is done or holds.
	Positive Tone = "positive"
	// Attention is a state whose next step is a run or a person.
	Attention Tone = "attention"
	// Risk is a state that fails.
	Risk Tone = "risk"
)

// Value is one value of a page: a text, a link, a status word, an instant or
// code. A value with a URL is a link, one with a tone is a status word, and
// one with a nonzero At is an instant with its age.
type Value struct {
	Text     string
	URL      string
	External bool
	Tone     Tone
	At       time.Time
	Age      string
	Code     bool
}

// Fact is one labelled entry of a list of facts.
type Fact struct {
	Label  string
	Values []Value
}

// Column is one column of a table and the kind of its cells.
type Column struct {
	Text string
	Kind ColumnKind
}

// ColumnKind is what the cells of a column hold, which sets how they wrap.
type ColumnKind string

const (
	// Plain cells hold short values.
	Plain ColumnKind = "plain"
	// Prose cells hold sentences, which need room to wrap.
	Prose ColumnKind = "prose"
	// Status cells hold status words, which never wrap.
	Status ColumnKind = "status"
	// Key cells hold the ID of the row.
	Key ColumnKind = "key"
)

// Table is a table of rows that the reader compares on fixed columns. Each
// row may carry an id so a link can point at it.
type Table struct {
	Caption string
	Columns []Column
	Rows    []Row
}

// Row is one row of a table.
type Row struct {
	ID    string
	Cells []Cell
}

// Cell is one cell of a table: its values, or the result of a criterion.
type Cell struct {
	Values []Value
	Result *Result
}

// Result is the result of a criterion as the reader must act on it: the
// word, and for an accepted criterion the result of the verdict and the
// decision that accepts it. Withdrawn names the decisions whose acceptance no
// longer holds.
type Result struct {
	Word      Value
	Verdict   string
	By        Value
	Withdrawn []Value
}

// Entry is one entry of a list: its main values and the secondary values of
// its meta line.
type Entry struct {
	ID   string
	Main []Value
	Meta []Value
}

// Notice is a sentence that the page shows in a box of its tone.
type Notice struct {
	Tone Tone
	Text []Value
}

// Body is a body of a document, or a part of it, under its heading with its
// id: the part of the Markdown that the HTML adapter renders with the
// resolver, or a text shown as it is, and the frontmatter text of an
// extension document. Outline is the outline of the part.
type Body struct {
	Heading     string
	ID          string
	Markdown    string
	Resolver    markdown.Resolver
	Part        markdown.Part
	Verbatim    string
	Frontmatter string
	Outline     []markdown.Heading
}

// Run is one run of a skill: when, which skill, what it did, who ran it and
// its log entry.
type Run struct {
	At     Value
	Skill  string
	Action string
	By     string
	Entry  Value
}

// Graph is a dependency graph: the layout of its boxes and the edges in the
// order of the layout's routes, each with whether its dependency is done.
// Summary says what the graph holds, Open is whether the page shows the
// drawing at once, and Keys are the signs that the drawing uses. Describes is
// the id of the list that says the same in words.
type Graph struct {
	ID        string
	Caption   string
	Summary   string
	Open      bool
	Describes string
	Layout    graph.Layout
	Nodes     []Node
	Edges     []Edge
	Keys      GraphKeys
}

// GraphKeys are the signs that a dependency graph uses, so its legend
// explains those and no other: an edge whose dependency is not done, an
// edge whose dependency is done, a failing item, an item of another package
// and the marks of the steps of an item.
type GraphKeys struct {
	Waits    bool
	Done     bool
	Failing  bool
	External bool
	Marks    bool
}

// Node is one node of a graph: the link to its item, the full title, which
// the box may cut, its status line, its tone, the sentence that names it
// with its status and its steps, the marks of the steps of a current item,
// each at its place in the drawing, and the package of an item of another
// package.
type Node struct {
	URL      string
	Title    string
	Status   string
	Tone     Tone
	Label    string
	Marks    []NodeMark
	External string
}

// NodeMark is the mark of one step of an item at the corner of its square
// in a drawing.
type NodeMark struct {
	Mark Mark
	At   graph.Point
}

// Edge is one edge of a graph: whether the dependency it starts at is done.
type Edge struct {
	Done bool
}

func text(s string) Value { return Value{Text: s} }

func code(s string) Value { return Value{Text: s, Code: true} }

func word(s string, t Tone) Value { return Value{Text: s, Tone: t} }

func link(s, url string) Value { return Value{Text: s, URL: url} }
