# laravel-go-ogm

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-ogm/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-ogm/actions/workflows/ci.yml) [![status: pre-release](https://img.shields.io/badge/status-pre--release-orange?style=flat)](#status-and-licence) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](docs/index.md) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%2055%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE)
<!-- /kit:badges -->

Go port of [`ruudvdd/ogm`](https://github.com/ruudvdd/ogm): generate, validate and format Belgian structured payment references (OGM/VCS) for Go and Laravel for Go. Community package, not affiliated with Laravel.

A structured payment reference such as `+++090/9337/55493+++` has 12 digits: ten chosen by the payee and
two check digits (the first ten modulo 97, written `97` when the remainder is 0). Belgian banks use it to
match a transfer to an invoice.

Its tests compare the output with fixtures that the PHP package generates.

**Status:** pre-release. Install from the main branch.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-ogm@main
```

```go
package ogm_test

import (
	"encoding/json"
	"errors"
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

To generate a reference for a new invoice with a prefix of your choice:

```go
ref, err := ogm.GenerateWithPrefix("2026") // +++202/xxxx/xxxxx+++
```

## PHP parity

<!-- kit:parity -->
Follows [ruudvdd/ogm](https://github.com/ruudvdd/ogm) 0.2.0 (commit `70ad9dde124f`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 9 | 4 | 5 | 0 | 55 | 2026-12-04 |

Every ability is listed in [`parity.toml`](parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- `Validator::isValid` rejects `***XXX/XXXX/XXXXX***`, although the PHP README documents that form. Go accepts it.
- `Validator::isValid` accepts one trailing newline (its regular expression ends in `$`). Go rejects it.
- `Validator::digitsAreValid` casts to `int`, so strings such as `abcdefghij97` and `00000000011x` pass. Go requires 12 ASCII digits.
- `Generator::generate` accepts any prefix of at most 10 characters and does arithmetic on it: `123456789x` gives `123456789x39` and `-5` gives `-533713205-96`. Go returns `ErrInvalidPrefix` for a prefix with anything but ASCII digits, before it checks the length.
- The prefix is a `string` in Go, so an integer prefix is written as `"1234"` and keeps its leading zeros. PHP takes a string or an int.
- The `bin/ogm` command-line tool is not ported. Go programs call `ogm.Generate`, `ogm.GenerateWithPrefix` and the predicates directly.

## Installation and configuration

See the [guide](docs/index.md). There is nothing to configure.

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Go |
| --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-ogm` | none | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
15 tests · 55 PHP fixtures (counted by `kit readme`)
<!-- /kit:counts -->

## Contributing

Bug reports, failing test cases, documentation fixes and features are welcome, including AI-assisted contributions. Run `scripts/kit ci` and describe what you checked in the pull request. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Credits

Based on [ruudvdd/ogm](https://github.com/ruudvdd/ogm) (MIT). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status is active. The package is available from the main branch under the [MIT licence](LICENSE).

Community package, not affiliated with Laravel.
