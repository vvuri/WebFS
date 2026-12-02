// Package domain defines the WebFS domain models. This file provides
// URL parsing, canonicalization and same-origin comparison.
package domain

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// ParseInput parses a raw string into an absolute http or https URL.
//
// The string is trimmed of surrounding whitespace. If it contains no
// "://" and is not an absolute http/https URL, "https://" is prepended so
// that bare hosts ("example.com/blog", "example.com:8080/blog") are
// accepted. Non-http(s) schemes ("mailto:", "tel:", "javascript:",
// "data:", ...) are rejected. The scheme and host are lowercased.
//
// The returned URL is canonicalized: scheme and host in lowercase, the
// default port removed, the fragment dropped, the path normalized.
func ParseInput(raw string) (*url.URL, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, fmt.Errorf("empty URL %q", raw)
	}

	candidate := trimmed
	if !strings.Contains(candidate, "://") {
		if scheme, ok := bareScheme(candidate); ok && scheme != "http" && scheme != "https" {
			return nil, fmt.Errorf("URL %q: unsupported scheme %q (only http and https)", raw, scheme)
		}
		candidate = "https://" + candidate
	}

	u, err := url.Parse(candidate)
	if err != nil {
		return nil, fmt.Errorf("URL %q: %w", raw, err)
	}
	if u == nil {
		return nil, fmt.Errorf("URL %q: could not parse", raw)
	}
	if scheme := strings.ToLower(u.Scheme); scheme != "http" && scheme != "https" {
		return nil, fmt.Errorf("URL %q: unsupported scheme %q (only http and https)", raw, u.Scheme)
	}
	if u.Hostname() == "" {
		return nil, fmt.Errorf("URL %q: empty host", raw)
	}
	return canonicalize(u)
}

// Canonicalize resolves raw — either absolute or relative to base — to a
// single canonical URL, returning a freshly constructed *url.URL. The
// scheme and host are lowercased, the default port (80 for http, 443 for
// https) is removed, the fragment is dropped, the path is normalized
// (".", ".." and duplicate slashes collapsed, trailing slash removed except
// on "/"), and the query is preserved verbatim.
//
// When base is nil, raw must be absolute; in that case ParseInput is used.
func Canonicalize(raw string, base *url.URL) (*url.URL, error) {
	if base != nil {
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			return nil, fmt.Errorf("URL %q: empty", raw)
		}
		ref, err := url.Parse(trimmed)
		if err != nil {
			return nil, fmt.Errorf("URL %q: %w", raw, err)
		}
		u := base.ResolveReference(ref)
		if u == nil {
			return nil, fmt.Errorf("URL %q: cannot resolve against base %q", raw, base.String())
		}
		out, err := canonicalize(u)
		if err != nil {
			return nil, fmt.Errorf("URL %q: %w", raw, err)
		}
		return out, nil
	}
	u, err := ParseInput(raw)
	if err != nil {
		return nil, err
	}
	return u, nil
}

// Resolve resolves ref against base (via ResolveReference) and returns the
// canonicalized result.
func Resolve(base, ref *url.URL) (*url.URL, error) {
	if base == nil {
		return nil, errors.New("URL: base is required")
	}
	if ref == nil {
		return nil, errors.New("URL: ref is nil")
	}
	u := base.ResolveReference(ref)
	if u == nil {
		return nil, fmt.Errorf("URL: cannot resolve %q against base %q", ref.String(), base.String())
	}
	return canonicalize(u)
}

// SameOrigin reports whether a and b share the same scheme, host and port.
// A missing port is equivalent to the scheme default (80/443).
func SameOrigin(a, b *url.URL) bool {
	if a == nil || b == nil {
		return false
	}
	return strings.EqualFold(a.Scheme, b.Scheme) &&
		strings.EqualFold(a.Hostname(), b.Hostname()) &&
		effectivePort(a) == effectivePort(b)
}

// OriginKey returns the canonical origin of u, e.g. "scheme://host" or
// "scheme://host:port" for non-default ports.
func OriginKey(u *url.URL) string {
	if u == nil {
		return ""
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	if port == "" || port == defaultPort(scheme) {
		port = ""
	}
	hostPart := host
	if strings.Contains(host, ":") {
		hostPart = "[" + host + "]"
	}
	if port != "" {
		hostPart += ":" + port
	}
	return scheme + "://" + hostPart
}

// IsHTTP reports whether u uses http or https.
func IsHTTP(u *url.URL) bool {
	if u == nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	return scheme == "http" || scheme == "https"
}

// defaultPort returns the implicit port for scheme, or "" if unknown.
func defaultPort(scheme string) string {
	switch strings.ToLower(scheme) {
	case "http":
		return "80"
	case "https":
		return "443"
	}
	return ""
}

// effectivePort returns the non-default (explicit) port of u, or the
// effective port (default applied) when none is given.
func effectivePort(u *url.URL) string {
	if u == nil {
		return ""
	}
	port := u.Port()
	if port != "" {
		return port
	}
	return defaultPort(u.Scheme)
}

// canonicalize normalizes a parsed URL into its canonical form. The
// original URL is never mutated.
func canonicalize(u *url.URL) (*url.URL, error) {
	if u == nil {
		return nil, errors.New("URL: nil")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return nil, fmt.Errorf("unsupported scheme %q (only http and https)", u.Scheme)
	}
	host := u.Hostname()
	if host == "" {
		return nil, errors.New("empty host")
	}
	port := u.Port()
	if port == "" || port == defaultPort(scheme) {
		port = ""
	}
	host = strings.ToLower(host)
	if strings.Contains(host, ":") {
		host = "[" + host + "]"
	}
	hostPart := host
	if port != "" {
		hostPart += ":" + port
	}
	return &url.URL{
		Scheme:   scheme,
		Host:     hostPart,
		Path:     cleanPath(u.Path),
		RawQuery: u.RawQuery,
		User:     u.User,
	}, nil
}

// cleanPath collapses duplicates and dot segments in path. "/" is the
// root; ".." beyond the root is dropped. Trailing slashes are removed
// except on "/".
func cleanPath(path string) string {
	if path == "" {
		return "/"
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	dirs := []string{}
	for _, dir := range strings.Split(path, "/") {
		if dir == "" || dir == "." {
			continue
		}
		if dir == ".." {
			if len(dirs) > 0 {
				dirs = dirs[:len(dirs)-1]
			}
			continue
		}
		dirs = append(dirs, dir)
	}
	if len(dirs) == 0 {
		return "/"
	}
	return "/" + strings.Join(dirs, "/")
}

// bareScheme detects a non-http(s) scheme prefix in a host-like string
// (e.g. "mailto:foo@bar.com", "tel:+123") that does not contain "://".
// It returns the scheme and true when a scheme-like prefix is present and
// the remainder is not a port, port-and-path combination or anything
// host-like.
func bareScheme(s string) (string, bool) {
	i := strings.IndexByte(s, ':')
	if i <= 1 {
		return "", false
	}
	prefix := s[:i]
	if strings.Contains(prefix, ".") {
		// Looks like a host ("example.com:8080"), not a scheme.
		return "", false
	}
	if !isSchemeLike(prefix) {
		return "", false
	}
	remainder := s[i+1:]
	if j := strings.IndexByte(remainder, '/'); j >= 0 {
		remainder = remainder[:j]
	}
	if isPortLike(remainder) {
		// "host:port[/path]" — not a scheme.
		return "", false
	}
	return strings.ToLower(prefix), true
}

// isSchemeLike reports whether s could be a URL scheme (letters, digits,
// '+', '-', starting with a letter, no dots — device hostnames with dots
// are not schemes).
func isSchemeLike(s string) bool {
	if s == "" {
		return false
	}
	if !isAlpha(s[0]) {
		return false
	}
	for i := 1; i < len(s); i++ {
		if !isAlpha(s[i]) && !isDigit(s[i]) && s[i] != '+' && s[i] != '-' {
			return false
		}
	}
	return true
}

// isPortLike reports whether s looks like a bare port (2–5 digits).
func isPortLike(s string) bool {
	if len(s) < 2 || len(s) > 5 {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !isDigit(s[i]) {
			return false
		}
	}
	return true
}

func isAlpha(c byte) bool { return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') }
func isDigit(c byte) bool { return c >= '0' && c <= '9' }
