package main

import (
	"runtime/debug"
	"testing"
)

func TestCLIVersion(t *testing.T) {
	info := func(v string) func() (*debug.BuildInfo, bool) {
		return func() (*debug.BuildInfo, bool) { return &debug.BuildInfo{Main: debug.Module{Version: v}}, true }
	}
	none := func() (*debug.BuildInfo, bool) { return nil, false }
	for _, tt := range []struct {
		name, linked string
		buildInfo    func() (*debug.BuildInfo, bool)
		want         string
	}{
		{"release ldflags", "2.3.1", info("(devel)"), "2.3.1"},
		{"ldflags with a leading v", "v2.3.1", none, "2.3.1"},
		{"ldflags win over the module version", "2.3.1", info("v2.3.0"), "2.3.1"},
		{"go install at a tag", "", info("v2.3.1"), "2.3.1"},
		{"go install at a pseudo-version", "", info("v2.3.2-0.20261225120000-abcdef123456"), "2.3.2-0.20261225120000-abcdef123456"},
		{"build from the repository", "", info("(devel)"), "dev"},
		{"no build information", "", none, "dev"},
		{"empty module version", "", info(""), "dev"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := cliVersion(tt.linked, tt.buildInfo); got != tt.want {
				t.Errorf("cliVersion(%q) = %q, want %q", tt.linked, got, tt.want)
			}
		})
	}
}

// El release fija la versión con -ldflags "-X main.version=...", que el linker ignora en silencio si version es una constante.
// Esta asignación no compila si version deja de ser una variable.
func TestVersionIsAssignableByTheLinker(t *testing.T) {
	saved := version
	t.Cleanup(func() { version = saved })
	version = "9.9.9"
	if got := cliVersion(version, nil); got != "9.9.9" {
		t.Errorf("cliVersion = %q, want 9.9.9", got)
	}
}
