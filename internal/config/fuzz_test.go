package config

import (
	"reflect"
	"testing"
)

func FuzzParseConfig(f *testing.F) {
	seeds := []string{
		`{"version":1}`,
		`{"version":1,"logging":{"level":"DEBUG","format":"text"}}`,
		`{"version":2}`,
		`{"version":1,"instruments":[{"id":"s","name":"n","protocol":"tcp","address":"a"}]}`,
		`{"version":1,"unknown":true}`,
		`{"version":1} {"version":1}`,
		`null`,
		`[]`,
		`{`,
	}
	for _, s := range seeds {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		cfg, err := Parse(data)
		cfg2, err2 := Parse(data)
		if (err == nil) != (err2 == nil) || !reflect.DeepEqual(cfg, cfg2) {
			t.Fatalf("Parse is not deterministic for %q", data)
		}
		if err != nil {
			return
		}
		if cfg.Version != CurrentVersion {
			t.Fatalf("Version = %d, want %d", cfg.Version, CurrentVersion)
		}
		if err := cfg.Validate(); err != nil {
			t.Fatalf("Parse succeeded but Validate failed: %v", err)
		}
	})
}
