package main

import (
	"log"
	"net/http"
	"time"

	"acoop-api/internal/auth"
	"acoop-api/internal/config"
	"acoop-api/internal/platform/database"
	"acoop-api/internal/roles"
	"acoop-api/internal/server"
	"acoop-api/internal/users"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	cfg := config.Load()

	db, err := database.OpenPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}
	defer db.Close()

	authStore := auth.NewPostgresStore(db)
	userRepository := users.NewPostgresRepository(db)
	roleRepository := roles.NewPostgresRepository(db)
	userService := users.NewService(userRepository)
	roleService := roles.NewService(roleRepository)
	handler := server.New(server.Config{
		AuthStore:   authStore,
		UserUseCase: userService,
		RoleUseCase: roleService,
		JWTSecret:   cfg.JWTSecret,
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("acoop api listening on http://localhost:%s", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}
