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
// Bind the field as a string (or *string, or validation.Sometimes[string]). In
// a request, every rule fails a field typed ogm.OGM: the binder has already
// read its text, in any of the four forms, before a rule runs.
//
// Community package, not affiliated with Laravel.
package ogmrule
