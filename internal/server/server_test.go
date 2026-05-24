package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"acoop-api/internal/auth"
)

func TestLoginSuccess(t *testing.T) {
	store := &fakeUserStore{
		user: auth.User{ID: "1", Name: "admin", Email: "admin@example.com", RoleName: "admin", Status: "active"},
	}
	handler := New(Config{AuthStore: store, JWTSecret: "test-secret"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"username":"admin","password":"secret"}`))
	req.RemoteAddr = "192.0.2.10:12345"
	req.Header.Set("User-Agent", "acoop-test")
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, res.Code)
	}

	var body auth.LoginResponse
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if body.Token == "" {
		t.Fatal("expected token")
	}
	if body.TokenType != "Bearer" {
		t.Fatalf("expected Bearer token type, got %q", body.TokenType)
	}
	if body.User.Username != "admin" {
		t.Fatalf("expected username admin, got %q", body.User.Username)
	}
	if body.User.RoleName != "admin" {
		t.Fatalf("expected role admin, got %q", body.User.RoleName)
	}
	if !store.sessionRecorded {
		t.Fatal("expected session to be recorded")
	}
	if store.session.IPAddress != "192.0.2.10" {
		t.Fatalf("expected session IP 192.0.2.10, got %q", store.session.IPAddress)
	}
	if store.session.UserAgent != "acoop-test" {
		t.Fatalf("expected session user agent, got %q", store.session.UserAgent)
	}
}

func TestLoginAcceptsEmailField(t *testing.T) {
	handler := New(Config{AuthStore: &fakeUserStore{
		user: auth.User{ID: "1", Name: "admin", Email: "admin@example.com", RoleName: "admin", Status: "active"},
	}})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"email":"admin@example.com","password":"secret"}`))
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, res.Code)
	}
}

func TestLoginRejectsInvalidCredentials(t *testing.T) {
	handler := New(Config{AuthStore: &fakeUserStore{authenticateErr: auth.ErrInvalidCredentials}})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"username":"admin","password":"wrong"}`))
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, res.Code)
	}
}

func TestLoginRateLimit(t *testing.T) {
	handler := New(Config{AuthStore: &fakeUserStore{authenticateErr: auth.ErrInvalidCredentials}})

	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"username":"admin","password":"wrong"}`))
		req.RemoteAddr = "192.0.2.1:12345"
		res := httptest.NewRecorder()

		handler.ServeHTTP(res, req)

		if res.Code != http.StatusUnauthorized {
			t.Fatalf("expected status %d on attempt %d, got %d", http.StatusUnauthorized, i+1, res.Code)
		}
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"username":"admin","password":"wrong"}`))
	req.RemoteAddr = "192.0.2.1:12345"
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusTooManyRequests {
		t.Fatalf("expected status %d, got %d", http.StatusTooManyRequests, res.Code)
	}
}

func TestLoginDoesNotRateLimitDifferentIdentifier(t *testing.T) {
	handler := New(Config{AuthStore: &fakeUserStore{authenticateErr: auth.ErrInvalidCredentials}})

	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"username":"admin","password":"wrong"}`))
		req.RemoteAddr = "192.0.2.1:12345"
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"username":"other","password":"wrong"}`))
	req.RemoteAddr = "192.0.2.1:12345"
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, res.Code)
	}
}

func TestLoginRejectsMalformedJSON(t *testing.T) {
	handler := New(Config{AuthStore: &fakeUserStore{}})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{bad json}`))
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, res.Code)
	}
}

func TestAPIRoutesRequireJWT(t *testing.T) {
	handler := New(Config{AuthStore: &fakeUserStore{}})
	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected status %d, got %d", http.StatusUnauthorized, res.Code)
	}
}

func TestLoginDoesNotRequireJWT(t *testing.T) {
	handler := New(Config{AuthStore: &fakeUserStore{authenticateErr: auth.ErrInvalidCredentials}})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBufferString(`{"username":"admin","password":"wrong"}`))
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusUnauthorized {
		t.Fatalf("expected login handler status %d, got %d", http.StatusUnauthorized, res.Code)
	}
}

func TestSwaggerSpec(t *testing.T) {
	handler := New(Config{AuthStore: &fakeUserStore{}})
	req := httptest.NewRequest(http.MethodGet, "/swagger/openapi.yaml", nil)
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, res.Code)
	}
	if contentType := res.Header().Get("Content-Type"); contentType != "application/yaml; charset=utf-8" {
		t.Fatalf("expected yaml content type, got %q", contentType)
	}
	if !bytes.Contains(res.Body.Bytes(), []byte("/api/v1/auth/login")) {
		t.Fatal("expected swagger spec to include login path")
	}
}

func TestSwaggerUI(t *testing.T) {
	handler := New(Config{AuthStore: &fakeUserStore{}})
	req := httptest.NewRequest(http.MethodGet, "/swagger", nil)
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, res.Code)
	}
	if !bytes.Contains(res.Body.Bytes(), []byte("/swagger/openapi.yaml")) {
		t.Fatal("expected swagger UI to reference openapi spec")
	}
}

type fakeUserStore struct {
	user            auth.User
	authenticateErr error
	recordErr       error
	sessionRecorded bool
	session         auth.Session
}

func (s *fakeUserStore) Authenticate(ctx context.Context, identifier, password string) (auth.User, error) {
	if identifier == "" {
		return auth.User{}, errors.New("identifier should not be empty")
	}
	if s.authenticateErr != nil {
		return auth.User{}, s.authenticateErr
	}
	return s.user, nil
}

func (s *fakeUserStore) RecordSession(ctx context.Context, session auth.Session) error {
	if s.recordErr != nil {
		return s.recordErr
	}
	s.sessionRecorded = true
	s.session = session
	return nil
}
