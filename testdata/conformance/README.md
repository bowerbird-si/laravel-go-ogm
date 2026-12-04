# Conformance fixtures

This folder holds the PHP parity oracle for `laravel-rust-ogm` (and follower ports such as
`laravel-go-ogm`), pinned to `ruudvdd/ogm@0.2.0`.

## Layout

- `php/`: Composer project pinning `ruudvdd/ogm` and `generate.php` runner.
- `cases/`: Input cases grouped by behaviour (`validate.json`, `generate.json`).
- `fixtures/`: Generated PHP outputs with provenance headers. Never edit by hand.

## Fixture count rule

`[fixtures] count` in `parity.toml` is the total number of entries across all `cases` arrays in
`conformance/fixtures/*.json` (`33` in `validate.json` + `22` in `generate.json` = `55`).

## Regenerating

```sh
scripts/kit parity regenerate
scripts/kit parity check
```
