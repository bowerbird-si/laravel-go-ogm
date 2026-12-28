# laravel-go-ogm

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-ogm/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-ogm/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-ogm) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-ogm/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%2055%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`ruudvdd/ogm`](https://github.com/ruudvdd/ogm): generate, validate and format Belgian structured payment references (OGM/VCS) for Go and Laravel for Go. Community package, not affiliated with Laravel. A reference such as `+++090/9337/55493+++` has 12 digits: a base of ten and two check digits, the base modulo 97, written `97` when the remainder is 0. Belgian banks use it to match a transfer to an invoice. The `ogm` package parses, generates and formats references with the standard library only; `ogmrule` adds validation rules for Laravel for Go. The tests compare the output with fixtures that the PHP package generates.

**Status:** alpha. The API may still change before 1.0.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-ogm
```

```go
package ogm_test

import (
	"fmt"
	"log"

	"github.com/bowerbird-si/laravel-go-ogm"
)

// The quick start: the README shows this example, and CI runs it.
func Example() {
	ref, err := ogm.FromBase("0909337554")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(ref.String())
	fmt.Println(ref.Digits())
	fmt.Println(ogm.ValidStructured("+++090/9337/55493+++"))
	// Output:
	// +++090/9337/55493+++
	// 090933755493
	// true
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles and runs it.

To give a new invoice a reference that starts with digits of your choice, and check one a customer typed:

```go
generated, err := ogm.GenerateWithPrefix("2026") // +++202/6xxx/xxxxx+++, the rest random
parsed, err := ogm.Parse(" 090/9337/55493 ")      // any of the four forms, outer whitespace trimmed
```

In a Laravel for Go app, check a submitted field with a rule:

```go
func (f *PaymentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reference, rule.Required, ogmrule.Structured()),
	)
}
```

See [Validation in Laravel for Go](docs/validation.md) for the three rules and the field types they accept.

## PHP parity

<!-- kit:parity -->
Follows [ruudvdd/ogm](https://github.com/ruudvdd/ogm) 0.2.0 (commit `70ad9dde124f`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 9 | 4 | 5 | 0 | 55 | 2026-12-04 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-ogm/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

Each difference is a `diverged` row in [`parity.toml`](parity.toml). The conformance tests compare
Go's answer with PHP's for every case whose answer is fixed; where digits are random, they check the
prefix, the format and the check digits of both answers. The reasons are in
[`design/decisions/0001-stricter-than-php.md`](design/decisions/0001-stricter-than-php.md).

- **Asterisks.** PHP's `Validator::isValid` rejects `***090/9337/55493***`, although the PHP README
  lists that form. Go's `ValidStructured` and `ParseStructured` accept it.
  Reported upstream: [ruudvdd/ogm#1](https://github.com/ruudvdd/ogm/issues/1).
- **Trailing newline.** PHP's `Validator::isValid` accepts `"+++090/9337/55493+++\n"`, because its
  regular expression ends in `$`. Go's `ValidStructured` rejects it. (`Parse` trims outer whitespace on
  purpose; the strict functions don't.) Reported upstream:
  [ruudvdd/ogm#2](https://github.com/ruudvdd/ogm/issues/2).
- **Non-digits in the 12 digits.** PHP's `Validator::digitsAreValid` casts the text to an integer, so
  `abcdefghij97`, `00000000011x` and `0x1234567997` pass. It also takes a number: `digitsAreValid(123456789002)`
  is `true`. Go's `ValidDigits` takes a string and requires exactly 12 ASCII digits.
  Reported upstream: [ruudvdd/ogm#3](https://github.com/ruudvdd/ogm/issues/3).
- **Non-digits in the prefix.** PHP's `Generator::generate` checks the prefix's length in bytes, then
  does arithmetic on whatever it holds. A prefix of at most 10 bytes that is not all digits gives a
  string that is not a reference, such as `123456789x39` (with a warning) or `-123456789-39` (without
  one), or a `TypeError`, as `x234567890` does. A longer prefix throws `TooMuchDigits` first. Go's
  `GenerateWithPrefix` returns `ErrInvalidPrefix` for a prefix with any byte other than an ASCII digit.
  It checks that before the length, so a prefix of 11 bytes with a letter in it is `ErrInvalidPrefix`,
  not `ErrPrefixTooLong`. Reported upstream: [ruudvdd/ogm#4](https://github.com/ruudvdd/ogm/issues/4).
- **The prefix is a string.** PHP takes a string or an integer. Go takes a `string`, so an integer prefix
  is written `"1234"`, and a prefix such as `"0012"` keeps its leading zeros. Another type doesn't
  compile.
- **No command-line tool.** `bin/ogm generate` and `bin/ogm validate` are not ported. Call
  `ogm.Generate`, `ogm.GenerateWithPrefix` and the `Valid` functions from your own program.

## Installation and configuration

```sh
go get github.com/bowerbird-si/laravel-go-ogm
```

There is nothing to configure. Import `github.com/bowerbird-si/laravel-go-ogm` for the `ogm` package,
which uses the standard library only, and `github.com/bowerbird-si/laravel-go-ogm/ogmrule` for the
validation rules. The [guide](docs/index.md) covers
[getting started](docs/getting-started.md), [validation](docs/validation.md) and
[migrating from PHP](docs/migrating-from-php.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-ogm` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
43 tests · 55 PHP fixtures (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-ogm`](https://github.com/bowerbird-si/laravel-rust-ogm) ([docs](https://oss.bowerbird.si/ogm/)): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Bug reports, failing test cases, documentation fixes and features are welcome, including AI-assisted contributions. Run `scripts/kit ci` and describe what you checked in the pull request. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Credits

Based on [ruudvdd/ogm](https://github.com/ruudvdd/ogm) (MIT). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Alpha. Install it with `go get github.com/bowerbird-si/laravel-go-ogm`. Maintenance status is active.
MIT licence, see [LICENSE](LICENSE).

Community package, not affiliated with Laravel.
