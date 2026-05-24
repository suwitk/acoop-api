package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"acoop-api/internal/platform/response"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const actorContextKey contextKey = "actor"

const (
	routeLogin = "/api/v1/auth/login"

	messageInvalidJSON   = "request body must be valid JSON"
	messageMissingToken  = "authorization bearer token is required"
	messageInvalidToken  = "authorization token is invalid"
	messageStoreMissing  = "user store is not configured"
	messageCredentialErr = "username/email or password is incorrect"
)

type Handler struct {
	store       Store
	jwtSecret   []byte
	rateLimiter *loginRateLimiter
}

func NewHandler(store Store, jwtSecret string) *Handler {
	if jwtSecret == "" {
		jwtSecret = "dev-only-change-me"
	}
	return &Handler{
		store:       store,
		jwtSecret:   []byte(jwtSecret),
		rateLimiter: newLoginRateLimiter(10, 15*time.Minute),
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST "+routeLogin, h.Login)
}

func (h *Handler) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/v1/") || r.URL.Path == routeLogin {
			next.ServeHTTP(w, r)
			return
		}

		actor, ok := h.parseActor(w, r)
		if !ok {
			return
		}

		ctx := context.WithValue(r.Context(), actorContextKey, actor)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func ActorFromContext(ctx context.Context) (Actor, bool) {
	actor, ok := ctx.Value(actorContextKey).(Actor)
	return actor, ok
}

func RequireActor(w http.ResponseWriter, r *http.Request) (Actor, bool) {
	actor, ok := ActorFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, response.CodeMissingToken, messageMissingToken)
		return Actor{}, false
	}
	return actor, true
}

type LoginRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token     string    `json:"token"`
	TokenType string    `json:"token_type"`
	ExpiresAt time.Time `json:"expires_at"`
	User      UserInfo  `json:"user"`
}

type UserInfo struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	RoleName string `json:"role_name"`
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, response.CodeInvalidJSON, messageInvalidJSON)
		return
	}

	username := strings.TrimSpace(req.Username)
	if username == "" {
		username = strings.TrimSpace(req.Email)
	}

	if username == "" || req.Password == "" {
		response.Error(w, http.StatusBadRequest, "missing_credentials", "username/email and password are required")
		return
	}
	username = strings.ToLower(username)

	if h.store == nil {
		response.Error(w, http.StatusInternalServerError, "store_not_configured", messageStoreMissing)
		return
	}

	rateLimitKey := clientIP(r) + ":" + username
	if h.rateLimiter.Blocked(rateLimitKey) {
		response.Error(w, http.StatusTooManyRequests, "too_many_requests", "too many login attempts, please try again later")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	user, err := h.store.Authenticate(ctx, username, req.Password)
	if errors.Is(err, ErrInvalidCredentials) {
		h.rateLimiter.RecordFailure(rateLimitKey)
		response.Error(w, http.StatusUnauthorized, "invalid_credentials", messageCredentialErr)
		return
	}
	if err != nil {
		response.Error(w, http.StatusInternalServerError, response.CodeDatabaseError, "could not authenticate user")
		return
	}

	expiresAt := time.Now().UTC().Add(24 * time.Hour)
	token, err := h.newJWT(user, expiresAt)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "token_error", "could not create access token")
		return
	}
	if err := h.store.RecordSession(ctx, Session{
		UserID:    user.ID,
		Token:     token,
		IPAddress: clientIP(r),
		UserAgent: r.UserAgent(),
	}); err != nil {
		response.Error(w, http.StatusInternalServerError, "session_error", "could not create user session")
		return
	}
	h.rateLimiter.Reset(rateLimitKey)

	response.JSON(w, http.StatusOK, LoginResponse{
		Token:     token,
		TokenType: "Bearer",
		ExpiresAt: expiresAt,
		User: UserInfo{
			ID:       user.ID,
			Username: user.Name,
			RoleName: user.RoleName,
		},
	})
}

type accessClaims struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	RoleName string `json:"role_name"`
	jwt.RegisteredClaims
}

func (h *Handler) newJWT(user User, expiresAt time.Time) (string, error) {
	claims := accessClaims{
		UserID:   user.ID,
		Username: user.Name,
		RoleName: user.RoleName,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.ID,
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
			Issuer:    "acoop-api",
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(h.jwtSecret)
}

func (h *Handler) parseActor(w http.ResponseWriter, r *http.Request) (Actor, bool) {
	authorization := strings.TrimSpace(r.Header.Get("Authorization"))
	tokenValue, ok := strings.CutPrefix(authorization, "Bearer ")
	if !ok || strings.TrimSpace(tokenValue) == "" {
		response.Error(w, http.StatusUnauthorized, response.CodeMissingToken, messageMissingToken)
		return Actor{}, false
	}

	claims := &accessClaims{}
	token, err := jwt.ParseWithClaims(strings.TrimSpace(tokenValue), claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return h.jwtSecret, nil
	})
	if err != nil || !token.Valid || claims.UserID == "" {
		response.Error(w, http.StatusUnauthorized, "invalid_token", messageInvalidToken)
		return Actor{}, false
	}

	return Actor{
		UserID:   claims.UserID,
		Username: claims.Username,
		RoleName: claims.RoleName,
	}, true
}

func clientIP(r *http.Request) string {
	forwardedFor := strings.TrimSpace(r.Header.Get("X-Forwarded-For"))
	if forwardedFor != "" {
		ip, _, _ := strings.Cut(forwardedFor, ",")
		return stripPort(strings.TrimSpace(ip))
	}

	return stripPort(r.RemoteAddr)
}

func stripPort(value string) string {
	host, _, err := net.SplitHostPort(value)
	if err == nil {
		return host
	}
	return value
}

type loginRateLimiter struct {
	mu       sync.Mutex
	limit    int
	window   time.Duration
	attempts map[string]loginAttempt
}

type loginAttempt struct {
	count     int
	resetAt   time.Time
	blockedAt time.Time
}

func newLoginRateLimiter(limit int, window time.Duration) *loginRateLimiter {
	return &loginRateLimiter{
		limit:    limit,
		window:   window,
		attempts: make(map[string]loginAttempt),
	}
}

func (l *loginRateLimiter) Blocked(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	attempt, ok := l.attempts[key]
	if !ok {
		return false
	}
	if time.Now().After(attempt.resetAt) {
		delete(l.attempts, key)
		return false
	}
	return !attempt.blockedAt.IsZero()
}

func (l *loginRateLimiter) RecordFailure(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	attempt := l.attempts[key]
	if attempt.resetAt.IsZero() || now.After(attempt.resetAt) {
		attempt = loginAttempt{resetAt: now.Add(l.window)}
	}
	attempt.count++
	if attempt.count >= l.limit {
		attempt.blockedAt = now
	}
	l.attempts[key] = attempt
}

func (l *loginRateLimiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}
