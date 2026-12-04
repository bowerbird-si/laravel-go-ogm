package ogm_test

import (
	"errors"
	"fmt"
	"log"
	"testing"

	"github.com/bowerbird-si/laravel-go-ogm"
)

type invoice struct {
	Reference ogm.OGM `json:"reference"`
}

// TestGuideSnippets keeps the code the README and the guide show compiling.
// What no Example runs is listed here; each block is a snippet from a page.
func TestGuideSnippets(t *testing.T) {
	// README: give a new invoice a reference, and check one a customer typed.
	generated, err := ogm.GenerateWithPrefix("2026") // +++202/6xxx/xxxxx+++, the rest random
	if err != nil {
		log.Fatal(err)
	}
	parsed, err := ogm.Parse(" 090/9337/55493 ") // any of the four forms, outer whitespace trimmed
	if err != nil {
		log.Fatal(err)
	}

	// Getting started: generate, build from a base, parse.
	ref := ogm.Generate()
	fmt.Println(ref)
	ref, err = ogm.FromBase("0909337554")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(ref)

	ref, err = ogm.Parse("+++090/9337/55493+++")
	switch {
	case errors.Is(err, ogm.ErrSyntax):
		// Not shaped like a reference: wrong length, separators or characters.
	case errors.Is(err, ogm.ErrChecksum):
		// Shaped like a reference, but the check digits don't match the base.
	default:
		fmt.Println(ref.Digits())
	}

	// Home page: a prefix that is not digits.
	if _, err := ogm.GenerateWithPrefix("2026"); errors.Is(err, ogm.ErrInvalidPrefix) {
		// the prefix holds something other than ASCII digits
	}

	// Getting started: a JSON field.
	_ = invoice{Reference: generated}
	_ = invoice{Reference: parsed}
}
