# Getting started

Add the module to a Go 1.27 or later project with `go get`, then create or check a reference with the
`ogm` package.

```sh
go get github.com/bowerbird-si/laravel-go-ogm@main
```

```go
import "github.com/bowerbird-si/laravel-go-ogm"
```

The package has no configuration and no dependencies of its own.

## The reference

A reference is 12 ASCII digits. The first ten are the base, chosen by the payee; the last two are the
check digits: the base modulo 97, written `97` when the remainder is 0. The same reference is written in
four ways:

| Form | Example |
| --- | --- |
| With plus signs (`String`) | `+++090/9337/55493+++` |
| With asterisks (`Asterisks`) | `***090/9337/55493***` |
| With slashes only (`Slashed`) | `090/9337/55493` |
| Digits only (`Digits`) | `090933755493` |

## Generate

`Generate` returns a new reference with ten random digits from `crypto/rand`:

```go
ref := ogm.Generate()
fmt.Println(ref) // +++123/4567/89002+++
```

`GenerateWithPrefix` fixes the first digits, which lets a reference start with an invoice number or a
year:

```go
ref, err := ogm.GenerateWithPrefix("2026")
```

The prefix must be ASCII digits and at most ten long: `ErrInvalidPrefix` otherwise, and `ErrPrefixTooLong`
when it has more than ten digits. An empty prefix is the same as `Generate`, and a ten-digit prefix always
gives the same reference, also available from `FromBase`.

Generation does not promise that two references differ. Store them under a unique index and generate
again on a conflict; a shorter prefix leaves fewer possible references.

## Parse

| Function | Accepts |
| --- | --- |
| `Parse` | Any of the four forms, with ASCII spaces, tabs and newlines around it |
| `ParseStructured` | `+++XXX/XXXX/XXXXX+++` or `***XXX/XXXX/XXXXX***`, exactly |
| `ParseDigits` | 12 digits, exactly |
| `FromBase` | 10 digits, and computes the check digits |

```go
ref, err := ogm.Parse(input)
if errors.Is(err, ogm.ErrSyntax) {
	// Not a reference: wrong length, wrong separators or a non-digit.
}
if errors.Is(err, ogm.ErrChecksum) {
	// Shaped like a reference, but the check digits are wrong.
}
```

A wrong shape is `ErrSyntax`, a wrong check digit is `ErrChecksum`, and the zero value `ogm.OGM{}` is
returned with both. `Valid`, `ValidStructured` and `ValidDigits` answer the same questions with a `bool`.

## Store and send

An `ogm.OGM` value fits a `CHAR(12)` column. `database/sql` stores it as the 12 digits and reads any of
the four forms back; the zero value is `NULL`, and an empty string from the database is an error.

JSON and form data use the `+++090/9337/55493+++` form, and decode any of the four:

```json
{"reference": "+++090/9337/55493+++"}
```

In a URL query or an `application/x-www-form-urlencoded` body the plus signs must be sent as `%2B`; a
plain `+` there is read as a space. Send `Digits()` instead when the other side expects digits.
