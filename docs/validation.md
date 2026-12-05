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
sends `090933755493` gets a 422. Its JSON has the message and, under `errors`, each field's messages
(the order of the two keys is not fixed):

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

Like the framework's own rules, an `ogmrule.Rule` skips a field that is missing, null or blank. Add
`rule.Required` when the field must be sent. For an optional field, bind a `*string` or a
`validation.Sometimes[string]`:

```go
type InvoiceFilter struct {
	Reference *string `json:"reference"`
}

func (f *InvoiceFilter) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reference, ogmrule.Any()))
}
```

## Field types

Bind the field as a `string`, a `*string`, a `validation.Sometimes[string]` or a named string type without
`UnmarshalText`.

Numbers, booleans, lists and maps fail every rule. Send the reference as a JSON string: a reference
that starts with a zero, such as `090933755493`, cannot be written as a JSON number at all, and
`123456789002` sent as a number fails.

The binder gives the digits of a JSON number, as text, to every type that reads itself from text. So a
rule cannot tell what the request sent for a field typed `ogm.OGM`, for a named string type with its
own `UnmarshalText`, or for `json.Number`. Every rule fails the last two when it runs, and fails a
field typed `ogm.OGM` in a request.

Like every Laravel rule, they are skipped for a value that binds as blank. A type whose `UnmarshalText`
turns a number into empty text therefore leaves an empty field, never a reference. Add `rule.Required`
to reject it, as for any other empty field.

- In a form, bind the reference as a `string`. After validation, `ogm.Parse` turns it into an `ogm.OGM`.
- Without a request, `validation.Validate` on a struct you filled in yourself, `Any` accepts a typed
  field that holds a reference. `Structured` and `Digits` reject a typed field there too.
- Without a request, `rule.Required` alone passes a zero `ogm.OGM`
  ([laravel/go-framework#461](https://github.com/laravel/go-framework/issues/461)). `Any` rejects it.
