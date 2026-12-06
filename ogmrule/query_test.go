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

// outerTypedFilterResponse binds a filter nested under "filter", with a typed
// reference.
func outerTypedFilterResponse(r *web.Request) *web.Response {
	form := outerTypedFilter{}
	if err := r.QueryInto(&form); err != nil {
		return web.Fail(err)
	}
	reference := "<zero>"
	if !form.Filter.Reference.IsZero() {
		reference = form.Filter.Reference.Digits()
	}
	return web.Text(fmt.Sprintf("%s %d | %d", reference, form.Filter.Page, form.Page))
}

// outerStringFilterResponse binds a filter nested under "filter", with a
// reference that holds text.
func outerStringFilterResponse(r *web.Request) *web.Response {
	form := outerStringFilter{}
	if err := r.QueryInto(&form); err != nil {
		return web.Fail(err)
	}
	reference := "<nil>"
	if form.Filter.Reference != nil {
		reference = *form.Filter.Reference
	}
	return web.Text(fmt.Sprintf("%s %d | %d", reference, form.Filter.Page, form.Page))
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

// requiredTypedFilter is typedFilter with a required parameter.
type requiredTypedFilter struct {
	Reference ogm.OGM `json:"reference"`
	Page      int     `json:"page"`
}

func (f *requiredTypedFilter) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reference, ogmrule.Any()),
		rule.Field(&f.Page, rule.Required),
	)
}

// outerFilter nests a filter under the key "filter".
type outerTypedFilter struct {
	Filter typedFilter `json:"filter"`
	Page   int         `json:"page"`
}

type outerStringFilter struct {
	Filter stringFilter `json:"filter"`
	Page   int          `json:"page"`
}

// presentFilters start at a Sometimes field that says Present.
type presentTypedFilter struct {
	Reference validation.Sometimes[ogm.OGM] `json:"reference"`
	Page      int                           `json:"page"`
}

type presentStringFilter struct {
	Reference validation.Sometimes[string] `json:"reference"`
	Page      int                          `json:"page"`
}

func (f *presentTypedFilter) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, ogmrule.Any()))
}

func (f *presentStringFilter) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, ogmrule.Any()))
}

func presentTypedFilterResponse(r *web.Request) *web.Response {
	form := presentTypedFilter{
		Reference: validation.Sometimes[ogm.OGM]{Present: true, Value: ogm.MustParse("090933755493")},
		Page:      1,
	}
	if err := r.QueryInto(&form); err != nil {
		return web.Fail(err)
	}
	return web.Text(fmt.Sprintf("present=%v %s %d", form.Reference.Present, form.Reference.Value.Digits(), form.Page))
}

func presentStringFilterResponse(r *web.Request) *web.Response {
	form := presentStringFilter{
		Reference: validation.Sometimes[string]{Present: true, Value: "not-a-reference"},
		Page:      1,
	}
	if err := r.QueryInto(&form); err != nil {
		return web.Fail(err)
	}
	return web.Text(fmt.Sprintf("present=%v %q %d", form.Reference.Present, form.Reference.Value, form.Page))
}

// TestQueryIntoWithARequiredParameter: the 200 of TestQueryInto is what
// happens to that filter, not a promise. Laravel cannot drop a parameter that
// is required, so the request fails with Any's message instead.
func TestQueryIntoWithARequiredParameter(t *testing.T) {
	client := newTestApp(t)
	for _, query := range []string{"?page=2", "?reference=090/9337/55493&page=4"} {
		res := client.Get("/api/required-typed-filter" + query)
		if res.Status != 400 || !strings.Contains(res.Body, anyMessage) {
			t.Errorf("typed filter with a required page, query %q: got %d %q, want 400 with Any's message", query, res.Status, res.Body)
		}
	}
}

// TestQueryIntoInANestedStruct: Laravel drops a failing top-level key. When
// the failing field is inside a nested struct, the whole struct's parameters
// go with it, and the other top-level parameters stay.
func TestQueryIntoInANestedStruct(t *testing.T) {
	client := newTestApp(t)

	// A typed reference: the struct's valid page is lost with it.
	res := client.Get("/api/nested-typed-filter?filter[reference]=090/9337/55493&filter[page]=3&page=7")
	if res.Status != 200 || res.Body != "<zero> 0 | 7" {
		t.Errorf("nested typed filter: got %d %q, want 200 %q", res.Status, res.Body, "<zero> 0 | 7")
	}

	// A reference that holds text: a rejected reference still drops the
	// struct's other parameters.
	for query, want := range map[string]string{
		"?filter[reference]=not-a-reference&filter[page]=3&page=7": "<nil> 0 | 7",
		"?filter[reference]=090/9337/55493&filter[page]=3&page=7":  "090/9337/55493 3 | 7",
	} {
		if res := client.Get("/api/nested-string-filter" + query); res.Status != 200 || res.Body != want {
			t.Errorf("nested string filter, query %q: got %d %q, want 200 %q", query, res.Status, res.Body, want)
		}
	}
}

// TestQueryIntoWithAPresentSometimes: a Sometimes field that starts at
// Present: true is checked like a submitted value. Only one that starts
// without Present skips every rule.
func TestQueryIntoWithAPresentSometimes(t *testing.T) {
	client := newTestApp(t)
	for _, query := range []string{"", "?page=2"} {
		res := client.Get("/api/present-string-filter" + query)
		if res.Status != 400 || !strings.Contains(res.Body, anyMessage) {
			t.Errorf("a present default that is not a reference, query %q: got %d %q, want 400 with Any's message", query, res.Status, res.Body)
		}
	}
	for _, tc := range []struct{ query, want string }{
		{"", "present=true 090933755493 1"},
		// The rule runs on the present typed default, fails it, and Laravel
		// drops the page.
		{"?page=2", "present=true 090933755493 1"},
	} {
		if res := client.Get("/api/present-typed-filter" + tc.query); res.Status != 200 || res.Body != tc.want {
			t.Errorf("a present typed default, query %q: got %d %q, want 200 %q", tc.query, res.Status, res.Body, tc.want)
		}
	}
}
