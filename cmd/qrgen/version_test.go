package main

import "testing"

func TestResolveVersion(t *testing.T) {
	tests := []struct {
		name            string
		ldflags, module string
		want            string
	}{
		{"release build keeps its version", "1.1.3", "(devel)", "1.1.3"},
		{"go install uses the module version", "dev", "v1.1.3", "1.1.3"},
		{"local build stays dev", "dev", "(devel)", "dev"},
		{"local build with git info stays dev", "dev", "v1.1.4-0.20261228180000-cecf7a6abcde", "dev"},
		{"changed checkout of a release stays dev", "dev", "v1.1.3+dirty", "dev"},
		{"no build info stays dev", "dev", "", "dev"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveVersion(tt.ldflags, tt.module); got != tt.want {
				t.Errorf("resolveVersion(%q, %q) = %q, want %q", tt.ldflags, tt.module, got, tt.want)
			}
		})
	}
}

func TestVersionLine(t *testing.T) {
	if got, want := versionLine("1.1.3", "none", "unknown"), "qrgen 1.1.3"; got != want {
		t.Errorf("without commit: got %q, want %q", got, want)
	}
	if got, want := versionLine("1.1.3", "abc123", "2026-12-28"), "qrgen 1.1.3 (commit: abc123, built: 2026-12-28)"; got != want {
		t.Errorf("with commit: got %q, want %q", got, want)
	}
}
