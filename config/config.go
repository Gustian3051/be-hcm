package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	AppPort        string
	AppEnv         string
	Timezone       string
	AllowedOrigins []string
	// TrustedProxies lists the reverse proxies whose forwarding headers are honoured.
	TrustedProxies []string
	// PublicRateLimit is the number of unauthenticated POSTs per IP, route and minute.
	PublicRateLimit int

	JwtSecret      string
	JWTSecretBytes []byte
	EncryptionKey  string
	EncryptionKeyB []byte

	DBHost string
	DBPort string
	DBUser string
	DBPass string
	DBName string
	DBSSL  string

	RedisAddr string
	RedisHost string
	RedisPort string
	RedisPass string

	MinioEndpoint  string
	MinioAccess    string
	MinioSecret    string
	MinioBucket    string
	MinioPublicURL string
	MinioUseSSL    bool

	SMTPHost string
	SMTPPort string
	SMTPUser string
	SMTPPass string

	ResetPasswordBaseURL string
	FirebasePath         string
}

var Cfg Config

func LoadConfig(envFilePath ...string) error {
	setDefaults()
	viper.SetConfigType("env")
	viper.AutomaticEnv()

	configPath := ".env"
	if len(envFilePath) > 0 && strings.TrimSpace(envFilePath[0]) != "" {
		configPath = envFilePath[0]
	} else if strings.EqualFold(os.Getenv("APP_ENV"), "production") {
		configPath = ".env.prod"
	}
	viper.SetConfigFile(configPath)

	if err := viper.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("read configuration: %w", err)
		}
	}

	jwtSecret := strings.TrimSpace(viper.GetString("JWT_SECRET"))
	jwtKey, err := decodeSecret(jwtSecret)
	if err != nil {
		return fmt.Errorf("JWT_SECRET: %w", err)
	}
	if len(jwtKey) < 32 {
		return fmt.Errorf("JWT_SECRET must contain at least 32 bytes")
	}

	encryptionSecret := strings.TrimSpace(viper.GetString("ENCRYPT_KEY"))
	encryptionKey, err := decodeSecret(encryptionSecret)
	if err != nil {
		return fmt.Errorf("ENCRYPT_KEY: %w", err)
	}
	if !isValidAESKeyLen(len(encryptionKey)) {
		return fmt.Errorf("ENCRYPT_KEY must contain 16, 24, or 32 bytes")
	}

	Cfg = Config{
		AppEnv:          strings.ToLower(strings.TrimSpace(viper.GetString("APP_ENV"))),
		AppPort:         strings.TrimPrefix(strings.TrimSpace(viper.GetString("APP_PORT")), ":"),
		Timezone:        strings.TrimSpace(viper.GetString("TIMEZONE")),
		AllowedOrigins:  splitCSV(viper.GetString("CORS_ALLOWED_ORIGINS")),
		TrustedProxies:  splitCSV(viper.GetString("TRUSTED_PROXIES")),
		PublicRateLimit: viper.GetInt("PUBLIC_RATE_LIMIT_PER_MINUTE"),

		JwtSecret:      jwtSecret,
		JWTSecretBytes: jwtKey,
		EncryptionKey:  encryptionSecret,
		EncryptionKeyB: encryptionKey,

		DBHost: strings.TrimSpace(viper.GetString("DB_HOST")),
		DBPort: strings.TrimSpace(viper.GetString("DB_PORT")),
		DBUser: strings.TrimSpace(viper.GetString("DB_USER")),
		DBPass: viper.GetString("DB_PASSWORD"),
		DBName: strings.TrimSpace(viper.GetString("DB_NAME")),
		DBSSL:  strings.TrimSpace(viper.GetString("DB_SSLMODE")),

		RedisHost: strings.TrimSpace(viper.GetString("REDIS_HOST")),
		RedisPort: strings.TrimSpace(viper.GetString("REDIS_PORT")),
		RedisPass: viper.GetString("REDIS_PASSWORD"),

		MinioEndpoint:  strings.TrimSpace(viper.GetString("RUSTFS_ENDPOINT")),
		MinioAccess:    strings.TrimSpace(viper.GetString("RUSTFS_ACCESS_KEY")),
		MinioSecret:    viper.GetString("RUSTFS_SECRET_KEY"),
		MinioBucket:    strings.TrimSpace(viper.GetString("RUSTFS_BUCKET_NAME")),
		MinioPublicURL: strings.TrimRight(strings.TrimSpace(viper.GetString("RUSTFS_PUBLIC_URL")), "/"),
		MinioUseSSL:    viper.GetBool("RUSTFS_USE_SSL"),

		SMTPHost: strings.TrimSpace(viper.GetString("SMTP_HOST")),
		SMTPPort: strings.TrimSpace(viper.GetString("SMTP_PORT")),
		SMTPUser: strings.TrimSpace(viper.GetString("SMTP_USER")),
		SMTPPass: viper.GetString("SMTP_PASS"),

		ResetPasswordBaseURL: strings.TrimRight(strings.TrimSpace(viper.GetString("RESET_PASSWORD_BASE_URL")), "/"),
		FirebasePath:         strings.TrimSpace(viper.GetString("FIREBASE_PATH_FILE")),
	}
	Cfg.RedisAddr = Cfg.RedisHost + ":" + Cfg.RedisPort

	if err := Cfg.validate(); err != nil {
		return err
	}
	return nil
}

func setDefaults() {
	viper.SetDefault("APP_ENV", "development")
	viper.SetDefault("APP_PORT", "9090")
	viper.SetDefault("TIMEZONE", "Asia/Jakarta")
	viper.SetDefault("CORS_ALLOWED_ORIGINS", "http://localhost:5173")
	viper.SetDefault("PUBLIC_RATE_LIMIT_PER_MINUTE", 60)
	viper.SetDefault("DB_PORT", "5432")
	viper.SetDefault("DB_SSLMODE", "disable")
	viper.SetDefault("REDIS_HOST", "localhost")
	viper.SetDefault("REDIS_PORT", "6379")
	viper.SetDefault("RUSTFS_USE_SSL", false)
}

func (c Config) validate() error {
	required := map[string]string{
		"APP_PORT":                c.AppPort,
		"TIMEZONE":                c.Timezone,
		"DB_HOST":                 c.DBHost,
		"DB_PORT":                 c.DBPort,
		"DB_USER":                 c.DBUser,
		"DB_NAME":                 c.DBName,
		"REDIS_HOST":              c.RedisHost,
		"REDIS_PORT":              c.RedisPort,
		"RUSTFS_ENDPOINT":         c.MinioEndpoint,
		"RUSTFS_ACCESS_KEY":       c.MinioAccess,
		"RUSTFS_SECRET_KEY":       c.MinioSecret,
		"RUSTFS_BUCKET_NAME":      c.MinioBucket,
		"RUSTFS_PUBLIC_URL":       c.MinioPublicURL,
		"SMTP_HOST":               c.SMTPHost,
		"SMTP_PORT":               c.SMTPPort,
		"SMTP_USER":               c.SMTPUser,
		"SMTP_PASS":               c.SMTPPass,
		"RESET_PASSWORD_BASE_URL": c.ResetPasswordBaseURL,
		"FIREBASE_PATH_FILE":      c.FirebasePath,
	}

	var missing []string
	for key, value := range required {
		if strings.TrimSpace(value) == "" {
			missing = append(missing, key)
		}
	}
	if len(c.AllowedOrigins) == 0 {
		missing = append(missing, "CORS_ALLOWED_ORIGINS")
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("missing required configuration: %s", strings.Join(missing, ", "))
	}
	return nil
}

func decodeSecret(value string) ([]byte, error) {
	if value == "" {
		return nil, errors.New("value is required")
	}

	decoded, err := base64.StdEncoding.DecodeString(value)
	if err == nil && len(decoded) > 0 {
		return decoded, nil
	}
	return []byte(value), nil
}

func isValidAESKeyLen(length int) bool {
	return length == 16 || length == 24 || length == 32
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}
