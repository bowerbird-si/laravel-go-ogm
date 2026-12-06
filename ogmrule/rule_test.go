package ogmrule_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/bowerbird-si/laravel-go-ogm"
	"github.com/bowerbird-si/laravel-go-ogm/ogmrule"
)

const (
	anyMessage        = "The reference field must be a valid structured payment reference (OGM)."
	structuredMessage = "The reference field must be a structured payment reference like +++123/4567/89002+++."
	digitsMessage     = "The reference field must be a 12-digit structured payment reference."
)

type digitsForm struct {
	Reference string `json:"reference"`
}

func (f *digitsForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, rule.Required, ogmrule.Digits()))
}

type optionalForm struct {
	Reference *string `json:"reference"`
}

func (f *optionalForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, ogmrule.Any()))
}

type sometimesForm struct {
	Reference validation.Sometimes[string] `json:"reference"`
}

func (f *sometimesForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, rule.Required, ogmrule.Any()))
}

type anyFieldForm struct {
	Reference any `json:"reference"`
}

func (f *anyFieldForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, ogmrule.Any()))
}

type namedRef string

type namedStringForm struct {
	Reference namedRef `json:"reference"`
}

func (f *namedStringForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, rule.Required, ogmrule.Structured()))
}

type anyStringForm struct {
	Reference string `json:"reference"`
}

func (f *anyStringForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, rule.Required, ogmrule.Any()))
}

// batchForm has a map, so its keys may contain a dot.
type batchForm struct {
	Payments map[string]anyStringForm `json:"payments"`
}

// itemForm nests a form one level down.
type itemForm struct {
	Item anyStringForm `json:"item"`
}

type typedAnyForm struct {
	Reference ogm.OGM `json:"reference"`
}

func (f *typedAnyForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, ogmrule.Any()))
}

type typedPtrAnyForm struct {
	Reference *ogm.OGM `json:"reference"`
}

func (f *typedPtrAnyForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, ogmrule.Any()))
}

type typedStructuredForm struct {
	Reference ogm.OGM `json:"reference"`
}

func (f *typedStructuredForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, ogmrule.Structured()))
}

type typedDigitsForm struct {
	Reference ogm.OGM `json:"reference"`
}

func (f *typedDigitsForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, ogmrule.Digits()))
}

// typedBatchForm is the release audit's case: typed fields under a map.
type typedBatchForm struct {
	Payments map[string]typedAnyForm `json:"payments"`
}

func ok[T any](r *web.Request) *web.Response {
	if _, err := r.Validate[T](); err != nil {
		return web.Fail(err)
	}
	return web.Text("ok")
}

func newTestApp(t *testing.T) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/pay", func(*web.Request) *web.Response { return web.Text("form") })
				route.Post("/pay", func(r *web.Request) *web.Response {
					form, err := r.Validate[PaymentForm]()
					if err != nil {
						return web.Fail(err)
					}
					return web.Text(form.Reference)
				})
			},
			API: func(route *routing.Router, _ *config.Config) {
				route.Post("/any", func(r *web.Request) *web.Response {
					form, err := r.Validate[anyStringForm]()
					if err != nil {
						return web.Fail(err)
					}
					return web.JSON(form)
				})
				route.Post("/structured", func(r *web.Request) *web.Response {
					form, err := r.Validate[PaymentForm]()
					if err != nil {
						return web.Fail(err)
					}
					return web.JSON(form)
				})
				route.Post("/digits", func(r *web.Request) *web.Response {
					return ok[digitsForm](r)
				})
				route.Post("/optional", func(r *web.Request) *web.Response { return ok[optionalForm](r) })
				route.Post("/sometimes", func(r *web.Request) *web.Response { return ok[sometimesForm](r) })
				route.Post("/any-field", func(r *web.Request) *web.Response { return ok[anyFieldForm](r) })
				route.Post("/named", func(r *web.Request) *web.Response { return ok[namedStringForm](r) })
				route.Post("/typed-any", func(r *web.Request) *web.Response { return ok[typedAnyForm](r) })
				route.Post("/typed-ptr-any", func(r *web.Request) *web.Response { return ok[typedPtrAnyForm](r) })
				route.Post("/typed-structured", func(r *web.Request) *web.Response {
					return ok[typedStructuredForm](r)
				})
				route.Post("/typed-digits", func(r *web.Request) *web.Response { return ok[typedDigitsForm](r) })
				route.Post("/batch", func(r *web.Request) *web.Response { return ok[batchForm](r) })
				route.Post("/typed-batch", func(r *web.Request) *web.Response { return ok[typedBatchForm](r) })
				route.Post("/item", func(r *web.Request) *web.Response { return ok[itemForm](r) })
				// Filters bound with QueryInto (TestQueryInto).
				route.Get("/typed-filter", typedFilterResponse)
				route.Get("/string-filter", func(r *web.Request) *web.Response { return stringFilterResponse(r, nil) })
				route.Get("/default-string-filter", func(r *web.Request) *web.Response {
					notAReference := "not-a-reference"
					return stringFilterResponse(r, &notAReference)
				})
				route.Get("/sometimes-typed-filter", sometimesTypedFilterResponse)
				route.Get("/required-typed-filter", func(r *web.Request) *web.Response {
					form := requiredTypedFilter{Reference: ogm.MustParse("090933755493"), Page: 1}
					if err := r.QueryInto(&form); err != nil {
						return web.Fail(err)
					}
					return web.Text(fmt.Sprintf("%s %d", form.Reference.Digits(), form.Page))
				})
				route.Get("/nested-typed-filter", outerTypedFilterResponse)
				route.Get("/nested-string-filter", outerStringFilterResponse)
				route.Get("/present-typed-filter", presentTypedFilterResponse)
				route.Get("/present-string-filter", presentStringFilterResponse)
				// Types the binder reads from text, with a rule chosen per mode.
				for name, check := range modes {
					route.Post("/reading/"+name, func(r *web.Request) *web.Response { return checkTextForm[readingText](r, check) })
					route.Post("/normalizing/"+name, func(r *web.Request) *web.Response { return checkTextForm[normalizingText](r, check) })
					route.Post("/number/"+name, func(r *web.Request) *web.Response { return checkTextForm[json.Number](r, check) })
					route.Post("/blank/"+name, func(r *web.Request) *web.Response { return blankForm(r, check, false) })
					route.Post("/blank-required/"+name, func(r *web.Request) *web.Response { return blankForm(r, check, true) })
				}
			},
		},
	})
}

func TestModesAndHTTPForms(t *testing.T) {
	client := newTestApp(t)

	// Any accepts the four forms, with whitespace around them.
	for _, ref := range []string{
		"+++090/9337/55493+++",
		"***090/9337/55493***",
		"090/9337/55493",
		"090933755493",
		"  +++090/9337/55493+++  ",
	} {
		client.PostJSON("/api/any", map[string]any{"reference": ref}).AssertOK()
	}
	client.PostJSON("/api/any", map[string]any{"reference": "+++090/9337/55494+++"}).
		AssertStatus(422).
		AssertInvalidMessage("reference", anyMessage)
	client.PostJSON("/api/any", map[string]any{"reference": "abcdefghij97"}).
		AssertStatus(422).
		AssertInvalidMessage("reference", anyMessage)

	// Structured accepts +++ and *** only.
	client.PostJSON("/api/structured", map[string]any{"reference": "+++090/9337/55493+++"}).AssertOK()
	client.PostJSON("/api/structured", map[string]any{"reference": "***090/9337/55493***"}).AssertOK()
	for _, bad := range []string{
		"090933755493", "090/9337/55493", "+++090/9337/55493***", "***090/9337/55493+++",
		"+++ 090/9337/55493+++", "++090/9337/55493+++", "+++090/9337/55494+++",
	} {
		client.PostJSON("/api/structured", map[string]any{"reference": bad}).
			AssertStatus(422).
			AssertInvalidMessage("reference", structuredMessage)
	}

	// Digits accepts 12 ASCII digits with the right check digits only.
	client.PostJSON("/api/digits", map[string]any{"reference": "090933755493"}).AssertOK()
	for _, bad := range []string{"+++090/9337/55493+++", "090/9337/55493", "abcdefghij97", "090933755494"} {
		client.PostJSON("/api/digits", map[string]any{"reference": bad}).
			AssertStatus(422).
			AssertInvalidMessage("reference", digitsMessage)
	}

	// A named string type is checked like a string.
	client.PostJSON("/api/named", map[string]any{"reference": "+++090/9337/55493+++"}).AssertOK()
	client.PostJSON("/api/named", map[string]any{"reference": "090933755493"}).AssertStatus(422)

	// Laravel's TrimStrings middleware trims a submitted string before any rule
	// runs, so the strict rules accept outer whitespace in a request. Without it
	// (validation.Validate on a struct), only Any does.
	client.PostJSON("/api/structured", map[string]any{"reference": " \t+++090/9337/55493+++\n"}).AssertOK()
	client.PostJSON("/api/digits", map[string]any{"reference": " 090933755493 "}).AssertOK()
	client.PostJSON("/api/digits", map[string]any{"reference": "0909337 55493"}).
		AssertStatus(422).
		AssertInvalid("reference")

	// A web form sends the reference with its plus signs. The handler echoes it.
	client.From("/pay").Post("/pay", url.Values{"reference": {"+++090/9337/55493+++"}}).
		AssertOK().
		AssertSee("+++090/9337/55493+++")
	client.From("/pay").Post("/pay", url.Values{"reference": {"+++090/9337/55493+++\r\n"}}).
		AssertOK().
		AssertSee("+++090/9337/55493+++")
	client.From("/pay").Post("/pay", url.Values{"reference": {"not-an-ogm"}}).
		AssertRedirect("/pay").
		AssertInvalidMessage("reference", structuredMessage)
	// The slashed form is not a structured reference.
	client.From("/pay").Post("/pay", url.Values{"reference": {"090/9337/55493"}}).
		AssertRedirect("/pay").
		AssertInvalid("reference")
	// A plus sign that a client did not escape is read as a space. What is
	// left is the slashed form, which Any accepts and the strict rules reject.
	raw := []byte("reference=+++090/9337/55493+++")
	client.PostBody("/api/any", "application/x-www-form-urlencoded", raw).AssertOK()
	client.PostBody("/api/structured", "application/x-www-form-urlencoded", raw).AssertStatus(422)
	client.PostBody("/api/digits", "application/x-www-form-urlencoded", raw).AssertStatus(422)
}

func TestOptionalSometimesAndNonStringInputs(t *testing.T) {
	client := newTestApp(t)

	// Optional (*string) skips missing, null, and blank.
	client.PostJSON("/api/optional", map[string]any{}).AssertOK()
	client.PostJSON("/api/optional", map[string]any{"reference": nil}).AssertOK()
	client.PostJSON("/api/optional", map[string]any{"reference": ""}).AssertOK()
	client.PostJSON("/api/optional", map[string]any{"reference": "   "}).AssertOK()
	client.PostJSON("/api/optional", map[string]any{"reference": "bad"}).AssertStatus(422).AssertInvalid("reference")
	client.PostJSON("/api/optional", map[string]any{"reference": "090/9337/55493"}).AssertOK()

	// Sometimes[string]: omitted passes even with Required; null or invalid fails.
	client.PostJSON("/api/sometimes", map[string]any{}).AssertOK()
	client.PostJSON("/api/sometimes", map[string]any{"reference": "090933755493"}).AssertOK()
	client.PostJSON("/api/sometimes", map[string]any{"reference": nil}).AssertStatus(422).AssertInvalid("reference")
	client.PostJSON("/api/sometimes", map[string]any{"reference": "bad"}).AssertStatus(422).AssertInvalid("reference")

	// Non-string JSON tokens fail on string fields, on an any field, and in
	// Sometimes: a number loses its leading zeros.
	client.PostJSON("/api/any", map[string]any{"reference": 123456789002}).AssertStatus(422).AssertInvalid("reference")
	client.PostJSON("/api/any", map[string]any{"reference": 90933755493}).AssertStatus(422).AssertInvalid("reference")
	client.PostJSON("/api/sometimes", map[string]any{"reference": 123456789002}).AssertStatus(422).AssertInvalid("reference")
	client.PostJSON("/api/any-field", map[string]any{"reference": 123456789002}).AssertStatus(422).AssertInvalid("reference")
	client.PostJSON("/api/any-field", map[string]any{"reference": true}).AssertStatus(422).AssertInvalid("reference")
	client.PostJSON("/api/any-field", map[string]any{"reference": []any{}}).AssertStatus(422).AssertInvalid("reference")
	client.PostJSON("/api/any-field", map[string]any{"reference": map[string]any{}}).AssertStatus(422).AssertInvalid("reference")
	client.PostJSON("/api/any-field", map[string]any{"reference": "090933755493"}).AssertOK()
}

// TestTypedFieldInARequest: the binder has already read a field typed ogm.OGM,
// in any form and from a number too, so every rule fails such a field.
func TestTypedFieldInARequest(t *testing.T) {
	client := newTestApp(t)

	for _, ref := range []string{"+++090/9337/55493+++", "090933755493", "090/9337/55493"} {
		client.PostJSON("/api/typed-any", map[string]any{"reference": ref}).
			AssertStatus(422).
			AssertInvalidMessage("reference", anyMessage)
		client.PostJSON("/api/typed-ptr-any", map[string]any{"reference": ref}).
			AssertStatus(422).
			AssertInvalidMessage("reference", anyMessage)
	}
	// The audit's case: a JSON number binds to a reference, under a key with a dot.
	client.PostJSON("/api/typed-any", map[string]any{"reference": 123456789002}).
		AssertStatus(422).
		AssertInvalidMessage("reference", anyMessage)
	client.PostJSON("/api/typed-batch", map[string]any{
		"payments": map[string]any{"invoice.2026": map[string]any{"reference": 123456789002}},
	}).AssertStatus(422).AssertInvalid("payments.invoice.2026.reference")
	client.PostJSON("/api/typed-batch", map[string]any{
		"payments": map[string]any{"invoice": map[string]any{"reference": "090933755493"}},
	}).AssertStatus(422).AssertInvalid("payments.invoice.reference")

	// A blank is skipped like for any rule: the field is then the zero value.
	client.PostJSON("/api/typed-any", map[string]any{"reference": ""}).AssertOK()
	client.PostJSON("/api/typed-any", map[string]any{"reference": nil}).AssertOK()
	client.PostJSON("/api/typed-ptr-any", map[string]any{"reference": nil}).AssertOK()
	// Text that is not a reference fails in the binder, before any rule runs.
	client.PostJSON("/api/typed-any", map[string]any{"reference": "not-a-reference"}).
		AssertStatus(422).
		AssertInvalid("reference")

	for _, ref := range []string{"+++090/9337/55493+++", "090933755493"} {
		client.PostJSON("/api/typed-structured", map[string]any{"reference": ref}).AssertStatus(422)
		client.PostJSON("/api/typed-digits", map[string]any{"reference": ref}).AssertStatus(422)
	}
}

// TestKeysWithDotsAndUnrelatedInput is from the release audit. A rule must judge
// the field's own value only: a key with a dot must not hide a number, and an
// unrelated input key must not fail a valid field.
func TestKeysWithDotsAndUnrelatedInput(t *testing.T) {
	client := newTestApp(t)

	post := func(path, body string, want int) {
		t.Helper()
		client.PostBody(path, "application/json", []byte(body)).AssertStatus(want)
	}
	// A map key that contains a dot.
	post("/api/batch", `{"payments":{"invoice.2026":{"reference":"090933755493"}}}`, 200)
	post("/api/batch", `{"payments":{"invoice.2026":{"reference":123456789002}}}`, 422)
	post("/api/batch", `{"payments":{"invoice.2026":{"reference":"bad"}}}`, 422)
	post("/api/batch", `{"payments":{"invoice":{"reference":123456789002}}}`, 422)
	post("/api/batch", `{"payments":{"0":{"reference":"090933755493"}}}`, 200)
	post("/api/batch", `{"payments":{"0":{"reference":123456789002}}}`, 422)

	// A nested field next to an input key that spells its path with a dot.
	post("/api/item", `{"item":{"reference":"090933755493"},"item.reference":123456789002}`, 200)
	post("/api/item", `{"item":{"reference":"bad"},"item.reference":"090933755493"}`, 422)
	post("/api/item", `{"item":{"reference":123456789002},"item.reference":"090933755493"}`, 422)
}

// readingText is a named string type with its own UnmarshalText: the binder
// gives it the digits of a JSON number as text.
type readingText string

func (t *readingText) UnmarshalText(text []byte) error {
	*t = readingText(text)
	return nil
}

// normalizingText keeps only the String form of what it reads, so a bound value
// no longer shows which form was sent.
type normalizingText string

func (t *normalizingText) UnmarshalText(text []byte) error {
	ref, err := ogm.Parse(string(text))
	if err != nil {
		return err
	}
	*t = normalizingText(ref.String())
	return nil
}

// textForm holds one field of a type the binder reads from text.
type textForm[T any] struct {
	Reference T `json:"reference"`
}

// checkTextForm validates that field with the given rule.
func checkTextForm[T any](r *web.Request, check ogmrule.Rule) *web.Response {
	var form textForm[T]
	if err := r.ValidateInto(&form, rule.Field(&form.Reference, rule.Required, check)); err != nil {
		return web.Fail(err)
	}
	return web.Text("ok")
}

// TestTypesThatReadTextFail is from the second release audit. The binder hands
// the digits of a JSON number to any type with UnmarshalText, and json.Number
// is a number, so a rule cannot know what the request sent for such a field:
// every rule fails them, whatever they hold.
func TestTypesThatReadTextFail(t *testing.T) {
	client := newTestApp(t)
	messages := map[string]string{"any": anyMessage, "digits": digitsMessage, "structured": structuredMessage}
	for _, dir := range []string{"reading", "normalizing", "number"} {
		for _, name := range []string{"any", "digits", "structured"} {
			for _, reference := range []string{`123456789002`, `"090933755493"`, `"+++090/9337/55493+++"`} {
				// A json.Number field is filled from a string only: a number
				// fails in the binder, with the binder's message. Every other
				// value reaches the rule, which fails it with its own.
				want := messages[name]
				if dir == "number" && !strings.HasPrefix(reference, `"`) {
					want = "The reference field must be a string."
				}
				client.PostBody("/api/"+dir+"/"+name, "application/json", []byte(`{"reference":`+reference+`}`)).
					AssertStatus(422).
					AssertInvalidMessage("reference", want)
			}
		}
	}

	// Called directly, the rules answer the same.
	ctx := context.Background()
	rules := map[string]ogmrule.Rule{"any": ogmrule.Any(), "digits": ogmrule.Digits(), "structured": ogmrule.Structured(), "zero": {}}
	for name, check := range rules {
		for _, value := range []any{
			json.Number("090933755493"), readingText("090933755493"), normalizingText("+++090/9337/55493+++"),
		} {
			if err := check.Validate(ctx, validation.Field{Value: value}); err == nil {
				t.Errorf("the %s rule accepted %#v", name, value)
			}
		}
	}

	// A named string type without UnmarshalText is read as a string: each rule
	// answers for it as for a string.
	const digits, plus = namedRef("090933755493"), namedRef("+++090/9337/55493+++")
	for name, accepted := range map[string][2]bool{
		"any": {true, true}, "zero": {true, true}, "digits": {true, false}, "structured": {false, true},
	} {
		for i, value := range []namedRef{digits, plus} {
			if err := rules[name].Validate(ctx, validation.Field{Value: value}); (err == nil) != accepted[i] {
				t.Errorf("the %s rule answers wrongly for %q of a named string type: %v", name, string(value), err)
			}
		}
	}
}

// emptyingText reads whatever it is given into empty text.
type emptyingText string

func (t *emptyingText) UnmarshalText([]byte) error {
	*t = ""
	return nil
}

// modes are the three rules, by name.
var modes = map[string]ogmrule.Rule{"any": ogmrule.Any(), "digits": ogmrule.Digits(), "structured": ogmrule.Structured()}

// blankForm reports what the handler sees for an optional field that a number
// binds into as empty text. With required, rule.Required is on the field.
func blankForm(r *web.Request, check ogmrule.Rule, required bool) *web.Response {
	var form textForm[validation.Sometimes[*emptyingText]]
	var rules []validation.Rule
	if required {
		rules = append(rules, rule.Required)
	}
	if err := r.ValidateInto(&form, rule.Field(&form.Reference, append(rules, check)...)); err != nil {
		return web.Fail(err)
	}
	// What the handler sees.
	text := "<nil>"
	if form.Reference.Value != nil {
		text = fmt.Sprintf("%q", string(*form.Reference.Value))
	}
	return web.Text(fmt.Sprintf("present=%v text=%s", form.Reference.Present, text))
}

// TestAValueThatBindsBlankIsSkipped is from the third release audit. Every
// Laravel rule is skipped for a value that binds as blank. A JSON number given
// to a type that reads it into empty text therefore leaves an empty field, and
// never a reference. rule.Required rejects it; without it the handler sees "".
func TestAValueThatBindsBlankIsSkipped(t *testing.T) {
	client := newTestApp(t)
	for name := range modes {
		// The rule is skipped for the blank value. The handler sees an empty
		// string, which is not a reference.
		client.PostJSON("/api/blank/"+name, map[string]any{"reference": 123456789002}).
			AssertOK().AssertSee(`present=true text=""`)
		// With rule.Required the empty field is rejected.
		client.PostJSON("/api/blank-required/"+name, map[string]any{"reference": 123456789002}).
			AssertStatus(422).AssertInvalid("reference")
	}
}

func TestTypedFieldWithoutARequest(t *testing.T) {
	ctx := context.Background()

	validate := func(form any, wantErrors bool) {
		t.Helper()
		v := validation.Validator{}
		errs, err := v.Validate(ctx, validation.Input{Target: form})
		if err != nil {
			t.Fatal(err)
		}
		if got := len(errs.Messages("reference")) > 0; got != wantErrors {
			t.Fatalf("%T: errors = %v, want errors: %v", form, errs, wantErrors)
		}
	}

	// Any accepts a typed field that holds a reference, and rejects the zero
	// value that rule.Required alone passes.
	validate(&typedAnyForm{Reference: ogm.MustParse("090933755493")}, false)
	validate(&typedAnyForm{Reference: ogm.MustParse("+++090/9337/55493+++")}, false)
	validate(&typedAnyForm{}, true)
	ref := ogm.MustParse("090933755493")
	validate(&typedPtrAnyForm{Reference: &ref}, false)
	// A nil pointer is a missing field: the rule skips it, and Required fails it.
	validate(&typedPtrAnyForm{}, false)
	var nilPointer typedPtrAnyForm
	if errs, err := validation.Validate(ctx, &nilPointer,
		rule.Field(&nilPointer.Reference, rule.Required, ogmrule.Any())); err != nil || len(errs) != 1 {
		t.Fatalf("a nil pointer with Required and Any: errors = %v, %v, want one", errs, err)
	}

	// rule.Required alone passes a zero ogm.OGM (laravel/go-framework#461).
	var zero typedAnyForm
	if errs, err := validation.Validate(ctx, &zero, rule.Field(&zero.Reference, rule.Required)); err != nil || len(errs) != 0 {
		t.Fatalf("Required alone: errors = %v, %v", errs, err)
	}
	if errs, err := validation.Validate(ctx, &zero,
		rule.Field(&zero.Reference, rule.Required, ogmrule.Any())); err != nil || len(errs) != 1 {
		t.Fatalf("Required and Any: errors = %v, %v, want one", errs, err)
	}

	// The strict rules cannot know the form of a typed value.
	validate(&typedStructuredForm{Reference: ogm.MustParse("+++090/9337/55493+++")}, true)
	validate(&typedDigitsForm{Reference: ogm.MustParse("090933755493")}, true)
}

func TestDirectStructValidationAndCustomization(t *testing.T) {
	ctx := context.Background()

	// Without the TrimStrings middleware, Structured rejects outer whitespace.
	trailing := PaymentForm{Reference: "+++090/9337/55493+++\n"}
	if errs, err := validation.Validate(ctx, &trailing); err != nil || len(errs.Messages("reference")) != 1 {
		t.Fatalf("a trailing newline: errors = %v, %v, want one", errs, err)
	}

	// The zero Rule is Any.
	var zeroRule ogmrule.Rule
	form := anyStringForm{Reference: "090/9337/55493"}
	if errs, err := validation.Validate(ctx, &form, rule.Field(&form.Reference, zeroRule)); err != nil || len(errs) != 0 {
		t.Fatalf("the zero Rule: errors = %v, %v", errs, err)
	}
	// Called directly, the rule answers for one value.
	for _, value := range []any{int64(123456789002), true, []string{"090933755493"}, nil, ""} {
		if err := zeroRule.Validate(ctx, validation.Field{Value: value}); err == nil {
			t.Errorf("the zero Rule accepted %#v", value)
		}
	}
	if err := zeroRule.Validate(ctx, validation.Field{Value: "090/9337/55493"}); err != nil {
		t.Errorf("the zero Rule rejected the slashed form: %v", err)
	}

	// Message, rule.Message and Label.
	bad := anyStringForm{Reference: "invalid"}
	errs, err := validation.Validate(ctx, &bad,
		rule.Field(&bad.Reference, ogmrule.Any().Message("Enter a valid :attribute.")).Label("payment reference"),
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := errs.Messages("reference"); len(got) != 1 || got[0] != "Enter a valid payment reference." {
		t.Fatalf("Message: got %v", got)
	}
	errs, err = validation.Validate(ctx, &bad,
		rule.Field(&bad.Reference, rule.Message(ogmrule.Any().Message("ignored"), "Check the :attribute.")),
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := errs.Messages("reference"); len(got) != 1 || got[0] != "Check the reference." {
		t.Fatalf("rule.Message: got %v", got)
	}
}

// InvoiceFilter is the optional field of the validation guide.
type InvoiceFilter struct {
	Reference *string `json:"reference"`
}

func (f *InvoiceFilter) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, ogmrule.Any()))
}

// TestGuideSnippets keeps the validation guide's code compiling.
func TestGuideSnippets(t *testing.T) {
	var f PaymentForm
	var filter InvoiceFilter
	_ = rule.Field(&f.Reference, ogmrule.Any().Message("Enter a valid :attribute.")).Label("payment reference")
	_ = rule.Field(&f.Reference, rule.Message(ogmrule.Any(), "Check the :attribute."))
	errs, _ := validation.Validate(context.Background(), &filter)
	_ = errs
}
