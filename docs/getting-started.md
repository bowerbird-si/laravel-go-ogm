# Getting started

This page installs the module, then shows how to create, check, format and store a structured payment
reference with the `ogm` package.

```sh
go get github.com/bowerbird-si/laravel-go-ogm@main
```

The module needs Go 1.27 or later. The `ogm` package imports the standard library only and has no
configuration:

```go
import "github.com/bowerbird-si/laravel-go-ogm"
```

## The reference

A reference is 12 ASCII digits. The first ten are the base, chosen by the payee. The last two are the
check digits: the base modulo 97, written `97` when the remainder is 0. The same reference is written in
four ways, and `ogm.OGM` has a method for each:

| Form | Method | Example |
| --- | --- | --- |
| With plus signs | `String` | `+++090/9337/55493+++` |
| With asterisks | `Asterisks` | `***090/9337/55493***` |
| With slashes only | `Slashed` | `090/9337/55493` |
| Digits only | `Digits` | `090933755493` |

`Base` returns the first ten digits, `0909337554` here.

Every `ogm.OGM` other than the zero value holds a valid reference. The zero value `ogm.OGM{}` means "no
reference": `IsZero` reports it, and every method above returns an empty string for it. Values compare
with `==`.

## Generate

`Generate` returns a new reference whose ten base digits come from `crypto/rand`:

```go
ref := ogm.Generate()
fmt.Println(ref) // +++XXX/XXXX/XXXXX+++, different digits each run
```

`GenerateWithPrefix` fixes the first digits, so a reference can start with a customer number or a year,
and fills the rest at random:

```go
ref, err := ogm.GenerateWithPrefix("2026") // +++202/6xxx/xxxxx+++
```

- The prefix must be ASCII digits only, or the error is `ogm.ErrInvalidPrefix`.
- It may be at most ten digits long, or the error is `ogm.ErrPrefixTooLong`. The digit check comes
  first, so `"1234567890x"` gives `ErrInvalidPrefix`.
- An empty prefix is the same as `Generate`.
- A ten-digit prefix leaves nothing to chance: it gives the same reference as `FromBase`.

Neither function promises that two references differ. Store references under a unique index and
generate again when an insert conflicts. A long prefix leaves few possible references: after a six-digit
prefix only four digits are random, which is 10,000 references.

## Build from a base

`FromBase` takes exactly ten ASCII digits and adds the check digits. It is deterministic, so you can
derive the reference from an invoice number you already have:

```go
ref, err := ogm.FromBase("0909337554")
fmt.Println(ref) // +++090/9337/55493+++
```

Anything other than ten ASCII digits is `ogm.ErrSyntax`.

## Parse and check

| Function | Accepts |
| --- | --- |
| `Parse` | Any of the four forms, after trimming outer whitespace |
| `ParseStructured` | `+++XXX/XXXX/XXXXX+++` or `***XXX/XXXX/XXXXX***`: exactly 20 bytes, nothing around it |
| `ParseDigits` | Exactly 12 ASCII digits |

`Parse` trims leading and trailing ASCII space, tab, newline, form feed and carriage return. It does not
trim a vertical tab or Unicode whitespace, and it does not accept whitespace inside the reference or
mixed delimiters such as `+++090/9337/55493***`.

```go
ref, err := ogm.Parse(input)
switch {
case errors.Is(err, ogm.ErrSyntax):
	// Not shaped like a reference: wrong length, separators or characters.
case errors.Is(err, ogm.ErrChecksum):
	// Shaped like a reference, but the check digits don't match the base.
default:
	fmt.Println(ref.Digits())
}
```

A wrong shape is always `ErrSyntax`, even when the check digits are also wrong. Every error comes with
the zero value. Error messages never contain the input, so logging one doesn't log an invoice's
reference.

`Valid`, `ValidStructured` and `ValidDigits` answer the same questions with a `bool`.

`MustParse` calls `Parse` and panics on an error. Use it to initialize a variable with a reference you
know when you write the code, and in tests. Its panic message contains the input, so don't give it text
that comes from a request. It cannot initialize a `const`.

```go
var example = ogm.MustParse("+++090/9337/55493+++")
```

## JSON and text

`ogm.OGM` implements `encoding.TextMarshaler` and `encoding.TextUnmarshaler`, so it works as a JSON field:

```go
type Invoice struct {
	Reference ogm.OGM `json:"reference"`
}
```

```json
{"reference":"+++090/9337/55493+++"}
```

- `MarshalText` writes the `+++090/9337/55493+++` form; the zero value writes an empty string. The Rust
  port of the same package writes the same JSON.
- `UnmarshalText` reads any form `Parse` reads. Empty text gives the zero value.

In a URL query or an `application/x-www-form-urlencoded` body, a `+` must be sent as `%2B`, or the other
side reads it as a space. Browsers encode form fields that way, but a query string you build by hand may
not. Send `Digits()` there instead.

## Databases

`ogm.OGM` implements `driver.Valuer` and `sql.Scanner`:

- It is stored as the 12 digits, which fit a `CHAR(12)` column.
- The zero value is stored as `NULL`, and `NULL` scans back to the zero value.
- `Scan` reads any form `Parse` reads, from a string or bytes. An empty string is an error, so an empty
  column never turns into `NULL` by being read and written back.

## Next

To check references submitted to a Laravel for Go app, see
[Validation in Laravel for Go](validation.md).
