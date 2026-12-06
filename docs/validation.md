# Validation in Laravel for Go

The `ogmrule` package checks a submitted structured payment reference with a Laravel for Go validation
rule.

```go
import (
	"github.com/bowerbird-si/laravel-go-ogm/ogmrule"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type PaymentForm struct {
	Reference string `json:"reference"`
}

func (f *PaymentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reference, rule.Required, ogmrule.Structured()),
	)
}
```

Validate the request in a handler as usual:

```go
route.Post("/payments", func(r *web.Request) *web.Response {
	form, err := r.Validate[PaymentForm]()
	if err != nil {
		return web.Fail(err)
	}
	return web.Text(ogm.MustParse(form.Reference).Digits())
})
```

The rule has passed when `Validate` returns, so `MustParse` cannot panic here. A JSON client that
sends the digits without the structured form, `"090933755493"`, gets a 422. Its JSON has the message
and, under `errors`, each field's messages (the order of the two keys is not fixed):

```json
{"message":"The reference field must be a structured payment reference like +++123/4567/89002+++.","errors":{"reference":["The reference field must be a structured payment reference like +++123/4567/89002+++."]}}
```

`ExampleRoute` in `ogmrule/example_test.go` sends both requests and runs in the package's tests.

The rules need `go.laravel.com` v0.2.0. The `ogm` package itself does not import the framework.

## The three rules

| Rule | Accepts | Default message |
| --- | --- | --- |
| `ogmrule.Any()` | Every form `ogm.Parse` reads: `+++XXX/XXXX/XXXXX+++`, `***XXX/XXXX/XXXXX***`, `XXX/XXXX/XXXXX` or 12 digits, with outer whitespace | The :attribute field must be a valid structured payment reference (OGM). |
| `ogmrule.Structured()` | `+++XXX/XXXX/XXXXX+++` or `***XXX/XXXX/XXXXX***`, exactly, like `ogm.ParseStructured` | The :attribute field must be a structured payment reference like +++123/4567/89002+++. |
| `ogmrule.Digits()` | Exactly 12 ASCII digits, like `ogm.ParseDigits` | The :attribute field must be a 12-digit structured payment reference. |

Each constructor returns an `ogmrule.Rule`, which implements `validation.Rule`. The zero `ogmrule.Rule`
behaves like `Any`. Every rule also checks the check digits.

Laravel's `TrimStrings` middleware trims the outer whitespace of a submitted string before the rules
run. Through a request, `Digits` also accepts `" 090933755493 "` and `Structured` accepts a trailing
newline. When you validate a struct in code with `validation.Validate`, nothing is trimmed first, and
only `Any` accepts outer whitespace.

A browser escapes the plus signs of a form field. A client that sends them raw leaves the slashes
form, because an unescaped `+` in form data is read as a space: `Any` then accepts the field and the
two strict rules reject it. Send `Digits()` when you build form data by hand.

## Messages

`Message` replaces a rule's message. `:attribute` still expands to the field's name, or its label when it has one:

```go
rule.Field(&f.Reference, ogmrule.Any().Message("Enter a valid :attribute.")).Label("payment reference")
// Enter a valid payment reference.
```

The framework's `rule.Message` works too, and takes precedence over `Message`:

```go
rule.Field(&f.Reference, rule.Message(ogmrule.Any(), "Check the :attribute."))
```

## Optional fields

Like most of the framework's own rules, an `ogmrule.Rule` is not implicit: it skips a field that is
missing, null or bound blank. Add `rule.Required` when the field must be sent. In a request body
(JSON or form data), an omitted `validation.Sometimes` field skips every rule, `rule.Required`
included. For an optional field, bind a `*string` or a `validation.Sometimes[string]`:

```go
type InvoiceFilter struct {
	Reference *string `json:"reference"`
}

func (f *InvoiceFilter) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, ogmrule.Any()))
}
```

A filter bound with `QueryInto` is different in two ways:

- The rule checks a default that is not blank, when validation falls back to it: a `*string` that
  starts at a reference passes `Any`; one that starts at other text gives a 400.
- When a submitted value fails, Laravel drops that query parameter and validates again with the
  default. The other top-level parameters stay: with `?reference=not-a-reference&page=3`, `Reference`
  is `nil` and `Page` is 3. A field inside a nested struct is different: when it fails, Laravel drops
  the whole struct's parameters, so `?filter[reference]=not-a-reference&filter[page]=3&page=7` gives
  no reference, `Filter.Page` 0 and `Page` 7.

An omitted `validation.Sometimes` field skips every rule there too, as long as it starts without
`Present`: one that starts at `Present: true` is checked like a submitted value.

## Field types

Bind the field as a `string`, a `*string`, a `validation.Sometimes[string]` or a named string type without
`UnmarshalText`.

Send the reference as a JSON string. A JSON number is not a string: `123456789002` sent as a number
fails in the binder, before any rule runs, with "The reference field must be a string." A number with a
leading zero, such as `090933755493`, is not valid JSON, and the request gets a 400.

The binder gives the digits of a JSON number, as text, to any type on the generic `UnmarshalText`
path. (It reads `time.Time` and dates itself.) So a rule cannot tell what the request sent for a field
typed `ogm.OGM` or for a named string type with its own `UnmarshalText`: every rule fails both when it
runs. A `json.Number` field is filled from a string only, so a number fails in the binder first, with
"The reference field must be a string."; the rules fail the field too.

- In a form, bind the reference as a `string`. After validation, `ogm.Parse` turns it into an `ogm.OGM`.
- These rules are not implicit: Laravel skips them for a value that binds as blank. A type whose
  `UnmarshalText` reads a number into empty text leaves its bound text empty, so `ogm.Parse` rejects
  that text, and `rule.Required` rejects the field. What such a type keeps is its own affair: don't use
  a type with `UnmarshalText` for a reference in a form.
- A rule judges the value it is given, not where that value came from. `Any` accepts a typed field
  only when the request carries no input at all. So don't use a field typed `ogm.OGM` in a filter
  bound with `QueryInto`: as soon as the query has a parameter, `Any` fails the typed default, and
  the request either loses data or fails. With `Reference` typed `ogm.OGM`, `Page` starting at 1 and
  `Any` on the reference, `?reference=090/9337/55493&page=4` gives a 200 with the default reference
  and page 1: Laravel dropped every parameter. Give `Page` `rule.Required`, and `?page=2` gives a
  400 with `Any`'s message, because a required parameter cannot be dropped. Bind the reference as a
  `*string`. An omitted `validation.Sometimes[ogm.OGM]` field that starts without `Present` skips
  every rule, so the other parameters stay; a submitted reference is then rejected, and the default
  stays. `Structured` and `Digits` reject a typed field whenever the rule runs.
- Without a request, `validation.Validate` on a struct you filled in yourself: `Any` accepts a typed
  field that holds a reference. `rule.Required` alone passes a zero `ogm.OGM`
  ([laravel/go-framework#461](https://github.com/laravel/go-framework/issues/461)). `Any` rejects it.
