package api_test

import (
	jsonv1 "encoding/json"
	"encoding/json/v2"
	"testing"

	types "github.com/hotaisle/hotaisle-go/api"
)

func TestEmailCanonicalJSON(t *testing.T) {
	for _, decoder := range []struct {
		name   string
		decode func([]byte, any) error
	}{
		{"API", func(data []byte, value any) error { return json.Unmarshal(data, value) }},
		{"encoding/json", jsonv1.Unmarshal},
	} {
		t.Run(decoder.name, func(t *testing.T) {
			for _, test := range []struct{ input, want string }{
				{`"Jane+GPU@Example.COM"`, "jane+gpu@example.com"},
				{`""`, ""},
			} {
				var address types.Email
				if err := decoder.decode([]byte(test.input), &address); err != nil {
					t.Fatal(err)
				}
				if address.String() != test.want {
					t.Fatalf("email = %q, want %q", address, test.want)
				}
			}
			for _, input := range []string{`123`, `{}`, `[]`} {
				var address types.Email
				if err := decoder.decode([]byte(input), &address); err == nil {
					t.Fatalf("accepted non-string email %s", input)
				}
			}
		})
	}
	wire, err := json.Marshal(struct {
		Email types.Email `json:"email"`
	}{Email: types.NewEmail("Jane+GPU@Example.COM")})
	if err != nil {
		t.Fatal(err)
	}
	if string(wire) != `{"email":"jane+gpu@example.com"}` {
		t.Fatalf("JSON email = %s", wire)
	}
}
