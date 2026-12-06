// Package ogmrule provides Laravel for Go validation rules for Belgian
// structured payment references (OGM/VCS).
//
// It is the Laravel adapter of github.com/bowerbird-si/laravel-go-ogm, a Go
// port of ruudvdd/ogm (https://github.com/ruudvdd/ogm).
//
// Use a Rule alongside built-in validation rules:
//
//	func (f *PaymentForm) Rules() validation.Rules {
//		return validation.For(f,
//			rule.Field(&f.Reference, rule.Required, ogmrule.Structured()),
//		)
//	}
//
// Bind the field as a string (or *string, or validation.Sometimes[string]), in
// a form and in a filter bound with QueryInto. The binder has already read a
// field typed ogm.OGM before a rule runs, and gives a JSON number's digits to
// any type on the generic UnmarshalText path, so every rule fails a typed
// field bound from request input, and fails json.Number and a named string
// type with UnmarshalText, when the rule runs. With QueryInto, Any fails a
// typed default as soon as the query has a parameter, and Laravel then drops
// every parameter, or answers 400 when one of them is required. These rules
// are not implicit: a value that binds as blank is skipped, so add
// rule.Required to reject it.
//
// Community package, not affiliated with Laravel.
package ogmrule
