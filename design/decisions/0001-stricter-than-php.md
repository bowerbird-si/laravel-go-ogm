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
  `0x1234567997` and `         1 1` pass. It also takes a number: `digitsAreValid(123456789002)` is
  `true`.
- `Generator::generate` checks the prefix's length in bytes, then does arithmetic on whatever it
  holds. A prefix of at most 10 bytes with a non-digit gives a string that is not a reference, such as
  `123456789x39` (with a warning) or `-533713205-96` (without one), or a `TypeError` (`x234567890`).
  A prefix longer than 10 bytes throws `TooMuchDigits` first, whatever it holds.

A port promises PHP's behaviour, and each difference has to be a reviewed decision.

## Decision

Go does what the PHP package means to do:

- `ParseStructured` accepts `+++XXX/XXXX/XXXXX+++` and `***XXX/XXXX/XXXXX***`, and nothing else.
- `ParseDigits` takes a string and requires exactly 12 ASCII digits.
- `GenerateWithPrefix` requires a prefix of ASCII digits and returns `ErrInvalidPrefix` for any
  other byte. It checks that before the length: for `1234567890x`, PHP throws `TooMuchDigits` and
  Go returns `ErrInvalidPrefix`.
- The PHP results are kept as fixtures. `conformance_test.go` runs every case: it checks Go's
  answer against the recorded one, and that PHP's answer is still the other one, for the validators
  and for a prefix with a non-digit.

## Consequences

- Five rows of `parity.toml` are `diverged`, and the README lists each one.
- A reference that PHP accepts and Go rejects was never a reference. Code that relied on it needs
  the digits, not the junk.
- If a later PHP release fixes these, the test that records a divergence fails, and the row goes
  back to `covered` in a breaking release.
