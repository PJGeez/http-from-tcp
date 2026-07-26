package router_test

import (
	"testing"

	"httpfromtcp/internal/request"
	"httpfromtcp/internal/response"
	"httpfromtcp/internal/router"
)

func TestRouter(t *testing.T) {
	r := router.NewRouter()

	dummyHandler := func(req *request.Request, w *response.Writer) error {
		return nil
	}

	r.GET("/users/:id", dummyHandler)
	r.GET("/static/styles.css", dummyHandler)
	r.GET("/httpbin/*filepath", dummyHandler)

	h, params := r.Match("GET", "/static/styles.css")
	if h == nil {
		t.Fatal("expected to find static handler")
	}
	if len(params) != 0 {
		t.Fatalf("expected 0 params, got %d", len(params))
	}

	h, params = r.Match("GET", "/users/12345")
	if h == nil {
		t.Fatal("expected to find parameterized handler")
	}
	if params["id"] != "12345" {
		t.Fatalf("expected id to be 12345, got %s", params["id"])
	}

	h, params = r.Match("GET", "/httpbin/stream/100")
	if h == nil {
		t.Fatal("expected to find wildcard handler")
	}
	if params["filepath"] != "/stream/100" {
		t.Fatalf("expected filepath to be /stream/100, got %s", params["filepath"])
	}

	h, _ = r.Match("GET", "/notfound")
	if h != nil {
		t.Fatal("expected nil handler for non-existing path")
	}

	h, _ = r.Match("POST", "/static/styles.css")
	if h != nil {
		t.Fatal("expected nil handler for POST method mismatch")
	}
}
