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
