package ecma

import (
	"regexp"
	"strings"
)

// Pattern compiles an ECMAScript regular expression without flags. The dot
// stops at every line terminator, \s and \S use the ECMAScript white space and
// $ ends the input, as in ECMAScript. A construct that RE2 lacks, such as a
// lookahead or a back reference, fails to compile.
func Pattern(source string) (*regexp.Regexp, error) {
	var out strings.Builder
	inClass := false
	for i := 0; i < len(source); i++ {
		c := source[i]
		if c == '\\' && i+1 < len(source) {
			switch escape := source[i : i+2]; {
			case escape == `\s` && inClass:
				out.WriteString(WhitespaceClass)
			case escape == `\s`:
				out.WriteString("[" + WhitespaceClass + "]")
			case escape == `\S` && !inClass:
				out.WriteString("[^" + WhitespaceClass + "]")
			default:
				out.WriteString(escape)
			}
			i++
			continue
		}
		switch {
		case inClass:
			inClass = c != ']'
			out.WriteByte(c)
		case c == '[':
			inClass = true
			out.WriteByte(c)
		case c == '$':
			out.WriteString(`\z`)
		case c == '.':
			out.WriteString(DotClass)
		default:
			out.WriteByte(c)
		}
	}
	return regexp.Compile(out.String())
}
