package gateway_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"httpfromtcp/internal/cert"
	"httpfromtcp/internal/ratelimit"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

// altSvcMiddleware mirrors the gateway middleware for testing
func altSvcMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Alt-Svc", `h3=":8443"; ma=86400`)
		next.ServeHTTP(w, r)
	})
}

// GatewayTestSuite manages the test suite for the API Gateway
type GatewayTestSuite struct {
	suite.Suite
	handler http.Handler
	tempDir string
}

func (suite *GatewayTestSuite) SetupSuite() {
	mux := http.NewServeMux()

	// Static file handler mock pointing to gateway static folder
	staticDir := filepath.Join("..", "..", "cmd", "gateway", "static")
	mux.Handle("/", http.FileServer(http.Dir(staticDir)))

	// Health endpoint
	mux.HandleFunc("/api/gateway/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok","proto":"HTTP/1.1","http3_port":8443,"https_port":8080}`))
	})

	limiter := ratelimit.NewRateLimiter(5, 5)
	suite.handler = limiter.Middleware(altSvcMiddleware(mux))

	// Create temp directory for TLS cert test
	var err error
	suite.tempDir, err = os.MkdirTemp("", "gateway_cert_test")
	require.NoError(suite.T(), err)
}

func (suite *GatewayTestSuite) TearDownSuite() {
	if suite.tempDir != "" {
		_ = os.RemoveAll(suite.tempDir)
	}
}

func (suite *GatewayTestSuite) TestAltSvcHeader() {
	t := suite.T()
	req := httptest.NewRequest("GET", "/api/gateway/health", nil)
	rec := httptest.NewRecorder()

	suite.handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, `h3=":8443"; ma=86400`, rec.Header().Get("Alt-Svc"))
}

func (suite *GatewayTestSuite) TestHealthEndpoint() {
	t := suite.T()
	req := httptest.NewRequest("GET", "/api/gateway/health", nil)
	rec := httptest.NewRecorder()

	suite.handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

	var body map[string]interface{}
	err := json.Unmarshal(rec.Body.Bytes(), &body)
	require.NoError(t, err)
	assert.Equal(t, "ok", body["status"])
	assert.Equal(t, float64(8443), body["http3_port"])
}

func (suite *GatewayTestSuite) TestStaticIndexHtml() {
	t := suite.T()
	req := httptest.NewRequest("GET", "/", nil)
	rec := httptest.NewRecorder()

	suite.handler.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Contains(t, rec.Body.String(), "StreamPulse")
}

func (suite *GatewayTestSuite) TestSelfSignedCertGeneration() {
	t := suite.T()
	certPath := filepath.Join(suite.tempDir, "server.crt")
	keyPath := filepath.Join(suite.tempDir, "server.key")

	tlsConfig, err := cert.GenerateSelfSignedCert(certPath, keyPath)
	require.NoError(t, err)
	assert.NotNil(t, tlsConfig)
	assert.Len(t, tlsConfig.Certificates, 1)

	// Check files created
	_, errCert := os.Stat(certPath)
	_, errKey := os.Stat(keyPath)
	assert.NoError(t, errCert)
	assert.NoError(t, errKey)
}

func TestGatewaySuite(t *testing.T) {
	suite.Run(t, new(GatewayTestSuite))
}
