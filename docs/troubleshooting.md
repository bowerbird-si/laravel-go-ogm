# Troubleshooting

Look up every sentinel error, the mod-97 check digit rules, how whitespace and delimiters are handled, and fixes for common validation problems.

## Error reference

Check errors with `errors.Is`. None of the messages contains the input.

| Error | Message | Returned by | Fix |
| --- | --- | --- | --- |
| `ogm.ErrSyntax` | `ogm: invalid syntax` | `Parse`, `ParseStructured`, `ParseDigits`, `FromBase`, `UnmarshalText` and `Scan` when the input has the wrong length, separators or characters | Use one of the four shapes below, with ASCII digits |
| `ogm.ErrChecksum` | `ogm: check digits do not match` | `Parse`, `ParseStructured`, `ParseDigits`, `UnmarshalText` and `Scan` when the shape is right but the last two digits are not the base modulo 97 | Re-check the reference for a typo |
| `ogm.ErrInvalidPrefix` | `ogm: prefix contains a non-digit` | `GenerateWithPrefix` when any byte is not an ASCII digit | Pass digits only |
| `ogm.ErrPrefixTooLong` | `ogm: prefix longer than 10 digits` | `GenerateWithPrefix` with more than 10 bytes | Use a prefix of 10 digits or fewer |

A wrong shape is always `ErrSyntax`, even when the check digits are also wrong. `ErrInvalidPrefix` is checked before `ErrPrefixTooLong`. Scanning a value of an unsupported Go type returns a separate error naming the type, such as `ogm: cannot scan int into OGM`. Every parse error comes with the zero value.

## The four accepted shapes

| Shape | Length in bytes | Accepted by |
| --- | --- | --- |
| `+++XXX/XXXX/XXXXX+++` | 20 | `Parse`, `ParseStructured`, `ogmrule.Any()`, `ogmrule.Structured()` |
| `***XXX/XXXX/XXXXX***` | 20 | `Parse`, `ParseStructured`, `ogmrule.Any()`, `ogmrule.Structured()` |
| `XXX/XXXX/XXXXX` | 14 | `Parse`, `ogmrule.Any()` |
| `XXXXXXXXXXXX` | 12 | `Parse`, `ParseDigits`, `ogmrule.Any()`, `ogmrule.Digits()` |

`Parse` reads the length after trimming outer whitespace, and any other length is `ErrSyntax`.

## Check digits: remainder 0 is `97`, never `00`

The last two digits are the first ten digits modulo 97. When the remainder is 0 the check is written `97`, so `00` is never a valid check:

```go
ref, _ := ogm.FromBase("0000000097") // 97 is a multiple of 97
fmt.Println(ref.Digits())            // 000000009797

_, err := ogm.ParseDigits("000000000000")
fmt.Println(errors.Is(err, ogm.ErrChecksum)) // true: the check must be 97
```

If another system computes the check digits, make sure it also uses 97 for a zero remainder. There is no accessor for the check digits: `Digits()[10:]` returns them as text and `Base()` returns the first ten digits.

## Whitespace and delimiters

- `Parse`, `Valid`, `ogmrule.Any()`, `UnmarshalText` and `Scan` trim leading and trailing ASCII space, tab, newline, form feed and carriage return.
- A vertical tab and Unicode whitespace such as a non-breaking space are not trimmed, and the input fails with `ErrSyntax`.
- `ParseStructured`, `ParseDigits`, `ValidStructured` and `ValidDigits` trim nothing, so `"+++090/9337/55493+++\n"` fails them. Trim first, or use `Parse`.
- Both delimiters must match: `+++090/9337/55493***` is `ErrSyntax`.
- Spaces, dots or hyphens inside the reference (`090 9337 55493`, `090-9337-55493`) are rejected. Normalize them before you call `Parse`.
- Digits must be ASCII.

## Common problems

### `MustParse` panics in a handler

`MustParse` panics on an invalid reference, and the panic message contains the input. Use it for references known when you write the code, in tests, and after a rule has already passed. Use `Parse` for anything that comes from a request.

### A valid reference is rejected after a round trip through a number

An OGM can start with zeros. Reading `090933755493` as an integer or float drops the leading zero and the 12 digits become 11. Keep references as strings or `ogm.OGM` values and format invoice numbers with `%010d` before `FromBase`.

### The rule rejects a reference with `+` signs sent in a form

An unescaped `+` in a query string or form body is read as a space. `ogmrule.Any()` then accepts the slashes-only form, and `Structured()` and `Digits()` reject it. Percent-encode each `+` as `%2B` or send `Digits()`.

### A JSON number is rejected

Send the reference as a JSON string. A JSON number fails in the binder with "The reference field must be a string.", and a number with a leading zero is not valid JSON.

### A field typed `ogm.OGM` fails validation

Rules judge the value they are given. Bind the form field as a `string`, a `*string` or a `validation.Sometimes[string]`, validate it, and convert it with `ogm.Parse` afterwards. A typed `ogm.OGM` field passes `ogmrule.Any()` only when the request carries no input at all. The cases are in [Validation in Laravel for Go](validation.md#field-types).

### The rule lets a blank field through

Like most of the framework's rules, an `ogmrule.Rule` skips a field that is missing, null or blank. Add `rule.Required` when the field must be sent.

### `Scan` returns an error for an empty column

`Scan("")` returns `ErrSyntax` so that an empty column is never turned into `NULL` by a read and a write. Store the zero value as `NULL`, not as an empty string. Empty JSON text, unlike `Scan`, gives the zero value.

### Two generated references collide

`Generate` and `GenerateWithPrefix` draw the digits after the prefix at random, so a prefix shorter than 10 digits does not guarantee uniqueness, and a long prefix leaves few possible references. Keep a unique index on the stored digits and generate again on a conflict, or build references from invoice numbers with `FromBase`.

### The result differs from PHP for a short prefix

The random digits come from `crypto/rand`; PHP's seeded `mt_rand` sequence is not reproduced. With a 10-digit prefix the reference matches PHP exactly. See [Migrating from PHP](migrating-from-php.md).
