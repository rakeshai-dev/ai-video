package config

import "testing"

func TestValidateProductionSecretsFailsOnDefaultKey(t *testing.T) {
	cfg := &Config{
		Env:                   "production",
		VaultEncryptionSecret: devFallbackVaultKey,
	}
	if err := cfg.ValidateProductionSecrets(); err == nil {
		t.Fatalf("expected production validation to reject default dev vault key")
	}

	cfg.VaultEncryptionSecret = "a-strong-unique-production-vault-key-32chars+"
	if err := cfg.ValidateProductionSecrets(); err != nil {
		t.Fatalf("expected strong production key to pass, got %v", err)
	}

	devCfg := &Config{
		Env:                   "development",
		VaultEncryptionSecret: devFallbackVaultKey,
	}
	if err := devCfg.ValidateProductionSecrets(); err != nil {
		t.Fatalf("expected dev environment to allow fallback key, got %v", err)
	}
}

func TestIsOriginAllowedStrictAllowlist(t *testing.T) {
	cfg := &Config{
		AllowedOrigins: parseAllowedOrigins("https://animora.app, https://studio.animora.app/", "http://localhost:3010"),
	}
	if !cfg.IsOriginAllowed("https://animora.app") {
		t.Fatalf("expected configured origin to be allowed")
	}
	if !cfg.IsOriginAllowed("https://studio.animora.app") {
		t.Fatalf("expected trailing-slash normalized origin to be allowed")
	}
	if !cfg.IsOriginAllowed("http://localhost:3010") {
		t.Fatalf("expected AppURL origin to be allowed")
	}
	if cfg.IsOriginAllowed("https://evil-attacker.example") {
		t.Fatalf("expected unlisted origin to be rejected")
	}
}
