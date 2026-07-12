package middleware

import "testing"

func TestBearerToken(t *testing.T) {
	tests := []struct {
		name   string
		header string
		want   string
		ok     bool
	}{
		{name: "valid", header: "Bearer token-value", want: "token-value", ok: true},
		{name: "case insensitive scheme", header: "bearer token-value", want: "token-value", ok: true},
		{name: "extra spaces", header: "  Bearer   token-value  ", want: "token-value", ok: true},
		{name: "missing", header: "", ok: false},
		{name: "wrong scheme", header: "Basic token-value", ok: false},
		{name: "missing token", header: "Bearer", ok: false},
		{name: "too many fields", header: "Bearer first second", ok: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := bearerToken(test.header)
			if got != test.want || ok != test.ok {
				t.Fatalf("bearerToken(%q) = (%q, %v), want (%q, %v)", test.header, got, ok, test.want, test.ok)
			}
		})
	}
}
