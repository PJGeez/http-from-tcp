package metrics

import (
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

type MetricsStore struct {
	mu             sync.RWMutex
	requestCounts  map[string]uint64
	uploadCounts   uint64
	transcodeOK    uint64
	transcodeError uint64
	cacheHits      uint64
	cacheMisses    uint64
	totalLatencyMs uint64
	requestTotal   uint64
}

var DefaultStore = &MetricsStore{
	requestCounts: make(map[string]uint64),
}

func (m *MetricsStore) IncRequests(service, method, status string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	key := fmt.Sprintf(`service="%s",method="%s",status="%s"`, service, method, status)
	m.requestCounts[key]++
	atomic.AddUint64(&m.requestTotal, 1)
}

func (m *MetricsStore) IncUploads() {
	atomic.AddUint64(&m.uploadCounts, 1)
}

func (m *MetricsStore) IncTranscode(success bool) {
	if success {
		atomic.AddUint64(&m.transcodeOK, 1)
	} else {
		atomic.AddUint64(&m.transcodeError, 1)
	}
}

func (m *MetricsStore) IncCache(hit bool) {
	if hit {
		atomic.AddUint64(&m.cacheHits, 1)
	} else {
		atomic.AddUint64(&m.cacheMisses, 1)
	}
}

func (m *MetricsStore) ObserveDuration(ms float64) {
	atomic.AddUint64(&m.totalLatencyMs, uint64(ms))
}

func (m *MetricsStore) PrometheusHandler(serviceName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")

		m.mu.RLock()
		defer m.mu.RUnlock()

		fmt.Fprintf(w, "# HELP http_requests_total Total number of HTTP requests processed.\n")
		fmt.Fprintf(w, "# TYPE http_requests_total counter\n")
		fmt.Fprintf(w, "http_requests_total{service=\"%s\"} %d\n\n", serviceName, atomic.LoadUint64(&m.requestTotal))

		fmt.Fprintf(w, "# HELP http_requests_by_route Requests breakdown by method and status.\n")
		fmt.Fprintf(w, "# TYPE http_requests_by_route counter\n")
		for labels, val := range m.requestCounts {
			fmt.Fprintf(w, "http_requests_by_route{%s} %d\n", labels, val)
		}
		fmt.Fprintln(w)

		fmt.Fprintf(w, "# HELP video_uploads_total Total number of videos uploaded.\n")
		fmt.Fprintf(w, "# TYPE video_uploads_total counter\n")
		fmt.Fprintf(w, "video_uploads_total %d\n\n", atomic.LoadUint64(&m.uploadCounts))

		fmt.Fprintf(w, "# HELP video_transcodes_total Transcoding jobs completed.\n")
		fmt.Fprintf(w, "# TYPE video_transcodes_total counter\n")
		fmt.Fprintf(w, "video_transcodes_total{status=\"success\"} %d\n", atomic.LoadUint64(&m.transcodeOK))
		fmt.Fprintf(w, "video_transcodes_total{status=\"error\"} %d\n\n", atomic.LoadUint64(&m.transcodeError))

		fmt.Fprintf(w, "# HELP hls_manifest_cache_total HLS manifest cache hit/miss count.\n")
		fmt.Fprintf(w, "# TYPE hls_manifest_cache_total counter\n")
		fmt.Fprintf(w, "hls_manifest_cache_total{type=\"hit\"} %d\n", atomic.LoadUint64(&m.cacheHits))
		fmt.Fprintf(w, "hls_manifest_cache_total{type=\"miss\"} %d\n\n", atomic.LoadUint64(&m.cacheMisses))
	}
}

func Middleware(serviceName string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriterWrapper{ResponseWriter: w, code: 200}

		next.ServeHTTP(rw, r)

		durationMs := float64(time.Since(start).Microseconds()) / 1000.0
		DefaultStore.ObserveDuration(durationMs)
		DefaultStore.IncRequests(serviceName, r.Method, fmt.Sprintf("%d", rw.code))
	})
}

type responseWriterWrapper struct {
	http.ResponseWriter
	code int
}

func (rw *responseWriterWrapper) WriteHeader(code int) {
	rw.code = code
	rw.ResponseWriter.WriteHeader(code)
}
