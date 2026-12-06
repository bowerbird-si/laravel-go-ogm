package ogm_test

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-ogm"
)

// TestCookbookInvoiceReference verifies the recipe "Build the reference for an invoice".
func TestCookbookInvoiceReference(t *testing.T) {
	invoiceNumber := 2026001234
	ref, err := ogm.FromBase(fmt.Sprintf("%010d", invoiceNumber))
	if err != nil {
		t.Fatal(err)
	}
	if got := ref.String(); got != "+++202/6001/23464+++" {
		t.Errorf("String = %q", got)
	}
	if got := ref.Digits(); got != "202600123464" {
		t.Errorf("Digits = %q", got)
	}
	if got := ref.Base(); got != "2026001234" {
		t.Errorf("Base = %q", got)
	}
	if got := ref.Asterisks(); got != "***202/6001/23464***" {
		t.Errorf("Asterisks = %q", got)
	}
	if got := ref.Slashed(); got != "202/6001/23464" {
		t.Errorf("Slashed = %q", got)
	}

	// A base that is not exactly ten ASCII digits is a syntax error.
	for _, base := range []string{"12345", "20260012x4", ""} {
		if _, err := ogm.FromBase(base); !errors.Is(err, ogm.ErrSyntax) {
			t.Errorf("FromBase(%q) error = %v, want ErrSyntax", base, err)
		}
	}
}

// allocate is the helper the recipe "Allocate a random reference with a prefix" shows.
func allocate(prefix string, taken func(ogm.OGM) bool) (ogm.OGM, error) {
	for range 5 {
		ref, err := ogm.GenerateWithPrefix(prefix)
		if err != nil {
			return ogm.OGM{}, err
		}
		if !taken(ref) {
			return ref, nil
		}
	}
	return ogm.OGM{}, errors.New("no free reference after 5 attempts")
}

// TestCookbookPrefixAllocation verifies the recipe "Allocate a random reference with a prefix".
func TestCookbookPrefixAllocation(t *testing.T) {
	used := map[ogm.OGM]bool{}
	for range 20 {
		ref, err := allocate("2026", func(r ogm.OGM) bool { return used[r] })
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(ref.Digits(), "2026") {
			t.Fatalf("%s does not start with the prefix", ref.Digits())
		}
		if !ogm.ValidDigits(ref.Digits()) {
			t.Fatalf("%s fails its own check", ref.Digits())
		}
		used[ref] = true
	}

	// A ten-digit prefix leaves nothing to chance.
	ref, err := ogm.GenerateWithPrefix("0909337554")
	if err != nil || ref.Digits() != "090933755493" {
		t.Errorf("GenerateWithPrefix(10 digits) = %q, %v", ref.Digits(), err)
	}

	// The digit check comes before the length check.
	if _, err := ogm.GenerateWithPrefix("20x6"); !errors.Is(err, ogm.ErrInvalidPrefix) {
		t.Errorf("non-digit prefix error = %v", err)
	}
	if _, err := ogm.GenerateWithPrefix("12345678901"); !errors.Is(err, ogm.ErrPrefixTooLong) {
		t.Errorf("long prefix error = %v", err)
	}
	if _, err := ogm.GenerateWithPrefix("1234567890x"); !errors.Is(err, ogm.ErrInvalidPrefix) {
		t.Errorf("long prefix with a letter error = %v", err)
	}
}

func classify(line string) string {
	ref, err := ogm.Parse(line)
	switch {
	case errors.Is(err, ogm.ErrChecksum):
		return "typo: check digits do not match"
	case errors.Is(err, ogm.ErrSyntax):
		return "not an OGM"
	case err != nil:
		return "rejected"
	default:
		return "match " + ref.Digits()
	}
}

// TestCookbookBankStatement verifies the recipe "Match references on a bank statement".
func TestCookbookBankStatement(t *testing.T) {
	cases := map[string]string{
		"+++090/9337/55493+++": "match 090933755493",
		" 090933755493\n":      "match 090933755493",
		"***090/9337/55493***": "match 090933755493",
		"+++090/9337/55494+++": "typo: check digits do not match",
		"+++09a/9337/55493+++": "not an OGM",
		"+++090/9337/55493***": "not an OGM",
		"hello":                "not an OGM",
		"":                     "not an OGM",
	}
	for line, want := range cases {
		if got := classify(line); got != want {
			t.Errorf("classify(%q) = %q, want %q", line, got, want)
		}
	}

	// Values compare with ==, so an OGM is a map key whatever form it was read from.
	open := map[ogm.OGM]string{ogm.MustParse("+++090/9337/55493+++"): "invoice 1"}
	if got := open[ogm.MustParse("090933755493")]; got != "invoice 1" {
		t.Errorf("lookup = %q", got)
	}
	// The zero value means there is no reference.
	var none ogm.OGM
	if !none.IsZero() || none.String() != "" || none.Digits() != "" {
		t.Errorf("zero value = %q, %q", none.String(), none.Digits())
	}
}

type cookbookInvoice struct {
	Reference ogm.OGM `json:"reference"`
}

type cookbookRow struct {
	Reference ogm.OGM
}

// TestCookbookJSONAndSQL verifies the recipe "Store as text, send as JSON".
func TestCookbookJSONAndSQL(t *testing.T) {
	data, err := json.Marshal(cookbookInvoice{Reference: ogm.MustParse("090933755493")})
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"reference":"+++090/9337/55493+++"}` {
		t.Errorf("JSON = %s", data)
	}

	var back cookbookInvoice
	if err := json.Unmarshal([]byte(`{"reference":"090/9337/55493"}`), &back); err != nil {
		t.Fatal(err)
	}
	if back.Reference.Digits() != "090933755493" {
		t.Errorf("round trip = %q", back.Reference.Digits())
	}

	// A bad reference fails the decode and leaves the value as it was.
	err = json.Unmarshal([]byte(`{"reference":"090933755494"}`), &back)
	if !errors.Is(err, ogm.ErrChecksum) {
		t.Errorf("bad reference error = %v, want ErrChecksum", err)
	}
	if back.Reference.Digits() != "090933755493" {
		t.Errorf("value changed after a failed decode: %q", back.Reference.Digits())
	}

	// The database stores the 12 digits, and the zero value is NULL.
	value, err := back.Reference.Value()
	if err != nil || value != "090933755493" {
		t.Errorf("Value = %v, %v", value, err)
	}
	var zero ogm.OGM
	if value, err := zero.Value(); err != nil || value != driver.Value(nil) {
		t.Errorf("zero Value = %v, %v", value, err)
	}

	var row cookbookRow
	if err := row.Reference.Scan("090933755493"); err != nil || row.Reference != back.Reference {
		t.Errorf("Scan(string) = %v, %v", row.Reference, err)
	}
	if err := row.Reference.Scan([]byte("+++090/9337/55493+++")); err != nil {
		t.Errorf("Scan([]byte) = %v", err)
	}
	if err := row.Reference.Scan(nil); err != nil || !row.Reference.IsZero() {
		t.Errorf("Scan(nil) = %v, %v", row.Reference, err)
	}
	// An empty string is an error, unlike empty JSON text.
	row.Reference = ogm.MustParse("090933755493")
	if err := row.Reference.Scan(""); !errors.Is(err, ogm.ErrSyntax) {
		t.Errorf("Scan(empty) = %v, want ErrSyntax", err)
	}
	if row.Reference.IsZero() {
		t.Error("a failed Scan changed the value")
	}
	if err := row.Reference.Scan(42); err == nil {
		t.Error("Scan(int) should fail")
	}

	// Empty JSON text is the zero value.
	if err := json.Unmarshal([]byte(`{"reference":""}`), &back); err != nil || !back.Reference.IsZero() {
		t.Errorf("empty JSON text = %v, %v", back.Reference, err)
	}
}
