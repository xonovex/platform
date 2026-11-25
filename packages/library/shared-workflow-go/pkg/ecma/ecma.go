// Package ecma holds the text and value rules of ECMAScript that the Workflow
// bundle contract inherits from its reference validator: white space, the
// UTF-16 order of strings, Number and JSON text, and the regular expression
// dialect of a schema pattern. Matching them byte for byte keeps every message
// and every order identical to the validator's.
package ecma

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
)

// whitespace lists the WhiteSpace and LineTerminator code points of ECMAScript.
const whitespace = "\t\n\v\f\r \u00a0\u1680\u2000\u2001\u2002\u2003\u2004\u2005\u2006\u2007\u2008\u2009\u200a\u2028\u2029\u202f\u205f\u3000\ufeff"

// WhitespaceClass is the content of a regular expression character class that
// matches exactly the ECMAScript white space.
const WhitespaceClass = `\t\n\x{0b}\f\r \x{a0}\x{1680}\x{2000}-\x{200a}\x{2028}\x{2029}\x{202f}\x{205f}\x{3000}\x{feff}`

// DotClass is a character class that matches what the ECMAScript dot matches:
// any code point but a line terminator.
const DotClass = `[^\n\r\x{2028}\x{2029}]`

// IsWhitespace reports whether r is ECMAScript white space.
func IsWhitespace(r rune) bool { return strings.ContainsRune(whitespace, r) }

// Trim removes leading and trailing ECMAScript white space, as String.trim.
func Trim(text string) string { return strings.Trim(text, whitespace) }

// TrimEnd removes trailing ECMAScript white space, as String.trimEnd.
func TrimEnd(text string) string { return strings.TrimRight(text, whitespace) }

// Collapse replaces each run of white space by one space and trims the result.
func Collapse(text string) string {
	return Trim(strings.Join(strings.FieldsFunc(text, IsWhitespace), " "))
}

// Compare orders two strings by their UTF-16 code units, so an order never
// depends on the locale of the machine. It returns -1, 0 or 1.
func Compare(a, b string) int {
	x, y := utf16.Encode([]rune(a)), utf16.Encode([]rune(b))
	for i := 0; i < len(x) && i < len(y); i++ {
		if x[i] != y[i] {
			if x[i] < y[i] {
				return -1
			}
			return 1
		}
	}
	switch {
	case len(x) < len(y):
		return -1
	case len(x) > len(y):
		return 1
	}
	return 0
}

// Less reports whether a sorts before b in UTF-16 code unit order.
func Less(a, b string) bool { return Compare(a, b) < 0 }

// IsInteger reports whether v is a number with no fraction.
func IsInteger(v any) bool {
	f, ok := v.(float64)
	return ok && !math.IsInf(f, 0) && f == math.Trunc(f)
}

// Number formats a number as Number::toString does, so 1.0 prints as 1 and
// 1e21 as 1e+21.
func Number(value float64) string {
	switch {
	case math.IsNaN(value):
		return "NaN"
	case math.IsInf(value, 1):
		return "Infinity"
	case math.IsInf(value, -1):
		return "-Infinity"
	case value == 0:
		return "0"
	}
	sign := ""
	if value < 0 {
		sign = "-"
	}
	mantissa, exponent, _ := strings.Cut(strconv.FormatFloat(math.Abs(value), 'e', -1, 64), "e")
	digits := strings.Replace(mantissa, ".", "", 1)
	power, _ := strconv.Atoi(exponent)
	k, n := len(digits), power+1
	switch {
	case k <= n && n <= 21:
		return sign + digits + strings.Repeat("0", n-k)
	case 0 < n && n <= 21:
		return sign + digits[:n] + "." + digits[n:]
	case -6 < n && n <= 0:
		return sign + "0." + strings.Repeat("0", -n) + digits
	}
	e := n - 1
	tail := "e+" + strconv.Itoa(e)
	if e < 0 {
		tail = "e-" + strconv.Itoa(-e)
	}
	if k == 1 {
		return sign + digits + tail
	}
	return sign + digits[:1] + "." + digits[1:] + tail
}

// Object is a JSON object that keeps the order its keys were written in, as
// an ECMAScript object does.
type Object struct {
	Order  []string
	Values map[string]any
}

// Keys returns the keys of an object in ECMAScript property order: keys that
// are array indexes ascending, then the others in insertion order.
func (o *Object) Keys() []string { return propertyOrder(o.Order) }

// Keys returns the keys of a map in ECMAScript property order. A Go map keeps
// no insertion order, so the keys that are not array indexes follow in UTF-16
// order.
func Keys(object map[string]any) []string {
	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool { return Less(keys[i], keys[j]) })
	return propertyOrder(keys)
}

func propertyOrder(keys []string) []string {
	var indexes, others []string
	for _, key := range keys {
		if isArrayIndex(key) {
			indexes = append(indexes, key)
		} else {
			others = append(others, key)
		}
	}
	sort.SliceStable(indexes, func(i, j int) bool {
		a, _ := strconv.ParseUint(indexes[i], 10, 64)
		b, _ := strconv.ParseUint(indexes[j], 10, 64)
		return a < b
	})
	return append(indexes, others...)
}

func isArrayIndex(key string) bool {
	if key == "" || (len(key) > 1 && key[0] == '0') {
		return false
	}
	for _, c := range key {
		if c < '0' || c > '9' {
			return false
		}
	}
	n, err := strconv.ParseUint(key, 10, 64)
	return err == nil && n < 1<<32-1
}

// Stringify renders a value as JSON.stringify does without indentation. A
// value is nil, a bool, a float64, a string, a []any, a map[string]any or an
// *Object.
func Stringify(value any) string {
	switch v := value.(type) {
	case nil:
		return "null"
	case bool:
		return strconv.FormatBool(v)
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return "null"
		}
		return Number(v)
	case string:
		return quote(v)
	case []any:
		parts := make([]string, len(v))
		for i, item := range v {
			parts[i] = Stringify(item)
		}
		return "[" + strings.Join(parts, ",") + "]"
	case map[string]any:
		return object(Keys(v), v)
	case *Object:
		return object(v.Keys(), v.Values)
	}
	return "null"
}

func object(keys []string, values map[string]any) string {
	parts := make([]string, len(keys))
	for i, key := range keys {
		parts[i] = quote(key) + ":" + Stringify(values[key])
	}
	return "{" + strings.Join(parts, ",") + "}"
}

// String converts a value to text as String(value) does.
func String(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case nil:
		return "null"
	case bool:
		return strconv.FormatBool(v)
	case float64:
		return Number(v)
	case []any:
		parts := make([]string, len(v))
		for i, item := range v {
			if item != nil {
				parts[i] = String(item)
			}
		}
		return strings.Join(parts, ",")
	}
	return "[object Object]"
}

func quote(text string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range text {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		default:
			if r < 0x20 {
				b.WriteString(`\u00`)
				b.WriteString(strconv.FormatInt(int64(r)>>4, 16))
				b.WriteString(strconv.FormatInt(int64(r)&0xf, 16))
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
	return b.String()
}
