# 3. One validation rule with three modes, and what it does with a typed field

Date: 2026-12-04

## Context

Laravel for Go's `validation.Rule` receives the bound Go value of a field, not the text the request
carried. For a field typed `ogm.OGM`, the binder has already run `UnmarshalText`, which reads all
four forms. Two things follow, checked against `go.laravel.com` v0.2.0:

- a rule cannot tell which form was submitted, so it cannot enforce `Structured` or `Digits` on a
  typed field;
- the binder passes the text of a JSON number to `UnmarshalText`, so `{"ref": 123456789002}` binds
  to a valid reference. `{"ref": 90933755493}` does not, because a number loses its leading zeros.

When a struct is validated without a request, the framework maps a zero `time.Time` and
`date.Date` to "empty", but not the zero value of another type, so `rule.Required` passes a zero
`ogm.OGM`.

PHP's package has no validation rule; this is the Laravel idiom for its two validators.

## Decision

- `ogmrule.Rule` is one comparable type with three constructors: `Any` (what `Parse` reads),
  `Structured` and `Digits`. `Message` replaces the text. The rule is not implicit: a missing or
  blank field is left to `rule.Required`, like the framework's own rules.
- A string (or a named string type) is checked with the mode's parser.
- A value typed `ogm.OGM` passes `Any` when it is not zero and the request sent text for it. It
  fails `Structured` and `Digits`, whatever it holds. Numbers, booleans, lists and maps fail.
- The package doc and the guide say to bind the field as a string when the form matters.

## Consequences

- A JSON number never becomes a reference through a form, in any mode.
- `ogmrule.Structured()` on a typed field fails every request. That is loud on purpose: a rule that
  silently did less than its name says is worse.
- The check for text looks the submitted value up in `field.Input()`, the only public way to see
  what the request carried.
- `rule.Required` alone still passes a zero `ogm.OGM` without a request; `ogmrule.Any()` catches
  it. The gap is reported to the framework:
  [laravel/go-framework#461](https://github.com/laravel/go-framework/issues/461).
- The three default messages are part of the contract: changing one is a breaking change.
