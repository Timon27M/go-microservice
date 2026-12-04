package services

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// AuditEntry — запись журнала операций, которую кладём в S3.
type AuditEntry struct {
	Timestamp time.Time `json:"timestamp"`
	Action    string    `json:"action"`      // CREATE / UPDATE / DELETE
	UserID    int       `json:"user_id"`
	UserName  string    `json:"user_name,omitempty"`
	UserEmail string    `json:"user_email,omitempty"`
}

type IntegrationService struct {
	client *minio.Client
	bucket string
}

func NewIntegrationService() (*IntegrationService, error) {
	endpoint := os.Getenv("S3_ENDPOINT")
	if endpoint == "" {
		log.Println("[S3] S3_ENDPOINT not set — S3 integration disabled")
		return nil, nil // nil-сервис = интеграция выключена
	}

	accessKey := getEnv("S3_ACCESS_KEY", "minioadmin")
	secretKey := getEnv("S3_SECRET_KEY", "minioadmin")
	bucket := getEnv("S3_BUCKET", "audit-log")
	useSSL := getEnv("S3_USE_SSL", "false") == "true"

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("minio client init: %w", err)
	}

	svc := &IntegrationService{client: client, bucket: bucket}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	exists, err := client.BucketExists(ctx, bucket)
	if err != nil {
		return nil, fmt.Errorf("check bucket: %w", err)
	}
	if !exists {
		if err := client.MakeBucket(ctx, bucket, minio.MakeBucketOptions{}); err != nil {
			return nil, fmt.Errorf("create bucket: %w", err)
		}
		log.Printf("[S3] bucket %q created", bucket)
	} else {
		log.Printf("[S3] bucket %q already exists", bucket)
	}

	log.Printf("[S3] integration initialized: endpoint=%s bucket=%s ssl=%v", endpoint, bucket, useSSL)
	return svc, nil
}

func (s *IntegrationService) WriteAuditAsync(entry AuditEntry) {
	if s == nil {
		return 
	}

	e := entry

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		now := e.Timestamp
		if now.IsZero() {
			now = time.Now().UTC()
		}
		objectName := fmt.Sprintf("audit/%s/%s_%d_%d.json",
			now.Format("2006/01/02"),
			e.Action,
			e.UserID,
			now.UnixNano(),
		)

		body, err := json.Marshal(e)
		if err != nil {
			log.Printf("[S3] marshal audit entry: %v", err)
			return
		}

		_, err = s.client.PutObject(ctx, s.bucket, objectName,
			bytes.NewReader(body), int64(len(body)),
			minio.PutObjectOptions{ContentType: "application/json"},
		)
		if err != nil {
			log.Printf("[S3] put object %s: %v", objectName, err)
			return
		}
		log.Printf("[S3] audit written: %s (%d bytes)", objectName, len(body))
	}()
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}