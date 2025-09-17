package main

import (
	"bytes"
	"context"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"

	"github.com/google/uuid"
	"github.com/jeje-gab/projeto-dev/backend/pkg/redisx"
	"github.com/jeje-gab/projeto-dev/backend/pkg/s3"
)

const (
	group    = "decl-workers"
	consumer = "worker-1"
)

func main() {
	_ = godotenv.Load(".env")
	_ = godotenv.Load(filepath.Join("..", "..", ".env"))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		ch := make(chan os.Signal, 1)
		signal.Notify(ch, os.Interrupt, syscall.SIGTERM)
		<-ch
		cancel()
	}()

	// Redis (com senha via REDIS_PASSWORD)
	rdb := redisx.New(os.Getenv("REDIS_ADDR"))
	defer rdb.Close()

	// Cria o grupo no stream de pedidos: "0" para ler desde o início (se houver)
	if err := rdb.XGroupCreateMkStream(ctx, redisx.StreamDeclarations, group, "0").Err(); err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
		log.Fatal("xgroup create:", err)
	}

	// S3
	s3c, err := s3.New()
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("[WORKER] iniciado | req-stream=%s group=%s redis=%s", redisx.StreamDeclarations, group, os.Getenv("REDIS_ADDR"))

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		res, err := rdb.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group:    group,
			Consumer: consumer,
			Streams:  []string{redisx.StreamDeclarations, ">"},
			Count:    1,
			Block:    5 * time.Second,
		}).Result()

		if err != nil {
			if err == redis.Nil || ctx.Err() != nil {
				continue
			}
			log.Println("xreadgroup:", err)
			continue
		}
		if len(res) == 0 {
			continue
		}

		for _, str := range res {
			for _, msg := range str.Messages {
				id64, ok := toInt64(msg.Values["id"])
				if !ok {
					log.Println("mensagem com id inválido:", msg.ID, msg.Values["id"])
					_ = rdb.XAck(ctx, redisx.StreamDeclarations, group, msg.ID).Err()
					continue
				}

				// gera “PDF” e sobe no S3
				att := uuid.New().String()
				body := []byte("Declaracao gerada. ID=" + strconv.FormatInt(id64, 10) + " UUID=" + att)
				key := "declarations/" + strconv.FormatInt(id64, 10) + ".pdf"

				url, upErr := s3c.Put(ctx, key, bytes.NewReader(body), int64(len(body)), "application/pdf")
				if upErr != nil {
					log.Println("upload s3 erro:", upErr)
					// publica resultado de erro
					_, _ = rdb.XAdd(ctx, &redis.XAddArgs{
						Stream: redisx.StreamResults,
						Values: map[string]any{
							"id":     id64,
							"status": "ERRO",
							"error":  upErr.Error(),
						},
					}).Result()
					_ = rdb.XAck(ctx, redisx.StreamDeclarations, group, msg.ID).Err()
					continue
				}

				// publica resultado de sucesso
				_, _ = rdb.XAdd(ctx, &redis.XAddArgs{
					Stream: redisx.StreamResults,
					Values: map[string]any{
						"id":              id64,
						"status":          "CONCLUIDA",
						"attachment_uuid": att,
						"s3_key":          key,
						"file_url":        url,
					},
				}).Result()

				// ACK do pedido
				_ = rdb.XAck(ctx, redisx.StreamDeclarations, group, msg.ID).Err()
			}
		}
	}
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
