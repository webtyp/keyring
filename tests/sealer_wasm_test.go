//go:build wasm

package tests

import (
	"errors"
	"testing"

	"webtyp.com/keyring/browser"
)

// What one sealer seals, it opens; the sealed bytes do not contain the plain text.
func TestSealer_SealsAndOpens(t *testing.T) {
	s, err := browser.OpenSealer(t.Name())
	if err != nil {
		t.Fatal(err)
	}
	plain := []byte("motivo de consulta: dolor lumbar")
	sealed, err := s.Seal(plain)
	if err != nil {
		t.Fatal(err)
	}
	if string(sealed) == string(plain) || len(sealed) != len(plain)+12+16 {
		t.Fatalf("sealed = %d bytes, want %d and different from the plain text", len(sealed), len(plain)+28)
	}
	got, err := s.Open(sealed)
	if err != nil || string(got) != string(plain) {
		t.Fatalf("Open = %q, %v; want %q", got, err, plain)
	}
}

// Two people never share a key: what one seals, the other cannot open.
func TestSealer_OnePerName(t *testing.T) {
	a, err := browser.OpenSealer(t.Name() + "-a")
	if err != nil {
		t.Fatal(err)
	}
	b, err := browser.OpenSealer(t.Name() + "-b")
	if err != nil {
		t.Fatal(err)
	}
	sealed, _ := a.Seal([]byte("x"))
	if _, err := b.Open(sealed); !errors.Is(err, browser.ErrCannotOpen) {
		t.Fatalf("another person's sealer opened it: %v", err)
	}
}

// Reopening the same sealer name keeps the same data key.
func TestSealer_ReopenedKeepsTheKey(t *testing.T) {
	s1, err := browser.OpenSealer(t.Name())
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := s1.Seal([]byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	s2, err := browser.OpenSealer(t.Name())
	if err != nil {
		t.Fatal(err)
	}
	got, err := s2.Open(sealed)
	if err != nil || string(got) != "x" {
		t.Fatalf("Open = %q, %v; want %q, nil", got, err, "x")
	}
}

// Destroying a sealer deletes its key; reopening creates a new key that cannot open old data.
func TestSealer_DestroyedCannotOpen(t *testing.T) {
	s1, err := browser.OpenSealer(t.Name())
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := s1.Seal([]byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	if err := browser.DestroySealer(t.Name()); err != nil {
		t.Fatal(err)
	}
	s2, err := browser.OpenSealer(t.Name())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s2.Open(sealed); !errors.Is(err, browser.ErrCannotOpen) {
		t.Fatalf("Open after DestroySealer = %v, want ErrCannotOpen", err)
	}
}

// OpenSealer and DestroySealer require a non-empty name.
func TestSealer_NameRequired(t *testing.T) {
	if _, err := browser.OpenSealer(""); !errors.Is(err, browser.ErrSealerName) {
		t.Fatalf("OpenSealer(\"\") = %v, want ErrSealerName", err)
	}
	if err := browser.DestroySealer(""); !errors.Is(err, browser.ErrSealerName) {
		t.Fatalf("DestroySealer(\"\") = %v, want ErrSealerName", err)
	}
}

// Opening a value shorter than the nonce + tag fails with ErrSealedShort.
func TestSealer_ShortValue(t *testing.T) {
	s, err := browser.OpenSealer(t.Name())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Open([]byte{1, 2, 3}); !errors.Is(err, browser.ErrSealedShort) {
		t.Fatalf("Open(short) = %v, want ErrSealedShort", err)
	}
}
