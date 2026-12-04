# 1. Be stricter than PHP where PHP is wrong

Date: 2026-12-04

## Context

`ruudvdd/ogm` 0.2.0 has four places where it does not do what its README and tests say, found by
running the package while porting it:

- `Validator::isValid` rejects `***XXX/XXXX/XXXXX***`. It counts the `+++` it replaces and requires
  exactly two, so a reference between asterisks has none and fails. The README lists that form.
- `Validator::isValid` accepts one trailing newline, because its regular expression ends in `$`,
  which PCRE matches before a final newline.
- `Validator::digitsAreValid` casts the text to `int`, so `abcdefghij97`, `00000000011x`,
  `0x1234567997` and `         1 1` pass.
- `Generator::generate` checks only the length of the prefix, then does arithmetic on it, so
  `123456789x` gives `123456789x39` and `-5` gives `-533713205-96`.

A port promises PHP's behaviour, and each difference has to be a reviewed decision.

## Decision

Go does what the PHP package means to do:

- `ParseStructured` accepts `+++XXX/XXXX/XXXXX+++` and `***XXX/XXXX/XXXXX***`, and nothing else.
- `ParseDigits` requires exactly 12 ASCII digits.
- `GenerateWithPrefix` requires a prefix of ASCII digits and returns `ErrInvalidPrefix` for any
  other byte. It checks that before the length, as PHP checks the type before the length, so an
  11-character prefix with a non-digit is `ErrInvalidPrefix`, not `ErrPrefixTooLong`.
- The PHP results are kept as fixtures, and `conformance_test.go` checks each one: Go's answer, and
  that PHP's answer is still the other one.

## Consequences

- Five rows of `parity.toml` are `diverged`, and the README lists each one.
- A reference that PHP accepts and Go rejects was never a reference. Code that relied on it needs
  the digits, not the junk.
- If a later PHP release fixes these, the test that records a divergence fails, and the row goes
  back to `covered` in a breaking release.
