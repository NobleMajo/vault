package userin

import (
	"os"
	"testing"
)

func TestReadPasswordNonTerminalFails(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	old := os.Stdin
	os.Stdin = r
	t.Cleanup(func() { os.Stdin = old })
	if _, err := ReadPassword(); err == nil {
		t.Fatal("expected error when stdin is not a terminal")
	}
}

func TestReadLine(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdin
	os.Stdin = r
	t.Cleanup(func() { os.Stdin = old })
	if _, err := w.WriteString("line\n"); err != nil {
		t.Fatal(err)
	}
	w.Close()
	got, err := ReadLine()
	if err != nil || got != "line\n" {
		t.Fatalf("ReadLine=%q err=%v", got, err)
	}
}
