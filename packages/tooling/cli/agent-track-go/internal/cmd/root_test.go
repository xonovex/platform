package cmd

import (
	"errors"
	"io"
	"slices"
	"strings"
	"testing"
)

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }

func TestRootHoldsTheCommandsAndTheVersion(t *testing.T) {
	root := NewRootCommand(Ports{Out: io.Discard})
	var names []string
	for _, command := range root.Commands() {
		names = append(names, command.Name())
	}
	slices.Sort(names)
	if want := []string{"completion", "serve", "status"}; !slices.Equal(names, want) {
		t.Errorf("commands = %v, want %v", names, want)
	}
	var output strings.Builder
	root.SetOut(&output)
	root.SetArgs([]string{"--version"})
	if err := root.Execute(); err != nil || output.String() != "agent-track version dev\n" {
		t.Errorf("--version = %q, %v", output.String(), err)
	}
}
