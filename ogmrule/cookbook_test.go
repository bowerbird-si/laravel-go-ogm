package ogmrule_test

import (
	"context"
	"testing"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/bowerbird-si/laravel-go-ogm"
	"github.com/bowerbird-si/laravel-go-ogm/ogmrule"
)

// cookbookPayment is the form of the recipe "Validate a payment form".
type cookbookPayment struct {
	Reference string `json:"reference"`
}

func (f *cookbookPayment) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reference, rule.Required, ogmrule.Structured().Message("Copy the :attribute exactly as printed on the invoice.")).
			Label("payment reference"),
	)
}

// cookbookFilter is the optional field of the recipe "Validate a payment form".
type cookbookFilter struct {
	Reference *string `json:"reference"`
}

func (f *cookbookFilter) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, ogmrule.Any()))
}

// TestCookbookValidatePaymentForm verifies the recipe "Validate a payment form".
func TestCookbookValidatePaymentForm(t *testing.T) {
	ctx := context.Background()

	form := cookbookPayment{Reference: "+++090/9337/55493+++"}
	errs, err := validation.Validate(ctx, &form)
	if err != nil || len(errs) != 0 {
		t.Fatalf("valid form: errs = %v, err = %v", errs, err)
	}
	// The rule has passed, so MustParse cannot panic; the typed value is what you store.
	if got := ogm.MustParse(form.Reference).Digits(); got != "090933755493" {
		t.Errorf("Digits = %q", got)
	}

	// Bare digits fail the structured rule, with the custom message and the field's label.
	form = cookbookPayment{Reference: "090933755493"}
	errs, err = validation.Validate(ctx, &form)
	if err != nil {
		t.Fatal(err)
	}
	if got := errs.Messages("reference"); len(got) != 1 || got[0] != "Copy the payment reference exactly as printed on the invoice." {
		t.Errorf("messages = %v", got)
	}

	// Wrong check digits fail every rule.
	form = cookbookPayment{Reference: "+++090/9337/55494+++"}
	errs, _ = validation.Validate(ctx, &form)
	if len(errs.Messages("reference")) != 1 {
		t.Errorf("wrong check digits: messages = %v", errs.Messages("reference"))
	}

	// An empty field fails Required.
	form = cookbookPayment{}
	errs, _ = validation.Validate(ctx, &form)
	if len(errs.Messages("reference")) == 0 {
		t.Error("an empty field must fail rule.Required")
	}
}

// TestCookbookOptionalAndDefaultMessages verifies the optional field and the default messages.
func TestCookbookOptionalAndDefaultMessages(t *testing.T) {
	ctx := context.Background()

	// A nil pointer is skipped: the rule is not implicit.
	errs, err := validation.Validate(ctx, &cookbookFilter{})
	if err != nil || len(errs) != 0 {
		t.Errorf("nil field: errs = %v, err = %v", errs, err)
	}

	// A reference in any of the four forms passes the Any rule.
	for _, input := range []string{"+++090/9337/55493+++", "***090/9337/55493***", "090/9337/55493", "090933755493"} {
		in := input
		errs, err := validation.Validate(ctx, &cookbookFilter{Reference: &in})
		if err != nil || len(errs) != 0 {
			t.Errorf("Any(%q): errs = %v, err = %v", input, errs, err)
		}
	}

	bad := "090933755494"
	errs, _ = validation.Validate(ctx, &cookbookFilter{Reference: &bad})
	want := "The reference field must be a valid structured payment reference (OGM)."
	if got := errs.Messages("reference"); len(got) != 1 || got[0] != want {
		t.Errorf("messages = %v", got)
	}

	digits := cookbookPaymentDigits{Reference: "+++090/9337/55493+++"}
	errs, _ = validation.Validate(ctx, &digits)
	want = "The reference field must be a 12-digit structured payment reference."
	if got := errs.Messages("reference"); len(got) != 1 || got[0] != want {
		t.Errorf("Digits messages = %v", got)
	}
}

type cookbookPaymentDigits struct {
	Reference string `json:"reference"`
}

func (f *cookbookPaymentDigits) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, ogmrule.Digits()))
}
