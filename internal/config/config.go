// Package config defines WebFS runtime configuration: HTTP client,
// crawl behaviour, UI output and logging. The package is intentionally
// self-contained: it never reads files or environment variables.
package config

import (
	"errors"
	"fmt"
	"time"
)

// Config is the root configuration for a single WebFS run.
type Config struct {
	HTTP  HTTPConfig
	Crawl CrawlConfig
	UI    UIConfig
	Log   LogConfig
}

// HTTPConfig controls the fetch client.
type HTTPConfig struct {
	Timeout      time.Duration
	MaxBodyBytes int64
	UserAgent    string
	MaxRedirects int
}

// CrawlConfig controls the crawler.
type CrawlConfig struct {
	Depth         int
	MaxPages      int
	Concurrency   int
	Delay         time.Duration
	RespectRobots bool
}

// UIConfig controls command output.
type UIConfig struct {
	Color string // "auto" | "always" | "never"
}

// LogConfig controls logging verbosity.
type LogConfig struct {
	Level string // "debug" | "info" | "warn" | "error"
}

// ValidColors is the set of accepted UI color modes.
var ValidColors = map[string]struct{}{
	"auto":   {},
	"always": {},
	"never":  {},
}

// ValidLogLevels is the set of accepted log levels.
var ValidLogLevels = map[string]struct{}{
	"debug": {},
	"info":  {},
	"warn":  {},
	"error": {},
}

// Default returns a Config populated with sensible defaults.
func Default() Config {
	return Config{
		HTTP: HTTPConfig{
			Timeout:      15 * time.Second,
			MaxBodyBytes: 10 * 1024 * 1024,
			UserAgent:    "WebFS/1.0",
			MaxRedirects: 5,
		},
		Crawl: CrawlConfig{
			Depth:         2,
			MaxPages:      200,
			Concurrency:   4,
			Delay:         100 * time.Millisecond,
			RespectRobots: true,
		},
		UI: UIConfig{
			Color: "auto",
		},
		Log: LogConfig{
			Level: "warn",
		},
	}
}

// Validate checks every field and returns an error naming the offending
// field. It never mutates the receiver.
func (c Config) Validate() error {
	var errs []error
	errs = append(errs, c.validateHTTP()...)
	errs = append(errs, c.validateCrawl()...)
	errs = append(errs, c.validateUI()...)
	errs = append(errs, c.validateLog()...)
	if len(errs) == 0 {
		return nil
	}
	return errors.Join(errs...)
}

func (c Config) validateHTTP() []error {
	var errs []error
	if c.HTTP.Timeout <= 0 {
		errs = append(errs, fmt.Errorf("HTTP.Timeout must be > 0"))
	}
	if c.HTTP.MaxBodyBytes <= 0 {
		errs = append(errs, fmt.Errorf("HTTP.MaxBodyBytes must be > 0"))
	}
	if c.HTTP.UserAgent == "" {
		errs = append(errs, fmt.Errorf("HTTP.UserAgent must not be empty"))
	}
	if c.HTTP.MaxRedirects < 0 {
		errs = append(errs, fmt.Errorf("HTTP.MaxRedirects must be >= 0"))
	}
	return errs
}

func (c Config) validateCrawl() []error {
	var errs []error
	if c.Crawl.Depth < 0 {
		errs = append(errs, fmt.Errorf("Crawl.Depth must be >= 0"))
	}
	if c.Crawl.MaxPages < 1 {
		errs = append(errs, fmt.Errorf("Crawl.MaxPages must be >= 1"))
	}
	if c.Crawl.Concurrency < 1 || c.Crawl.Concurrency > 32 {
		errs = append(errs, fmt.Errorf("Crawl.Concurrency must be in [1,32]"))
	}
	if c.Crawl.Delay < 0 {
		errs = append(errs, fmt.Errorf("Crawl.Delay must be >= 0"))
	}
	return errs
}

func (c Config) validateUI() []error {
	if _, ok := ValidColors[c.UI.Color]; !ok {
		return []error{fmt.Errorf("UI.Color %q is not one of auto, always, never", c.UI.Color)}
	}
	return nil
}

func (c Config) validateLog() []error {
	if _, ok := ValidLogLevels[c.Log.Level]; !ok {
		return []error{fmt.Errorf("Log.Level %q is not one of debug, info, warn, error", c.Log.Level)}
	}
	return nil
}
