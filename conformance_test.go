package ogm_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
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
			if out.Valid == diverged.goValid {
				t.Fatalf("case %q is recorded as a divergence (%s), but PHP now returns %v too: "+
					"remove it from parity.toml", tc.ID, diverged.reason, out.Valid)
			}
			t.Logf("differs from PHP by design: PHP %v, Go %v (%s)", out.Valid, got, diverged.reason)
		})
	}
}

func TestConformanceGenerate(t *testing.T) {
	cases := readCases(t, "generate")
	php := readFixtures(t, "generate")

	if len(cases) != len(php) {
		t.Fatalf("generate.json has %d cases and %d fixtures", len(cases), len(php))
	}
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

			// A prefix with a non-digit is not a prefix in Go, whatever PHP made of it:
			// a reference with the junk inside, a TypeError, or TooMuchDigits.
			if !onlyDigits(prefix) {
				if !errors.Is(err, ogm.ErrInvalidPrefix) {
					t.Fatalf("case %q (prefix %q): Go error = %v, want ErrInvalidPrefix; PHP %s",
						tc.ID, prefix, err, phpResult(out))
				}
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
			// Ten digits leave nothing to chance: Go must equal PHP byte for byte.
			if len(prefix) == 10 {
				if render(ref, tc.Formatted) != out.Value {
					t.Fatalf("case %q (prefix %q): Go returned %q, PHP returned %q",
						tc.ID, prefix, render(ref, tc.Formatted), out.Value)
				}
				return
			}

			// A shorter prefix leaves random digits (mt_rand in PHP, crypto/rand in Go), so
			// each answer must keep the prefix, pass the check digits, and use the format
			// the case asks for.
			phpRef, err := ogm.Parse(out.Value)
			if err != nil {
				t.Fatalf("case %q: PHP returned %q, which Go rejects: %v", tc.ID, out.Value, err)
			}
			for _, answer := range []struct {
				name string
				ref  ogm.OGM
			}{{"Go", ref}, {"PHP", phpRef}} {
				if !strings.HasPrefix(answer.ref.Digits(), prefix) {
					t.Fatalf("case %q: %s returned %q, which does not start with the prefix %q",
						tc.ID, answer.name, answer.ref, prefix)
				}
			}
			if render(phpRef, tc.Formatted) != out.Value {
				t.Fatalf("case %q: PHP wrote %q; Go writes the same reference as %q",
					tc.ID, out.Value, render(phpRef, tc.Formatted))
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
		return "threw " + out.Error
	case out.Warnings != nil:
		return "returned " + out.Value + " with a warning"
	case out.Value != "":
		return "returned " + out.Value
	default:
		return "returned " + map[bool]string{true: "true", false: "false"}[out.Valid]
	}
}
