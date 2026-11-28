package html

import (
	"html/template"
	"strconv"
	"strings"
	"time"

	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/markdown"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/screen"
	"github.com/xonovex/platform/packages/tooling/cli/agent-cli-go/internal/workflow/screen/graph"
)

var functions = template.FuncMap{
	"rfc3339": func(t time.Time) string { return t.UTC().Format(time.RFC3339) },
	"clock":   func(t time.Time) string { return t.UTC().Format("2006-01-02 15:04 UTC") },
	"badge":   badge,
	"notice":  notice,
	"render":  render,
	"path":    pathData,
	"points":  points,
	"cell":    cell,
	"percent": percent,
	"inc":     func(i int) int { return i + 1 },
	"spaced":  spaced,
	"facts":   func(a, b []screen.Fact) []screen.Fact { return append(append([]screen.Fact{}, a...), b...) },
	"join":    func(list []string) string { return strings.Join(list, ", ") },
	"font":    func() int { return graph.FontSize },
	"part":    func(id, title string) part { return part{ID: id, Title: title} },
	"lines":   func(class string, lines []graph.Line) textLines { return textLines{Class: class, Lines: lines} },
	"pill":    pillOf,
	"navLists": func(prefix string, f screen.Frame) navLists {
		return navLists{Prefix: prefix, Nav: f.Nav, Phases: f.Phases, Outline: f.Outline}
	},
}

// navLists are the lists of one copy of the side navigation. Prefix keeps
// the IDs of its headings apart from those of the other copy.
type navLists struct {
	Prefix  string
	Nav     []screen.NavEntry
	Phases  []screen.NavEntry
	Outline []screen.NavEntry
}

// textLines are the lines of text of one part of a box with the element
// name of that part.
type textLines struct {
	Class string
	Lines []graph.Line
}

// The size of the pill of a count on a line, for the digits of the extra
// small font size.
const (
	pillHeight = 16
	pillDigit  = 7
	pillPad    = 4
	// pillDrop is the distance from the middle of the pill down to the
	// baseline of its digits.
	pillDrop = 4
)

// pill is the rounded box of a count on a line around its label point, and
// the baseline of the count.
type pill struct {
	X, Y, Width, Height, Radius, Baseline int
}

func pillOf(at graph.Point, label string) pill {
	width := pillDigit*len(label) + 2*pillPad
	return pill{X: at.X - width/2, Y: at.Y - pillHeight/2, Width: width, Height: pillHeight, Radius: pillHeight / 2, Baseline: at.Y + pillDrop}
}

// part is a part of a page: the id of its heading and the heading.
type part struct {
	ID    string
	Title string
}

// piece is one value of a list of words and whether a space comes before it.
type piece struct {
	Space bool
	Value screen.Value
}

// spaced puts a space between two values, except before punctuation and after
// a value that ends in a space, so a list of words reads as a sentence.
func spaced(values []screen.Value) []piece {
	out := make([]piece, len(values))
	for i, v := range values {
		out[i] = piece{Value: v, Space: i > 0 && !strings.HasSuffix(values[i-1].Text, " ") && !strings.ContainsAny(v.Text[:min(len(v.Text), 1)], ",.;:)")}
	}
	return out
}

// badge is the class of the badge of a status word: the color of the design
// system whose meaning matches the tone. A neutral word has none.
func badge(t screen.Tone) string {
	switch t {
	case screen.Positive:
		return "badge badge--green"
	case screen.Attention:
		return "badge badge--blue"
	case screen.Risk:
		return "badge badge--red"
	}
	return "badge"
}

// notice is the data-tone of the notice of a tone, empty for a neutral one.
func notice(t screen.Tone) string {
	switch t {
	case screen.Positive:
		return "success"
	case screen.Attention:
		return "info"
	case screen.Risk:
		return "error"
	}
	return ""
}

// percent writes a share as an SVG length in percent: 2500 is "25%" and 3334
// is "33.34%".
func percent(p screen.Percent) string {
	return strconv.FormatFloat(float64(p)/100, 'f', -1, 64) + "%"
}

// cell is the class of a cell of a table by the kind of its column.
func cell(k screen.ColumnKind) string {
	return "record-table__cell record-table__cell--" + string(k)
}

// render renders the Markdown of a body with its resolver.
func render(b screen.Body) template.HTML {
	return markdown.Render(b.Markdown, b.Resolver, b.Part).HTML
}

// pathData is the SVG path data of a route.
func pathData(r graph.Route) string {
	out := []string{"M" + coordinates(r.Start)}
	for _, c := range r.Curves {
		out = append(out, "C"+coordinates(c.C1), coordinates(c.C2), coordinates(c.End))
	}
	return strings.Join(out, " ")
}

// points is the point list of an arrowhead.
func points(head [3]graph.Point) string {
	out := make([]string, len(head))
	for i, p := range head {
		out[i] = strconv.Itoa(p.X) + "," + strconv.Itoa(p.Y)
	}
	return strings.Join(out, " ")
}

func coordinates(p graph.Point) string { return strconv.Itoa(p.X) + " " + strconv.Itoa(p.Y) }
