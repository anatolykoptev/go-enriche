package maps

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGoSearchSearch_BearerToken(t *testing.T) {
	for _, tc := range []struct {
		name, token, want string
		present           bool
	}{
		{"set", "k-123", "Bearer k-123", true},
		{"trimmed", " k-123\n", "Bearer k-123", true},
		{"unset", "", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got string
			var present bool
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = r.Header.Get("Authorization")
				_, present = r.Header["Authorization"]
				_, _ = w.Write([]byte(`{"structured":{"results":[{"title":"t","url":"https://x.test/"}]}}`))
			}))
			defer srv.Close()

			res, err := GoSearchSearch(srv.URL, WithGoSearchToken(tc.token))(context.Background(), "q")
			if err != nil || len(res) != 1 {
				t.Fatalf("res=%v err=%v", res, err)
			}
			if got != tc.want || present != tc.present {
				t.Errorf("Authorization = %q (present=%v), want %q (present=%v)", got, present, tc.want, tc.present)
			}
		})
	}
}
