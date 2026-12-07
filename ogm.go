package ogm

// Provenance: the logic of this file is translated from ruudvdd/ogm 0.2.0
// (the OGM object, its validator and its generator,
// https://github.com/ruudvdd/ogm), MIT licence. See NOTICE.

import (
	"crypto/rand"
	"database/sql/driver"
	"encoding"
	"errors"
	"fmt"
)

// Sentinel errors returned by parsing and generation functions. Check them with
// errors.Is. None of their messages contains the input.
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

// OGM is a Belgian structured payment reference (OGM/VCS): ten base digits and
// two check digits, the base modulo 97, written 97 when the remainder is 0.
//
// Every OGM other than the zero value holds a valid reference. The zero value,
// OGM{}, means that there is no reference; IsZero reports it.
//
// OGM compares with == and copies by value. Its methods only read the value, so
// copies can be used from several goroutines at once. UnmarshalText and Scan
// write into the variable they are called on: don't run them on one variable
// from two goroutines at once.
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

// text is what the parsers read: a string, or the bytes of UnmarshalText and
// Scan, without copying them to a string first.
type text interface {
	~string | ~[]byte
}

// Parse parses a Belgian structured payment reference written in any of the
// four common forms, after removing leading and trailing ASCII whitespace
// (space, tab, newline, form feed and carriage return; a vertical tab and
// Unicode whitespace are not removed):
//
//   - +++XXX/XXXX/XXXXX+++
//   - ***XXX/XXXX/XXXXX***
//   - XXX/XXXX/XXXXX
//   - XXXXXXXXXXXX (12 digits)
//
// Mixed delimiters (such as +++...***), whitespace inside the reference,
// non-ASCII digits, the empty string and a wrong check digit are rejected:
// ErrSyntax for the shape, ErrChecksum for the check digits.
func Parse(s string) (OGM, error) {
	return parse(s)
}

// ParseStructured parses a reference in one of the two delimited forms,
// +++XXX/XXXX/XXXXX+++ or ***XXX/XXXX/XXXXX***, and nothing else: no whitespace
// around it, no mixed delimiters, exactly 20 bytes.
//
// It is the equivalent of PHP's Validator::isValid, which rejects the second
// form and accepts a trailing newline.
func ParseStructured(s string) (OGM, error) {
	return parseStructured(s)
}

// ParseDigits parses 12 digits, and nothing else.
//
// It is the equivalent of PHP's Validator::digitsAreValid, which also accepts
// strings such as abcdefghij97 and numbers.
func ParseDigits(s string) (OGM, error) {
	return parseDigits(s)
}

// FromBase returns the reference with the given base: exactly 10 digits. It
// computes the two check digits. The result is the same as
// GenerateWithPrefix(base), without randomness.
func FromBase(base string) (OGM, error) {
	if len(base) != 10 {
		return OGM{}, ErrSyntax
	}
	var digits [12]byte
	for i := range 10 {
		if !isDigit(base[i]) {
			return OGM{}, ErrSyntax
		}
		digits[i] = base[i]
	}
	digits[10], digits[11] = checkDigits(digits)
	return OGM{digits: digits}, nil
}

// MustParse calls Parse(s) and panics if it returns an error. The panic message
// contains s. Use it to initialize a variable with a reference known at write
// time, and in tests and examples: not for text that comes from a request, and
// not for a const, which it cannot initialize.
func MustParse(s string) OGM {
	v, err := Parse(s)
	if err != nil {
		panic(fmt.Sprintf("ogm.MustParse(%q): %v", s, err))
	}
	return v
}

// Generate returns a new reference whose ten base digits are random and
// uniformly distributed, taken from crypto/rand.
//
// It is the equivalent of PHP's Generator::generate(false); String gives the
// formatted output of Generator::generate(true).
//
// Generate does not guarantee that two references differ. Store references
// under a unique index and generate again when an insert conflicts.
func Generate() OGM {
	v, err := generate("", rand.Read)
	if err != nil {
		// Unreachable: the prefix is empty, and crypto/rand.Read never returns
		// an error.
		panic(err)
	}
	return v
}

// GenerateWithPrefix returns a new reference whose base starts with prefix and
// whose other digits are random and uniformly distributed, taken from
// crypto/rand, followed by the two check digits.
//
// It is the equivalent of PHP's Generator::generate($formatted, $prefix). An
// empty prefix is the same as Generate. A prefix of 10 digits leaves nothing
// random: the result is FromBase(prefix).
//
// A prefix with any byte but an ASCII digit gives ErrInvalidPrefix. A prefix
// longer than 10 digits gives ErrPrefixTooLong. The digits are checked first,
// so a prefix of 11 bytes with a letter in it is ErrInvalidPrefix.
//
// GenerateWithPrefix does not guarantee that two references differ, and a long
// prefix leaves few possible references: after 6 digits, 10,000 remain. Enforce
// uniqueness in storage.
func GenerateWithPrefix(prefix string) (OGM, error) {
	return generate(prefix, rand.Read)
}

// Valid reports whether Parse accepts s.
func Valid(s string) bool {
	_, err := parse(s)
	return err == nil
}

// ValidStructured reports whether ParseStructured accepts s.
func ValidStructured(s string) bool {
	_, err := parseStructured(s)
	return err == nil
}

// ValidDigits reports whether ParseDigits accepts s.
func ValidDigits(s string) bool {
	_, err := parseDigits(s)
	return err == nil
}

func parse[T text](s T) (OGM, error) {
	s = trimWhitespace(s)
	switch len(s) {
	case 20:
		return parseStructured(s)
	case 14:
		if s[3] != '/' || s[8] != '/' {
			return OGM{}, ErrSyntax
		}
		var raw [12]byte
		copy(raw[0:3], s[0:3])
		copy(raw[3:7], s[4:8])
		copy(raw[7:12], s[9:14])
		return validate(raw)
	case 12:
		return parseDigits(s)
	default:
		return OGM{}, ErrSyntax
	}
}

func parseStructured[T text](s T) (OGM, error) {
	if len(s) != 20 || s[6] != '/' || s[11] != '/' {
		return OGM{}, ErrSyntax
	}
	mark := s[0]
	if (mark != '+' && mark != '*') || s[1] != mark || s[2] != mark ||
		s[17] != mark || s[18] != mark || s[19] != mark {
		return OGM{}, ErrSyntax
	}
	var raw [12]byte
	copy(raw[0:3], s[3:6])
	copy(raw[3:7], s[7:11])
	copy(raw[7:12], s[12:17])
	return validate(raw)
}

func parseDigits[T text](s T) (OGM, error) {
	if len(s) != 12 {
		return OGM{}, ErrSyntax
	}
	var raw [12]byte
	copy(raw[:], s)
	return validate(raw)
}

// validate checks that raw holds 12 digits whose last two are the check digits
// of the first ten.
func validate(raw [12]byte) (OGM, error) {
	for _, b := range raw {
		if !isDigit(b) {
			return OGM{}, ErrSyntax
		}
	}
	if c0, c1 := checkDigits(raw); raw[10] != c0 || raw[11] != c1 {
		return OGM{}, ErrChecksum
	}
	return OGM{digits: raw}, nil
}

// checkDigits returns the two check digits of the first ten bytes of a
// reference: that number modulo 97, written 97 when the remainder is 0.
func checkDigits(digits [12]byte) (byte, byte) {
	var n uint64
	for _, b := range digits[:10] {
		n = n*10 + uint64(b-'0')
	}
	if rest := n % 97; rest != 0 {
		return '0' + byte(rest/10), '0' + byte(rest%10)
	}
	return '9', '7'
}

// generate is Generate and GenerateWithPrefix, with the source of random bytes
// as a parameter so tests can supply one.
func generate(prefix string, random func([]byte) (int, error)) (OGM, error) {
	for i := range len(prefix) {
		if !isDigit(prefix[i]) {
			return OGM{}, ErrInvalidPrefix
		}
	}
	if len(prefix) > 10 {
		return OGM{}, ErrPrefixTooLong
	}

	var digits [12]byte
	n := copy(digits[:], prefix)
	// Each random byte below 250 gives one digit, byte modulo 10. The other
	// six values are dropped, so that each digit stays as likely as the others.
	var buf [32]byte
	for n < 10 {
		k, err := random(buf[:])
		if err != nil {
			return OGM{}, err
		}
		for _, b := range buf[:k] {
			if b < 250 {
				digits[n] = '0' + b%10
				if n++; n == 10 {
					break
				}
			}
		}
	}
	digits[10], digits[11] = checkDigits(digits)
	return OGM{digits: digits}, nil
}

// IsZero reports whether o is the zero value, OGM{}.
func (o OGM) IsZero() bool {
	return o == OGM{}
}

// String returns o as +++XXX/XXXX/XXXXX+++. The zero value is an empty string.
//
// It is the form of PHP's Generator::generate(true).
func (o OGM) String() string {
	return o.delimited('+')
}

// Asterisks returns o as ***XXX/XXXX/XXXXX***. The zero value is an empty string.
func (o OGM) Asterisks() string {
	return o.delimited('*')
}

// Slashed returns o as XXX/XXXX/XXXXX. The zero value is an empty string.
func (o OGM) Slashed() string {
	if o.IsZero() {
		return ""
	}
	var b [14]byte
	copy(b[0:3], o.digits[0:3])
	b[3] = '/'
	copy(b[4:8], o.digits[3:7])
	b[8] = '/'
	copy(b[9:14], o.digits[7:12])
	return string(b[:])
}

// Digits returns the 12 digits of o. The zero value is an empty string.
//
// It is the form of PHP's Generator::generate(false).
func (o OGM) Digits() string {
	if o.IsZero() {
		return ""
	}
	return string(o.digits[:])
}

// Base returns the first ten digits of o, without the check digits. The zero
// value is an empty string.
func (o OGM) Base() string {
	if o.IsZero() {
		return ""
	}
	return string(o.digits[:10])
}

func (o OGM) delimited(mark byte) string {
	if o.IsZero() {
		return ""
	}
	var b [20]byte
	b[0], b[1], b[2] = mark, mark, mark
	copy(b[3:6], o.digits[0:3])
	b[6] = '/'
	copy(b[7:11], o.digits[3:7])
	b[11] = '/'
	copy(b[12:17], o.digits[7:12])
	b[17], b[18], b[19] = mark, mark, mark
	return string(b[:])
}

// AppendText implements encoding.TextAppender. It appends the String form, and
// nothing for the zero value.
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
	return append(b, '+', '+', '+'), nil
}

// MarshalText implements encoding.TextMarshaler with the String form,
// +++XXX/XXXX/XXXXX+++, or an empty text for the zero value. JSON and form data
// therefore carry the same text.
//
// In a URL query or an application/x-www-form-urlencoded body, send each + as
// %2B, or send Digits instead: a bare + there is read as a space.
func (o OGM) MarshalText() ([]byte, error) {
	return o.AppendText(make([]byte, 0, 20))
}

// UnmarshalText implements encoding.TextUnmarshaler. Empty text gives the zero
// value. Anything else is read by Parse. On an error, o is left as it was.
func (o *OGM) UnmarshalText(text []byte) error {
	if len(text) == 0 {
		*o = OGM{}
		return nil
	}
	parsed, err := parse(text)
	if err != nil {
		return err
	}
	*o = parsed
	return nil
}

// Value implements database/sql/driver.Valuer with the 12 digits, which fit a
// CHAR(12) column. The zero value is NULL.
func (o OGM) Value() (driver.Value, error) {
	if o.IsZero() {
		return nil, nil
	}
	return o.Digits(), nil
}

// Scan implements database/sql.Scanner. NULL gives the zero value. Text is read
// by Parse. An empty string or byte slice, and a value of any other type, give
// an error and leave o as it was, so that an empty column is never stored as
// NULL after a read and a write.
func (o *OGM) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*o = OGM{}
		return nil
	case string:
		if v == "" {
			return ErrSyntax
		}
		parsed, err := parse(v)
		if err != nil {
			return err
		}
		*o = parsed
		return nil
	case []byte:
		if len(v) == 0 {
			return ErrSyntax
		}
		parsed, err := parse(v)
		if err != nil {
			return err
		}
		*o = parsed
		return nil
	default:
		return fmt.Errorf("ogm: cannot scan %T into OGM", src)
	}
}

func isDigit(b byte) bool {
	return '0' <= b && b <= '9'
}

func isWhitespace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\f' || b == '\r'
}

func trimWhitespace[T text](s T) T {
	start, end := 0, len(s)
	for start < end && isWhitespace(s[start]) {
		start++
	}
	for end > start && isWhitespace(s[end-1]) {
		end--
	}
	return s[start:end]
}
