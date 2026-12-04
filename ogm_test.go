package ogm

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

var _ sql.Scanner = (*OGM)(nil)

func TestParse(t *testing.T) {
	valid := []struct {
		name      string
		input     string
		wantDigit string
		wantPlus  string
	}{
		{"plus", "+++090/9337/55493+++", "090933755493", "+++090/9337/55493+++"},
		{"asterisks", "***090/9337/55493***", "090933755493", "+++090/9337/55493+++"},
		{"slashed", "090/9337/55493", "090933755493", "+++090/9337/55493+++"},
		{"digits", "090933755493", "090933755493", "+++090/9337/55493+++"},
		{"leading zero", "+++045/5372/71911+++", "045537271911", "+++045/5372/71911+++"},
		{"remainder zero all zeros", "000000000097", "000000000097", "+++000/0000/00097+++"},
		{"remainder zero 97", "000000009797", "000000009797", "+++000/0000/09797+++"},
		{"checksum 01", "000000000101", "000000000101", "+++000/0000/00101+++"},
		{"max base", "999999999948", "999999999948", "+++999/9999/99948+++"},
		{"ascii whitespace around plus", " \t\n\f\r+++090/9337/55493+++\r\n\t ", "090933755493", "+++090/9337/55493+++"},
		{"ascii whitespace around digits", "  123456789002\n", "123456789002", "+++123/4567/89002+++"},
	}

	for _, tc := range valid {
		t.Run("valid/"+tc.name, func(t *testing.T) {
			got, err := Parse(tc.input)
			if err != nil {
				t.Fatalf("Parse(%q) unexpected error: %v", tc.input, err)
			}
			if got.Digits() != tc.wantDigit {
				t.Errorf("Digits() = %q, want %q", got.Digits(), tc.wantDigit)
			}
			if got.String() != tc.wantPlus {
				t.Errorf("String() = %q, want %q", got.String(), tc.wantPlus)
			}
			if !Valid(tc.input) {
				t.Errorf("Valid(%q) = false, want true", tc.input)
			}
		})
	}

	invalid := []struct {
		name    string
		input   string
		wantErr error
	}{
		{"empty", "", ErrSyntax},
		{"whitespace only", "   \t\n", ErrSyntax},
		{"vertical tab not trimmed", "\v090933755493", ErrSyntax},
		{"trailing vertical tab", "090933755493\v", ErrSyntax},
		{"nbsp not trimmed", "\u00a0090933755493", ErrSyntax},
		{"mixed plus star", "+++623/5790/50505***", ErrSyntax},
		{"mixed star plus", "***623/5790/50505+++", ErrSyntax},
		{"wrong delimiter count", "++090/9337/55493++", ErrSyntax},
		{"delimiters without slashes", "+++090933755493+++", ErrSyntax},
		{"internal spaces", "+++ 090/9337/55493+++", ErrSyntax},
		{"grouped spaces", "090 9337 55493", ErrSyntax},
		{"hyphens", "090-9337-55493", ErrSyntax},
		{"wrong slash positions", "0909/337/55493", ErrSyntax},
		{"too short", "09093375549", ErrSyntax},
		{"too long", "1623579050554", ErrSyntax},
		{"alpha coercion", "abcdefghij97", ErrSyntax},
		{"trailing x coercion", "00000000011x", ErrSyntax},
		{"unicode fullwidth digits", "０９０９３３７５５４９３", ErrSyntax},
		{"arabic-indic digits", "٠٩٠٩٣٣٧٥٥٤٩٣", ErrSyntax},
		{"bad checksum plus", "+++623/5790/50506+++", ErrChecksum},
		{"bad checksum digits", "623579050506", ErrChecksum},
		{"bad checksum slashed", "623/5790/50506", ErrChecksum},
		{"checksum 00 impossible", "000000000000", ErrChecksum},
		{"checksum 98 impossible", "000000000098", ErrChecksum},
		{"checksum 99 impossible", "000000000099", ErrChecksum},
		{"syntax precedes checksum", "+++abc/defg/hij00+++", ErrSyntax},
	}

	for _, tc := range invalid {
		t.Run("invalid/"+tc.name, func(t *testing.T) {
			got, err := Parse(tc.input)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("Parse(%q) error = %v, want %v", tc.input, err, tc.wantErr)
			}
			if !got.IsZero() {
				t.Errorf("Parse(%q) returned non-zero %q", tc.input, got)
			}
			if Valid(tc.input) {
				t.Errorf("Valid(%q) = true, want false", tc.input)
			}
			if tc.input != "" && strings.Contains(err.Error(), tc.input) {
				t.Errorf("error message %q must not echo input %q", err.Error(), tc.input)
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
		if _, err := ParseStructured(in); err != nil {
			t.Errorf("ParseStructured(%q) error = %v, want nil", in, err)
		}
		if !ValidStructured(in) {
			t.Errorf("ValidStructured(%q) = false, want true", in)
		}
	}

	bad := []struct {
		input   string
		wantErr error
	}{
		{"+++090/9337/55493+++\n", ErrSyntax},
		{"+++090/9337/55493+++\r\n", ErrSyntax},
		{" +++090/9337/55493+++", ErrSyntax},
		{"+++090/9337/55493+++ ", ErrSyntax},
		{"+++623/5790/50505***", ErrSyntax},
		{"***623/5790/50505+++", ErrSyntax},
		{"090/9337/55493", ErrSyntax},
		{"090933755493", ErrSyntax},
		{"+++623/5790/50506+++", ErrChecksum},
	}
	for _, tc := range bad {
		if _, err := ParseStructured(tc.input); !errors.Is(err, tc.wantErr) {
			t.Errorf("ParseStructured(%q) error = %v, want %v", tc.input, err, tc.wantErr)
		}
		if ValidStructured(tc.input) {
			t.Errorf("ValidStructured(%q) = true, want false", tc.input)
		}
	}
}

func TestParseDigits(t *testing.T) {
	for _, in := range []string{"090933755493", "623579050505", "000000000097", "000000000101", "999999999948"} {
		if _, err := ParseDigits(in); err != nil {
			t.Errorf("ParseDigits(%q) error = %v, want nil", in, err)
		}
		if !ValidDigits(in) {
			t.Errorf("ValidDigits(%q) = false, want true", in)
		}
	}

	bad := []struct {
		input   string
		wantErr error
	}{
		{"+++090/9337/55493+++", ErrSyntax},
		{"090/9337/55493", ErrSyntax},
		{" 090933755493", ErrSyntax},
		{"090933755493\n", ErrSyntax},
		{"abcdefghij97", ErrSyntax},
		{"00000000011x", ErrSyntax},
		{"         1 1", ErrSyntax},
		{"0x1234567997", ErrSyntax},
		{"09093375549", ErrSyntax},
		{"1623579050554", ErrSyntax},
		{"623579050506", ErrChecksum},
	}
	for _, tc := range bad {
		if _, err := ParseDigits(tc.input); !errors.Is(err, tc.wantErr) {
			t.Errorf("ParseDigits(%q) error = %v, want %v", tc.input, err, tc.wantErr)
		}
		if ValidDigits(tc.input) {
			t.Errorf("ValidDigits(%q) = true, want false", tc.input)
		}
	}
}

func TestFromBase(t *testing.T) {
	cases := []struct {
		base string
		want string
	}{
		{"0000000000", "000000000097"},
		{"0000000001", "000000000101"},
		{"0000000097", "000000009797"},
		{"0909337554", "090933755493"},
		{"1234567890", "123456789002"},
		{"9999999999", "999999999948"},
	}
	for _, tc := range cases {
		got, err := FromBase(tc.base)
		if err != nil {
			t.Fatalf("FromBase(%q) error = %v", tc.base, err)
		}
		if got.Digits() != tc.want {
			t.Errorf("FromBase(%q).Digits() = %q, want %q", tc.base, got.Digits(), tc.want)
		}
		if got.Base() != tc.base {
			t.Errorf("FromBase(%q).Base() = %q, want %q", tc.base, got.Base(), tc.base)
		}
	}

	for _, bad := range []string{"", "123456789", "12345678901", "123456789x", " 123456789", "123456789 "} {
		if _, err := FromBase(bad); !errors.Is(err, ErrSyntax) {
			t.Errorf("FromBase(%q) error = %v, want ErrSyntax", bad, err)
		}
	}
}

func TestGenerateAndPrefix(t *testing.T) {
	t.Run("Generate", func(t *testing.T) {
		seen := make(map[OGM]struct{}, 100)
		for range 100 {
			g := Generate()
			if g.IsZero() {
				t.Fatal("Generate() returned zero OGM")
			}
			if !ValidDigits(g.Digits()) {
				t.Fatalf("Generate().Digits() = %q invalid", g.Digits())
			}
			if !ValidStructured(g.String()) {
				t.Fatalf("Generate().String() = %q invalid", g.String())
			}
			seen[g] = struct{}{}
		}
		if len(seen) < 90 {
			t.Fatalf("expected high entropy from Generate(), got only %d distinct values out of 100", len(seen))
		}
	})

	t.Run("GenerateWithPrefix/valid", func(t *testing.T) {
		for _, prefix := range []string{"", "0", "0012", "12345", "123456789"} {
			for range 20 {
				g, err := GenerateWithPrefix(prefix)
				if err != nil {
					t.Fatalf("GenerateWithPrefix(%q) error = %v", prefix, err)
				}
				if !strings.HasPrefix(g.Digits(), prefix) {
					t.Errorf("GenerateWithPrefix(%q).Digits() = %q, missing prefix", prefix, g.Digits())
				}
				if !ValidDigits(g.Digits()) || !ValidStructured(g.String()) {
					t.Errorf("GenerateWithPrefix(%q) produced invalid %q", prefix, g.String())
				}
			}
		}

		// Exact 10-digit prefix is deterministic and equals FromBase.
		g, err := GenerateWithPrefix("1234567890")
		if err != nil {
			t.Fatalf("GenerateWithPrefix(10 digits) error = %v", err)
		}
		want, _ := FromBase("1234567890")
		if g != want {
			t.Errorf("GenerateWithPrefix(10 digits) = %q, want %q", g, want)
		}
	})

	t.Run("GenerateWithPrefix/errors", func(t *testing.T) {
		cases := []struct {
			prefix  string
			wantErr error
		}{
			{"12345678901", ErrPrefixTooLong},
			{"00000000000", ErrPrefixTooLong},
			{"123456789x", ErrInvalidPrefix},
			{"x234567890", ErrInvalidPrefix},
			{"1234567890x", ErrInvalidPrefix}, // InvalidPrefix checked before PrefixTooLong
			{"abcdefghijk", ErrInvalidPrefix}, // InvalidPrefix checked before PrefixTooLong
			{"-123456789", ErrInvalidPrefix},
			{"+123", ErrInvalidPrefix},
			{" 123456789", ErrInvalidPrefix},
			{"123456789 ", ErrInvalidPrefix},
			{"１２", ErrInvalidPrefix},
		}
		for _, tc := range cases {
			got, err := GenerateWithPrefix(tc.prefix)
			if !errors.Is(err, tc.wantErr) {
				t.Errorf("GenerateWithPrefix(%q) error = %v, want %v", tc.prefix, err, tc.wantErr)
			}
			if !got.IsZero() {
				t.Errorf("GenerateWithPrefix(%q) returned non-zero %q", tc.prefix, got)
			}
			if strings.Contains(err.Error(), tc.prefix) {
				t.Errorf("error %q must not echo prefix %q", err.Error(), tc.prefix)
			}
		}
	})

	t.Run("rejection_sampling_skips_250_to_255", func(t *testing.T) {
		// Feed bytes 250..255 first (must be rejected), then 0..9.
		stream := []byte{250, 251, 252, 253, 254, 255, 0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
		pos := 0
		got, err := generateWithRand("", func(p []byte) (int, error) {
			n := copy(p, stream[pos:])
			pos += n
			return n, nil
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want, _ := FromBase("0123456789")
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	})
}

func TestFormattingAndZeroValue(t *testing.T) {
	ref := MustParse("123456789002")
	if ref.IsZero() {
		t.Fatal("non-zero OGM reported IsZero() == true")
	}
	if got := ref.String(); got != "+++123/4567/89002+++" {
		t.Errorf("String() = %q", got)
	}
	if got := ref.Asterisks(); got != "***123/4567/89002***" {
		t.Errorf("Asterisks() = %q", got)
	}
	if got := ref.Slashed(); got != "123/4567/89002" {
		t.Errorf("Slashed() = %q", got)
	}
	if got := ref.Digits(); got != "123456789002" {
		t.Errorf("Digits() = %q", got)
	}
	if got := ref.Base(); got != "1234567890" {
		t.Errorf("Base() = %q", got)
	}

	var zero OGM
	if !zero.IsZero() {
		t.Fatal("zero OGM reported IsZero() == false")
	}
	for name, val := range map[string]string{
		"String":    zero.String(),
		"Asterisks": zero.Asterisks(),
		"Slashed":   zero.Slashed(),
		"Digits":    zero.Digits(),
		"Base":      zero.Base(),
	} {
		if val != "" {
			t.Errorf("zero.%s() = %q, want empty", name, val)
		}
	}
}

func TestMustParsePanics(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Fatal("MustParse did not panic on invalid input")
		}
	}()
	_ = MustParse("invalid")
}

func TestTextAndJSONInterfaces(t *testing.T) {
	ref := MustParse("090933755493")

	type payload struct {
		Ref  OGM `json:"ref"`
		Omit OGM `json:"omit,omitzero"`
	}

	data, err := json.Marshal(payload{Ref: ref})
	if err != nil {
		t.Fatalf("json.Marshal error: %v", err)
	}
	const wantJSON = `{"ref":"+++090/9337/55493+++"}`
	if string(data) != wantJSON {
		t.Fatalf("json.Marshal = %s, want %s", data, wantJSON)
	}

	// Zero value without omitzero marshals as "" and round-trips to zero.
	zeroData, err := json.Marshal(payload{})
	if err != nil {
		t.Fatalf("json.Marshal(zero) error: %v", err)
	}
	if string(zeroData) != `{"ref":""}` {
		t.Fatalf("json.Marshal(zero) = %s, want {\"ref\":\"\"}", zeroData)
	}

	// Empty text clears a populated OGM to zero.
	got := payload{Ref: ref}
	if err := json.Unmarshal(zeroData, &got); err != nil {
		t.Fatalf("json.Unmarshal(empty) error: %v", err)
	}
	if !got.Ref.IsZero() {
		t.Errorf("empty JSON string did not clear OGM: %q", got.Ref)
	}

	// Lenient decoding accepts all 4 forms.
	for _, raw := range []string{
		`{"ref":"+++090/9337/55493+++"}`,
		`{"ref":"***090/9337/55493***"}`,
		`{"ref":"090/9337/55493"}`,
		`{"ref":"090933755493"}`,
	} {
		var p payload
		if err := json.Unmarshal([]byte(raw), &p); err != nil {
			t.Fatalf("json.Unmarshal(%s) error: %v", raw, err)
		}
		if p.Ref != ref {
			t.Errorf("json.Unmarshal(%s) = %q, want %q", raw, p.Ref, ref)
		}
	}

	// Direct json.Unmarshal rejects numeric JSON tokens.
	var numPayload payload
	if err := json.Unmarshal([]byte(`{"ref":123456789002}`), &numPayload); err == nil {
		t.Fatal("json.Unmarshal accepted numeric JSON token into OGM")
	}

	// UnmarshalText error leaves receiver unchanged.
	keep := ref
	if err := keep.UnmarshalText([]byte("bad")); !errors.Is(err, ErrSyntax) {
		t.Fatalf("UnmarshalText(bad) error = %v, want ErrSyntax", err)
	}
	if keep != ref {
		t.Errorf("UnmarshalText error mutated receiver to %q", keep)
	}

	// Whitespace-only UnmarshalText returns ErrSyntax and leaves receiver unchanged.
	if err := keep.UnmarshalText([]byte("   ")); !errors.Is(err, ErrSyntax) {
		t.Fatalf("UnmarshalText(spaces) error = %v, want ErrSyntax", err)
	}
	if keep != ref {
		t.Errorf("UnmarshalText(spaces) mutated receiver to %q", keep)
	}

	// AppendText on zero and non-zero.
	buf, err := (OGM{}).AppendText([]byte("pre:"))
	if err != nil || string(buf) != "pre:" {
		t.Errorf("zero.AppendText = %q, %v", buf, err)
	}
	buf, err = ref.AppendText([]byte("pre:"))
	if err != nil || string(buf) != "pre:+++090/9337/55493+++" {
		t.Errorf("ref.AppendText = %q, %v", buf, err)
	}
}

func TestSQLInterfaces(t *testing.T) {
	ref := MustParse("090933755493")

	val, err := ref.Value()
	if err != nil {
		t.Fatalf("Value() error: %v", err)
	}
	if val != "090933755493" {
		t.Fatalf("Value() = %#v, want 12-digit string", val)
	}

	zeroVal, err := (OGM{}).Value()
	if err != nil || zeroVal != nil {
		t.Fatalf("zero.Value() = %#v, %v, want nil, nil", zeroVal, err)
	}

	// Scan valid string and []byte (lenient) and nil (SQL NULL -> zero).
	var got OGM
	if err := got.Scan("090933755493"); err != nil || got != ref {
		t.Fatalf("Scan(string) = %q, %v", got, err)
	}
	if err := got.Scan([]byte("+++090/9337/55493+++")); err != nil || got != ref {
		t.Fatalf("Scan([]byte) = %q, %v", got, err)
	}
	if err := got.Scan(nil); err != nil || !got.IsZero() {
		t.Fatalf("Scan(nil) = %q, %v, want zero", got, err)
	}

	// Scan rejects empty string, empty []byte, typed []byte(nil), invalid text, and unsupported types
	// while leaving the receiver unchanged.
	badInputs := []any{
		"",
		[]byte{},
		[]byte(nil),
		"   ",
		"623579050506",
		123456789002,
		int64(123456789002),
		true,
	}
	for _, src := range badInputs {
		keep := ref
		err := keep.Scan(src)
		if err == nil {
			t.Errorf("Scan(%#v) succeeded, want error", src)
		}
		if keep != ref {
			t.Errorf("Scan(%#v) mutated receiver to %q on error", src, keep)
		}
	}
}
