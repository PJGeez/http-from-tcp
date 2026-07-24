package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTokenBucket(t *testing.T) {
	// Capacity 3, refill rate 10 tokens per second
	tb := NewTokenBucket(3, 10)

	// Consume 3 tokens
	if !tb.Allow() {
		t.Fatal("expected first request to be allowed")
	}
	if !tb.Allow() {
		t.Fatal("expected second request to be allowed")
	}
	if !tb.Allow() {
		t.Fatal("expected third request to be allowed")
	}

	// 4th request should be blocked immediately (capacity is 3)
	if tb.Allow() {
		t.Fatal("expected 4th request to be blocked")
	}

	// Sleep for 100ms, should refill ~1 token
	time.Sleep(105 * time.Millisecond)

	if !tb.Allow() {
		t.Fatal("expected request to be allowed after refill")
	}
}

func TestRateLimiterMiddleware(t *testing.T) {
	// Create a rate limiter allowing 2 requests/sec with capacity 2
	rl := NewRateLimiter(2, 2)

	handlerCalled := 0
	nextHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handlerCalled++
		w.WriteHeader(http.StatusOK)
	})

	middleware := rl.Middleware(nextHandler)

	// Send 2 requests from the same IP (RemoteAddr: "127.0.0.1:1234")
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

	// 3rd request should be rate limited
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
