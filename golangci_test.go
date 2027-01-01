package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestGolangciLint ビルドしたドライバーを実際の golangci-lint から使い、golangci-lint が型情報を読めることを見る
func TestGolangciLint(t *testing.T) {
	t.Parallel()
	requireTinygo(t)

	if _, err := exec.LookPath("golangci-lint"); err != nil {
		t.Skip("skip: golangci-lint not found")
	}
	driver := filepath.Join(t.TempDir(), "tinygo-packages-driver")
	if out, err := exec.Command("go", "build", "-o", driver, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}

	// blink には指摘がなく、unchecked の 1 件だけが出る
	wants := []string{
		"testdata/unchecked/unchecked.go:8:24: Error return value of `machine.I2C0.Configure` is not checked (errcheck)",
		"\n1 issues:\n",
	}
	tests := []struct {
		name   string
		target string
	}{
		{name: "board name", target: testTarget},
		{name: "relative path to JSON target", target: "./testdata/custom-target.json"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cmd := exec.Command("golangci-lint", "run", "--no-config", "--default=none", "--enable=errcheck",
				"--allow-parallel-runners", fixturePattern, "./testdata/unchecked")
			cmd.Env = append(os.Environ(),
				"GOPACKAGESDRIVER="+driver,
				"TINYGO_TARGET="+tt.target,
				"TINYGO_PACKAGES_DRIVER_CACHE="+t.TempDir(),
				"GOLANGCI_LINT_CACHE="+t.TempDir(),
			)
			out, err := cmd.CombinedOutput()
			var exitErr *exec.ExitError
			if err != nil && !errors.As(err, &exitErr) {
				t.Fatal(err)
			}
			// golangci-lint は指摘があると 1 で終わる
			if got := cmd.ProcessState.ExitCode(); got != 1 {
				t.Errorf("golangci-lint exit code = %d, want 1", got)
			}
			for _, want := range wants {
				if !strings.Contains(string(out), want) {
					t.Errorf("golangci-lint output has no %q:\n%s", want, out)
				}
			}
		})
	}
}
