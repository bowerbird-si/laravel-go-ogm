package ogm

import (
	"crypto/rand"
	"database/sql/driver"
	"encoding"
	"errors"
	"fmt"
)

// Sentinel errors returned by parsing and generation functions. Callers should
// inspect errors with errors.Is. Error messages never echo the input value.
var (
	// ErrSyntax reports an input that does not match an accepted OGM/VCS shape,
	// has the wrong length, or contains non-ASCII-digit characters where digits
	// are required. Syntax errors always take precedence over ErrChecksum.
	ErrSyntax = errors.New("ogm: invalid syntax")

	// ErrChecksum reports a well-formed 12-digit reference whose last two
	// control digits do not equal the mod-97 check value of the first ten
	// digits (with remainder 0 encoded as 97).
	ErrChecksum = errors.New("ogm: check digits do not match")

	// ErrInvalidPrefix reports a generation prefix containing a byte outside
	// ASCII '0'-'9'. Checked before ErrPrefixTooLong.
	ErrInvalidPrefix = errors.New("ogm: prefix contains a non-digit")

	// ErrPrefixTooLong reports a generation prefix longer than 10 ASCII digits.
	// Equivalent to PHP's Ruudvdd\OGM\Exception\TooMuchDigits.
	ErrPrefixTooLong = errors.New("ogm: prefix longer than 10 digits")
)

// OGM is a Belgian structured payment reference (OGM/VCS): ten base ASCII
// digits followed by two mod-97 check digits (where remainder 0 is encoded as
// 97).
//
// Every non-zero OGM is valid by construction. The zero value OGM{} represents
// the absence of a reference; see IsZero. OGM values are comparable with ==,
// safe to copy, and safe for concurrent use.
type OGM struct {
	digits [12]byte
}

var (
	_ fmt.Stringer             = OGM{}
	_ encoding.TextMarshaler   = OGM{}
	_ encoding.TextAppender    = OGM{}
	_ encoding.TextUnmarshaler = (*OGM)(nil)
	_ driver.Valuer            = OGM{}
)

// Parse parses a Belgian structured payment reference in any of the four common
// representations after stripping leading and trailing ASCII whitespace
// (' ', '\t', '\n', '\f', '\r'; vertical tab '\v' and Unicode whitespace are
// not stripped):
//
//   - +++XXX/XXXX/XXXXX+++
//   - ***XXX/XXXX/XXXXX***
//   - XXX/XXXX/XXXXX
//   - XXXXXXXXXXXX (12 ASCII digits)
//
// Mixed delimiters (such as +++...***), internal whitespace, non-ASCII digits,
// and empty strings return ErrSyntax. Well-formed inputs with invalid check
// digits return ErrChecksum.
func Parse(s string) (OGM, error) {
	s = trimASCIIWhitespace(s)
	switch len(s) {
	case 20:
		return ParseStructured(s)
	case 14:
		return parseSlashed(s)
	case 12:
		return ParseDigits(s)
	default:
		return OGM{}, ErrSyntax
	}
}

// ParseStructured parses a strictly formatted reference in either
// +++XXX/XXXX/XXXXX+++ or ***XXX/XXXX/XXXXX*** form (exact 20 bytes, no
// leading or trailing whitespace, no mixed delimiters).
//
// Equivalent to PHP's Ruudvdd\OGM\Validator::isValid, while accepting
// ***...*** delimiters and rejecting trailing newlines.
func ParseStructured(s string) (OGM, error) {
	if len(s) != 20 {
		return OGM{}, ErrSyntax
	}
	plus := s[0] == '+' && s[1] == '+' && s[2] == '+' && s[17] == '+' && s[18] == '+' && s[19] == '+'
	star := s[0] == '*' && s[1] == '*' && s[2] == '*' && s[17] == '*' && s[18] == '*' && s[19] == '*'
	if (!plus && !star) || s[6] != '/' || s[11] != '/' {
		return OGM{}, ErrSyntax
	}
	var raw [12]byte
	copy(raw[0:3], s[3:6])
	copy(raw[3:7], s[7:11])
	copy(raw[7:12], s[12:17])
	return validateDigits(raw)
}

func parseSlashed(s string) (OGM, error) {
	if len(s) != 14 || s[3] != '/' || s[8] != '/' {
		return OGM{}, ErrSyntax
	}
	var raw [12]byte
	copy(raw[0:3], s[0:3])
	copy(raw[3:7], s[4:8])
	copy(raw[7:12], s[9:14])
	return validateDigits(raw)
}

// ParseDigits parses a strictly formatted 12-digit reference (exact 12 ASCII
// digits, no whitespace or separators).
//
// Equivalent to PHP's Ruudvdd\OGM\Validator::digitsAreValid, without PHP's
// integer-coercion acceptance of non-digit characters.
func ParseDigits(s string) (OGM, error) {
	if len(s) != 12 {
		return OGM{}, ErrSyntax
	}
	var raw [12]byte
	copy(raw[:], s)
	return validateDigits(raw)
}

// FromBase constructs an OGM deterministically from exactly 10 ASCII base
// digits, computing and appending the two mod-97 check digits (with remainder
// 0 encoded as 97).
func FromBase(base string) (OGM, error) {
	if len(base) != 10 {
		return OGM{}, ErrSyntax
	}
	var digits [12]byte
	for i := range 10 {
		if !isASCIIDigit(base[i]) {
			return OGM{}, ErrSyntax
		}
		digits[i] = base[i]
	}
	digits[10], digits[11] = computeCheckDigits(digits[:10])
	return OGM{digits: digits}, nil
}

// MustParse calls Parse(s) and panics if it returns an error. It is intended
// for package-level constants, examples, and tests.
func MustParse(s string) OGM {
	v, err := Parse(s)
	if err != nil {
		panic(fmt.Sprintf("ogm.MustParse(%q): %v", s, err))
	}
	return v
}

// Generate creates a new random OGM with 10 uniformly distributed digits from
// crypto/rand followed by two mod-97 check digits.
//
// Equivalent to PHP's Ruudvdd\OGM\Generator::generate(false) (call .String()
// for the formatted +++XXX/XXXX/XXXXX+++ form).
//
// Generate does not guarantee uniqueness across calls; store generated
// references under a unique database index when uniqueness is required.
func Generate() OGM {
	v, err := generateWithRand("", rand.Read)
	if err != nil {
		// Unreachable: prefix is empty and crypto/rand.Read cannot fail in Go 1.24+.
		panic(err)
	}
	return v
}

// GenerateWithPrefix creates a new OGM starting with prefix (0 to 10 ASCII
// digits), filling the remaining base digits uniformly from crypto/rand, and
// appending the two mod-97 check digits.
//
// Equivalent to PHP's Ruudvdd\OGM\Generator::generate($formatted, $prefix).
// Passing "" behaves like Generate(); passing 10 ASCII digits produces the
// same deterministic result as FromBase(prefix).
//
// Non-ASCII-digit prefixes return ErrInvalidPrefix (checked before length);
// prefixes of more than 10 ASCII digits return ErrPrefixTooLong.
//
// GenerateWithPrefix does not guarantee uniqueness across calls (for example,
// a 6-digit prefix leaves only 10,000 possible references); enforce uniqueness
// in storage when required.
func GenerateWithPrefix(prefix string) (OGM, error) {
	return generateWithRand(prefix, rand.Read)
}

func generateWithRand(prefix string, readRand func([]byte) (int, error)) (OGM, error) {
	for i := range len(prefix) {
		if !isASCIIDigit(prefix[i]) {
			return OGM{}, ErrInvalidPrefix
		}
	}
	if len(prefix) > 10 {
		return OGM{}, ErrPrefixTooLong
	}

	var digits [12]byte
	n := copy(digits[:], prefix)
	if n < 10 {
		var buf [32]byte
		for n < 10 {
			k, err := readRand(buf[:])
			if err != nil {
				return OGM{}, err
			}
			for i := range k {
				if buf[i] < 250 {
					digits[n] = '0' + buf[i]%10
					n++
					if n == 10 {
						break
					}
				}
			}
		}
	}
	digits[10], digits[11] = computeCheckDigits(digits[:10])
	return OGM{digits: digits}, nil
}

// Valid reports whether s is accepted by Parse.
func Valid(s string) bool {
	_, err := Parse(s)
	return err == nil
}

// ValidStructured reports whether s is accepted by ParseStructured.
//
// Equivalent to PHP's Ruudvdd\OGM\Validator::isValid (with the *** delimiter
// bug and trailing-newline quirk fixed).
func ValidStructured(s string) bool {
	_, err := ParseStructured(s)
	return err == nil
}

// ValidDigits reports whether s is accepted by ParseDigits.
//
// Equivalent to PHP's Ruudvdd\OGM\Validator::digitsAreValid (without PHP's
// integer-coercion acceptance of non-digit strings).
func ValidDigits(s string) bool {
	_, err := ParseDigits(s)
	return err == nil
}

// IsZero reports whether o is the zero value OGM{}.
func (o OGM) IsZero() bool {
	return o == (OGM{})
}

// String formats o as +++XXX/XXXX/XXXXX+++, or returns "" for the zero value.
//
// Equivalent to the formatted output of PHP's Ruudvdd\OGM\Generator::generate(true).
func (o OGM) String() string {
	if o.IsZero() {
		return ""
	}
	return o.formatDelimited('+')
}

// Asterisks formats o as ***XXX/XXXX/XXXXX***, or returns "" for the zero value.
func (o OGM) Asterisks() string {
	if o.IsZero() {
		return ""
	}
	return o.formatDelimited('*')
}

// Slashed formats o as XXX/XXXX/XXXXX, or returns "" for the zero value.
func (o OGM) Slashed() string {
	if o.IsZero() {
		return ""
	}
	var buf [14]byte
	copy(buf[0:3], o.digits[0:3])
	buf[3] = '/'
	copy(buf[4:8], o.digits[3:7])
	buf[8] = '/'
	copy(buf[9:14], o.digits[7:12])
	return string(buf[:])
}

// Digits returns the 12 plain ASCII digits of o, or "" for the zero value.
func (o OGM) Digits() string {
	if o.IsZero() {
		return ""
	}
	return string(o.digits[:])
}

// Base returns the first 10 ASCII digits of o (without the check digits), or
// "" for the zero value.
func (o OGM) Base() string {
	if o.IsZero() {
		return ""
	}
	return string(o.digits[:10])
}

func (o OGM) formatDelimited(delim byte) string {
	var buf [20]byte
	buf[0], buf[1], buf[2] = delim, delim, delim
	copy(buf[3:6], o.digits[0:3])
	buf[6] = '/'
	copy(buf[7:11], o.digits[3:7])
	buf[11] = '/'
	copy(buf[12:17], o.digits[7:12])
	buf[17], buf[18], buf[19] = delim, delim, delim
	return string(buf[:])
}

// AppendText implements encoding.TextAppender, appending the +++XXX/XXXX/XXXXX+++
// representation (or nothing for the zero value).
func (o OGM) AppendText(b []byte) ([]byte, error) {
	if o.IsZero() {
		return b, nil
	}
	b = append(b, '+', '+', '+')
	b = append(b, o.digits[0:3]...)
	b = append(b, '/')
	b = append(b, o.digits[3:7]...)
	b = append(b, '/')
	b = append(b, o.digits[7:12]...)
	b = append(b, '+', '+', '+')
	return b, nil
}

// MarshalText implements encoding.TextMarshaler, encoding o as
// +++XXX/XXXX/XXXXX+++ (or an empty byte slice for the zero value).
//
// When placing an OGM in URL query parameters or application/x-www-form-urlencoded
// bodies, percent-encode '+' signs or use Digits().
func (o OGM) MarshalText() ([]byte, error) {
	if o.IsZero() {
		return []byte{}, nil
	}
	return o.AppendText(make([]byte, 0, 20))
}

// UnmarshalText implements encoding.TextUnmarshaler. An empty byte slice sets
// *o to the zero value; any non-empty input is parsed leniently via Parse.
// On error, *o is left unchanged.
func (o *OGM) UnmarshalText(text []byte) error {
	if len(text) == 0 {
		*o = OGM{}
		return nil
	}
	parsed, err := Parse(string(text))
	if err != nil {
		return err
	}
	*o = parsed
	return nil
}

// Value implements database/sql/driver.Valuer. A non-zero OGM is stored as its
// canonical 12-digit string (fitting a CHAR(12) column); the zero value is
// stored as SQL NULL.
func (o OGM) Value() (driver.Value, error) {
	if o.IsZero() {
		return nil, nil
	}
	return o.Digits(), nil
}

// Scan implements database/sql.Scanner. SQL NULL (nil) sets *o to the zero
// value. Non-empty string or []byte values are parsed via Parse. Empty strings,
// empty byte slices (including typed []byte(nil)), and unsupported types return
// an error and leave *o unchanged.
func (o *OGM) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*o = OGM{}
		return nil
	case string:
		if v == "" {
			return ErrSyntax
		}
		parsed, err := Parse(v)
		if err != nil {
			return err
		}
		*o = parsed
		return nil
	case []byte:
		if len(v) == 0 {
			return ErrSyntax
		}
		parsed, err := Parse(string(v))
		if err != nil {
			return err
		}
		*o = parsed
		return nil
	default:
		return fmt.Errorf("ogm: cannot scan %T into OGM", src)
	}
}

func validateDigits(raw [12]byte) (OGM, error) {
	for i := range 12 {
		if !isASCIIDigit(raw[i]) {
			return OGM{}, ErrSyntax
		}
	}
	c0, c1 := computeCheckDigits(raw[:10])
	if raw[10] != c0 || raw[11] != c1 {
		return OGM{}, ErrChecksum
	}
	return OGM{digits: raw}, nil
}

func computeCheckDigits(base []byte) (byte, byte) {
	var n uint64
	for i := range 10 {
		n = n*10 + uint64(base[i]-'0')
	}
	rem := n % 97
	if rem == 0 {
		rem = 97
	}
	return byte('0' + rem/10), byte('0' + rem%10)
}

func isASCIIDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

func isASCIIWhitespace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\f' || b == '\r'
}

func trimASCIIWhitespace(s string) string {
	start := 0
	for start < len(s) && isASCIIWhitespace(s[start]) {
		start++
	}
	end := len(s)
	for end > start && isASCIIWhitespace(s[end-1]) {
		end--
	}
	return s[start:end]
}
