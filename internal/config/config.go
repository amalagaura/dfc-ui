package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/chainguard-dev/dfc/pkg/dfc"
	"gopkg.in/yaml.v3"
)

// Config holds process-wide settings loaded from the environment at startup.
type Config struct {
	ListenAddr          string
	Org                 string
	Registry            string
	NoBuiltIn           bool
	Update              bool
	Strict              bool
	WarnMissingPackages bool
	MappingsFile        string
	MaxDockerfileBytes  int64
	ExtraMappings       dfc.MappingsConfig
}

// Public returns the non-secret subset of config exposed to the browser.
type Public struct {
	Org                 string `json:"org"`
	Registry            string `json:"registry,omitempty"`
	NoBuiltIn           bool   `json:"noBuiltin"`
	Update              bool   `json:"update"`
	Strict              bool   `json:"strict"`
	WarnMissingPackages bool   `json:"warnMissingPackages"`
	HasCustomMappings   bool   `json:"hasCustomMappings"`
	MaxDockerfileBytes  int64  `json:"maxDockerfileBytes"`
}

// Load reads configuration from environment variables.
func Load() (Config, error) {
	cfg := Config{
		ListenAddr:          envOr("LISTEN_ADDR", ":8080"),
		Org:                 envOr("DFC_ORG", dfc.DefaultOrg),
		Registry:            strings.TrimSpace(os.Getenv("DFC_REGISTRY")),
		NoBuiltIn:           envBool("DFC_NO_BUILTIN", false),
		Update:              envBool("DFC_UPDATE", false),
		Strict:              envBool("DFC_STRICT", false),
		WarnMissingPackages: envBool("DFC_WARN_MISSING_PACKAGES", false),
		MappingsFile:        strings.TrimSpace(os.Getenv("DFC_MAPPINGS_FILE")),
		MaxDockerfileBytes:  envInt64("MAX_DOCKERFILE_BYTES", 1<<20), // 1 MiB
	}

	if port := strings.TrimSpace(os.Getenv("PORT")); port != "" {
		if strings.HasPrefix(cfg.ListenAddr, ":") || cfg.ListenAddr == "" {
			cfg.ListenAddr = ":" + strings.TrimPrefix(port, ":")
		}
	}

	if cfg.MaxDockerfileBytes < 1024 {
		return Config{}, fmt.Errorf("MAX_DOCKERFILE_BYTES must be at least 1024")
	}

	if cfg.MappingsFile != "" {
		raw, err := os.ReadFile(cfg.MappingsFile)
		if err != nil {
			return Config{}, fmt.Errorf("read DFC_MAPPINGS_FILE %q: %w", cfg.MappingsFile, err)
		}
		var mappings dfc.MappingsConfig
		if err := yaml.Unmarshal(raw, &mappings); err != nil {
			return Config{}, fmt.Errorf("parse DFC_MAPPINGS_FILE %q: %w", cfg.MappingsFile, err)
		}
		cfg.ExtraMappings = mappings
	}

	return cfg, nil
}

func (c Config) Public() Public {
	return Public{
		Org:                 c.Org,
		Registry:            c.Registry,
		NoBuiltIn:           c.NoBuiltIn,
		Update:              c.Update,
		Strict:              c.Strict,
		WarnMissingPackages: c.WarnMissingPackages,
		HasCustomMappings:   c.MappingsFile != "",
		MaxDockerfileBytes:  c.MaxDockerfileBytes,
	}
}

func (c Config) Options() dfc.Options {
	return dfc.Options{
		Organization:        c.Org,
		Registry:            c.Registry,
		ExtraMappings:       c.ExtraMappings,
		Update:              c.Update,
		NoBuiltIn:           c.NoBuiltIn,
		Strict:              c.Strict,
		WarnMissingPackages: c.WarnMissingPackages,
	}
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}

func envInt64(key string, fallback int64) int64 {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return fallback
	}
	return n
}
