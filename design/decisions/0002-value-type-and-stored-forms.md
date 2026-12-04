# 2. One value type, four spellings, two stored forms

Date: 2026-12-04

## Context

PHP passes references around as strings and offers two validators and a generator. Go needs a value
that cannot hold an invalid reference, and has to choose what the text and SQL interfaces write:

- `String` for people and templates;
- `MarshalText` for JSON, form data and query strings;
- `driver.Valuer` for the database.

The Rust port of the same package is written at the same time, and both should serialize alike.

## Decision

- `OGM` holds 12 validated ASCII digits in an unexported array. The zero value means "no reference".
- `String` and `MarshalText` write `+++XXX/XXXX/XXXXX+++`, the form on invoices, as the Rust port's
  `Display` and Serde do. `UnmarshalText` reads any form `Parse` reads, and an empty text gives the
  zero value.
- `driver.Valuer` writes the 12 digits, which fit a `CHAR(12)` column and a SEPA reference. The zero
  value is `NULL`. `Scan` reads any form and rejects an empty string, so an empty column is never
  turned into `NULL` by a read and a write.
- Error values are four sentinels (`ErrSyntax`, `ErrChecksum`, `ErrInvalidPrefix`,
  `ErrPrefixTooLong`) and never contain the input: a reference names an invoice.
- Random digits come from `crypto/rand`: a reference that can be predicted lets someone guess
  another customer's next one.

## Consequences

- The two ports emit the same JSON for the same reference.
- A `+` in a URL query or an `application/x-www-form-urlencoded` body must be sent as `%2B`. The
  docs say so; `Digits()` is the alternative.
- Changing any stored form is a breaking change.
