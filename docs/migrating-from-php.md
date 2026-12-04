# Migrating from PHP

This page lists each `ruudvdd/ogm` 0.2.0 call with its Go equivalent, and the inputs where Go gives a
different answer.

```php
$generator = new \Ruudvdd\OGM\Generator();
$validator = new \Ruudvdd\OGM\Validator();
```

PHP passes references around as strings. Go has a value type, `ogm.OGM`, that always holds a valid
reference; its methods give the string you need.

## Generating

| PHP | Go |
| --- | --- |
| `$generator->generate()` | `ogm.Generate().Digits()` |
| `$generator->generate(true)` | `ogm.Generate().String()` |
| `$generator->generate(false, '0012')` | `ref, err := ogm.GenerateWithPrefix("0012")`, then `ref.Digits()` |
| `$generator->generate(true, 1234)` | `ref, err := ogm.GenerateWithPrefix("1234")`, then `ref.String()` |
| `$generator->generate(false, '1234567890')` | `ogm.GenerateWithPrefix("1234567890")`, the same as `ogm.FromBase("1234567890")` |
| `TooMuchDigits` (prefix longer than ten) | `ogm.ErrPrefixTooLong` |
| `InvalidArgumentException` (prefix of another type) | Doesn't compile: the prefix is a `string` |
| A prefix with non-digits | `ogm.ErrInvalidPrefix` (PHP returns a value that is not a reference) |

Go reads the random digits from `crypto/rand`. It does not promise that two generated references
differ: keep a unique index on the column that stores them.

## Validating

| PHP | Go |
| --- | --- |
| `$validator->isValid('+++090/9337/55493+++')` | `ogm.ValidStructured("+++090/9337/55493+++")` |
| `$validator->digitsAreValid('090933755493')` | `ogm.ValidDigits("090933755493")` |
| none | `ogm.Valid(s)`: any of the four forms, outer whitespace trimmed |
| none | `ogm.Parse`, `ogm.ParseStructured`, `ogm.ParseDigits`: the value and an error that says why |

PHP has no Laravel validation rule. In Laravel for Go, `ogmrule.Structured()` and `ogmrule.Digits()`
apply the two validators to a form field, and `ogmrule.Any()` accepts every form. See
[Validation in Laravel for Go](validation.md).

## Where Go is stricter

In four places PHP doesn't do what its README and tests describe, and Go does. Each was reported upstream.

| Input | PHP | Go |
| --- | --- | --- |
| `isValid('***090/9337/55493***')` | `false` ([#1](https://github.com/ruudvdd/ogm/issues/1)) | `ValidStructured` is `true` |
| `isValid("+++090/9337/55493+++\n")` | `true` ([#2](https://github.com/ruudvdd/ogm/issues/2)) | `ValidStructured` is `false` |
| `digitsAreValid('abcdefghij97')` | `true` ([#3](https://github.com/ruudvdd/ogm/issues/3)) | `ValidDigits` is `false`: it needs 12 ASCII digits |
| `generate(false, '123456789x')` | `123456789x39` ([#4](https://github.com/ruudvdd/ogm/issues/4)) | `ErrInvalidPrefix` |

The prefix check comes before the length check, so an 11-character prefix with a non-digit gives
`ErrInvalidPrefix`, not `ErrPrefixTooLong`.

An integer prefix in PHP becomes a string in Go. Write it with the leading zeros you mean: `"0012"` and
`"12"` are different prefixes.

## The command line

`bin/ogm generate` and `bin/ogm validate` have no Go counterpart. Call `ogm.Generate`,
`ogm.GenerateWithPrefix` and the `Valid` functions from your own command.

The shared test cases and PHP's answers are in [`testdata/conformance`](../testdata/conformance).
