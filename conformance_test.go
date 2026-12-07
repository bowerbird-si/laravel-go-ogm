package ogm_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-ogm"
)

// The PHP parity fixtures are copied unchanged from bowerbird-si/laravel-rust-ogm (see
// testdata/conformance/SOURCE): cases/<group>.json holds the inputs, fixtures/<group>.json
// holds what PHP returned for each case id.

const conformanceDir = "testdata/conformance"

type conformanceCase struct {
	ID        string          `json:"id"`
	Fn        string          `json:"fn"`
	Input     string          `json:"input"`
	Formatted bool            `json:"formatted"`
	Prefix    json.RawMessage `json:"prefix"`
}

type phpOutput struct {
	Valid    bool     `json:"valid"`
	Value    string   `json:"value"`
	Error    string   `json:"error"`
	Message  string   `json:"message"`
	Warnings []string `json:"warnings"`
}

func readCases(t *testing.T, group string) []conformanceCase {
	t.Helper()
	return readConformance[struct {
		Cases []conformanceCase `json:"cases"`
	}](t, filepath.Join("cases", group+".json")).Cases
}

// readFixtures maps every case id to PHP's output, and fails on a duplicate id.
func readFixtures(t *testing.T, group string) map[string]phpOutput {
	t.Helper()
	file := readConformance[struct {
		Cases []struct {
			ID  string    `json:"id"`
			Out phpOutput `json:"out"`
		} `json:"cases"`
	}](t, filepath.Join("fixtures", group+".json"))
	out := make(map[string]phpOutput, len(file.Cases))
	for _, c := range file.Cases {
		if _, dup := out[c.ID]; dup {
			t.Fatalf("fixtures/%s.json: duplicate case id %q", group, c.ID)
		}
		out[c.ID] = c.Out
	}
	return out
}

func readConformance[T any](t *testing.T, name string) T {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(conformanceDir, name))
	if err != nil {
		t.Fatalf("read %s: %v", name, err)
	}
	var value T
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatalf("decode %s: %v", name, err)
	}
	return value
}

func TestConformanceValidate(t *testing.T) {
	cases := readCases(t, "validate")
	php := readFixtures(t, "validate")

	// Where Go deliberately differs from PHP (the diverged rows in parity.toml and the
	// README's "Differences from PHP"): what Go answers, and why.
	divergences := map[string]struct {
		goValid bool
		reason  string
	}{
		// Validator::isValid rejects ***...***, although the PHP README documents that form.
		"structured-valid-asterisks-php-bug": {true, "Go accepts ***XXX/XXXX/XXXXX***"},
		// PCRE's $ matches before a final newline, so PHP accepts a trailing LF.
		"structured-trailing-lf-php-quirk": {false, "Go rejects a trailing newline"},
		// (int) stops at the first non-digit: PHP reads these as 0 followed by 97, or 1 by 1.
		"digits-coercion-alpha-php-bug":      {false, "Go requires 12 ASCII digits"},
		"digits-coercion-trailing-x-php-bug": {false, "Go requires 12 ASCII digits"},
		"digits-coercion-hex-php-bug":        {false, "Go requires 12 ASCII digits"},
		"digits-coercion-spaces-php-bug":     {false, "Go requires 12 ASCII digits"},
	}

	// Every recorded divergence is met by a case of this run, or the record is
	// stale: its case is gone, or PHP answers as Go does there now.
	met := map[string]bool{}
	defer checkStale(t, "validate", divergences, met)

	if len(cases) != len(php) {
		t.Fatalf("validate.json has %d cases and %d fixtures", len(cases), len(php))
	}
	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			out, ok := php[tc.ID]
			if !ok {
				t.Fatalf("case %q has no PHP fixture", tc.ID)
			}

			var got bool
			switch tc.Fn {
			case "isValid":
				got = ogm.ValidStructured(tc.Input)
			case "digitsAreValid":
				got = ogm.ValidDigits(tc.Input)
			default:
				t.Fatalf("case %q: unknown fn %q", tc.ID, tc.Fn)
			}

			diverged, differs := divergences[tc.ID]
			if !differs {
				if got != out.Valid {
					t.Fatalf("case %q (%s(%q)): Go returned %v, PHP returned %v",
						tc.ID, tc.Fn, tc.Input, got, out.Valid)
				}
				return
			}
			if got != diverged.goValid {
				t.Fatalf("case %q (%s(%q)): Go returned %v, want %v (%s)",
					tc.ID, tc.Fn, tc.Input, got, diverged.goValid, diverged.reason)
			}
			met[tc.ID] = true
			if out.Valid == diverged.goValid {
				t.Fatalf("case %q is recorded as a divergence (%s), but PHP now returns %v too: "+
					"remove it from parity.toml", tc.ID, diverged.reason, out.Valid)
			}
			t.Logf("differs from PHP by design: PHP %v, Go %v (%s)", out.Valid, got, diverged.reason)
		})
	}
}

// phpPrefixOutcomes is what PHP 0.2.0 does with a prefix that is not all digits,
// case by case. Go returns ErrInvalidPrefix for each of them.
var phpPrefixOutcomes = map[string]phpOutput{
	// PHP does arithmetic on the prefix: a string that is not a reference, with a warning.
	"generate-prefix-trailing-non-digit-php-quirk": {Value: "123456789x39", Warnings: []string{"A non-numeric value encountered"}},
	// A prefix that starts with a non-digit is not a number at all.
	"generate-prefix-leading-non-digit-php-quirk": {Error: "TypeError", Message: "Unsupported operand types: string % int"},
	// PHP measures the prefix before it looks at it: 11 bytes throw.
	"generate-error-too-long-non-digit-prefix": {Error: `Ruudvdd\OGM\Exception\TooMuchDigits`, Message: "You can't provide more than 10 digits to generate an OGM"},
	"generate-error-too-long-negative-int":     {Error: `Ruudvdd\OGM\Exception\TooMuchDigits`, Message: "You can't provide more than 10 digits to generate an OGM"},
	// A leading space or a minus sign goes into the result, without a warning.
	"generate-prefix-spaces-php-quirk":       {Value: " 12345678939"},
	"generate-prefix-negative-int-php-quirk": {Value: "-123456789-39"},
}

func TestConformanceGenerate(t *testing.T) {
	cases := readCases(t, "generate")
	php := readFixtures(t, "generate")

	if len(cases) != len(php) {
		t.Fatalf("generate.json has %d cases and %d fixtures", len(cases), len(php))
	}

	// As in the validate group: every pinned outcome of PHP is met by a case.
	met := map[string]bool{}
	defer checkStale(t, "generate", phpPrefixOutcomes, met)

	for _, tc := range cases {
		t.Run(tc.ID, func(t *testing.T) {
			out, ok := php[tc.ID]
			if !ok {
				t.Fatalf("case %q has no PHP fixture", tc.ID)
			}

			prefix, kind := goPrefix(t, tc.Prefix)

			// PHP throws InvalidArgumentException for a prefix that is not a string, an
			// int or null. Go's prefix is a string, so such a call does not compile.
			if kind == "not a string" {
				if out.Error != "InvalidArgumentException" {
					t.Fatalf("case %q: PHP %s, want InvalidArgumentException", tc.ID, phpResult(out))
				}
				return
			}

			// What a Go caller passes to GenerateWithPrefix for this case.
			ref, err := ogm.GenerateWithPrefix(prefix)

			// A prefix with a non-digit is not a prefix in Go. PHP makes something
			// else of it: the outcome is pinned per case, so a change in what PHP
			// answers, or in the fixture, fails here until the divergence record
			// (parity.toml, the README) is updated.
			if !onlyDigits(prefix) {
				if !errors.Is(err, ogm.ErrInvalidPrefix) {
					t.Fatalf("case %q (prefix %q): Go error = %v, want ErrInvalidPrefix; PHP %s",
						tc.ID, prefix, err, phpResult(out))
				}
				if want, pinned := phpPrefixOutcomes[tc.ID]; !pinned {
					t.Fatalf("case %q: PHP answers %s for the prefix %q, and no outcome is pinned for it",
						tc.ID, phpResult(out), prefix)
				} else if !reflect.DeepEqual(out, want) {
					t.Fatalf("case %q: PHP now answers %s, where the record says %s. If PHP changed, this "+
						"row may no longer be a divergence: update parity.toml", tc.ID, phpResult(out), phpResult(want))
				}
				met[tc.ID] = true
				t.Logf("differs from PHP by design: PHP %s, Go ErrInvalidPrefix", phpResult(out))
				return
			}

			// More than ten digits: PHP's TooMuchDigits is Go's ErrPrefixTooLong.
			if len(prefix) > 10 {
				if !errors.Is(err, ogm.ErrPrefixTooLong) {
					t.Fatalf("case %q (prefix %q): Go error = %v, want ErrPrefixTooLong", tc.ID, prefix, err)
				}
				if out.Error != `Ruudvdd\OGM\Exception\TooMuchDigits` {
					t.Fatalf("case %q: PHP %s, want TooMuchDigits", tc.ID, phpResult(out))
				}
				return
			}

			if err != nil {
				t.Fatalf("case %q (prefix %q): Go error = %v; PHP %s", tc.ID, prefix, err, phpResult(out))
			}
			if out.Error != "" || out.Warnings != nil {
				t.Fatalf("case %q: Go returned %q; PHP %s", tc.ID, ref, phpResult(out))
			}

			// Both answers are judged without the package: the format the case asks
			// for, 12 ASCII digits, the prefix, and check digits computed anew.
			goDigits := assertReference(t, render(ref, tc.Formatted), prefix, tc.Formatted)
			phpDigits := assertReference(t, out.Value, prefix, tc.Formatted)

			// Ten digits leave nothing to chance: Go must equal PHP. A shorter prefix
			// leaves random digits (mt_rand in PHP, crypto/rand in Go), so the two
			// answers differ in them.
			if len(prefix) == 10 && goDigits != phpDigits {
				t.Fatalf("case %q (prefix %q): Go returned %q, PHP returned %q",
					tc.ID, prefix, goDigits, phpDigits)
			}
		})
	}
}

// render writes ref the way the case asks: the +++XXX/XXXX/XXXXX+++ form, or 12 digits.
func render(ref ogm.OGM, formatted bool) string {
	if formatted {
		return ref.String()
	}
	return ref.Digits()
}

// goPrefix returns the prefix of a case as the string a Go caller passes: null is the
// empty prefix, and a number is its literal text, so a negative one keeps its sign.
// kind is "not a string" when PHP rejected the prefix's type.
func goPrefix(t *testing.T, raw json.RawMessage) (prefix, kind string) {
	t.Helper()
	text := strings.TrimSpace(string(raw))
	switch text[0] {
	case 'n':
		return "", ""
	case '"':
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			t.Fatalf("prefix %s: %v", text, err)
		}
		return s, ""
	case '-', '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
		return text, ""
	default:
		return "", "not a string"
	}
}

func onlyDigits(s string) bool {
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func phpResult(out phpOutput) string {
	switch {
	case out.Error != "":
		return "threw " + out.Error + ": " + out.Message
	case out.Warnings != nil:
		return fmt.Sprintf("returned %q with the warnings %q", out.Value, out.Warnings)
	case out.Value != "":
		return "returned " + out.Value
	default:
		return "returned " + map[bool]string{true: "true", false: "false"}[out.Valid]
	}
}

// checkStale fails for every record of a difference from PHP that no case of the
// group met in this run. The record is stale then: its case is gone from the
// fixtures, or it no longer differs there. parity.toml and the README's
// "Differences from PHP" name the same cases, so they are looked at again.
func checkStale[record any](t *testing.T, group string, records map[string]record, met map[string]bool) {
	t.Helper()
	for id := range records {
		if !met[id] {
			t.Errorf("%s: case %q is recorded as a difference from PHP, and no case met it as one: the record is stale", group, id)
		}
	}
}
