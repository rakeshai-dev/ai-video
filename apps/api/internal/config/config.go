package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const devFallbackVaultKey = "animora-dev-aes256-gcm-account-vault-secret-2026"

type Config struct {
	Port                  string
	Env                   string
	RepoRoot              string
	WebRoot               string
	EngineRoot            string
	DBPath                string
	RendersDir            string
	GeminiAPIKey          string
	NvidiaAPIKey          string
	GroqAPIKey            string
	ElevenLabsAPIKey      string
	MetaAppID             string
	MetaAppSecret         string
	MetaConfigID          string
	GoogleClientID        string
	GoogleClientSecret    string
	CloudinaryCloudName   string
	CloudinaryAPIKey      string
	CloudinaryAPISecret   string
	StripeSecretKey       string
	ResendAPIKey          string
	EmailFrom             string
	VaultEncryptionSecret string
	AppURL                string
	AllowedOrigins        []string
	MaxConcurrentRenders  int
}

func Load() *Config {
	cwd, _ := os.Getwd()
	repoRoot := resolveRepoRoot(cwd)
	webRoot := filepath.Join(repoRoot, "apps", "web")

	// Load .env.local and .env from apps/web and repo root (without overwriting explicit OS env vars)
	loadDotEnvFile(filepath.Join(webRoot, ".env.local"))
	loadDotEnvFile(filepath.Join(webRoot, ".env"))
	loadDotEnvFile(filepath.Join(repoRoot, ".env.local"))
	loadDotEnvFile(filepath.Join(repoRoot, ".env"))

	port := getEnv("GO_API_PORT", getEnv("PORT", "8080"))
	env := getEnv("GO_ENV", getEnv("NODE_ENV", "development"))

	dbPath := os.Getenv("ANIMORA_DB_PATH")
	if dbPath == "" {
		dbPath = filepath.Join(webRoot, "data", "animora-studio.sqlite")
	} else if !filepath.IsAbs(dbPath) {
		dbPath = filepath.Join(repoRoot, dbPath)
	}

	rendersDir := filepath.Join(webRoot, "data", "renders")
	_ = os.MkdirAll(rendersDir, 0755)

	vaultKey := strings.TrimSpace(os.Getenv("ACCOUNT_VAULT_KEY"))
	if vaultKey == "" {
		vaultKey = strings.TrimSpace(os.Getenv("IG_TOKEN_ENCRYPTION_KEY"))
	}
	if vaultKey == "" {
		vaultKey = strings.TrimSpace(os.Getenv("TOKEN_ENCRYPTION_KEY"))
	}
	if vaultKey == "" {
		vaultKey = devFallbackVaultKey
	}

	appURL := strings.TrimRight(getEnv("NEXT_PUBLIC_APP_URL", getEnv("APP_URL", "http://localhost:3010")), "/")
	allowedOrigins := parseAllowedOrigins(os.Getenv("ALLOWED_ORIGINS"), appURL)

	maxRenders := 2
	if rawMax := strings.TrimSpace(os.Getenv("MAX_CONCURRENT_RENDERS")); rawMax != "" {
		if parsed, err := strconv.Atoi(rawMax); err == nil && parsed >= 1 && parsed <= 8 {
			maxRenders = parsed
		}
	}

	return &Config{
		Port:                  port,
		Env:                   env,
		RepoRoot:              repoRoot,
		WebRoot:               webRoot,
		EngineRoot:            filepath.Join(repoRoot, "packages", "video-engine"),
		DBPath:                dbPath,
		RendersDir:            rendersDir,
		GeminiAPIKey:          os.Getenv("GEMINI_API_KEY"),
		NvidiaAPIKey:          os.Getenv("NVIDIA_API_KEY"),
		GroqAPIKey:            os.Getenv("GROQ_API_KEY"),
		ElevenLabsAPIKey:      os.Getenv("ELEVENLABS_API_KEY"),
		MetaAppID:             os.Getenv("META_APP_ID"),
		MetaAppSecret:         os.Getenv("META_APP_SECRET"),
		MetaConfigID:          strings.TrimSpace(os.Getenv("META_CONFIG_ID")),
		GoogleClientID:        os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret:    os.Getenv("GOOGLE_CLIENT_SECRET"),
		CloudinaryCloudName:   os.Getenv("CLOUDINARY_CLOUD_NAME"),
		CloudinaryAPIKey:      os.Getenv("CLOUDINARY_API_KEY"),
		CloudinaryAPISecret:   os.Getenv("CLOUDINARY_API_SECRET"),
		StripeSecretKey:       os.Getenv("STRIPE_SECRET_KEY"),
		ResendAPIKey:          strings.TrimSpace(os.Getenv("RESEND_API_KEY")),
		EmailFrom:             strings.TrimSpace(getEnv("EMAIL_FROM", getEnv("RESEND_FROM_EMAIL", "Animora Studio <onboarding@resend.dev>"))),
		VaultEncryptionSecret: vaultKey,
		AppURL:                appURL,
		AllowedOrigins:        allowedOrigins,
		MaxConcurrentRenders:  maxRenders,
	}
}

// ValidateProductionSecrets enforces fail-fast secret hygiene when running in production.
func (c *Config) ValidateProductionSecrets() error {
	if !strings.EqualFold(c.Env, "production") {
		return nil
	}
	if strings.TrimSpace(c.VaultEncryptionSecret) == "" || c.VaultEncryptionSecret == devFallbackVaultKey || len(c.VaultEncryptionSecret) < 32 {
		return fmt.Errorf("GO_ENV=production requires a strong ACCOUNT_VAULT_KEY (>= 32 chars); refusing to boot with default dev encryption secret")
	}
	return nil
}

// IsOriginAllowed checks an HTTP Origin header against the configured CORS allowlist.
func (c *Config) IsOriginAllowed(origin string) bool {
	norm := strings.TrimRight(strings.TrimSpace(origin), "/")
	if norm == "" {
		return false
	}
	for _, allowed := range c.AllowedOrigins {
		if allowed == norm {
			return true
		}
	}
	return false
}

func parseAllowedOrigins(rawCSV, appURL string) []string {
	seen := map[string]bool{}
	out := []string{}
	add := func(u string) {
		clean := strings.TrimRight(strings.TrimSpace(u), "/")
		if clean != "" && !seen[clean] {
			seen[clean] = true
			out = append(out, clean)
		}
	}
	for _, part := range strings.Split(rawCSV, ",") {
		add(part)
	}
	add(appURL)
	add("http://localhost:3010")
	add("http://127.0.0.1:3010")
	add("http://localhost:3000")
	return out
}

func IsRealAPIKey(val string) bool {
	trimmed := strings.TrimSpace(val)
	if len(trimmed) < 15 {
		return false
	}
	lower := strings.ToLower(trimmed)
	placeholders := []string{"your_", "placeholder", "replace", "example", "demo", "mock", "sample", "dummy", "123456789", "xxxx", "0000"}
	for _, p := range placeholders {
		if strings.Contains(lower, p) {
			return false
		}
	}
	return true
}

func IsRealShortSecret(val string) bool {
	trimmed := strings.TrimSpace(val)
	if len(trimmed) < 5 {
		return false
	}
	lower := strings.ToLower(trimmed)
	placeholders := []string{"your_", "placeholder", "replace", "example", "demo", "mock", "sample", "dummy", "xxxx"}
	for _, p := range placeholders {
		if strings.Contains(lower, p) {
			return false
		}
	}
	return true
}

func IsRealStripeKey(val string) bool {
	trimmed := strings.TrimSpace(val)
	if len(trimmed) < 32 {
		return false
	}
	lower := strings.ToLower(trimmed)
	for _, p := range []string{"your_", "placeholder", "replace", "example", "demo", "mock", "sample", "dummy", "animora"} {
		if strings.Contains(lower, p) {
			return false
		}
	}
	return strings.HasPrefix(trimmed, "sk_live_") || strings.HasPrefix(trimmed, "sk_test_")
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func resolveRepoRoot(start string) string {
	cur := start
	for i := 0; i < 5; i++ {
		if _, err := os.Stat(filepath.Join(cur, "PROJECT_STATUS.md")); err == nil {
			return cur
		}
		if _, err := os.Stat(filepath.Join(cur, "packages", "video-engine", "package.json")); err == nil {
			return cur
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	return start
}

func loadDotEnvFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	// Collect values from this file (later lines in the same file override earlier lines),
	// then apply only keys not already defined in the OS environment or an earlier higher-priority .env file.
	parsed := map[string]string{}
	order := []string{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.IndexByte(line, '=')
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		val := strings.TrimSpace(line[idx+1:])
		val = strings.Trim(val, `"'`)
		if key != "" {
			if _, seen := parsed[key]; !seen {
				order = append(order, key)
			}
			parsed[key] = val
		}
	}
	for _, key := range order {
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, parsed[key])
		}
	}
}
