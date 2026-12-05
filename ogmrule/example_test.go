package ogmrule_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/bowerbird-si/laravel-go-ogm"
	"github.com/bowerbird-si/laravel-go-ogm/ogmrule"
)

// PaymentForm is a form with one reference field, bound as a string.
type PaymentForm struct {
	Reference string `json:"reference"`
}

func (f *PaymentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reference, rule.Required, ogmrule.Structured()),
	)
}

func ExampleStructured() {
	form := PaymentForm{Reference: "+++090/9337/55493+++"}
	errs, _ := validation.Validate(context.Background(), &form)
	fmt.Println("valid:", len(errs) == 0)

	form = PaymentForm{Reference: "090933755493"}
	errs, _ = validation.Validate(context.Background(), &form)
	fmt.Println(errs.Messages("reference")[0])
	// Output:
	// valid: true
	// The reference field must be a structured payment reference like +++123/4567/89002+++.
}

// ExampleRoute checks a reference submitted to a handler. The rule has passed
// when Validate returns, so MustParse cannot panic here.
func ExampleRoute() {
	app, err := laravel.New(laravel.Options{
		Config: laraveltest.Config(),
		Routes: laravel.Routes{API: func(route *routing.Router, _ *config.Config) {
			route.Post("/payments", func(r *web.Request) *web.Response {
				form, err := r.Validate[PaymentForm]()
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(ogm.MustParse(form.Reference).Digits())
			})
		}},
	})
	if err != nil {
		panic(err)
	}
	defer app.Close()

	type failure struct {
		Message string              `json:"message"`
		Errors  map[string][]string `json:"errors"`
	}
	for _, body := range []string{
		`{"reference":"+++090/9337/55493+++"}`,
		`{"reference":"090933755493"}`,
	} {
		request := httptest.NewRequest(http.MethodPost, "/api/payments", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Accept", "application/json")
		request.Header.Set("Sec-Fetch-Site", "same-origin")
		response := httptest.NewRecorder()
		app.ServeHTTP(response, request)
		if response.Code == http.StatusOK {
			fmt.Println(response.Code, response.Body.String())
			continue
		}
		var rejected failure
		if err := json.Unmarshal(response.Body.Bytes(), &rejected); err != nil {
			panic(err)
		}
		fmt.Println(response.Code, rejected.Message, rejected.Errors["reference"])
	}
	// Output:
	// 200 090933755493
	// 422 The reference field must be a structured payment reference like +++123/4567/89002+++. [The reference field must be a structured payment reference like +++123/4567/89002+++.]
}

func ExampleRule_Message() {
	form := PaymentForm{Reference: "nope"}
	errs, _ := validation.Validate(context.Background(), &form,
		rule.Field(&form.Reference, ogmrule.Any().Message("Check the :attribute.")).Label("payment reference"),
	)
	fmt.Println(errs.Messages("reference")[0])
	// Output:
	// Check the payment reference.
}
