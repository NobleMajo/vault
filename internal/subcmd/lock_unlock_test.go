package subcmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NobleMajo/vault/internal/config"
)

func rsaOnlyConfig(t *testing.T) *config.AppConfig {
	t.Helper()
	privPath, pubPath := testKeyPaths(t)
	return &config.AppConfig{
		PrivateKeyPath:     privPath,
		PublicKeyPath:      pubPath,
		VaultFileExtension: "vt",
		PlainFileExtension: "txt",
		DisableAES256:      true,
	}
}

func TestLockThenUnlockRoundTrip(t *testing.T) {
	appConfig := rsaOnlyConfig(t)
	target := filepath.Join(t.TempDir(), "notes")
	plainFile := target + ".txt"
	vaultFile := target + ".vt"
	const secret = "lock and unlock me"

	if err := os.WriteFile(plainFile, []byte(secret), 0o600); err != nil {
		t.Fatal(err)
	}

	out := captureStdout(t, func() { LockOperation(target, appConfig) })
	if !strings.Contains(out, "Locked!") {
		t.Fatalf("lock output=%q", out)
	}
	if _, err := os.Stat(plainFile); !os.IsNotExist(err) {
		t.Fatal("lock must remove the plain file")
	}
	if _, err := os.Stat(vaultFile); err != nil {
		t.Fatalf("lock must write the vault file: %v", err)
	}

	out = captureStdout(t, func() { UnlockOperation(target, appConfig) })
	if !strings.Contains(out, "Unlocked!") {
		t.Fatalf("unlock output=%q", out)
	}
	if _, err := os.Stat(vaultFile); !os.IsNotExist(err) {
		t.Fatal("unlock must remove the vault file")
	}
	got, err := os.ReadFile(plainFile)
	if err != nil || string(got) != secret {
		t.Fatalf("restored=%q err=%v", got, err)
	}
}
