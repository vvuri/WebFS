package config

import (
	"testing"
	"time"
)

func TestValidateRejectsInvalidFields(t *testing.T) {
	cases := []struct {
		name string
		mut  func(*Config)
	}{
		{"HTTP.Timeout", func(c *Config) { c.HTTP.Timeout = 0 }},
		{"HTTP.MaxBodyBytes", func(c *Config) { c.HTTP.MaxBodyBytes = -1 }},
		{"HTTP.UserAgent", func(c *Config) { c.HTTP.UserAgent = "" }},
		{"HTTP.MaxRedirects", func(c *Config) { c.HTTP.MaxRedirects = -1 }},
		{"Crawl.Depth", func(c *Config) { c.Crawl.Depth = -1 }},
		{"Crawl.MaxPages", func(c *Config) { c.Crawl.MaxPages = 0 }},
		{"Crawl.ConcurrencyLow", func(c *Config) { c.Crawl.Concurrency = 0 }},
		{"Crawl.ConcurrencyHigh", func(c *Config) { c.Crawl.Concurrency = 33 }},
		{"Crawl.Delay", func(c *Config) { c.Crawl.Delay = -time.Millisecond }},
		{"UI.Color", func(c *Config) { c.UI.Color = "off" }},
		{"Log.Level", func(c *Config) { c.Log.Level = "verbose" }},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := Default()
			tc.mut(&cfg)
			if err := cfg.Validate(); err == nil {
				t.Fatalf("Validate() expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestValidateAcceptsDefault(t *testing.T) {
	if err := Default().Validate(); err != nil {
		t.Fatalf("Validate() on default config: %v", err)
	}
}

func TestDefaultValues(t *testing.T) {
	c := Default()
	if c.HTTP.Timeout != 15*time.Second {
		t.Errorf("HTTP.Timeout = %v, want 15s", c.HTTP.Timeout)
	}
	if c.HTTP.MaxBodyBytes != 10*1024*1024 {
		t.Errorf("HTTP.MaxBodyBytes = %d, want 10MiB", c.HTTP.MaxBodyBytes)
	}
	if c.HTTP.UserAgent != "WebFS/1.0" {
		t.Errorf("HTTP.UserAgent = %q, want WebFS/1.0", c.HTTP.UserAgent)
	}
	if c.HTTP.MaxRedirects != 5 {
		t.Errorf("HTTP.MaxRedirects = %d, want 5", c.HTTP.MaxRedirects)
	}
	if c.Crawl.Depth != 2 {
		t.Errorf("Crawl.Depth = %d, want 2", c.Crawl.Depth)
	}
	if c.Crawl.MaxPages != 200 {
		t.Errorf("Crawl.MaxPages = %d, want 200", c.Crawl.MaxPages)
	}
	if c.Crawl.Concurrency != 4 {
		t.Errorf("Crawl.Concurrency = %d, want 4", c.Crawl.Concurrency)
	}
	if c.Crawl.Delay != 100*time.Millisecond {
		t.Errorf("Crawl.Delay = %v, want 100ms", c.Crawl.Delay)
	}
	if !c.Crawl.RespectRobots {
		t.Error("Crawl.RespectRobots = false, want true")
	}
	if c.UI.Color != "auto" {
		t.Errorf("UI.Color = %q, want auto", c.UI.Color)
	}
	if c.Log.Level != "warn" {
		t.Errorf("Log.Level = %q, want warn", c.Log.Level)
	}
}
