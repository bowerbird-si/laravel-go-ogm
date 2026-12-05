package ogmrule_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/bowerbird-si/laravel-go-ogm"
	"github.com/bowerbird-si/laravel-go-ogm/ogmrule"
)

// The filters below are bound with QueryInto, whose pre-populated fields are
// the defaults for parameters that are missing, blank or rejected.

// typedFilter has a typed reference the application set beforehand.
type typedFilter struct {
	Reference ogm.OGM `json:"reference"`
	Page      int     `json:"page"`
}

func (f *typedFilter) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, ogmrule.Any()))
}

// stringFilter holds the reference as text.
type stringFilter struct {
	Reference *string `json:"reference"`
	Page      int     `json:"page"`
}

func (f *stringFilter) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, ogmrule.Any()))
}

// sometimesTypedFilter is a typed reference that the query may omit.
type sometimesTypedFilter struct {
	Reference validation.Sometimes[ogm.OGM] `json:"reference"`
	Page      int                           `json:"page"`
}

func (f *sometimesTypedFilter) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, rule.Required, ogmrule.Any()))
}

func typedFilterResponse(r *web.Request) *web.Response {
	form := typedFilter{Reference: ogm.MustParse("090933755493"), Page: 1}
	if err := r.QueryInto(&form); err != nil {
		return web.Fail(err)
	}
	return web.Text(fmt.Sprintf("%s %d", form.Reference.Digits(), form.Page))
}

// stringFilterResponse binds a filter whose reference starts at start, which
// may be nil.
func stringFilterResponse(r *web.Request, start *string) *web.Response {
	form := stringFilter{Reference: start, Page: 1}
	if err := r.QueryInto(&form); err != nil {
		return web.Fail(err)
	}
	reference := "<nil>"
	if form.Reference != nil {
		reference = *form.Reference
	}
	return web.Text(fmt.Sprintf("%s %d", reference, form.Page))
}

func sometimesTypedFilterResponse(r *web.Request) *web.Response {
	form := sometimesTypedFilter{
		Reference: validation.Sometimes[ogm.OGM]{Value: ogm.MustParse("090933755493")},
		Page:      1,
	}
	if err := r.QueryInto(&form); err != nil {
		return web.Fail(err)
	}
	return web.Text(fmt.Sprintf("present=%v %s %d", form.Reference.Present, form.Reference.Value.Digits(), form.Page))
}

// TestQueryInto is from the fifth release audit. QueryInto drops the query
// parameter of a field whose value fails and validates again, so a rejected
// optional value falls back to its default.
//
// Any cannot see which field the request's input belongs to: it accepts a
// typed field only when the request carries no input at all. So with a typed
// field, Any fails the default as soon as the query has one parameter, Laravel
// then drops every parameter, and the handler sees the starting values with a
// 200. A field that holds text, and an omitted Sometimes field, keep the other
// parameters. The rules check a default that is not blank.
func TestQueryInto(t *testing.T) {
	client := newTestApp(t)
	get := func(path, query string) (int, string) {
		t.Helper()
		res := client.Get("/api" + path + query)
		return res.Status, res.Body
	}

	// A typed field: the starting values come back, whatever the query holds.
	// The submitted page and the submitted reference are both lost.
	for _, query := range []string{
		"", "?page=2", "?reference=not-a-reference&page=3", "?reference=090/9337/55493&page=4",
		"?reference=&page=5",
	} {
		if status, body := get("/typed-filter", query); status != 200 || body != "090933755493 1" {
			t.Errorf("typed filter %q: got %d %q, want 200 with the starting values", query, status, body)
		}
	}

	// A field that holds text: a rejected reference falls back to no reference,
	// and the other parameters stay.
	for query, want := range map[string]string{
		"":                                  "<nil> 1",
		"?page=2":                           "<nil> 2",
		"?reference=not-a-reference&page=3": "<nil> 3",
		"?reference=090/9337/55493&page=4":  "090/9337/55493 4",
		"?reference=&page=5":                "<nil> 5",
		"?reference=123456789002":           "123456789002 1",
	} {
		if status, body := get("/string-filter", query); status != 200 || body != want {
			t.Errorf("string filter %q: got %d %q, want 200 %q", query, status, body, want)
		}
	}

	for _, query := range []string{"", "?page=2"} {
		if status, body := get("/default-string-filter", query); status != 400 || !strings.Contains(body, anyMessage) {
			t.Errorf("a default that is not a reference, query %q: got %d %q, want 400 with Any's message", query, status, body)
		}
	}
	if status, body := get("/default-string-filter", "?reference=090/9337/55493&page=4"); status != 200 || body != "090/9337/55493 4" {
		t.Errorf("a submitted reference replaces a bad default: got %d %q, want 200 %q", status, body, "090/9337/55493 4")
	}

	// A Sometimes field the query omits skips every rule, typed or not: the
	// other parameters stay. A submitted typed reference is rejected and falls
	// back to the default.
	for query, want := range map[string]string{
		"":                                 "present=false 090933755493 1",
		"?page=2":                          "present=false 090933755493 2",
		"?reference=090/9337/55493&page=4": "present=false 090933755493 4",
	} {
		if status, body := get("/sometimes-typed-filter", query); status != 200 || body != want {
			t.Errorf("Sometimes filter %q: got %d %q, want 200 %q", query, status, body, want)
		}
	}
}
