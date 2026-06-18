package internal

import (
	"testing"
)

func TestConfigRoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("CORREN_CONFIG_DIR", dir)

	in := &Config{
		Profiles: map[string]Profile{
			"sandbox":    {APIURL: "http://localhost:3068", APIKey: "sk_sandbox"},
			"production": {APIURL: "https://api.corren.io", APIKey: "sk_live"},
		},
		ActiveProfile: "sandbox",
	}
	if err := SaveConfig(in); err != nil {
		t.Fatal(err)
	}
	out, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if out.ActiveProfile != "sandbox" {
		t.Fatalf("active_profile: got %q", out.ActiveProfile)
	}
	if out.Profiles["production"].APIURL != "https://api.corren.io" {
		t.Fatalf("production api_url not persisted: %+v", out.Profiles["production"])
	}
}

func TestLoadConfigMissingDefaults(t *testing.T) {
	t.Setenv("CORREN_CONFIG_DIR", t.TempDir())
	c, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if c.ActiveProfile != "sandbox" {
		t.Fatalf("expected default active profile sandbox, got %q", c.ActiveProfile)
	}
	if c.Profiles == nil {
		t.Fatal("expected non-nil profiles map")
	}
}
