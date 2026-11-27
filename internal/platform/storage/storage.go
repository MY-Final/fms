package storage

import (
	"context"
	"errors"
	"io"
	"net/url"
	"strings"
	"time"

	appErrors "fms-go/internal/common/errors"
	"fms-go/internal/config"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// Port 是附件的唯一存储抽象，业务代码不得直接依赖 MinIO SDK。
type Port interface {
	Provider() string
	Bucket() string
	Put(ctx context.Context, key string, reader io.Reader, size int64, contentType string) error
	PresignedURL(ctx context.Context, key string, ttl time.Duration, downloadName string) (string, error)
	Delete(ctx context.Context, key string) error
	Compose(ctx context.Context, key string, sourceKeys []string, contentType string) error
}

type Manager struct {
	write      Port
	byProvider map[string]Port
	configured bool
	maxSize    int64
	partSize   int64
	sessionTTL time.Duration
	urlTTL     time.Duration
	extensions []string
}

func NewManager(cfg config.StorageConfig) *Manager {
	manager := &Manager{
		byProvider: map[string]Port{},
		maxSize:    cfg.MaxSize,
		partSize:   cfg.PartSize,
		sessionTTL: cfg.UploadSessionTTL,
		urlTTL:     cfg.URLTTL,
		extensions: cfg.AllowedExtensions,
	}
	if strings.EqualFold(cfg.Provider, "MINIO") {
		port, err := newMinioPort(cfg.MinIO)
		if err == nil && port != nil {
			manager.write = port
			manager.byProvider["MINIO"] = port
			manager.configured = port.Configured()
		}
	}
	return manager
}

func (m *Manager) Configured() bool            { return m.configured }
func (m *Manager) MaxSize() int64              { return m.maxSize }
func (m *Manager) PartSize() int64             { return m.partSize }
func (m *Manager) SessionTTL() time.Duration   { return m.sessionTTL }
func (m *Manager) URLTTL() time.Duration       { return m.urlTTL }
func (m *Manager) AllowedExtensions() []string { return m.extensions }

// ForWrite 用于新上传；未配置 MinIO 时返回 2908，但应用本身照常启动。
func (m *Manager) ForWrite() (Port, error) {
	if m.write == nil || !m.configured {
		return nil, appErrors.New(appErrors.StorageNotConfigured)
	}
	return m.write, nil
}

func (m *Manager) ForProvider(name string) (Port, error) {
	port, ok := m.byProvider[strings.ToUpper(strings.TrimSpace(name))]
	if !ok || port == nil {
		return nil, appErrors.New(appErrors.StorageProviderUnsupported)
	}
	return port, nil
}

type minioPort struct {
	client     *minio.Client
	bucket     string
	configured bool
}

func newMinioPort(cfg config.MinIOConfig) (*minioPort, error) {
	endpoint := strings.TrimSpace(cfg.Endpoint)
	if endpoint == "" {
		return nil, errors.New("minio endpoint is empty")
	}
	secure := cfg.UseSSL || strings.HasPrefix(strings.ToLower(endpoint), "https://")
	endpoint = strings.TrimPrefix(strings.TrimPrefix(endpoint, "http://"), "https://")
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: secure,
		Region: cfg.Region,
	})
	if err != nil {
		return nil, err
	}
	port := &minioPort{
		client:     client,
		bucket:     cfg.Bucket,
		configured: cfg.AccessKey != "" && cfg.SecretKey != "",
	}
	if port.configured && cfg.AutoCreateBucket {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		exists, err := client.BucketExists(ctx, cfg.Bucket)
		if err == nil && !exists {
			_ = client.MakeBucket(ctx, cfg.Bucket, minio.MakeBucketOptions{Region: cfg.Region})
		}
	}
	return port, nil
}

func (p *minioPort) Configured() bool { return p.configured }
func (p *minioPort) Provider() string { return "MINIO" }
func (p *minioPort) Bucket() string   { return p.bucket }

func (p *minioPort) Put(ctx context.Context, key string, reader io.Reader, size int64, contentType string) error {
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	_, err := p.client.PutObject(ctx, p.bucket, key, reader, size, minio.PutObjectOptions{ContentType: contentType})
	if err != nil {
		return appErrors.New(appErrors.StorageUploadFailed)
	}
	return nil
}

func (p *minioPort) PresignedURL(ctx context.Context, key string, ttl time.Duration, downloadName string) (string, error) {
	params := url.Values{}
	if downloadName != "" {
		params.Set("response-content-disposition", "attachment; filename=\""+downloadName+"\"")
	}
	u, err := p.client.PresignedGetObject(ctx, p.bucket, key, ttl, params)
	if err != nil {
		return "", appErrors.New(appErrors.StorageURLFailed)
	}
	return u.String(), nil
}

func (p *minioPort) Delete(ctx context.Context, key string) error {
	err := p.client.RemoveObject(ctx, p.bucket, key, minio.RemoveObjectOptions{})
	if err != nil {
		return appErrors.New(appErrors.StorageDeleteFailed)
	}
	return nil
}

func (p *minioPort) Compose(ctx context.Context, key string, sourceKeys []string, contentType string) error {
	sources := make([]minio.CopySrcOptions, 0, len(sourceKeys))
	for _, source := range sourceKeys {
		sources = append(sources, minio.CopySrcOptions{Bucket: p.bucket, Object: source})
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	dest := minio.CopyDestOptions{Bucket: p.bucket, Object: key, ContentType: contentType, ReplaceMetadata: true}
	_, err := p.client.ComposeObject(ctx, dest, sources...)
	if err != nil {
		return appErrors.New(appErrors.StorageUploadFailed)
	}
	return nil
}
