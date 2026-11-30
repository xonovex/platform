package jsonout

import (
	"bytes"
	"errors"
	"testing"
)

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("output unavailable") }

func TestWriteIndentsAndEndsTheLine(t *testing.T) {
	var out bytes.Buffer
	if err := Write(&out, map[string]int{"a": 1}); err != nil || out.String() != "{\n  \"a\": 1\n}\n" {
		t.Errorf("Write = %q, %v", out.String(), err)
	}
}

func TestWriteReportsEachFailure(t *testing.T) {
	if err := Write(&bytes.Buffer{}, func() {}); err == nil {
		t.Error("a value without a JSON form passed")
	}
	if err := Write(failingWriter{}, 1); err == nil {
		t.Error("the output error was ignored")
	}
}
