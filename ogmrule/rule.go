package ogmrule

import (
	"context"
	"reflect"
	"strconv"
	"strings"

	"github.com/bowerbird-si/laravel-go-ogm"
	"go.laravel.com/validation"
)

// mode selects which representations a Rule accepts.
type mode uint8

const (
	modeAny        mode = iota // zero value: every form ogm.Parse accepts
	modeStructured             // only +++XXX/XXXX/XXXXX+++ or ***XXX/XXXX/XXXXX***
	modeDigits                 // only 12 plain digits
)

// Default messages for each mode. Placeholders such as :attribute expand.
const (
	anyMessage        = "The :attribute field must be a valid structured payment reference (OGM)."
	structuredMessage = "The :attribute field must be a structured payment reference like +++123/4567/89002+++."
	digitsMessage     = "The :attribute field must be a 12-digit structured payment reference."
)

// Rule is a Laravel for Go validation rule that checks a Belgian structured
// payment reference (OGM/VCS). The zero value is the same as Any.
//
// Like the framework's built-in rules, Rule skips a field that is missing,
// null, or blank; add rule.Required when the field must be sent.
//
// Bind the field as a string (or *string, or validation.Sometimes[string]):
// numbers, booleans, lists, and other types fail, because a JSON number loses
// leading zeros. A field typed ogm.OGM passes Any when it holds a reference
// that was submitted as text, and fails Structured and Digits, since binding
// has already removed the form it was submitted in.
type Rule struct {
	mode    mode
	message string
}

var _ validation.Rule = Rule{}

// Any returns a Rule that accepts every form ogm.Parse accepts:
// +++XXX/XXXX/XXXXX+++, ***XXX/XXXX/XXXXX***, XXX/XXXX/XXXXX, and 12 plain
// digits, with surrounding ASCII whitespace allowed.
//
// Its message is "The :attribute field must be a valid structured payment
// reference (OGM).".
func Any() Rule { return Rule{mode: modeAny} }

// Structured returns a Rule that accepts only +++XXX/XXXX/XXXXX+++ or
// ***XXX/XXXX/XXXXX***, exactly, like PHP's Validator::isValid.
//
// Its message is "The :attribute field must be a structured payment reference
// like +++123/4567/89002+++.".
func Structured() Rule { return Rule{mode: modeStructured} }

// Digits returns a Rule that accepts only 12 plain digits, like PHP's
// Validator::digitsAreValid.
//
// Its message is "The :attribute field must be a 12-digit structured payment
// reference.".
func Digits() Rule { return Rule{mode: modeDigits} }

// Message returns a copy of r that reports text instead of its default message.
// Placeholders such as :attribute still expand.
func (r Rule) Message(text string) Rule {
	r.message = text
	return r
}

// Validate checks field against r. It returns nil, or a *validation.Failure
// with Rule "ogm"; it never returns another error.
func (r Rule) Validate(ctx context.Context, field validation.Field) error {
	if !r.check(field) {
		return &validation.Failure{Rule: "ogm", Message: r.text()}
	}
	return nil
}

func (r Rule) check(field validation.Field) bool {
	switch value := field.Value.(type) {
	case nil:
		return false
	case *ogm.OGM:
		if value == nil {
			return false
		}
		return r.checkBound(*value, field)
	case ogm.OGM:
		return r.checkBound(value, field)
	}

	value := reflect.ValueOf(field.Value)
	if value.Kind() != reflect.String {
		return false
	}
	text := value.String()

	var err error
	switch r.mode {
	case modeStructured:
		_, err = ogm.ParseStructured(text)
	case modeDigits:
		_, err = ogm.ParseDigits(text)
	default:
		_, err = ogm.Parse(text)
	}
	return err == nil
}

// checkBound checks a field that holds an ogm.OGM. Binding already ran
// ogm.Parse on the submitted text, so only Any can accept it, and only when the
// request sent text: a JSON number reads as digits before the leading zeros
// are lost.
func (r Rule) checkBound(value ogm.OGM, field validation.Field) bool {
	if r.mode != modeAny || value.IsZero() {
		return false
	}
	return !nonTextInput(field.Input(), field.Path)
}

func (r Rule) text() string {
	if r.message != "" {
		return r.message
	}
	switch r.mode {
	case modeStructured:
		return structuredMessage
	case modeDigits:
		return digitsMessage
	default:
		return anyMessage
	}
}

// nonTextInput reports whether the request sent anything other than text for
// the field at path. It returns false when the input has nothing there, as
// when a struct is validated without a request. A path can also name one key
// that contains a dot, so both spellings are checked: a string under one must
// not hide a number under the other.
func nonTextInput(input any, path string) bool {
	head, rest, nested := strings.Cut(path, ".")
	switch node := input.(type) {
	case map[string]any:
		if sent := node[path]; sent != nil {
			if _, isText := sent.(string); !isText {
				return true
			}
		}
		return nested && nonTextInput(node[head], rest)
	case []any:
		index, err := strconv.Atoi(head)
		if err != nil || index < 0 || index >= len(node) {
			return false
		}
		if nested {
			return nonTextInput(node[index], rest)
		}
		_, isText := node[index].(string)
		return node[index] != nil && !isText
	default:
		return false
	}
}
