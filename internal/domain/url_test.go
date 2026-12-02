package domain

import (
	"net/url"
	"strings"
	"testing"
)

func TestParseInput(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{"bare host", "example.com", "https://example.com/", false},
		{"bare host uppercase", "EXAMPLE.com", "https://example.com/", false},
		{"bare host with path", "example.com/blog", "https://example.com/blog", false},
		{"bare host with path uppercase", "EXAMPLE.COM/blog", "https://example.com/blog", false},
		{"bare host with port", "example.com:8080/blog", "https://example.com:8080/blog", false},
		{"bare host with port no path", "example.com:8080", "https://example.com:8080/", false},
		{"bare host with default-ish port", "example.com:80", "https://example.com:80/", false},
		{"bare localhost with port", "localhost:8080/blog", "https://localhost:8080/blog", false},
		{"bare host with query", "example.com/some/path?q=1&r=2", "https://example.com/some/path?q=1&r=2", false},
		{"http with default port removed", "http://EXAMPLE.com:80/a", "http://example.com/a", false},
		{"http with path", "http://example.com/a/b", "http://example.com/a/b", false},
		{"https without path", "https://example.com", "https://example.com/", false},
		{"https with path and slash", "https://example.com/", "https://example.com/", false},
		{"https with default port", "https://example.com:443", "https://example.com/", false},
		{"https with non-default port", "https://example.com:4432/a", "https://example.com:4432/a", false},
		{"fragment is dropped", "https://example.com/#x", "https://example.com/", false},
		{"fragment drops whole path", "https://example.com/blog/#frag", "https://example.com/blog", false},
		{"path dot segments", "https://example.com/a/../b", "https://example.com/b", false},
		{"path dot segments deep", "http://example.com/foo/bar/baz/../../../qux", "http://example.com/qux", false},
		{"duplicate slashes", "https://example.com/a//b//c", "https://example.com/a/b/c", false},
		{"trailing slash dropped", "https://example.com/a/b/c/", "https://example.com/a/b/c", false},
		{"query order preserved", "https://example.com?b=2&a=1", "https://example.com/?b=2&a=1", false},
		{"query with fragments split", "https://example.com/a/b?x=1&y=2#frag", "https://example.com/a/b?x=1&y=2", false},
		{"leading trailing spaces", "  example.com/blog  ", "https://example.com/blog", false},
		{"uppercase scheme", "HTTP://example.com/a", "http://example.com/a", false},
		{"uppercase host", "https://EXAMPLE.com/blog", "https://example.com/blog", false},
		{"empty query with path", "https://example.com/blog?", "https://example.com/blog", false},
		{"IPv6 with port", "https://[::1]:8080/a", "https://[::1]:8080/a", false},
		{"IPv6 without port", "https://[::1]/a", "https://[::1]/a", false},
		{"IPv6 implicit default port", "http://[::1]:80/a", "http://[::1]/a", false},
		{"IPv6 no path", "https://[::1]", "https://[::1]/", false},
		{"unicode host", "https://münchen.de/blog", "https://m%C3%BCnchen.de/blog", false},
		{"empty string", "", "", true},
		{"whitespace only", "   ", "", true},
		{"empty host", "https://", "", true},
		{"empty host 2", "http://", "", true},
		{"unsupported scheme", "ftp://example.com", "", true},
		{"unsupported scheme no slashes", "file:///etc/passwd", "", true},
		{"mailto", "mailto:foo@bar.com", "", true},
		{"tel", "tel:+123", "", true},
		{"javascript", "javascript:alert(1)", "", true},
		{"data", "data:image/png", "", true},
		{"bad port", "example.com:badport", "", true},
		{"bad port absolute", "http://example.com:badport/a", "", true},
		{"scheme-relative", "//example.com/blog", "", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u, err := ParseInput(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %q", u.String())
				}
				if !strings.Contains(err.Error(), tc.raw) {
					t.Errorf("error %q does not contain original string %q", err.Error(), tc.raw)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if u.String() != tc.want {
				t.Errorf("got %q, want %q", u.String(), tc.want)
			}
			if !IsHTTP(u) {
				t.Errorf("IsHTTP = false for %q", u.String())
			}
		})
	}
}

func TestCanonicalize(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{"https empty path", "https://example.com", "https://example.com/", false},
		{"https root path", "https://example.com/", "https://example.com/", false},
		{"http uppercase", "http://EXAMPLE.com:80/a", "http://example.com/a", false},
		{"fragment dropped", "https://example.com/a/#frag", "https://example.com/a", false},
		{"fragment keeps path", "https://example.com/a/b/c?x=1&y=2#x", "https://example.com/a/b/c?x=1&y=2", false},
		{"query order preserved", "https://example.com?b=2&a=1", "https://example.com/?b=2&a=1", false},
		{"dot segments", "https://example.com/a/../b", "https://example.com/b", false},
		{"multiple dot segments", "https://example.com/a/b/c/../../d", "https://example.com/a/d", false},
		{"trailing slash", "https://example.com/a/b/c/", "https://example.com/a/b/c", false},
		{"duplicate slashes", "https://example.com/a//b//c", "https://example.com/a/b/c", false},
		{"default port on https", "https://example.com:443/a", "https://example.com/a", false},
		{"default port on http", "http://example.com:80/a", "http://example.com/a", false},
		{"non-default port", "http://example.com:8080/a", "http://example.com:8080/a", false},
		{"default port stays on non-default scheme", "https://example.com:80/a", "https://example.com:80/a", false},
		{"default port on https with path", "https://example.com:443/a", "https://example.com/a", false},
		{"unicode uppercase host", "https://MÜNCHEN.de/blog", "https://m%C3%BCnchen.de/blog", false},
		{"uppercase host", "https://EXAMPLE.com/blog", "https://example.com/blog", false},
		{"IPv6", "https://[::1]:8080/a", "https://[::1]:8080/a", false},
		{"IPv6 case-insensitive host", "https://[::1]:443/a", "https://[::1]/a", false},
		{"IPv6 implicit default port", "http://[::1]:80/a", "http://[::1]/a", false},
		{"empty query path", "https://example.com/?", "https://example.com/", false},
		{"leading spaces trimmed", "  https://example.com/a  ", "https://example.com/a", false},
		{"empty string", "", "", true},
		{"white space", "   ", "", true},
		{"unsupported scheme", "ftp://example.com", "", true},
		{"empty host", "https://", "", true},
		{"mailto", "mailto:foo@bar.com", "", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u, err := Canonicalize(tc.raw, nil)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %q", u.String())
				}
				if !strings.Contains(err.Error(), tc.raw) {
					t.Errorf("error %q does not contain original string %q", err.Error(), tc.raw)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if u.String() != tc.want {
				t.Errorf("got %q, want %q", u.String(), tc.want)
			}
		})
	}
}

func TestCanonicalizeRelative(t *testing.T) {
	base, err := url.Parse("https://example.com/blog/page")
	if err != nil {
		t.Fatalf("parsing base: %v", err)
	}

	cases := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{"query only", "?q=2", "https://example.com/blog/page?q=2", false},
		{"relative path", "b", "https://example.com/blog/b", false},
		{"relative with dot segment", "../sibling", "https://example.com/sibling", false},
		{"absolute path", "/a", "https://example.com/a", false},
		{"absolute other host", "https://other.com/x", "https://other.com/x", false},
		{"query with path", "b?x=1", "https://example.com/blog/b?x=1", false},
		{"dot beyond root", "../../../../a", "https://example.com/a", false},
		{"empty reference", "", "", true},
		{"invalid reference", "%", "", true},
		{"unsupported scheme", "ftp://example.com/x", "", true},
		{"mailto", "mailto:foo@bar.com", "", true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u, err := Canonicalize(tc.raw, base)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %q", u.String())
				}
				if !strings.Contains(err.Error(), tc.raw) {
					t.Errorf("error %q does not contain original string %q", err.Error(), tc.raw)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if u.String() != tc.want {
				t.Errorf("got %q, want %q", u.String(), tc.want)
			}
		})
	}
}

func TestResolve(t *testing.T) {
	base, err := url.Parse("https://example.com/a/b")
	if err != nil {
		t.Fatalf("parsing base: %v", err)
	}

	cases := []struct {
		name    string
		ref     string
		want    string
		wantErr bool
	}{
		{"relative", "c", "https://example.com/a/c", false},
		{"dot relative", "../d", "https://example.com/d", false},
		{"absolute root", "/x", "https://example.com/x", false},
		{"absolute with query", "/x?y=2", "https://example.com/x?y=2", false},
		{"other host absolute", "https://other.com/z", "https://other.com/z", false},
		{"query only", "?a=1", "https://example.com/a/b?a=1", false},
		{"empty string resolves to base", "", "https://example.com/a/b", false},
		{"directory with trailing slash", "b/", "https://example.com/a/b", false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ref, err := url.Parse(tc.ref)
			if err != nil {
				t.Fatalf("parsing ref %q: %v", tc.ref, err)
			}
			u, err := Resolve(base, ref)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %q", u.String())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if u.String() != tc.want {
				t.Errorf("got %q, want %q", u.String(), tc.want)
			}
		})
	}

	t.Run("nil base", func(t *testing.T) {
		ref, _ := url.Parse("https://example.com/a")
		if _, err := Resolve(nil, ref); err == nil {
			t.Fatalf("expected error, got nil")
		}
	})
	t.Run("nil ref", func(t *testing.T) {
		if _, err := Resolve(base, nil); err == nil {
			t.Fatalf("expected error, got nil")
		}
	})
}

func TestIdempotency(t *testing.T) {
	inputs := []string{
		"https://example.com",
		"http://EXAMPLE.com:80/a",
		"https://example.com/a/../b/c",
		"https://example.com/?b=2&a=1",
		"https://example.com/#frag",
		"https://[::1]:8080/a",
		"https://münchen.de/blog",
		"https://[::1]",
	}
	for _, raw := range inputs {
		t.Run(raw, func(t *testing.T) {
			u1, err := Canonicalize(raw, nil)
			if err != nil {
				t.Fatalf("first canonicalize: %v", err)
			}
			u2, err := Canonicalize(u1.String(), nil)
			if err != nil {
				t.Fatalf("second canonicalize: %v", err)
			}
			if u2.String() != u1.String() {
				t.Errorf("not idempotent: %q -> %q", u1.String(), u2.String())
			}
		})
	}

	t.Run("with base", func(t *testing.T) {
		base, _ := url.Parse("https://example.com/blog/page")
		u1, err := Canonicalize("?q=2", base)
		if err != nil {
			t.Fatalf("first resolve: %v", err)
		}
		u2, err := Canonicalize(u1.String(), base)
		if err != nil {
			t.Fatalf("second resolve: %v", err)
		}
		if u2.String() != u1.String() {
			t.Errorf("not idempotent: %q -> %q", u1.String(), u2.String())
		}
	})
}

func TestSameOrigin(t *testing.T) {
	cases := []struct {
		name string
		a    string
		b    string
		want bool
	}{
		{"implicit vs explicit http 80", "http://example.com/a", "http://example.com:80/b", true},
		{"implicit vs explicit https 443", "https://example.com", "https://example.com:443/", true},
		{"same origin", "http://example.com/a", "http://example.com/b/c", true},
		{"scheme differs", "http://example.com", "https://example.com", false},
		{"port differs", "http://example.com", "http://example.com:8080", false},
		{"host differs", "http://example.com", "http://other.com", false},
		{"IPv6 same", "http://[::1]:80/a", "http://[::1]/b", true},
		{"IPv6 port differs", "http://[::1]:80", "http://[::1]:443", false},
		{"case-insensitive host", "https://EXAMPLE.com/a", "https://example.com/b", true},
		{"case-insensitive scheme", "HTTPS://example.com", "https://example.com", true},
		{"relative same origin", "http://example.com/a", "http://example.com/", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			a, err := url.Parse(tc.a)
			if err != nil {
				t.Fatalf("parsing a: %v", err)
			}
			b, err := url.Parse(tc.b)
			if err != nil {
				t.Fatalf("parsing b: %v", err)
			}
			if got := SameOrigin(a, b); got != tc.want {
				t.Errorf("SameOrigin(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
	t.Run("nil arguments", func(t *testing.T) {
		u, _ := url.Parse("http://example.com")
		if SameOrigin(u, nil) {
			t.Errorf("SameOrigin(x, nil) = true")
		}
		if SameOrigin(nil, u) {
			t.Errorf("SameOrigin(nil, x) = true")
		}
		if SameOrigin(nil, nil) {
			t.Errorf("SameOrigin(nil, nil) = true")
		}
	})
}

func TestOriginKey(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{"plain https", "https://example.com", "https://example.com"},
		{"plain http", "http://example.com", "http://example.com"},
		{"default https port dropped", "https://example.com:443", "https://example.com"},
		{"default http port dropped", "http://example.com:80", "http://example.com"},
		{"explicit non-default port kept", "https://example.com:8080", "https://example.com:8080"},
		{"explicit http port kept", "http://example.com:8080", "http://example.com:8080"},
		{"non-default port on https kept", "https://example.com:80", "https://example.com:80"},
		{"with path", "https://example.com/blog/page?x=1", "https://example.com"},
		{"fragment dropped", "https://example.com/#x", "https://example.com"},
		{"IPv6", "https://[::1]:8080", "https://[::1]:8080"},
		{"IPv6 no port", "http://[::1]", "http://[::1]"},
		{"uppercase host", "https://EXAMPLE.com", "https://example.com"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u, err := url.Parse(tc.raw)
			if err != nil {
				t.Fatalf("parsing %q: %v", tc.raw, err)
			}
			if got := OriginKey(u); got != tc.want {
				t.Errorf("OriginKey(%q) = %q, want %q", tc.raw, got, tc.want)
			}
		})
	}
	t.Run("nil", func(t *testing.T) {
		if got := OriginKey(nil); got != "" {
			t.Errorf("OriginKey(nil) = %q, want %q", got, "")
		}
	})
}

func TestIsHTTP(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want bool
	}{
		{"http", "http://example.com", true},
		{"https", "https://example.com", true},
		{"mixed case http", "HTTP://example.com", true},
		{"mailto", "mailto:foo@bar.com", false},
		{"tel", "tel:+123", false},
		{"ftp", "ftp://example.com", false},
		{"empty", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			u, err := url.Parse(tc.raw)
			if err != nil {
				if tc.want == true {
					t.Fatalf("parsing %q: %v", tc.raw, err)
				}
				return
			}
			if got := IsHTTP(u); got != tc.want {
				t.Errorf("IsHTTP(%q) = %v, want %v", tc.raw, got, tc.want)
			}
		})
	}
	t.Run("nil", func(t *testing.T) {
		if IsHTTP(nil) {
			t.Errorf("IsHTTP(nil) = true")
		}
	})
}
