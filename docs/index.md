# laravel-go-ogm

Generate, validate and format Belgian structured payment references (OGM/VCS) in Go and Laravel for Go.

A port of [ruudvdd/ogm](https://github.com/ruudvdd/ogm) 0.2.0: a reference such as `+++090/9337/55493+++` is 12 digits (a base of ten digits and two check digits). The
`ogm` package parses, generates, formats and stores references using the standard library only. The
`ogmrule` package adds validation rules for Laravel for Go.

The package is alpha. Install it:

```sh
go get github.com/bowerbird-si/laravel-go-ogm
```

## Start

| If you want to… | Read |
| --- | --- |
| Install the package, create and check references, store them and send them as JSON | [Getting started](getting-started.md) |

## Guides

| If you want to… | Read |
| --- | --- |
| Check a submitted reference in a Laravel for Go form | [Validation in Laravel for Go](validation.md) |

## Cookbook

| If you want to… | Read |
| --- | --- |
| Copy tested recipes for invoice references, bank statement matching, form validation and JSON or SQL storage | [Cookbook](cookbook.md) |

## Reference

| If you want to… | Read |
| --- | --- |
| Look up every error, the check digit rules and how input is trimmed | [Troubleshooting](troubleshooting.md) |

## Migrating

| If you want to… | Read |
| --- | --- |
| Find the Go equivalent of a PHP call, and see where Go is stricter | [Migrating from PHP](migrating-from-php.md) |

Community package, not affiliated with Laravel.
