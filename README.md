# Sistema de Solicitação de Declarações Acadêmicas

Aplicação full-stack para gerenciar pedidos de declarações (matrícula, conclusão, frequência).
O backend é Go + Echo + PostgreSQL + Redis Streams + MinIO (S3), com auth JWT.
O processamento de declarações é assíncrono via Redis Streams e worker separado.
Frontend em React + TypeScript (Vite) e CSS puro.

# 🧱 Stack

Backend: Go (Echo), PGX (Postgres), JWT, Redis Streams, MinIO (S3)

Worker: Go (consome stream, gera arquivo, sobe no S3, publica resultado)

DB: PostgreSQL (schema project)

Cache/Queue: Redis 7 (Streams)

Storage: MinIO (compatível com S3)

Frontend: React + TS (Vite), CSS puro

Infra: Docker e docker-compose

# ✨ Funcionalidades

Autenticação (sign up / login) com JWT
CRUD de usuários
CRUD de declarações, com filtros:
- por tipo (matricula|conclusao|frequencia)
- por mês (YYYY-MM)
Processamento assíncrono de pedidos:
- API cria a solicitação → marca PROCESSANDO e publica no stream declarations:requests
- Worker gera “PDF” (placeholder), salva no S3/MinIO e publica resultado em declarations:results
- Server consome declarations:results e atualiza a solicitação no DB (status/URL)

backend/
├── cmd/
│   ├── server/   # API HTTP (Echo) + consumer de resultados
│   └── worker/   # worker que processa declarações
├── internal/
│   ├── auth/         # signup/login
│   ├── user/         # CRUD de usuários
│   └── declaration/  # declarações (delivery/repository/usecase)
├── pkg/
│   ├── config/  # env vars
│   ├── db/      # PGX pool
│   ├── jwt/     # service JWT
│   ├── logger/  # slog
│   ├── redisx/  # publisher + nomes de streams
│   └── s3/      # cliente S3 (MinIO)
└── migrations/
└── 01_init.sql




# 🐳 Subindo com Docker

## Pré-requisitos: Docker e docker-compose.

docker compose up --build


# ▶️ Rodando sem Docker (dev)

## Backend:
```
cd backend
cp .env.example .env  # (se houver) ou crie o seu
go mod tidy
go run ./cmd/server
# em outro terminal:
go run ./cmd/worker
```

## Frontend:
```
cd frontend
npm ci
npm run dev

```