package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofhir/validator/v2/pkg/logger"
)

// Un perfil pedido con -ig que no se puede usar: salida 2, nada en stdout, y no se lee ningún archivo (#255; plan
// 2026-12-28, punto 7).
func TestUnusableProfileExitCode(t *testing.T) {
	const missing = "http://example.org/StructureDefinition/cli-missing"
	dir := t.TempDir()
	file := filepath.Join(dir, "p.json")
	if err := os.WriteFile(file, []byte(`{"resourceType":"Patient"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	stdin, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	previousIn := os.Stdin
	os.Stdin = stdin
	defer func() { os.Stdin = previousIn }()
	unreadable := filepath.Join(dir, "absent.json")

	for _, format := range []string{"text", "json"} {
		t.Run(format, func(t *testing.T) {
			config, err := parseArgs([]string{"-quiet", "-no-download", "-output", format, "-ig", missing, unreadable, file, "-"})
			if err != nil {
				t.Fatal(err)
			}
			stdout, errPath := filepath.Join(dir, "stdout"), filepath.Join(dir, "stderr")
			outFile, err := os.Create(stdout)
			if err != nil {
				t.Fatal(err)
			}
			defer outFile.Close()
			errFile, err := os.Create(errPath)
			if err != nil {
				t.Fatal(err)
			}
			defer errFile.Close()
			previousOut, previousErr, previousLog := os.Stdout, os.Stderr, logger.Default()
			os.Stdout, os.Stderr = outFile, errFile
			logger.SetDefault(logger.New(errFile, logger.LevelWarn))
			code := run(config)
			os.Stdout, os.Stderr = previousOut, previousErr
			logger.SetDefault(previousLog)

			if read, err := stdin.Seek(0, io.SeekCurrent); err != nil || read != 0 {
				t.Errorf("%d bytes of stdin were read, %v", read, err)
			}
			out, err := os.ReadFile(stdout)
			if err != nil {
				t.Fatal(err)
			}
			errText, err := os.ReadFile(errPath)
			if err != nil {
				t.Fatal(err)
			}
			if code != 2 || len(out) != 0 || !strings.Contains(string(errText), missing) ||
				strings.Contains(string(errText), "absent.json") {
				t.Errorf("exit code %d, stdout %q, stderr:\n%s\nwant 2, nothing and the profile, with no file read",
					code, out, errText)
			}
		})
	}
}
