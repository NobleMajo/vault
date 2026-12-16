package cryption

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"testing"
)

func TestSplitByteSliceIntoSize(t *testing.T) {
	got := SplitByteSliceIntoSize([]byte("abcdefg"), 3)
	want := []string{"abc", "def", "g"}
	if len(got) != len(want) {
		t.Fatalf("got %d chunks, want %d", len(got), len(want))
	}
	for i := range want {
		if string(got[i]) != want[i] {
			t.Fatalf("chunk %d=%q, want %q", i, got[i], want[i])
		}
	}
}

func TestSplitByteSliceIntoSizeEdges(t *testing.T) {
	if SplitByteSliceIntoSize([]byte("abc"), 0) != nil {
		t.Fatal("size 0 must return nil")
	}
	if SplitByteSliceIntoSize([]byte("abc"), -1) != nil {
		t.Fatal("negative size must return nil")
	}
	if len(SplitByteSliceIntoSize(nil, 4)) != 0 {
		t.Fatal("empty input must give no chunks")
	}
	joined := bytes.Join(SplitByteSliceIntoSize([]byte("0123456789"), 4), nil)
	if string(joined) != "0123456789" {
		t.Fatalf("split must be lossless, got %q", joined)
	}
}

func TestX509MaxEncryptPayloadLength(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	if got := X509PrivateKeyMaxEncryptPayloadLength(priv); got != 256-11 {
		t.Fatalf("private max=%d, want %d", got, 256-11)
	}
	if got := X509PubicKeyMaxEncryptPayloadLength(&priv.PublicKey); got != 256-11 {
		t.Fatalf("public max=%d, want %d", got, 256-11)
	}
}
