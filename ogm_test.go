package ogm_test

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-ogm"
)

var _ sql.Scanner = (*ogm.OGM)(nil)

// withCheck returns base followed by its two check digits, computed without the
// package: the base read as a number, modulo 97, and 97 for a remainder of 0.
func withCheck(t *testing.T, base string) string {
	t.Helper()
	n, err := strconv.ParseUint(base, 10, 64)
	if err != nil {
		t.Fatalf("test base %q: %v", base, err)
	}
	if rest := n % 97; rest != 0 {
		return base + fmt.Sprintf("%02d", rest)
	}
	return base + "97"
}

var (
	digitsShape     = regexp.MustCompile(`^[0-9]{12}$`)
	structuredShape = regexp.MustCompile(`^\+\+\+([0-9]{3})/([0-9]{4})/([0-9]{5})\+\+\+$`)
)

// assertReference fails unless s is a well-formed reference that starts with
// prefix, judged without the package: by its shape and by withCheck.
func assertReference(t *testing.T, s, prefix string, formatted bool) string {
	t.Helper()
	digits := s
	if formatted {
		parts := structuredShape.FindStringSubmatch(s)
		if parts == nil {
			t.Fatalf("%q is not +++XXX/XXXX/XXXXX+++", s)
		}
		digits = parts[1] + parts[2] + parts[3]
	}
	if !digitsShape.MatchString(digits) {
		t.Fatalf("%q is not 12 ASCII digits", digits)
	}
	if got, want := digits, withCheck(t, digits[:10]); got != want {
		t.Fatalf("check digits of %q are wrong: got %s, want %s", digits[:10], got[10:], want[10:])
	}
	if !strings.HasPrefix(digits, prefix) {
		t.Fatalf("%q does not start with the prefix %q", digits, prefix)
	}
	return digits
}

func TestParse(t *testing.T) {
	valid := []struct {
		name   string
		input  string
		digits string
	}{
		{"plus", "+++090/9337/55493+++", "090933755493"},
		{"asterisks", "***090/9337/55493***", "090933755493"},
		{"slashed", "090/9337/55493", "090933755493"},
		{"digits", "090933755493", "090933755493"},
		{"leading zero", "+++045/5372/71911+++", "045537271911"},
		{"remainder zero", "000000000097", "000000000097"},
		{"remainder zero on base 97", "000000009797", "000000009797"},
		{"smallest check digits", "000000000101", "000000000101"},
		{"largest base", "+++999/9999/99948+++", "999999999948"},
		{"whitespace around", " \t\n\f\r+++090/9337/55493+++\r\n\t ", "090933755493"},
	}
	for _, tc := range valid {
		t.Run("valid/"+tc.name, func(t *testing.T) {
			got, err := ogm.Parse(tc.input)
			if err != nil {
				t.Fatalf("ogm.Parse(%q): %v", tc.input, err)
			}
			if got.Digits() != tc.digits {
				t.Errorf("Digits() = %q, want %q", got.Digits(), tc.digits)
			}
			if got.String() != "+++"+tc.digits[:3]+"/"+tc.digits[3:7]+"/"+tc.digits[7:]+"+++" {
				t.Errorf("String() = %q", got.String())
			}
			if !ogm.Valid(tc.input) {
				t.Errorf("ogm.Valid(%q) = false", tc.input)
			}
		})
	}

	invalid := []struct {
		name  string
		input string
		want  error
	}{
		{"empty", "", ogm.ErrSyntax},
		{"whitespace only", "   \t\n", ogm.ErrSyntax},
		{"vertical tab is kept", "\v090933755493", ogm.ErrSyntax},
		{"trailing vertical tab", "090933755493\v", ogm.ErrSyntax},
		{"no-break space is kept", "\u00a0090933755493", ogm.ErrSyntax},
		{"mixed plus then asterisks", "+++623/5790/50505***", ogm.ErrSyntax},
		{"mixed asterisks then plus", "***623/5790/50505+++", ogm.ErrSyntax},
		{"two plus signs", "++090/9337/55493++", ogm.ErrSyntax},
		{"four plus signs", "++++090/9337/55493++++", ogm.ErrSyntax},
		{"no slashes", "+++090933755493+++", ogm.ErrSyntax},
		{"space inside", "+++ 090/9337/55493+++", ogm.ErrSyntax},
		{"grouped spaces", "090 9337 55493", ogm.ErrSyntax},
		{"hyphens", "090-9337-55493", ogm.ErrSyntax},
		{"slash in the wrong place", "0909/337/55493", ogm.ErrSyntax},
		{"too short", "09093375549", ogm.ErrSyntax},
		{"too long", "1623579050554", ogm.ErrSyntax},
		{"letters that PHP casts to digits", "abcdefghij97", ogm.ErrSyntax},
		{"trailing letter that PHP ignores", "00000000011x", ogm.ErrSyntax},
		{"fullwidth digits", "０９０９３３７５５４９３", ogm.ErrSyntax},
		{"arabic-indic digits", "٠٩٠٩٣٣٧٥٥٤٩٣", ogm.ErrSyntax},
		{"invalid UTF-8", "\xff090933755493", ogm.ErrSyntax},
		{"wrong check digits, plus", "+++623/5790/50506+++", ogm.ErrChecksum},
		{"wrong check digits, digits", "623579050506", ogm.ErrChecksum},
		{"wrong check digits, slashed", "623/5790/50506", ogm.ErrChecksum},
		{"check digits 00 never match", "000000000000", ogm.ErrChecksum},
		{"check digits 98 never match", "000000000098", ogm.ErrChecksum},
		{"check digits 99 never match", "000000000099", ogm.ErrChecksum},
		{"shape is reported before check digits", "+++abc/defg/hij00+++", ogm.ErrSyntax},
	}
	for _, tc := range invalid {
		t.Run("invalid/"+tc.name, func(t *testing.T) {
			got, err := ogm.Parse(tc.input)
			if !errors.Is(err, tc.want) {
				t.Fatalf("ogm.Parse(%q) error = %v, want %v", tc.input, err, tc.want)
			}
			if !got.IsZero() {
				t.Errorf("ogm.Parse(%q) returned %q with an error", tc.input, got)
			}
			if ogm.Valid(tc.input) {
				t.Errorf("ogm.Valid(%q) = true", tc.input)
			}
			if strings.Contains(err.Error(), strings.TrimSpace(tc.input)) && len(strings.TrimSpace(tc.input)) >= 6 {
				t.Errorf("error %q contains the input", err)
			}
		})
	}
}

func TestParseStructured(t *testing.T) {
	for _, in := range []string{
		"+++090/9337/55493+++",
		"***090/9337/55493***",
		"+++045/5372/71911+++",
		"***000/0000/00097***",
		"+++999/9999/99948+++",
	} {
		got, err := ogm.ParseStructured(in)
		if err != nil {
			t.Errorf("ogm.ParseStructured(%q): %v", in, err)
		}
		if in[:3] == "+++" && got.String() != in {
			t.Errorf("ogm.ParseStructured(%q).String() = %q", in, got)
		}
		if !ogm.ValidStructured(in) {
			t.Errorf("ogm.ValidStructured(%q) = false", in)
		}
	}

	for _, tc := range []struct {
		input string
		want  error
	}{
		{"+++090/9337/55493+++\n", ogm.ErrSyntax},
		{"+++090/9337/55493+++\r\n", ogm.ErrSyntax},
		{" +++090/9337/55493+++", ogm.ErrSyntax},
		{"+++090/9337/55493+++ ", ogm.ErrSyntax},
		{"+++623/5790/50505***", ogm.ErrSyntax},
		{"***623/5790/50505+++", ogm.ErrSyntax},
		{"090/9337/55493", ogm.ErrSyntax},
		{"090933755493", ogm.ErrSyntax},
		{"+++623/5790/50506+++", ogm.ErrChecksum},
	} {
		if _, err := ogm.ParseStructured(tc.input); !errors.Is(err, tc.want) {
			t.Errorf("ogm.ParseStructured(%q) error = %v, want %v", tc.input, err, tc.want)
		}
		if ogm.ValidStructured(tc.input) {
			t.Errorf("ogm.ValidStructured(%q) = true", tc.input)
		}
	}
}

func TestParseDigits(t *testing.T) {
	for _, in := range []string{"090933755493", "623579050505", "000000000097", "000000000101", "999999999948"} {
		if _, err := ogm.ParseDigits(in); err != nil {
			t.Errorf("ogm.ParseDigits(%q): %v", in, err)
		}
		if !ogm.ValidDigits(in) {
			t.Errorf("ogm.ValidDigits(%q) = false", in)
		}
	}

	// PHP returns true for the first five: it casts the text to an integer.
	for _, tc := range []struct {
		input string
		want  error
	}{
		{"abcdefghij97", ogm.ErrSyntax},
		{"00000000011x", ogm.ErrSyntax},
		{"         1 1", ogm.ErrSyntax},
		{"0x1234567997", ogm.ErrSyntax},
		{"+++090/9337/55493+++", ogm.ErrSyntax},
		{"090/9337/55493", ogm.ErrSyntax},
		{" 090933755493", ogm.ErrSyntax},
		{"090933755493\n", ogm.ErrSyntax},
		{"09093375549", ogm.ErrSyntax},
		{"1623579050554", ogm.ErrSyntax},
		{"623579050506", ogm.ErrChecksum},
	} {
		if _, err := ogm.ParseDigits(tc.input); !errors.Is(err, tc.want) {
			t.Errorf("ogm.ParseDigits(%q) error = %v, want %v", tc.input, err, tc.want)
		}
		if ogm.ValidDigits(tc.input) {
			t.Errorf("ogm.ValidDigits(%q) = true", tc.input)
		}
	}
}

func TestFromBase(t *testing.T) {
	for _, base := range []string{"0000000000", "0000000001", "0000000097", "0909337554", "1234567890", "9999999999"} {
		got, err := ogm.FromBase(base)
		if err != nil {
			t.Fatalf("ogm.FromBase(%q): %v", base, err)
		}
		if got.Digits() != withCheck(t, base) {
			t.Errorf("ogm.FromBase(%q) = %q, want %q", base, got, withCheck(t, base))
		}
		if got.Base() != base {
			t.Errorf("ogm.FromBase(%q).Base() = %q", base, got.Base())
		}
	}

	for _, bad := range []string{"", "123456789", "12345678901", "123456789x", " 123456789", "123456789 ", "-123456789"} {
		if _, err := ogm.FromBase(bad); !errors.Is(err, ogm.ErrSyntax) {
			t.Errorf("ogm.FromBase(%q) error = %v, want ogm.ErrSyntax", bad, err)
		}
	}
}

func TestGenerate(t *testing.T) {
	// Generate reads crypto/rand, so each result is checked without the package,
	// and the results must differ. 1000 draws from 10^10 bases repeat 0.00005
	// times on average, so fewer than 990 distinct results cannot happen by
	// chance. A Generate that returns one value fails here.
	seen := make(map[string]struct{}, 1000)
	for range 1000 {
		ref := ogm.Generate()
		digits := assertReference(t, ref.Digits(), "", false)
		if got, want := ref.String(), "+++"+digits[:3]+"/"+digits[3:7]+"/"+digits[7:]+"+++"; got != want {
			t.Fatalf("String() = %q, want %q", got, want)
		}
		seen[digits] = struct{}{}
	}
	if len(seen) < 990 {
		t.Errorf("Generate returned only %d distinct references in 1000 calls", len(seen))
	}
}

func TestGenerateWithPrefix(t *testing.T) {
	for _, prefix := range []string{"", "0", "0012", "12345", "123456789"} {
		for range 20 {
			ref, err := ogm.GenerateWithPrefix(prefix)
			if err != nil {
				t.Fatalf("ogm.GenerateWithPrefix(%q): %v", prefix, err)
			}
			assertReference(t, ref.Digits(), prefix, false)
		}
	}

	// The digits after a short prefix are random. With the prefix 123 there
	// are 10^7 bases, so 1000 draws repeat 0.05 times on average: fewer than
	// 990 distinct results cannot happen by chance.
	seen := make(map[string]struct{}, 1000)
	for range 1000 {
		ref, err := ogm.GenerateWithPrefix("123")
		if err != nil {
			t.Fatal(err)
		}
		seen[assertReference(t, ref.Digits(), "123", false)] = struct{}{}
	}
	if len(seen) < 990 {
		t.Errorf("ogm.GenerateWithPrefix(\"123\") gave only %d distinct references in 1000 calls", len(seen))
	}

	// Ten digits leave nothing to chance.
	ref, err := ogm.GenerateWithPrefix("1234567890")
	if err != nil {
		t.Fatal(err)
	}
	if want, _ := ogm.FromBase("1234567890"); ref != want {
		t.Errorf("ogm.GenerateWithPrefix(10 digits) = %q, want %q", ref, want)
	}
	if ref.String() != "+++123/4567/89002+++" {
		t.Errorf("ogm.GenerateWithPrefix(10 digits).String() = %q", ref)
	}

	for _, tc := range []struct {
		prefix string
		want   error
	}{
		{"12345678901", ogm.ErrPrefixTooLong},
		{"00000000000", ogm.ErrPrefixTooLong},
		{"123456789x", ogm.ErrInvalidPrefix},
		{"x234567890", ogm.ErrInvalidPrefix},
		// PHP throws TooMuchDigits for this one: it checks the length first.
		{"1234567890x", ogm.ErrInvalidPrefix},
		{"abcdefghijk", ogm.ErrInvalidPrefix},
		{"-123456789", ogm.ErrInvalidPrefix},
		{"+123", ogm.ErrInvalidPrefix},
		{" 123456789", ogm.ErrInvalidPrefix},
		{"123456789 ", ogm.ErrInvalidPrefix},
		{"１２", ogm.ErrInvalidPrefix},
		{"12\n", ogm.ErrInvalidPrefix},
	} {
		got, err := ogm.GenerateWithPrefix(tc.prefix)
		if !errors.Is(err, tc.want) {
			t.Fatalf("ogm.GenerateWithPrefix(%q) error = %v, want %v", tc.prefix, err, tc.want)
		}
		if !got.IsZero() {
			t.Errorf("ogm.GenerateWithPrefix(%q) returned %q with an error", tc.prefix, got)
		}
		if strings.Contains(err.Error(), tc.prefix) {
			t.Errorf("error %q contains the prefix", err)
		}
	}
}

func TestFormattingAndZeroValue(t *testing.T) {
	ref := ogm.MustParse("123456789002")
	if ref.IsZero() {
		t.Fatal("a reference reports IsZero")
	}
	for name, got := range map[string]string{
		"String":    ref.String(),
		"Asterisks": ref.Asterisks(),
		"Slashed":   ref.Slashed(),
		"Digits":    ref.Digits(),
		"Base":      ref.Base(),
	} {
		want := map[string]string{
			"String": "+++123/4567/89002+++", "Asterisks": "***123/4567/89002***",
			"Slashed": "123/4567/89002", "Digits": "123456789002", "Base": "1234567890",
		}[name]
		if got != want {
			t.Errorf("%s() = %q, want %q", name, got, want)
		}
	}

	var zero ogm.OGM
	if !zero.IsZero() || zero != (ogm.OGM{}) {
		t.Fatal("the zero value does not report IsZero")
	}
	for name, got := range map[string]string{
		"String": zero.String(), "Asterisks": zero.Asterisks(), "Slashed": zero.Slashed(),
		"Digits": zero.Digits(), "Base": zero.Base(),
	} {
		if got != "" {
			t.Errorf("zero.%s() = %q, want an empty string", name, got)
		}
	}
}

var initializer = ogm.MustParse("090933755493")

func TestMustParse(t *testing.T) {
	if initializer.String() != "+++090/9337/55493+++" {
		t.Errorf("initializer = %q", initializer)
	}
	defer func() {
		r := recover()
		message, ok := r.(string)
		if !ok || !strings.Contains(message, "not-a-reference") {
			t.Errorf("panic value = %v, want a message that names the input", r)
		}
	}()
	_ = ogm.MustParse("not-a-reference")
}

func TestTextAndJSONInterfaces(t *testing.T) {
	ref := ogm.MustParse("090933755493")

	type payload struct {
		Ref ogm.OGM `json:"ref"`
	}

	data, err := json.Marshal(payload{Ref: ref})
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"ref":"+++090/9337/55493+++"}` {
		t.Fatalf("json.Marshal = %s", data)
	}

	// The zero value is written as an empty string, which reads back as zero.
	zero, err := json.Marshal(payload{})
	if err != nil {
		t.Fatal(err)
	}
	if string(zero) != `{"ref":""}` {
		t.Fatalf("json.Marshal(zero) = %s", zero)
	}
	var cleared payload
	if err := json.Unmarshal(zero, &cleared); err != nil {
		t.Fatal(err)
	}
	if !cleared.Ref.IsZero() {
		t.Errorf("an empty string decoded to %q", cleared.Ref)
	}

	// All four forms decode to the same reference.
	for _, raw := range []string{
		`{"ref":"+++090/9337/55493+++"}`,
		`{"ref":"***090/9337/55493***"}`,
		`{"ref":"090/9337/55493"}`,
		`{"ref":"090933755493"}`,
		`{"ref":" 090933755493 "}`,
	} {
		var p payload
		if err := json.Unmarshal([]byte(raw), &p); err != nil {
			t.Fatalf("json.Unmarshal(%s): %v", raw, err)
		}
		if p.Ref != ref {
			t.Errorf("json.Unmarshal(%s) = %q", raw, p.Ref)
		}
	}

	// encoding/json refuses a number. Laravel's binder is the one that reads a
	// number as text; ogmrule covers that.
	var numbered payload
	if err := json.Unmarshal([]byte(`{"ref":123456789002}`), &numbered); err == nil {
		t.Error("json.Unmarshal accepted a number")
	}

	// A failed UnmarshalText leaves the variable as it was.
	keep := ref
	for _, bad := range [][]byte{[]byte("bad"), []byte("   "), []byte("090933755494"), []byte("\xff")} {
		if err := keep.UnmarshalText(bad); err == nil {
			t.Errorf("UnmarshalText(%q) succeeded", bad)
		}
		if keep != ref {
			t.Errorf("UnmarshalText(%q) changed the value to %q", bad, keep)
		}
	}

	b, err := (ogm.OGM{}).AppendText([]byte("pre:"))
	if err != nil || string(b) != "pre:" {
		t.Errorf("zero.AppendText = %q, %v", b, err)
	}
	b, err = ref.AppendText([]byte("pre:"))
	if err != nil || string(b) != "pre:+++090/9337/55493+++" {
		t.Errorf("ref.AppendText = %q, %v", b, err)
	}
	if text, err := (ogm.OGM{}).MarshalText(); err != nil || len(text) != 0 {
		t.Errorf("zero.MarshalText = %q, %v", text, err)
	}
}

func TestSQLInterfaces(t *testing.T) {
	ref := ogm.MustParse("090933755493")

	if value, err := ref.Value(); err != nil || value != "090933755493" {
		t.Errorf("Value() = %#v, %v", value, err)
	}
	if value, err := (ogm.OGM{}).Value(); err != nil || value != nil {
		t.Errorf("zero.Value() = %#v, %v, want nil", value, err)
	}

	var got ogm.OGM
	for _, src := range []any{"090933755493", []byte("+++090/9337/55493+++"), []byte("090933755493")} {
		if err := got.Scan(src); err != nil || got != ref {
			t.Errorf("Scan(%#v) = %q, %v", src, got, err)
		}
	}
	if err := got.Scan(nil); err != nil || !got.IsZero() {
		t.Errorf("Scan(nil) = %q, %v, want the zero value", got, err)
	}

	for _, src := range []any{"", []byte{}, []byte(nil), "   ", "623579050506", 123456789002, int64(123456789002), true} {
		keep := ref
		if err := keep.Scan(src); err == nil {
			t.Errorf("Scan(%#v) succeeded", src)
		}
		if keep != ref {
			t.Errorf("Scan(%#v) changed the value to %q", src, keep)
		}
	}
}

func TestParsingAllocatesNothing(t *testing.T) {
	ref := ogm.MustParse("090933755493")
	long := make([]byte, 8<<20)
	for i := range long {
		long[i] = '7'
	}
	longString := string(long)
	wideBytes := append([]byte(" \t"), long...)
	validBytes := []byte("090933755493")
	structuredBytes := []byte("+++090/9337/55493+++")
	// Scan takes an any, and putting a slice in an interface allocates in the
	// caller. Box the values once, outside the measured code.
	wide, structured := any(wideBytes), any(structuredBytes)

	allocs := testing.AllocsPerRun(100, func() {
		if _, err := ogm.Parse("  +++090/9337/55493+++ "); err != nil {
			t.Fatal(err)
		}
		if !ogm.ValidDigits("090933755493") {
			t.Fatal("ogm.ValidDigits")
		}
		if err := ref.UnmarshalText(validBytes); err != nil {
			t.Fatal(err)
		}
		if err := ref.Scan(structured); err != nil {
			t.Fatal(err)
		}
		// A long input is rejected after its length is read, before any copy.
		if _, err := ogm.Parse(longString); !errors.Is(err, ogm.ErrSyntax) {
			t.Fatal(err)
		}
		if err := ref.UnmarshalText(long); !errors.Is(err, ogm.ErrSyntax) {
			t.Fatal(err)
		}
		if err := ref.Scan(wide); !errors.Is(err, ogm.ErrSyntax) {
			t.Fatal(err)
		}
	})
	if allocs != 0 {
		t.Errorf("parsing allocates %v times per run", allocs)
	}
}

// TestReadmeQuickStartIsTheExample keeps the README's quick start equal to
// example_test.go, so the code a reader copies is the code CI runs.
func TestReadmeQuickStartIsTheExample(t *testing.T) {
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	_, block, found := strings.Cut(string(readme), "## Quick start\n")
	if !found {
		t.Fatal("README.md has no Quick start section")
	}
	start := strings.Index(block, "```go\n")
	end := strings.Index(block[start+6:], "\n```")
	if start < 0 || end < 0 {
		t.Fatal("README.md's Quick start has no Go block")
	}
	want := block[start+6:start+6+end] + "\n"

	source, err := os.ReadFile("example_test.go")
	if err != nil {
		t.Fatal(err)
	}
	if string(source) != want {
		t.Fatalf("README.md's quick start differs from example_test.go:\n%s", diff(string(source), want))
	}
}

func diff(a, b string) string {
	x, y := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := range max(len(x), len(y)) {
		var left, right string
		if i < len(x) {
			left = x[i]
		}
		if i < len(y) {
			right = y[i]
		}
		if left != right {
			return fmt.Sprintf("example_test.go has %q\nREADME.md has       %q", left, right)
		}
	}
	return ""
}
