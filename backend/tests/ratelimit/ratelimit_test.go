package ratelimit_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"httpfromtcp/internal/ratelimit"
)

func TestTokenBucket(t *testing.T) {
	tb := ratelimit.NewTokenBucket(3, 10)

	if !tb.Allow() {
		t.Fatal("expected first request to be allowed")
	}
	if !tb.Allow() {
		t.Fatal("expected second request to be allowed")
	}
	if !tb.Allow() {
		t.Fatal("expected third request to be allowed")
	}

	if tb.Allow() {
		t.Fatal("expected 4th request to be blocked")
	}

	time.Sleep(105 * time.Millisecond)

	if !tb.Allow() {
		t.Fatal("expected request to be allowed after refill")
	}
}

func TestRateLimiterMiddleware(t *testing.T) {
	rl := ratelimit.NewRateLimiter(2, 2)

	handlerCalled := 0
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handlerCalled++
		w.WriteHeader(http.StatusOK)
	})

	middleware := rl.Middleware(nextHandler)

	req1 := httptest.NewRequest("GET", "/", nil)
	req1.RemoteAddr = "127.0.0.1:1234"
	rec1 := httptest.NewRecorder()

	middleware.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec1.Code)
	}

	req2 := httptest.NewRequest("GET", "/", nil)
	req2.RemoteAddr = "127.0.0.1:1234"
	rec2 := httptest.NewRecorder()

	middleware.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec2.Code)
	}

	req3 := httptest.NewRequest("GET", "/", nil)
	req3.RemoteAddr = "127.0.0.1:1234"
	rec3 := httptest.NewRecorder()

	middleware.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusTooManyRequests {
		t.Fatalf("expected status 429, got %d", rec3.Code)
	}

	if handlerCalled != 2 {
		t.Fatalf("expected next handler to be called 2 times, got %d", handlerCalled)
	}
}
