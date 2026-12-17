//go:build wasm

package tests

import (
	"errors"
	"testing"

	"webtyp.com/keyring/frontend"
)

// What one sealer seals, it opens; the sealed bytes do not contain the plain text.
func TestSealer_SealsAndOpens(t *testing.T) {
	s, err := frontend.OpenSealer(t.Name())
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
	a, err := frontend.OpenSealer(t.Name() + "-a")
	if err != nil {
		t.Fatal(err)
	}
	b, err := frontend.OpenSealer(t.Name() + "-b")
	if err != nil {
		t.Fatal(err)
	}
	sealed, _ := a.Seal([]byte("x"))
	if _, err := b.Open(sealed); !errors.Is(err, frontend.ErrCannotOpen) {
		t.Fatalf("another person's sealer opened it: %v", err)
	}
}

// Reopening the same sealer name keeps the same data key.
func TestSealer_ReopenedKeepsTheKey(t *testing.T) {
	s1, err := frontend.OpenSealer(t.Name())
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := s1.Seal([]byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	s2, err := frontend.OpenSealer(t.Name())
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
	s1, err := frontend.OpenSealer(t.Name())
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := s1.Seal([]byte("x"))
	if err != nil {
		t.Fatal(err)
	}
	if err := frontend.DestroySealer(t.Name()); err != nil {
		t.Fatal(err)
	}
	s2, err := frontend.OpenSealer(t.Name())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s2.Open(sealed); !errors.Is(err, frontend.ErrCannotOpen) {
		t.Fatalf("Open after DestroySealer = %v, want ErrCannotOpen", err)
	}
}

// OpenSealer and DestroySealer require a non-empty name.
func TestSealer_NameRequired(t *testing.T) {
	if _, err := frontend.OpenSealer(""); !errors.Is(err, frontend.ErrSealerName) {
		t.Fatalf("OpenSealer(\"\") = %v, want ErrSealerName", err)
	}
	if err := frontend.DestroySealer(""); !errors.Is(err, frontend.ErrSealerName) {
		t.Fatalf("DestroySealer(\"\") = %v, want ErrSealerName", err)
	}
}

// Opening a value shorter than the nonce + tag fails with ErrSealedShort.
func TestSealer_ShortValue(t *testing.T) {
	s, err := frontend.OpenSealer(t.Name())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Open([]byte{1, 2, 3}); !errors.Is(err, frontend.ErrSealedShort) {
		t.Fatalf("Open(short) = %v, want ErrSealedShort", err)
	}
}

// HasSealer reports false before OpenSealer, true after, and false again after DestroySealer.
func TestSealer_HasSealerAfterOpenAndDestroy(t *testing.T) {
	name := t.Name()
	ok, err := frontend.HasSealer(name)
	if err != nil || ok {
		t.Fatalf("HasSealer before open = %v, %v; want false, nil", ok, err)
	}
	if _, err := frontend.OpenSealer(name); err != nil {
		t.Fatal(err)
	}
	ok, err = frontend.HasSealer(name)
	if err != nil || !ok {
		t.Fatalf("HasSealer after open = %v, %v; want true, nil", ok, err)
	}
	if err := frontend.DestroySealer(name); err != nil {
		t.Fatal(err)
	}
	ok, err = frontend.HasSealer(name)
	if err != nil || ok {
		t.Fatalf("HasSealer after destroy = %v, %v; want false, nil", ok, err)
	}
}

// HasSealer requires a non-empty name.
func TestSealer_HasSealerRequiresName(t *testing.T) {
	if _, err := frontend.HasSealer(""); !errors.Is(err, frontend.ErrSealerName) {
		t.Fatalf("HasSealer(\"\") = %v, want ErrSealerName", err)
	}
}
