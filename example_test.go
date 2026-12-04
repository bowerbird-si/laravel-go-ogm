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

func ExampleParse() {
	for _, input := range []string{
		"+++090/9337/55493+++",
		"***090/9337/55493***",
		"090/9337/55493",
		"090933755493",
	} {
		ref, err := ogm.Parse(input)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(ref.String())
	}

	_, err := ogm.Parse("+++623/5790/50505***")
	fmt.Println(errors.Is(err, ogm.ErrSyntax))
	// Output:
	// +++090/9337/55493+++
	// +++090/9337/55493+++
	// +++090/9337/55493+++
	// +++090/9337/55493+++
	// true
}

func ExampleGenerateWithPrefix() {
	ref, err := ogm.GenerateWithPrefix("1234567890")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(ref.String())

	_, err = ogm.GenerateWithPrefix("1234567890x")
	fmt.Println("invalid prefix:", errors.Is(err, ogm.ErrInvalidPrefix))

	_, err = ogm.GenerateWithPrefix("12345678901")
	fmt.Println("prefix too long:", errors.Is(err, ogm.ErrPrefixTooLong))
	// Output:
	// +++123/4567/89002+++
	// invalid prefix: true
	// prefix too long: true
}

func ExampleOGM_MarshalText() {
	type invoice struct {
		Reference ogm.OGM `json:"reference"`
	}
	data, err := json.Marshal(invoice{Reference: ogm.MustParse("090933755493")})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(data))
	// Output:
	// {"reference":"+++090/9337/55493+++"}
}
