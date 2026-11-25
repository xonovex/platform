package schema

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/ecma"
	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/pointer"
)

// parseJSON decodes one JSON value, keeping the key order of every object as
// an *ecma.Object. It returns the line of a syntax error.
func parseJSON(text string) (any, int, error) {
	decoder := json.NewDecoder(strings.NewReader(text))
	value, err := readValue(decoder)
	if err == nil {
		if _, extra := decoder.Token(); !errors.Is(extra, io.EOF) {
			err = fmt.Errorf("extra data after the value at offset %d", decoder.InputOffset())
		}
	}
	if err != nil {
		return nil, lineAt(text, errorOffset(err, decoder)), err
	}
	return value, 0, nil
}

func errorOffset(err error, decoder *json.Decoder) int64 {
	var syntax *json.SyntaxError
	if errors.As(err, &syntax) {
		return syntax.Offset
	}
	return decoder.InputOffset()
}

func lineAt(text string, offset int64) int {
	if offset > int64(len(text)) {
		offset = int64(len(text))
	}
	return 1 + strings.Count(text[:offset], "\n")
}

func readValue(decoder *json.Decoder) (any, error) {
	token, err := decoder.Token()
	if err != nil {
		if errors.Is(err, io.EOF) {
			return nil, io.ErrUnexpectedEOF
		}
		return nil, err
	}
	switch t := token.(type) {
	case json.Delim:
		if t == '[' {
			items := []any{}
			for decoder.More() {
				item, err := readValue(decoder)
				if err != nil {
					return nil, err
				}
				items = append(items, item)
			}
			_, err := decoder.Token()
			return items, err
		}
		object := &ecma.Object{Values: map[string]any{}}
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return nil, err
			}
			key := keyToken.(string)
			value, err := readValue(decoder)
			if err != nil {
				return nil, err
			}
			if _, repeated := object.Values[key]; !repeated {
				object.Order = append(object.Order, key)
			}
			object.Values[key] = value
		}
		_, err := decoder.Token()
		return object, err
	}
	return token, nil
}

// jsonLines maps each JSON Pointer of a valid JSON text to the line it starts
// on; a member's pointer starts on the line of its key.
func jsonLines(text string) map[string]int {
	s := lineScanner{text: text, line: 1, lines: map[string]int{}}
	s.value("")
	return s.lines
}

type lineScanner struct {
	text  string
	pos   int
	line  int
	lines map[string]int
}

func (s *lineScanner) locate(pointer string, line int) {
	if _, ok := s.lines[pointer]; !ok {
		s.lines[pointer] = line
	}
}

func (s *lineScanner) at() byte {
	if s.pos < len(s.text) {
		return s.text[s.pos]
	}
	return 0
}

func (s *lineScanner) space() {
	for s.pos < len(s.text) && strings.IndexByte(" \t\n\r", s.text[s.pos]) >= 0 {
		if s.text[s.pos] == '\n' {
			s.line++
		}
		s.pos++
	}
}

func (s *lineScanner) str() string {
	start := s.pos
	s.pos++
	for s.pos < len(s.text) && s.text[s.pos] != '"' {
		if s.text[s.pos] == '\\' {
			s.pos++
		}
		s.pos++
	}
	s.pos++
	var out string
	_ = json.Unmarshal([]byte(s.text[start:min(s.pos, len(s.text))]), &out)
	return out
}

func (s *lineScanner) value(at string) {
	s.space()
	s.locate(at, s.line)
	c := s.at()
	switch c {
	case '{', '[':
		closing := byte('}')
		if c == '[' {
			closing = ']'
		}
		s.pos++
		s.space()
		more := s.at() != closing
		if !more {
			s.pos++
		}
		for index := 0; more; index++ {
			s.space()
			if c == '{' {
				keyLine := s.line
				child := pointer.Key(at, s.str())
				s.locate(child, keyLine)
				s.space()
				s.pos++
				s.value(child)
			} else {
				s.value(pointer.Index(at, index))
			}
			s.space()
			more = s.at() == ','
			s.pos++
		}
	case '"':
		s.str()
	default:
		for s.pos < len(s.text) && strings.IndexByte(" \t\n\r,]}", s.text[s.pos]) < 0 {
			s.pos++
		}
	}
}
