package ogmrule_test

import (
	"context"
	"net/url"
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

type paymentStringForm struct {
	Reference string `json:"reference"`
}

func (f *paymentStringForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, rule.Required, ogmrule.Any()))
}

type structuredForm struct {
	Reference string `json:"reference"`
}

func (f *structuredForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, rule.Required, ogmrule.Structured()))
}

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

type namedRef string

type namedStringForm struct {
	Reference namedRef `json:"reference"`
}

func (f *namedStringForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, rule.Required, ogmrule.Structured()))
}

func newTestApp(t *testing.T) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, laravel.Options{
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/pay", func(*web.Request) *web.Response { return web.Text("form") })
				route.Post("/pay", func(r *web.Request) *web.Response {
					form, err := r.Validate[structuredForm]()
					if err != nil {
						return web.Fail(err)
					}
					return web.Text(form.Reference)
				})
			},
			API: func(route *routing.Router, _ *config.Config) {
				route.Post("/any", func(r *web.Request) *web.Response {
					form, err := r.Validate[paymentStringForm]()
					if err != nil {
						return web.Fail(err)
					}
					return web.JSON(form)
				})
				route.Post("/structured", func(r *web.Request) *web.Response {
					form, err := r.Validate[structuredForm]()
					if err != nil {
						return web.Fail(err)
					}
					return web.JSON(form)
				})
				route.Post("/digits", func(r *web.Request) *web.Response {
					form, err := r.Validate[digitsForm]()
					if err != nil {
						return web.Fail(err)
					}
					return web.JSON(form)
				})
				route.Post("/optional", func(r *web.Request) *web.Response {
					if _, err := r.Validate[optionalForm](); err != nil {
						return web.Fail(err)
					}
					return web.Text("ok")
				})
				route.Post("/sometimes", func(r *web.Request) *web.Response {
					if _, err := r.Validate[sometimesForm](); err != nil {
						return web.Fail(err)
					}
					return web.Text("ok")
				})
				route.Post("/any-field", func(r *web.Request) *web.Response {
					if _, err := r.Validate[anyFieldForm](); err != nil {
						return web.Fail(err)
					}
					return web.Text("ok")
				})
				route.Post("/typed-any", func(r *web.Request) *web.Response {
					form, err := r.Validate[typedAnyForm]()
					if err != nil {
						return web.Fail(err)
					}
					return web.JSON(form)
				})
				route.Post("/typed-ptr-any", func(r *web.Request) *web.Response {
					if _, err := r.Validate[typedPtrAnyForm](); err != nil {
						return web.Fail(err)
					}
					return web.Text("ok")
				})
				route.Post("/typed-structured", func(r *web.Request) *web.Response {
					if _, err := r.Validate[typedStructuredForm](); err != nil {
						return web.Fail(err)
					}
					return web.Text("ok")
				})
				route.Post("/typed-digits", func(r *web.Request) *web.Response {
					if _, err := r.Validate[typedDigitsForm](); err != nil {
						return web.Fail(err)
					}
					return web.Text("ok")
				})
			},
		},
	})
}

func TestModesAndHTTPForms(t *testing.T) {
	client := newTestApp(t)

	// Any accepts all four representations (and surrounding ASCII whitespace).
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
		AssertInvalidMessage("reference", "The reference field must be a valid structured payment reference (OGM).")

	// Structured accepts +++ and *** strictly, rejects plain/slashed/mixed/internal spaces.
	// (Default Laravel TrimStrings middleware trims outer whitespace before validation.)
	client.PostJSON("/api/structured", map[string]any{"reference": "+++090/9337/55493+++"}).AssertOK()
	client.PostJSON("/api/structured", map[string]any{"reference": "***090/9337/55493***"}).AssertOK()
	for _, bad := range []string{"090933755493", "090/9337/55493", "+++090/9337/55493***", "+++ 090/9337/55493+++"} {
		client.PostJSON("/api/structured", map[string]any{"reference": bad}).
			AssertStatus(422).
			AssertInvalidMessage("reference", "The reference field must be a structured payment reference like +++123/4567/89002+++.")
	}

	// Digits accepts 12 plain ASCII digits only.
	client.PostJSON("/api/digits", map[string]any{"reference": "090933755493"}).AssertOK()
	for _, bad := range []string{"+++090/9337/55493+++", "090/9337/55493", "abcdefghij97", "090933755494"} {
		client.PostJSON("/api/digits", map[string]any{"reference": bad}).
			AssertStatus(422).
			AssertInvalidMessage("reference", "The reference field must be a 12-digit structured payment reference.")
	}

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
		AssertInvalidMessage("reference", "The reference field must be a structured payment reference like +++123/4567/89002+++.")
	// The slashed form is not a structured reference.
	client.From("/pay").Post("/pay", url.Values{"reference": {"090/9337/55493"}}).
		AssertRedirect("/pay").
		AssertInvalid("reference")
	// A plus sign that a client did not escape is read as a space. What is
	// left is the slashed form, which Any accepts and Structured rejects.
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

	// Sometimes[string]: omitted passes even with Required; null or invalid fails.
	client.PostJSON("/api/sometimes", map[string]any{}).AssertOK()
	client.PostJSON("/api/sometimes", map[string]any{"reference": "090933755493"}).AssertOK()
	client.PostJSON("/api/sometimes", map[string]any{"reference": nil}).AssertStatus(422).AssertInvalid("reference")
	client.PostJSON("/api/sometimes", map[string]any{"reference": "bad"}).AssertStatus(422).AssertInvalid("reference")

	// Non-string JSON tokens fail on both string and any fields (never lose leading zeros).
	client.PostJSON("/api/any", map[string]any{"reference": 123456789002}).AssertStatus(422).AssertInvalid("reference")
	client.PostJSON("/api/any-field", map[string]any{"reference": 123456789002}).AssertStatus(422).AssertInvalid("reference")
	client.PostJSON("/api/any-field", map[string]any{"reference": true}).AssertStatus(422).AssertInvalid("reference")
	client.PostJSON("/api/any-field", map[string]any{"reference": []string{"090933755493"}}).AssertStatus(422).AssertInvalid("reference")
}

func TestTypedOGMFieldBehavior(t *testing.T) {
	client := newTestApp(t)

	// Typed OGM field with Any accepts valid text and rejects JSON numbers.
	client.PostJSON("/api/typed-any", map[string]any{"reference": "+++090/9337/55493+++"}).AssertOK()
	client.PostJSON("/api/typed-any", map[string]any{"reference": 123456789002}).
		AssertStatus(422).
		AssertInvalid("reference")
	client.PostJSON("/api/typed-ptr-any", map[string]any{"reference": 123456789002}).
		AssertStatus(422).
		AssertInvalid("reference")

	// Empty string clears a typed OGM field and skips non-implicit rule.
	client.PostJSON("/api/typed-any", map[string]any{"reference": ""}).AssertOK()

	// Structured and Digits reject typed OGM fields so strict format constraints are never silently lost.
	client.PostJSON("/api/typed-structured", map[string]any{"reference": "090933755493"}).
		AssertStatus(422).
		AssertInvalid("reference")
	client.PostJSON("/api/typed-structured", map[string]any{"reference": "+++090/9337/55493+++"}).
		AssertStatus(422).
		AssertInvalid("reference")
	client.PostJSON("/api/typed-digits", map[string]any{"reference": "+++090/9337/55493+++"}).
		AssertStatus(422).
		AssertInvalid("reference")
	client.PostJSON("/api/typed-digits", map[string]any{"reference": "090933755493"}).
		AssertStatus(422).
		AssertInvalid("reference")
}

func TestDirectStructValidationAndCustomization(t *testing.T) {
	ctx := context.Background()

	// Without TrimStrings middleware, Structured rejects trailing LF.
	trailingLF := structuredForm{Reference: "+++090/9337/55493+++\n"}
	errs, err := validation.Validate(ctx, &trailingLF)
	if err != nil || len(errs.Messages("reference")) == 0 {
		t.Fatalf("direct-struct trailing LF must fail Structured(), got %v, %v", errs, err)
	}

	// Zero value Rule behaves like Any().
	var zeroRule ogmrule.Rule
	form := paymentStringForm{Reference: "090/9337/55493"}
	errs, err = validation.Validate(ctx, &form, rule.Field(&form.Reference, zeroRule))
	if err != nil || len(errs) != 0 {
		t.Fatalf("zero Rule failed valid slashed ref: %v, %v", errs, err)
	}

	// Named string type works.
	named := namedStringForm{Reference: "+++090/9337/55493+++"}
	errs, err = validation.Validate(ctx, &named)
	if err != nil || len(errs) != 0 {
		t.Fatalf("named string failed: %v, %v", errs, err)
	}

	// Direct-struct validation rejects zero ogm.OGM.
	directZero := typedAnyForm{}
	errs, err = validation.Validate(ctx, &directZero)
	if err != nil || len(errs.Messages("reference")) == 0 {
		t.Fatalf("direct-struct zero OGM should fail, got %v, %v", errs, err)
	}
	directValid := typedAnyForm{Reference: ogm.MustParse("090933755493")}
	errs, err = validation.Validate(ctx, &directValid)
	if err != nil || len(errs) != 0 {
		t.Fatalf("direct-struct valid OGM failed: %v, %v", errs, err)
	}

	// Direct-struct Structured/Digits reject typed OGM.
	directStrict := typedStructuredForm{Reference: ogm.MustParse("090933755493")}
	errs, err = validation.Validate(ctx, &directStrict)
	if err != nil || len(errs.Messages("reference")) == 0 {
		t.Fatalf("direct-struct typed OGM must fail Structured(), got %v, %v", errs, err)
	}

	// Custom .Message(...) and rule.Message(...) override with :attribute and Label().
	bad := paymentStringForm{Reference: "invalid"}
	errs, err = validation.Validate(ctx, &bad,
		rule.Field(&bad.Reference, ogmrule.Any().Message("Enter a valid :attribute.")).Label("payment reference"),
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := errs.Messages("reference"); len(got) != 1 || got[0] != "Enter a valid payment reference." {
		t.Fatalf(".Message() got %v", got)
	}

	errs, err = validation.Validate(ctx, &bad,
		rule.Field(&bad.Reference, rule.Message(ogmrule.Any().Message("ignored"), "Custom :attribute error.")).Label("OGM"),
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := errs.Messages("reference"); len(got) != 1 || got[0] != "Custom OGM error." {
		t.Fatalf("rule.Message() got %v", got)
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
	var f InvoiceFilter
	var reference string
	_ = rule.Field(&f.Reference, ogmrule.Any().Message("Enter a valid :attribute.")).Label("payment reference")
	_ = rule.Field(&reference, rule.Message(ogmrule.Any(), "Check the :attribute."))
}
