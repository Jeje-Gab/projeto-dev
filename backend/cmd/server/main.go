package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/redis/go-redis/v9"

	authHttp "github.com/jeje-gab/projeto-dev/backend/internal/auth/delivery/http"
	authRepository "github.com/jeje-gab/projeto-dev/backend/internal/auth/repository"
	authUseCase "github.com/jeje-gab/projeto-dev/backend/internal/auth/usecase"

	declarationDomain "github.com/jeje-gab/projeto-dev/backend/internal/declaration"
	declarationHttp "github.com/jeje-gab/projeto-dev/backend/internal/declaration/delivery/http"
	declarationRepository "github.com/jeje-gab/projeto-dev/backend/internal/declaration/repository"
	declarationUseCase "github.com/jeje-gab/projeto-dev/backend/internal/declaration/usecase"

	userHttp "github.com/jeje-gab/projeto-dev/backend/internal/user/delivery/http"
	userRepository "github.com/jeje-gab/projeto-dev/backend/internal/user/repository"
	userUseCase "github.com/jeje-gab/projeto-dev/backend/internal/user/usecase"

	"github.com/jeje-gab/projeto-dev/backend/pkg/config"
	"github.com/jeje-gab/projeto-dev/backend/pkg/db"
	"github.com/jeje-gab/projeto-dev/backend/pkg/jwt"
	"github.com/jeje-gab/projeto-dev/backend/pkg/logger"
	"github.com/jeje-gab/projeto-dev/backend/pkg/redisx"
	"github.com/jeje-gab/projeto-dev/backend/pkg/s3"
)

func main() {
	_ = godotenv.Load(".env")
	_ = godotenv.Load(filepath.Join("..", "..", ".env"))

	cfg := config.Load()
	logg := logger.New(cfg.Env)

	// ctx raiz que cancela com SIGINT/SIGTERM
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// S3: garante bucket
	if _, err := s3.New(); err != nil {
		log.Fatal("s3 init / ensure bucket:", err)
	}
	log.Printf("[S3] bucket '%s' ok no endpoint %s", os.Getenv("S3_BUCKET"), os.Getenv("S3_ENDPOINT"))

	// DB
	pool, err := db.NewPGXPool(ctx, cfg.DB.DSN)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	log.Printf("[BOOT] usando DB_DSN: %s", maskDSN(cfg.DB.DSN))

	// JWT
	jwtSvc := jwt.NewJWT(cfg.JWT.Secret, 12*time.Hour)

	// Redis
	rdb := redisx.New(cfg.RedisAddr)
	defer rdb.Close()
	publisher := &redisx.StreamPublisher{R: rdb}

	// Repos / Usecases
	authRepo := authRepository.NewRepository(pool)
	userRepo := userRepository.NewRepository(pool)
	declarationRepo := declarationRepository.NewRepository(pool)

	authUC := authUseCase.NewUseCase(authRepo, jwtSvc)
	userUC := userUseCase.NewUseCase(userRepo)
	declarationUC := declarationUseCase.NewUseCase(declarationRepo, publisher)

	// consumer dos resultados do worker (fecha junto com ctx)
	startResultsConsumer(ctx, rdb, declarationRepo, logg)

	// HTTP
	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// CORS GLOBAL
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"http://localhost:5173", "http://127.0.0.1:5173"},
		AllowMethods: []string{
			http.MethodGet, http.MethodPost, http.MethodPut,
			http.MethodDelete, http.MethodOptions,
		},
		AllowHeaders: []string{"Authorization", "Content-Type"},
	}))

	// Rotas
	authHttp.RegisterAuthRoutes(e, authUC)                                           // /api/auth/*
	userHttp.RegisterUserRoutes(e, userUC, jwtSvc.Middleware())                      // /api/users/*
	declarationHttp.RegisterDeclarationRoutes(e, declarationUC, jwtSvc.Middleware()) // /api/declarations/*

	// Start
	go func() {
		if err := e.Start(":" + cfg.HTTP.Port); err != nil && err != http.ErrServerClosed {
			logg.Error("server error", "err", err)
		}
	}()
	logg.Info("server started", "port", cfg.HTTP.Port)

	// espera sinal
	<-ctx.Done()

	// shutdown gracioso
	shCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := e.Shutdown(shCtx); err != nil {
		logg.Error("shutdown error", "err", err)
	}
}

// consumer de resultados (idempotente / recomeça de "0")
func startResultsConsumer(ctx context.Context, rdb *redis.Client, repo declarationDomain.Repository, logg *slog.Logger) {
	const group = "decl-api"
	const consumer = "api-1"

	if err := rdb.XGroupCreateMkStream(ctx, redisx.StreamResults, group, "0").Err(); err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
		logg.Error("xgroup create results", "err", err)
		return
	}

	go func() {
		log.Println("[RESULTS] consumer iniciado")
		for {
			select {
			case <-ctx.Done():
				log.Println("[RESULTS] consumer encerrado")
				return
			default:
			}

			res, err := rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
				Group:    group,
				Consumer: consumer,
				Streams:  []string{redisx.StreamResults, ">"},
				Count:    10,
				Block:    5 * time.Second,
			}).Result()

			if err != nil {
				if err == redis.Nil || ctx.Err() != nil {
					continue
				}
				logg.Error("xreadgroup results", "err", err)
				continue
			}
			if len(res) == 0 {
				continue
			}

			for _, str := range res {
				for _, m := range str.Messages {
					id64, ok := toInt64(m.Values["id"])
					if !ok {
						logg.Error("resultado sem id", "msg", m)
						_ = rdb.XAck(ctx, redisx.StreamResults, group, m.ID).Err()
						continue
					}
					status := strVal(m.Values["status"])
					att := optStr(m.Values["attachment_uuid"])
					s3k := optStr(m.Values["s3_key"])
					furl := optStr(m.Values["file_url"])
					errMsg := optStr(m.Values["error"])

					if err := repo.UpdateOutcome(id64, status, att, s3k, furl, errMsg); err != nil {
						logg.Error("apply outcome", "id", id64, "err", err)
						continue // não dá ACK para reprocessar
					}
					_ = rdb.XAck(ctx, redisx.StreamResults, group, m.ID).Err()
				}
			}
		}
	}()
}

func toInt64(v any) (int64, bool) {
	switch t := v.(type) {
	case string:
		i, err := strconv.ParseInt(t, 10, 64)
		return i, err == nil
	case []byte:
		i, err := strconv.ParseInt(string(t), 10, 64)
		return i, err == nil
	case int64:
		return t, true
	case int:
		return int64(t), true
	case float64:
		return int64(t), true
	default:
		return 0, false
	}
}

func strVal(v any) string {
	switch t := v.(type) {
	case string:
		return t
	case []byte:
		return string(t)
	default:
		return ""
	}
}

func optStr(v any) *string {
	s := strVal(v)
	if s == "" {
		return nil
	}
	return &s
}

func maskDSN(dsn string) string {
	i := strings.Index(dsn, "://")
	if i == -1 {
		return dsn
	}
	at := strings.Index(dsn[i+3:], "@")
	col := strings.Index(dsn[i+3:], ":")
	if at == -1 || col == -1 || col > at {
		return dsn
	}
	prefix := dsn[:i+3]
	rest := dsn[i+3:]
	return prefix + rest[:col] + ":****" + rest[at:]
}
