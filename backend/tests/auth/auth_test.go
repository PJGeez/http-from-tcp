package auth_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"httpfromtcp/internal/auth"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequireRolesAuthenticatesAndForwardsIdentity(t *testing.T) {
	validator, err := auth.NewValidator("this-is-a-long-enough-test-secret-for-hs256")
	require.NoError(t, err)
	token, err := validator.IssueForDevelopment("creator-1", []string{"creator"}, time.Hour)
	require.NoError(t, err)

	handler := validator.RequireRoles("creator")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "creator-1", r.Header.Get(auth.UserIDHeader))
		w.WriteHeader(http.StatusNoContent)
	}))
	req := httptest.NewRequest(http.MethodPost, "/api/videos/upload", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	assert.Equal(t, http.StatusNoContent, response.Code)
}

func TestRequireRolesRejectsMissingAndWrongRole(t *testing.T) {
	validator, err := auth.NewValidator("this-is-a-long-enough-test-secret-for-hs256")
	require.NoError(t, err)
	handler := validator.RequireRoles("admin")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))

	missing := httptest.NewRecorder()
	handler.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/", nil))
	assert.Equal(t, http.StatusUnauthorized, missing.Code)

	token, err := validator.IssueForDevelopment("viewer-1", []string{"viewer"}, time.Hour)
	require.NoError(t, err)
	wrongRole := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	handler.ServeHTTP(wrongRole, req)
	assert.Equal(t, http.StatusForbidden, wrongRole.Code)
}
