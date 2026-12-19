// Package config lê a configuração do processo a partir de variáveis de ambiente.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// devAuthSecret só vale em local e test; ValidateAuth barra o resto.
const devAuthSecret = "bora-local-inseguro-nao-use-em-producao"

// Config reúne tudo o que a API e o worker precisam para subir.
type Config struct {
	Env             string
	Version         string
	HTTPAddr        string
	DatabaseURL     string
	RedisURL        string
	RabbitMQURL     string
	LogLevel        string
	LogFormat       string
	ShutdownTimeout time.Duration
	Auth            Auth
	SMTP            SMTP
	Catalog         Catalog
}

// Auth configura o login (módulo identity).
type Auth struct {
	// Secret assina os tokens de acesso e protege os códigos de login.
	Secret string
	// GoogleClientIDs e AppleClientIDs são os públicos (aud) aceitos no ID token.
	// Lista vazia desliga o provedor.
	GoogleClientIDs []string
	AppleClientIDs  []string
	// OTPPerIPHour limita os envios de código por IP a cada hora.
	OTPPerIPHour int
	// AdminEmails são as contas com acesso ao painel (P-19).
	AdminEmails []string
}

// Catalog configura a carga do catálogo (módulo catalog, usada só pelo worker).
type Catalog struct {
	// AnthropicAPIKey liga a geração com o Claude. Vazia, a carga usa a amostra do repositório.
	AnthropicAPIKey string
	Model           string
	Effort          string
	// UserAgent identifica o Bora para a Wikipedia e o Wikimedia Commons.
	UserAgent string
	// Bancos de fotos opcionais; o Wikimedia Commons não precisa de chave.
	UnsplashKey, PexelsKey string
}

// SMTP configura o envio de e-mail (módulo notifications).
type SMTP struct {
	Addr, From, Username, Password string
}

// Load monta a Config com padrões que batem com o Docker Compose local.
func Load(defaultAddr string) (Config, error) {
	c := Config{
		Env:         get("BORA_ENV", "local"),
		Version:     get("BORA_VERSION", "dev"),
		HTTPAddr:    get("HTTP_ADDR", defaultAddr),
		DatabaseURL: get("DATABASE_URL", "postgres://bora:bora@localhost:5432/bora?sslmode=disable"),
		RedisURL:    get("REDIS_URL", "redis://localhost:6379/0"),
		RabbitMQURL: get("RABBITMQ_URL", "amqp://bora:bora@localhost:5672/"),
		LogLevel:    get("LOG_LEVEL", "info"),
		LogFormat:   get("LOG_FORMAT", "text"),
	}
	c.Auth = Auth{
		Secret:          get("AUTH_SECRET", devAuthSecret),
		GoogleClientIDs: list("GOOGLE_CLIENT_IDS", ""),
		AppleClientIDs:  list("APPLE_CLIENT_IDS", "app.bora.mobile"),
		AdminEmails:     list("ADMIN_EMAILS", ""),
	}
	c.Catalog = Catalog{
		AnthropicAPIKey: get("ANTHROPIC_API_KEY", ""),
		Model:           get("CATALOG_MODEL", "claude-opus-5-5"),
		Effort:          get("CATALOG_EFFORT", "medium"),
		UserAgent:       get("CATALOG_USER_AGENT", "bora-catalog/0.1"),
		UnsplashKey:     get("UNSPLASH_ACCESS_KEY", ""),
		PexelsKey:       get("PEXELS_API_KEY", ""),
	}
	c.SMTP = SMTP{
		Addr:     get("SMTP_ADDR", "localhost:1025"),
		From:     get("SMTP_FROM", "Bora <nao-responda@bora.local>"),
		Username: get("SMTP_USERNAME", ""),
		Password: get("SMTP_PASSWORD", ""),
	}
	n, err := strconv.Atoi(get("OTP_PER_IP_HOUR", "5"))
	if err != nil || n < 1 {
		return Config{}, errors.New("OTP_PER_IP_HOUR deve ser um inteiro positivo")
	}
	c.Auth.OTPPerIPHour = n
	d, err := time.ParseDuration(get("SHUTDOWN_TIMEOUT", "15s"))
	if err != nil {
		return Config{}, fmt.Errorf("SHUTDOWN_TIMEOUT inválido: %w", err)
	}
	c.ShutdownTimeout = d
	if !c.isDev() && c.LogFormat == "text" {
		c.LogFormat = "json"
	}
	return c, nil
}

// ValidateAuth impede a API de subir fora do ambiente local com segredo fraco ou padrão.
func (c Config) ValidateAuth() error {
	if c.isDev() {
		return nil
	}
	if c.Auth.Secret == devAuthSecret || len(c.Auth.Secret) < 32 {
		return errors.New("defina AUTH_SECRET com pelo menos 32 caracteres aleatórios (ex.: openssl rand -base64 48)")
	}
	return nil
}

func (c Config) isDev() bool { return c.Env == "local" || c.Env == "test" }

// list lê uma lista separada por vírgulas.
func list(key, fallback string) []string {
	var out []string
	for _, v := range strings.Split(get(key, fallback), ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func get(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
