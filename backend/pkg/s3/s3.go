package s3

import (
	"context"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Client struct {
	mc            *minio.Client
	bucket        string
	baseURL       string // ex.: http://minio:9000 (sem / final)
	publicBaseURL string // ex.: http://localhost:9000 (para o browser)
}

func New() (*Client, error) {
	endpointRaw := os.Getenv("S3_ENDPOINT") // ex.: http://127.0.0.1:9000
	accessKey := os.Getenv("S3_ACCESS_KEY")
	secretKey := os.Getenv("S3_SECRET_KEY")
	region := os.Getenv("S3_REGION")
	bucket := os.Getenv("S3_BUCKET")
	if bucket == "" {
		bucket = "declaracoes"
	}

	useSSL := strings.EqualFold(os.Getenv("S3_USE_SSL"), "true")

	// Normaliza endpoint (sem path e sem barra final)
	baseURL := endpointRaw
	hostPort := endpointRaw
	if strings.HasPrefix(endpointRaw, "http://") || strings.HasPrefix(endpointRaw, "https://") {
		u, err := url.Parse(endpointRaw)
		if err != nil {
			return nil, fmt.Errorf("S3_ENDPOINT inválido: %w", err)
		}
		u.Path = "" // remove qualquer path (/minio, /foo, etc)
		baseURL = strings.TrimRight(u.String(), "/")
		hostPort = u.Host
		if u.Scheme == "https" {
			useSSL = true
		}
	} else {
		if useSSL {
			baseURL = "https://" + endpointRaw
		} else {
			baseURL = "http://" + endpointRaw
		}
		hostPort = endpointRaw
	}
	baseURL = strings.TrimRight(baseURL, "/")

	// Cria client
	mc, err := minio.New(hostPort, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
		Region: region,
	})
	if err != nil {
		return nil, err
	}

	// Garante bucket
	ctx := context.Background()
	exists, err := mc.BucketExists(ctx, bucket)
	if err != nil {
		return nil, err
	}
	if !exists {
		if err := mc.MakeBucket(ctx, bucket, minio.MakeBucketOptions{Region: region}); err != nil {
			return nil, err
		}
	}

	// (Opcional) base pública para montar a URL que o navegador acessa
	public := strings.TrimRight(os.Getenv("S3_PUBLIC_BASE_URL"), "/")
	if public != "" && !strings.HasPrefix(public, "http") {
		if useSSL {
			public = "https://" + public
		} else {
			public = "http://" + public
		}
	}

	return &Client{
		mc:            mc,
		bucket:        bucket,
		baseURL:       baseURL,
		publicBaseURL: public,
	}, nil
}

// Put faz upload e retorna uma URL path-style: http(s)://host:port/bucket/key
func (c *Client) Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) (string, error) {
	_, err := c.mc.PutObject(ctx, c.bucket, key, r, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	if err != nil {
		return "", err
	}
	base := c.baseURL
	if c.publicBaseURL != "" {
		base = c.publicBaseURL
	}
	return fmt.Sprintf("%s/%s/%s", base, c.bucket, key), nil
}
