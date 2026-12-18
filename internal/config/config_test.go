package config

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestDefaultIsValid(t *testing.T) {
	cfg := Default()
	if cfg.Version != CurrentVersion {
		t.Fatalf("Default().Version = %d, want %d", cfg.Version, CurrentVersion)
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Default().Validate() = %v, want nil", err)
	}
}

func TestDefaultMatchesConfigsDefaultJSON(t *testing.T) {
	cfg, err := Load("../../configs/default.json")
	if err != nil {
		t.Fatalf("Load(configs/default.json) = %v", err)
	}
	if !reflect.DeepEqual(cfg, Default()) {
		t.Fatalf("configs/default.json = %+v, want Default() = %+v", cfg, Default())
	}
}

func TestLoadValidFixture(t *testing.T) {
	cfg, err := Load("../../tests/fixtures/config/valid.json")
	if err != nil {
		t.Fatalf("Load(valid.json) = %v", err)
	}
	if cfg.Logging.Level != "debug" || cfg.Logging.Format != "json" {
		t.Errorf("logging = %+v, want debug/json", cfg.Logging)
	}
	if cfg.AI.TimeoutSeconds != 45 {
		t.Errorf("AI.TimeoutSeconds = %d, want 45", cfg.AI.TimeoutSeconds)
	}
	if len(cfg.Instruments) != 1 || cfg.Instruments[0].ID != "scope-1" || cfg.Instruments[0].Protocol != "tcp" {
		t.Errorf("Instruments = %+v, want one tcp scope-1", cfg.Instruments)
	}
}

func TestParseMinimalAppliesDefaults(t *testing.T) {
	cfg, err := Load("../../configs/examples/minimal.json")
	if err != nil {
		t.Fatalf("Load(minimal.json) = %v", err)
	}
	want := Default()
	if !reflect.DeepEqual(cfg, want) {
		t.Fatalf("minimal config = %+v, want defaults %+v", cfg, want)
	}
}

func TestParseNormalizesLoggingCase(t *testing.T) {
	cfg, err := Parse([]byte(`{"version":1,"logging":{"level":" DEBUG ","format":"TEXT"}}`))
	if err != nil {
		t.Fatalf("Parse() = %v", err)
	}
	if cfg.Logging.Level != "debug" || cfg.Logging.Format != "text" {
		t.Errorf("logging = %+v, want debug/text", cfg.Logging)
	}
}

func TestParseErrors(t *testing.T) {
	cases := []struct {
		name    string
		input   string
		wantErr string
	}{
		{"malformed json", `{"version":`, "decode config JSON"},
		{"version zero", `{"version":0}`, "version 0 is invalid"},
		{"negative version", `{"version":-1}`, "version -1 is invalid"},
		{"future version", `{"version":2}`, "newer than supported version"},
		{"bad log level", `{"version":1,"logging":{"level":"verbose"}}`, `logging.level "verbose"`},
		{"bad log format", `{"version":1,"logging":{"format":"xml"}}`, `logging.format "xml"`},
		{"bad server url", `{"version":1,"ai":{"server_url":"127.0.0.1:8080"}}`, "ai.server_url"},
		{"empty model path", `{"version":1,"ai":{"model_path":"  "}}`, "ai.model_path"},
		{"zero timeout", `{"version":1,"ai":{"timeout_seconds":0}}`, "ai.timeout_seconds"},
		{"instrument missing id", `{"version":1,"instruments":[{"name":"s","protocol":"tcp","address":"a"}]}`, "instruments[0].id"},
		{"instrument bad protocol", `{"version":1,"instruments":[{"id":"s","name":"s","protocol":"gpib","address":"a"}]}`, `instruments[0].protocol "gpib"`},
		{"duplicate instrument id", `{"version":1,"instruments":[{"id":"s","name":"a","protocol":"tcp","address":"a"},{"id":"s","name":"b","protocol":"tcp","address":"b"}]}`, "duplicates instruments[0].id"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Parse([]byte(tc.input))
			if err == nil {
				t.Fatalf("Parse() = nil error, want containing %q", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("Parse() error = %q, want containing %q", err.Error(), tc.wantErr)
			}
		})
	}
}

func TestLoadInvalidFixtureReportsAllIssues(t *testing.T) {
	_, err := Load("../../tests/fixtures/config/invalid.json")
	if err == nil {
		t.Fatal("Load(invalid.json) = nil error, want validation failure")
	}
	for _, want := range []string{"logging.level", "logging.format", "ai.server_url", "ai.model_path", "ai.timeout_seconds", "instruments[0].protocol", "instruments[1].name", "instruments[1].address", "duplicates"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load("../../tests/fixtures/config/does-not-exist.json")
	if err == nil || !strings.Contains(err.Error(), "read config") {
		t.Fatalf("Load(missing) = %v, want read config error", err)
	}
}

func TestConfigSchemaIsValidJSON(t *testing.T) {
	data, err := os.ReadFile("../../schemas/config.schema.json")
	if err != nil {
		t.Fatalf("read schema: %v", err)
	}
	if !json.Valid(data) {
		t.Fatal("schemas/config.schema.json is not valid JSON")
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("unmarshal schema: %v", err)
	}
	if doc["title"] != "SCPI Studio Configuration" {
		t.Errorf("schema title = %v, want SCPI Studio Configuration", doc["title"])
	}
}
