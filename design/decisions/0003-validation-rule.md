# 3. One validation rule with three modes, and what it does with a typed field

Date: 2026-12-04, revised 2026-12-05 after the release audit

## Context

Laravel for Go's `validation.Rule` receives the bound Go value of a field, not the text the request
carried. For a field typed `ogm.OGM`, the binder has already run `UnmarshalText`, which reads all four
forms. Two things follow, checked against `go.laravel.com` v0.2.0:

- a rule cannot tell which form was submitted, so it cannot enforce `Structured` or `Digits` on a
  typed field;
- the binder passes the text of a JSON number to `UnmarshalText`, so `{"ref": 123456789002}` binds to
  a valid reference.

A rule could look the submitted value up in `field.Input()`, but `field.Path` joins the keys with
dots, and a key may contain a dot. The first version did that, and the release audit showed both
mistakes: with a map key `invoice.2026`, a JSON number passed into a typed field, and an unrelated
input key `item.reference` holding a number made a valid string field fail. There is no public way to
find the exact submitted value of a field.

When a struct is validated without a request, the framework maps a zero `time.Time` and `date.Date`
to "empty", but not the zero value of another type, so `rule.Required` passes a zero `ogm.OGM`.

PHP's package has no validation rule; this is the Laravel idiom for its two validators.

## Decision

- `ogmrule.Rule` is one comparable type with three constructors: `Any` (what `Parse` reads),
  `Structured` and `Digits`. `Message` replaces the text. The rule is not implicit: a missing or
  blank field is left to `rule.Required`, like the framework's own rules. With `QueryInto`, a
  default that is not blank is checked like a submitted value, when validation falls back to it.
- A string (or a named string type) is checked with the mode's parser, and with nothing else.
  Numbers, booleans, lists and maps fail.
- A field typed `ogm.OGM` that was bound from request input fails every rule. The guard is not a
  check of where one value came from: `Any` accepts a typed value only when the request carries no
  input at all. With `QueryInto` that fails a typed default as soon as the query has one parameter,
  and Laravel then drops every parameter and returns the starting values with a 200, or answers 400
  when a dropped parameter would be required. So the guide says to bind the reference as a string
  in a form and in a filter, or as an omitted `validation.Sometimes[ogm.OGM]` that starts without
  `Present`, which skips every rule. (The fifth release audit found this.)
- Without request input, where the value was set in code, `Any` accepts a typed value that holds a
  reference and rejects the zero value. `Structured` and `Digits` reject a typed value there too.
  "Without request input" is `len(field.Input()) == 0`.
- A named string type without `UnmarshalText` is read as a string. A named string type with
  `UnmarshalText` fails every rule: the binder gives it the digits of a JSON number. A `json.Number`
  field is filled from a string only, so a number fails in the binder first; the rule fails the field
  too. (The second release audit found this hole.)

## Consequences

- A JSON number never becomes a reference through a form field that has one of these rules. These
  rules are not implicit: the framework skips them, as most of its own, for a value that binds as
  blank. A type whose `UnmarshalText` reads a number into empty text leaves its bound text empty, so
  `Parse` rejects it, and `rule.Required` rejects the field. (The third release audit found this
  limit of every non-implicit rule.)
- `ogmrule.Structured()` and `ogmrule.Digits()` on a typed field fail every time the rule runs, and
  so does `Any` for a typed field bound from request input. That is loud on purpose: a rule that
  silently did less than its name says is worse. The guide says to bind the reference as a `string`.
- `rule.Required` alone still passes a zero `ogm.OGM` without a request; `ogmrule.Any()` catches it.
  The gaps are reported to the framework:
  [laravel/go-framework#461](https://github.com/laravel/go-framework/issues/461) and
  [laravel/go-framework#470](https://github.com/laravel/go-framework/issues/470), the missing exact
  lookup of a field's submitted value.
- The three default messages are part of the contract: changing one is a breaking change.
