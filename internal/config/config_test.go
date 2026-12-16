package config

import (
	"errors"
	"os"
	"os/exec"
	"testing"
)

func TestParseConfigRejectsUnknownSubcommand(t *testing.T) {
	if os.Getenv("TEST_PARSE_CONFIG_SUBCMD") == "1" {
		os.Args = []string{"vault", "help"}
		ParseConfig("Demo", "demo", "1.0.0", "abc")
		os.Exit(0)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestParseConfigRejectsUnknownSubcommand$") // #nosec G204
	cmd.Env = append(os.Environ(), "TEST_PARSE_CONFIG_SUBCMD=1")
	err := cmd.Run()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("expected exit error, got %v", err)
	}
	if exitErr.ExitCode() != 1 {
		t.Fatalf("exit code = %d, want 1", exitErr.ExitCode())
	}
}

func TestParseConfigPrintHelpExits(t *testing.T) {
	if os.Getenv("TEST_PARSE_CONFIG_PRINT_HELP") == "1" {
		os.Args = []string{"vault", "print", "--help"}
		ParseConfig("Demo", "demo", "1.0.0", "abc")
		os.Exit(0)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestParseConfigPrintHelpExits$") // #nosec G204
	cmd.Env = append(os.Environ(), "TEST_PARSE_CONFIG_PRINT_HELP=1")
	err := cmd.Run()
	if err != nil {
		t.Fatalf("expected exit 0, got %v", err)
	}
}

func TestParseConfigRootHelpExits(t *testing.T) {
	if os.Getenv("TEST_PARSE_CONFIG_ROOT_HELP") == "1" {
		os.Args = []string{"vault", "--help"}
		ParseConfig("Demo", "demo", "1.0.0", "abc")
		os.Exit(0)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestParseConfigRootHelpExits$") // #nosec G204
	cmd.Env = append(os.Environ(), "TEST_PARSE_CONFIG_ROOT_HELP=1")
	err := cmd.Run()
	if err != nil {
		t.Fatalf("expected exit 0, got %v", err)
	}
}
