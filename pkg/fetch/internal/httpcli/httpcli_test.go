package httpcli_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/IPA-CyberLab/latest/pkg/fetch/internal/httpcli"
)

func TestGet(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path == "/limited" {
			w.WriteHeader(http.StatusTooManyRequests)
		}
		_, _ = w.Write([]byte("body"))
	}))
	defer srv.Close()

	bs, err := httpcli.Get(t.Context(), srv.URL+"/ok")
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}
	if string(bs) != "body" {
		t.Errorf("Unexpected body: %q", bs)
	}

	_, err = httpcli.Get(t.Context(), srv.URL+"/limited")
	if err == nil || !strings.Contains(err.Error(), "429") {
		t.Errorf("Expected an error mentioning status 429, got: %v", err)
	}
}
