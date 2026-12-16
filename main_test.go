package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestMainHelper(t *testing.T) {
	if os.Getenv("APP_MAIN_HELPER") != "1" {
		t.Skip("helper process only")
	}
	os.Args = append([]string{"vault"}, strings.Split(os.Getenv("APP_MAIN_ARGS"), "\x1f")...)
	main()
}

func TestMainVersionFlag(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=TestMainHelper")
	cmd.Dir = t.TempDir()
	cmd.Env = []string{"APP_MAIN_HELPER=1", "APP_MAIN_ARGS=--version"}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("--version must exit 0: %v out=%s", err, out)
	}
	if !strings.Contains(string(out), "version") {
		t.Fatalf("out=%q", out)
	}
}
