// Package jsonout writes the JSON form of a command's result, which every
// command-line tool prints with the same layout.
package jsonout

import (
	"encoding/json"
	"fmt"
	"io"
)

// Write prints value as indented JSON that ends with a newline.
func Write(out io.Writer, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("encode JSON: %w", err)
	}
	_, err = fmt.Fprintf(out, "%s\n", data)
	return err
}
