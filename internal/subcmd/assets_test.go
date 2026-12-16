package subcmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NobleMajo/vault/internal/config"
	"github.com/NobleMajo/vault/lib/cryption"
)

const testAESKey = "qwertzuiopasdfghjklyxcvbnm1234567890"

func testKeyPaths(t *testing.T) (string, string) {
	t.Helper()
	dir, err := filepath.Abs("../../test-keys")
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir, "test_id_rsa"), filepath.Join(dir, "test_id_rsa.pub.pem")
}

func TestVaultEncryptDecryptAES(t *testing.T) {
	payload := []byte("secret text")
	cipher, err := VaultEncrypt(payload, false, nil, true, []byte(testAESKey))
	if err != nil {
		t.Fatalf("VaultEncrypt: %v", err)
	}
	plain, err := VaultDecrypt(cipher, false, nil, true, []byte(testAESKey))
	if err != nil || string(plain) != string(payload) {
		t.Fatalf("plain=%q err=%v", plain, err)
	}
}

func TestVaultEncryptDecryptX509(t *testing.T) {
	privPath, pubPath := testKeyPaths(t)
	priv, err := cryption.LoadRsaPrivateKey(privPath)
	if err != nil {
		t.Fatalf("LoadRsaPrivateKey: %v", err)
	}
	pub, err := cryption.LoadRsaPublicKey(pubPath)
	if err != nil {
		t.Fatalf("LoadRsaPublicKey: %v", err)
	}
	payload := []byte("rsa secret")
	cipher, err := VaultEncrypt(payload, true, pub, true, []byte(testAESKey))
	if err != nil {
		t.Fatalf("VaultEncrypt: %v", err)
	}
	plain, err := VaultDecrypt(cipher, true, priv, true, []byte(testAESKey))
	if err != nil || string(plain) != string(payload) {
		t.Fatalf("plain=%q err=%v", plain, err)
	}
}

func TestVaultNoMethodSelected(t *testing.T) {
	if _, err := VaultEncrypt([]byte("x"), false, nil, false, nil); err == nil {
		t.Fatal("encrypt without method: expected error")
	}
	if _, err := VaultDecrypt([]byte("x"), false, nil, false, nil); err == nil {
		t.Fatal("decrypt without method: expected error")
	}
}

func TestVaultDecryptWrongPassword(t *testing.T) {
	cipher, err := VaultEncrypt([]byte("secret"), false, nil, true, []byte(testAESKey))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := VaultDecrypt(cipher, false, nil, true, []byte("wrong-password-value-1234567890ab")); err == nil {
		t.Fatal("expected error for wrong password")
	} else if !strings.Contains(err.Error(), "maybe wrong password") {
		t.Fatalf("err=%v", err)
	}
}

func TestInitPrintLockRoundTripRSA(t *testing.T) {
	privPath, pubPath := testKeyPaths(t)
	appConfig := &config.AppConfig{
		PrivateKeyPath:     privPath,
		PublicKeyPath:      pubPath,
		VaultFileExtension: "vt",
		PlainFileExtension: "txt",
		DisableAES256:      true,
	}
	target := filepath.Join(t.TempDir(), "note")

	InitOperation(target, appConfig)
	vaultFile := target + ".vt"
	if _, err := os.Stat(vaultFile); err != nil {
		t.Fatalf("init did not write vault file: %v", err)
	}

	appConfig.CleanPrint = true
	out := captureStdout(t, func() { PrintOperation(target, appConfig) })
	if !strings.Contains(out, "Hello and welcome to your own vault!") {
		t.Fatalf("print output=%q", out)
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = old }()
	fn()
	w.Close()
	buf := make([]byte, 1<<16)
	n, _ := r.Read(buf)
	return string(buf[:n])
}

// TestExitErrorHelper runs exitError in a child process so the parent survives os.Exit.
func TestExitErrorHelper(t *testing.T) {
	if os.Getenv("VAULT_EXIT_HELPER") != "1" {
		t.Skip("helper process only")
	}
	exitError("boom")
}

func TestExitErrorExitsWithCode1(t *testing.T) {
	cmd := exec.Command(os.Args[0], "-test.run=TestExitErrorHelper")
	cmd.Env = append(os.Environ(), "VAULT_EXIT_HELPER=1")
	out, err := cmd.CombinedOutput()
	if exitErr, ok := err.(*exec.ExitError); !ok || exitErr.ExitCode() != 1 {
		t.Fatalf("err=%v out=%s", err, out)
	}
	if !strings.Contains(string(out), "boom") {
		t.Fatalf("out=%s", out)
	}
}
