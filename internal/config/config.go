package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
)

const CurrentVersion = 1

const maxConfigSize = 1 << 20

var validProtocols = map[string]bool{
	"tcp":    true,
	"serial": true,
	"usbtmc": true,
	"visa":   true,
}

type Config struct {
	Version     int                `json:"version"`
	Logging     LoggingConfig      `json:"logging"`
	AI          AIConfig           `json:"ai"`
	Safety      SafetyConfig       `json:"safety"`
	Instruments []InstrumentConfig `json:"instruments"`
}

type LoggingConfig struct {
	Level  string `json:"level"`
	Format string `json:"format"`
	Output string `json:"output"`
}

type AIConfig struct {
	ServerURL      string `json:"server_url"`
	ModelPath      string `json:"model_path"`
	TimeoutSeconds int    `json:"timeout_seconds"`
}

type SafetyConfig struct {
	RequireApprovalForHighRisk bool `json:"require_approval_for_high_risk"`
}

type InstrumentConfig struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Protocol string `json:"protocol"`
	Address  string `json:"address"`
}

func Default() Config {
	return Config{
		Version: CurrentVersion,
		Logging: LoggingConfig{
			Level:  "info",
			Format: "json",
			Output: "stdout",
		},
		AI: AIConfig{
			ServerURL:      "http://127.0.0.1:8080",
			ModelPath:      "models/qwen3-0.6b/Qwen3-0.6B-Q8_0.gguf",
			TimeoutSeconds: 30,
		},
		Safety: SafetyConfig{
			RequireApprovalForHighRisk: true,
		},
		Instruments: []InstrumentConfig{},
	}
}

func Load(path string) (Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("read config %q: %w", path, err)
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxConfigSize+1))
	if err != nil {
		return Config{}, fmt.Errorf("read config %q: %w", path, err)
	}
	if len(data) > maxConfigSize {
		return Config{}, fmt.Errorf("read config %q: file exceeds maximum size of %d bytes", path, maxConfigSize)
	}
	cfg, err := Parse(data)
	if err != nil {
		return Config{}, fmt.Errorf("load config %q: %w", path, err)
	}
	return cfg, nil
}

func Parse(data []byte) (Config, error) {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return Config{}, fmt.Errorf("decode config JSON: %w", err)
	}
	rawVersion, ok := raw["version"]
	if !ok {
		return Config{}, errors.New(`decode config JSON: missing required field "version"`)
	}
	var version *int
	if err := json.Unmarshal(rawVersion, &version); err != nil {
		return Config{}, fmt.Errorf("decode config JSON: invalid version: %w", err)
	}
	if version == nil {
		return Config{}, errors.New("decode config JSON: version must not be null")
	}
	cfg := Default()
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("decode config JSON: %w", err)
	}
	cfg.Logging.Level = strings.ToLower(strings.TrimSpace(cfg.Logging.Level))
	cfg.Logging.Format = strings.ToLower(strings.TrimSpace(cfg.Logging.Format))
	cfg, err := migrate(cfg)
	if err != nil {
		return Config{}, err
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func migrate(cfg Config) (Config, error) {
	switch {
	case cfg.Version <= 0:
		return Config{}, fmt.Errorf("config version %d is invalid: must be >= 1", cfg.Version)
	case cfg.Version > CurrentVersion:
		return Config{}, fmt.Errorf("config version %d is newer than supported version %d", cfg.Version, CurrentVersion)
	}
	// Future schema migrations run here in ascending version order.
	cfg.Version = CurrentVersion
	return cfg, nil
}

func (c Config) Validate() error {
	var errs []error

	switch c.Logging.Level {
	case "debug", "info", "warn", "error":
	default:
		errs = append(errs, fmt.Errorf("logging.level %q is not one of debug, info, warn, error", c.Logging.Level))
	}
	switch c.Logging.Format {
	case "json", "text":
	default:
		errs = append(errs, fmt.Errorf("logging.format %q is not one of json, text", c.Logging.Format))
	}

	u, err := url.Parse(c.AI.ServerURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		errs = append(errs, fmt.Errorf("ai.server_url %q must be an absolute http or https URL", c.AI.ServerURL))
	}
	if strings.TrimSpace(c.AI.ModelPath) == "" {
		errs = append(errs, fmt.Errorf("ai.model_path must not be empty"))
	}
	if c.AI.TimeoutSeconds <= 0 {
		errs = append(errs, fmt.Errorf("ai.timeout_seconds %d must be > 0", c.AI.TimeoutSeconds))
	}

	seen := make(map[string]int, len(c.Instruments))
	for i, inst := range c.Instruments {
		prefix := fmt.Sprintf("instruments[%d]", i)
		if strings.TrimSpace(inst.ID) == "" {
			errs = append(errs, fmt.Errorf("%s.id must not be empty", prefix))
		} else if prev, dup := seen[inst.ID]; dup {
			errs = append(errs, fmt.Errorf("%s.id %q duplicates instruments[%d].id", prefix, inst.ID, prev))
		} else {
			seen[inst.ID] = i
		}
		if strings.TrimSpace(inst.Name) == "" {
			errs = append(errs, fmt.Errorf("%s.name must not be empty", prefix))
		}
		if !validProtocols[inst.Protocol] {
			errs = append(errs, fmt.Errorf("%s.protocol %q is not one of tcp, serial, usbtmc, visa", prefix, inst.Protocol))
		}
		if strings.TrimSpace(inst.Address) == "" {
			errs = append(errs, fmt.Errorf("%s.address must not be empty", prefix))
		}
	}

	return errors.Join(errs...)
}
