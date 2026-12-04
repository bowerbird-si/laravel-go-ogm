# Migrating from PHP

This page lists each `ruudvdd/ogm` call and its Go equivalent, for code moving from PHP to Go.

```php
$generator = new \Ruudvdd\OGM\Generator();
$validator = new \Ruudvdd\OGM\Validator();
```

| PHP | Go |
| --- | --- |
| `$generator->generate()` | `ogm.Generate().Digits()` |
| `$generator->generate(true)` | `ogm.Generate().String()` |
| `$generator->generate(false, 1234)` | `ogm.GenerateWithPrefix("1234")` |
| `$generator->generate(true, '0012')` | `ogm.GenerateWithPrefix("0012")`, then `.String()` |
| `$generator->generate(false, '1234567890')` | `ogm.GenerateWithPrefix("1234567890")`, the same as `ogm.FromBase("1234567890")` |
| `TooMuchDigits` | `ogm.ErrPrefixTooLong` |
| `InvalidArgumentException` | A prefix with a non-digit gives `ogm.ErrInvalidPrefix`; another type does not compile |
| `$validator->isValid('+++090/9337/55493+++')` | `ogm.ValidStructured("+++090/9337/55493+++")` |
| `$validator->digitsAreValid('090933755493')` | `ogm.ValidDigits("090933755493")` |
| none | `ogm.Parse` and `ogm.Valid` accept all four forms |

## What changes

- `isValid` also accepts `***XXX/XXXX/XXXXX***` in Go, as the PHP README says it should.
- A trailing newline fails in Go. PHP's regular expression accepts one.
- `digitsAreValid` requires 12 ASCII digits in Go. PHP casts the text to an integer, so `abcdefghij97`
  passes there.
- A prefix may only hold ASCII digits in Go. PHP turns a prefix such as `123456789x` into a string that
  is not a reference.
- `bin/ogm` has no counterpart. Call the package from your own command.

The shared test cases and PHP's answers are in [`testdata/conformance`](../testdata/conformance).
