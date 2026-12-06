# Cookbook

Tested Go recipes for invoice references, bank statement matching, Laravel for Go form validation and storing references as JSON or SQL values.

Runnable versions of these recipes are compiled and checked in `cookbook_test.go` and `ogmrule/cookbook_test.go`.

## Build the reference for an invoice

An OGM is a 10-digit base plus two check digits. Zero-pad your invoice number to 10 digits and call `ogm.FromBase`, which adds the check digits and uses no randomness, so the same invoice always gets the same reference:

```go
invoiceNumber := 2026001234
ref, err := ogm.FromBase(fmt.Sprintf("%010d", invoiceNumber))
if err != nil {
	log.Fatal(err)
}

fmt.Println(ref.String()) // +++202/6001/23464+++  print this on the invoice
fmt.Println(ref.Digits()) // 202600123464          store this
fmt.Println(ref.Base())   // 2026001234
```

`FromBase` returns `ogm.ErrSyntax` unless the base is exactly 10 ASCII digits. `Asterisks()` and `Slashed()` give the other two printed forms. Keep invoice numbers as integers or strings formatted with `%010d`, never as floats, so leading zeros survive.

## Allocate a random reference with a prefix

`ogm.GenerateWithPrefix` keeps your prefix and fills the rest of the base from `crypto/rand`. A 10-digit prefix leaves nothing random and gives the same reference as `FromBase`. A shorter prefix does not guarantee a unique reference, so store references under a unique index and generate again when an insert conflicts:

```go
func allocate(prefix string, taken func(ogm.OGM) bool) (ogm.OGM, error) {
	for range 5 {
		ref, err := ogm.GenerateWithPrefix(prefix)
		if err != nil {
			return ogm.OGM{}, err
		}
		if !taken(ref) {
			return ref, nil
		}
	}
	return ogm.OGM{}, errors.New("no free reference after 5 attempts")
}

ref, err := allocate("2026", func(r ogm.OGM) bool { return alreadyStored(r.Digits()) })
// ref starts with 2026: +++202/6xxx/xxxxx+++

_, err = ogm.GenerateWithPrefix("20x6")        // errors.Is(err, ogm.ErrInvalidPrefix)
_, err = ogm.GenerateWithPrefix("12345678901") // errors.Is(err, ogm.ErrPrefixTooLong)
```

The digit check comes first, so an 11-byte prefix with a letter in it is `ErrInvalidPrefix`. After a six-digit prefix only 10,000 references remain, so a long prefix needs a retry limit like the one above.

## Match references on a bank statement

Statement lines carry references in different shapes. `ogm.Parse` reads all four common forms, trims outer whitespace, and returns a single sentinel error telling you why a line failed:

```go
func classify(line string) string {
	ref, err := ogm.Parse(line)
	switch {
	case errors.Is(err, ogm.ErrChecksum):
		return "typo: check digits do not match"
	case errors.Is(err, ogm.ErrSyntax):
		return "not an OGM"
	case err != nil:
		return "rejected"
	default:
		return "match " + ref.Digits()
	}
}

classify("+++090/9337/55493+++") // match 090933755493
classify(" 090933755493\n")      // match 090933755493
classify("+++090/9337/55494+++") // typo: check digits do not match
classify("+++090/9337/55493***") // not an OGM
```

`ogm.OGM` is comparable, so it works as a map key whatever form the reference was read from (the zero value `ogm.OGM{}` represents an absent reference, checked with `IsZero()`):

```go
open := map[ogm.OGM]string{ogm.MustParse("+++090/9337/55493+++"): "invoice 1"}
fmt.Println(open[ogm.MustParse("090933755493")]) // invoice 1
```

## Validate a payment form in Laravel for Go

Bind the reference as a `string` and add `rule.Required` and `ogmrule.Structured()`, which accepts only `+++…+++` and `***…***`. `Message` replaces the default message, and `:attribute` expands to the field's label:

```go
type PaymentForm struct {
	Reference string `json:"reference"`
}

func (f *PaymentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reference, rule.Required,
			ogmrule.Structured().Message("Copy the :attribute exactly as printed on the invoice.")).
			Label("payment reference"),
	)
}

errs, err := validation.Validate(ctx, &PaymentForm{Reference: "090933755493"})
fmt.Println(errs.Messages("reference")[0])
// Copy the payment reference exactly as printed on the invoice.
```

After validation passes, `ogm.MustParse(form.Reference)` cannot panic and gives the typed value for storage. For an optional field bind a `*string` and leave out `rule.Required`: a nil field is skipped. See [Validation in Laravel for Go](validation.md) for the field types a rule accepts.

## Store as text, send as JSON

`ogm.OGM` implements the text and SQL interfaces. JSON carries the `+++090/9337/55493+++` form and reads any form back; a database column holds the 12 digits, which fit a `CHAR(12)`, and the zero value is `NULL`:

```go
type Invoice struct {
	Reference ogm.OGM `json:"reference"`
}

data, _ := json.Marshal(Invoice{Reference: ogm.MustParse("090933755493")})
fmt.Println(string(data)) // {"reference":"+++090/9337/55493+++"}

var back Invoice
err := json.Unmarshal([]byte(`{"reference":"090/9337/55493"}`), &back)
// back.Reference.Digits() == "090933755493"

err = json.Unmarshal([]byte(`{"reference":"090933755494"}`), &back)
// errors.Is(err, ogm.ErrChecksum); back keeps its old value

value, _ := back.Reference.Value() // "090933755493"
var row ogm.OGM
err = row.Scan("090933755493") // also []byte and nil (NULL)
```

A failed `UnmarshalText` or `Scan` leaves the value as it was. Empty JSON text gives the zero value, but `Scan("")` is an error. In a URL query or a form body send `Digits()`, or percent-encode each `+` as `%2B`, because a bare `+` is read as a space.

See [Troubleshooting](troubleshooting.md) for every sentinel error and the check digit rules.
