package screen

// Pipeline is the eight phases of a change as connected steps, in the order
// of the workflow. It shows as steps with their words, or as the marks alone
// where the room is small; then the name and the status of each step are in
// the page for assistive technology.
type Pipeline struct {
	Steps []PipelineStep
}

// PipelineStep is one phase of a pipeline: its name, which is a link when
// the phase has a page, the mark and the word of its status, and what it
// counts, as "11 of 11" and "questions". A step that counts nothing has an
// empty figure and unit.
type PipelineStep struct {
	Name   Value
	Mark   Mark
	Status Value
	Figure string
	Unit   string
}
