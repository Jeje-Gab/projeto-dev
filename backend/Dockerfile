# ---------- build ----------
FROM golang:1.24-alpine AS build
WORKDIR /src
RUN apk add --no-cache git ca-certificates

# cache de deps
COPY go.mod go.sum ./
RUN go mod download

# código
COPY . .

# binários (server e worker)
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/server ./cmd/server
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/worker ./cmd/worker

# ---------- runtime ----------
FROM alpine:3.20
RUN adduser -D -u 10001 app && apk add --no-cache ca-certificates
USER app
WORKDIR /app

COPY --from=build /out/server /app/server
COPY --from=build /out/worker /app/worker

EXPOSE 8080
CMD ["/app/server"]
