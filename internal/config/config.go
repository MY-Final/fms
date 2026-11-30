package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config 是服务的全部运行配置。所有默认值与旧 Spring Boot 配置保持一致。
type Config struct {
	AppName    string
	Port       string
	Env        string
	Timezone   string
	MySQL      MySQLConfig
	Redis      RedisConfig
	Storage    StorageConfig
	Snowflake  SnowflakeConfig
	CORSOrigin    string
	TokenTTL      time.Duration
	EncryptionKey string
	// 数据保留期（天），0 表示不自动清理
	LogRetentionDays     int
	RecycleRetentionDays int
}

type MySQLConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Database string
	Params   string
}

func (m MySQLConfig) DSN() string {
	params := m.Params
	if params == "" {
		params = "charset=utf8mb4&parseTime=true&loc=Asia%2FShanghai&multiStatements=true&collation=utf8mb4_general_ci"
	} else if !strings.Contains(params, "multiStatements") {
		params += "&multiStatements=true"
	}
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?%s", m.User, m.Password, m.Host, m.Port, m.Database, params)
}

type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

func (r RedisConfig) Addr() string { return r.Host + ":" + r.Port }

type StorageConfig struct {
	Provider          string
	MaxSize           int64
	PartSize          int64
	UploadSessionTTL  time.Duration
	URLTTL            time.Duration
	AllowedExtensions []string
	MinIO             MinIOConfig
}

type MinIOConfig struct {
	Endpoint         string
	AccessKey        string
	SecretKey        string
	Bucket           string
	Region           string
	AutoCreateBucket bool
	UseSSL           bool
}

type SnowflakeConfig struct {
	WorkerID     int64
	DatacenterID int64
}

func Load() (*Config, error) {
	_ = godotenvLoad()
	timezone := env("TZ", "Asia/Shanghai")
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		loc = time.FixedZone("CST", 8*3600)
	}
	time.Local = loc

	cfg := &Config{
		AppName:    env("APP_NAME", "fms"),
		Port:       env("PORT", "8080"),
		Env:        env("APP_ENV", "dev"),
		Timezone:   timezone,
		CORSOrigin:    env("FMS_CORS_ORIGIN", "http://localhost:5173"),
		TokenTTL:      durationEnv("FMS_TOKEN_TTL", 30*24*time.Hour),
		EncryptionKey: env("FMS_ENCRYPTION_KEY", env("FMS_SECRET_KEY", "fms-default-aes-key-"+env("MYSQL_PASSWORD", "root"))),
		LogRetentionDays:     intEnv("LOG_RETENTION_DAYS", 0),
		RecycleRetentionDays: intEnv("RECYCLE_RETENTION_DAYS", 0),
		MySQL: MySQLConfig{
			Host:     env("MYSQL_HOST", "127.0.0.1"),
			Port:     env("MYSQL_PORT", "3306"),
			User:     env("MYSQL_USER", "root"),
			Password: env("MYSQL_PASSWORD", "root"),
			Database: env("MYSQL_DATABASE", "fms"),
			Params:   env("MYSQL_PARAMS", ""),
		},
		Redis: RedisConfig{
			Host:     env("REDIS_HOST", "127.0.0.1"),
			Port:     env("REDIS_PORT", "6379"),
			Password: env("REDIS_PASSWORD", ""),
			DB:       intEnv("REDIS_DB", 1),
		},
		Snowflake: SnowflakeConfig{
			WorkerID:     int64(intEnv("SNOWFLAKE_WORKER_ID", 1)),
			DatacenterID: int64(intEnv("SNOWFLAKE_DATACENTER_ID", 1)),
		},
		Storage: StorageConfig{
			Provider:         strings.ToUpper(env("FMS_STORAGE_PROVIDER", "MINIO")),
			MaxSize:          int64(intEnv("FMS_STORAGE_MAX_SIZE_MB", 2048)) * 1024 * 1024,
			PartSize:         int64(intEnv("FMS_STORAGE_PART_SIZE_MB", 5)) * 1024 * 1024,
			UploadSessionTTL: durationEnv("FMS_STORAGE_SESSION_TTL", 24*time.Hour),
			URLTTL:           durationEnv("FMS_STORAGE_URL_TTL", 30*time.Minute),
			AllowedExtensions: splitCSV(env("FMS_STORAGE_ALLOWED_EXTENSIONS",
				"jpg,jpeg,png,webp,gif,pdf,doc,docx,xls,xlsx,ppt,pptx,zip,txt,md")),
			MinIO: MinIOConfig{
				Endpoint:         env("FMS_STORAGE_MINIO_ENDPOINT", "http://127.0.0.1:9000"),
				AccessKey:        env("FMS_STORAGE_MINIO_ACCESS_KEY", ""),
				SecretKey:        env("FMS_STORAGE_MINIO_SECRET_KEY", ""),
				Bucket:           env("FMS_STORAGE_MINIO_BUCKET", "fms-attachments"),
				Region:           env("FMS_STORAGE_MINIO_REGION", "us-east-1"),
				AutoCreateBucket: boolEnv("FMS_STORAGE_MINIO_AUTO_CREATE_BUCKET", true),
				UseSSL:           boolEnv("FMS_STORAGE_MINIO_USE_SSL", false),
			},
		},
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && strings.TrimSpace(v) != "" {
		return strings.TrimSpace(v)
	}
	return fallback
}

func intEnv(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
			return n
		}
	}
	return fallback
}

func boolEnv(key string, fallback bool) bool {
	if v, ok := os.LookupEnv(key); ok {
		if b, err := strconv.ParseBool(strings.TrimSpace(v)); err == nil {
			return b
		}
	}
	return fallback
}

func durationEnv(key string, fallback time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok {
		if d, err := time.ParseDuration(strings.TrimSpace(v)); err == nil {
			return d
		}
	}
	return fallback
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(strings.ToLower(p)); p != "" {
			out = append(out, p)
		}
	}
	return out
}
