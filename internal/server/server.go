package server

import (
	_ "embed"
	"net/http"

	"acoop-api/internal/auth"
	"acoop-api/internal/platform/response"
	"acoop-api/internal/roles"
	"acoop-api/internal/users"
)

//go:embed openapi.yaml
var openAPISpec []byte

type Config struct {
	AuthHandler *auth.Handler
	UserHandler *users.Handler
	RoleHandler *roles.Handler
	AuthStore   auth.Store
	UserUseCase users.UseCase
	RoleUseCase roles.UseCase
	JWTSecret   string
}

func New(cfg Config) http.Handler {
	authHandler := cfg.AuthHandler
	if authHandler == nil {
		authHandler = auth.NewHandler(cfg.AuthStore, cfg.JWTSecret)
	}
	userHandler := cfg.UserHandler
	if userHandler == nil {
		userHandler = users.NewHandler(cfg.UserUseCase)
	}
	roleHandler := cfg.RoleHandler
	if roleHandler == nil {
		roleHandler = roles.NewHandler(cfg.RoleUseCase)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", health)
	authHandler.RegisterRoutes(mux)
	userHandler.RegisterRoutes(mux)
	roleHandler.RegisterRoutes(mux)
	mux.HandleFunc("GET /swagger", swaggerUI)
	mux.HandleFunc("GET /swagger/openapi.yaml", swaggerSpec)

	return authHandler.Middleware(mux)
}

func health(w http.ResponseWriter, r *http.Request) {
	response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func swaggerSpec(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(openAPISpec)
}

func swaggerUI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(swaggerHTML))
}

const swaggerHTML = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>ACoop API Swagger</title>
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.ui = SwaggerUIBundle({
      url: "/swagger/openapi.yaml",
      dom_id: "#swagger-ui"
    });
  </script>
</body>
</html>`
