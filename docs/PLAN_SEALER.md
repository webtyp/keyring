---
PLAN: "feat(browser): Sealer — encrypt bytes with one person's non-extractable data key, and destroy it (S4)"
EXECUTOR: local
REVIEWER: none
---

> Read AGENTS.md at the repo root before any change.
> **Local execution:** when the delivery check passes, mark S-F1 🟢 local in `webtyp/docs/SECRETS_MASTER_PLAN.md`
> and stop. Never push, tag or publish. Never `git stash`, `git reset`, `git restore` or `git checkout -- <file>`.
> Never pause to ask: a failure this plan did not cause goes to that master's «Bloqueos».

# keyring/browser — a Sealer per person (SECRETS S-F1)

Master: `webtyp/docs/SECRETS_MASTER_PLAN.md` (S2, S4). Next: S-F2 (`model/docs/PLAN_ENCRYPTED_ON_DEVICE.md`:
`columncipher` encrypts the marked fields of a device's database through this Sealer).

## Why

- S4: a device keeps an encrypted copy of each person's data; the key must be **non-extractable** (WebCrypto), **one
  per person** (two people on one browser never share it) and **destroyable** (sign-out or a new day: what was sealed
  can never be opened again).
- `keyring/browser` already has the hierarchy (`docs/BROWSER_SECURITY.md`): a non-extractable device KEK (AES-KW) in
  IndexedDB wraps a data key (AES-GCM). But it offers only `Set`/`Get` of strings under **one** data key for the whole
  origin, and nothing destroys a key (`DeleteAll` deletes secrets, not the key).
- Rotation needs no API: what a device already synchronized is a cache of the server, so a destroyed key is replaced
  by a new one the next time `OpenSealer` runs and the copy is downloaded again.
- **Not everything sealed is a cache:** the offline queue (`outbox_mutation.payload`, sealed since S-F2) holds writes
  that exist only on this device until they reach the server. Destroying a key while its person still has queued
  writes loses them without a trace (OFFLINE_FIRST guarantee 1, D14). So the caller (`appkit`, S-F3) destroys a
  person's sealer at sign-out or a new day **only if that person has nothing queued on the device**, and otherwise
  when the queue of that person drains (their own delivery, `dbsync.Deliver`, or another person's after the delivery
  permit expired). `DestroySealer` itself does not check: `keyring` knows nothing of queues; its comment states the
  caller's duty.

## Design gate

1. **Prior art:** Google Tink `Aead` (`Encrypt(plaintext)`/`Decrypt(ciphertext)`, nonce prepended); envelope
   encryption (one DEK per subject, wrapped by a KEK; crypto-shredding = delete the wrapped DEK). In this repo: the
   device KEK and `wrapKey`/`unwrapKey` of `browser/keys.go`.
2. **Novice-name test:** `browser.OpenSealer("mjosefa-cms-u1")`, `s.Seal(b)`, `s.Open(b)`, `browser.DestroySealer(name)`.
3. **Complexity ledger:** +1 type (`Sealer`), +2 funcs, +2 methods, +3 errors; `keys.go` loses the duplicated
   wrap-a-new-DEK block (one function, used twice).
4. **Where it belongs:** `keyring/browser` owns the key hierarchy of the browser; `columncipher` (S-F2) only consumes
   `Seal`/`Open` (S2: one key hierarchy, never a second one).
5. **What it deletes:** the inline generate-wrap-store block of `ensureKeys` (moved to `newWrappedDEK`) and the inline
   delete of `RevokePasskey` (moved to `deleteKEKRecord`).

## Tools

```bash
go install webtyp.com/devflow/cmd/gotest@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```

## APIs used (read in the local tree)

| Symbol | Signature | File |
|---|---|---|
| `ensureKeys` | `func ensureKeys() (js.Value, error)` — creates the device KEK (record `"device"`) on first use | `browser/keys.go:12` |
| `unwrapDEK` | `func unwrapDEK(wrappedDEK []byte, kek js.Value, extractable bool) (js.Value, error)` | `browser/keys.go:70` |
| `encryptAESGCM` / `decryptAESGCM` | `func(dek js.Value, iv, data []byte) ([]byte, error)`; `decryptAESGCM` returns `keyring.ErrNotFound` on any failure | `browser/keys.go:86,100` |
| `getKEKRecord` / `putKEKRecord` | `func getKEKRecord(id string) (*KEKRecord, error)` (`keyring.ErrNotFound` when absent); `func putKEKRecord(id string, key js.Value, wrappedDEK []byte) error` | `browser/db.go:168,198` |
| `checkAvailable`, `jsCrypto`, `sliceToUint8Array`, `arrayBufferToSlice` | as in `browser/provider.go` | `browser/provider.go` |
| `keyring.Error` | `type Error string` | `errors.go:5` |

## Stage 1 — refactor without behaviour change (apply exactly)

`browser/keys.go`: the block of `ensureKeys` from `genDEKOpts := jsObject.New()` to
`wrappedDEK := arrayBufferToSlice(wrappedAB)` becomes a call, and the block moves into:

```go
// newWrappedDEK makes a new AES-GCM data key and returns it wrapped by kek: the raw key exists only inside this call,
// as a temporarily extractable handle, and is never stored unwrapped.
func newWrappedDEK(kek js.Value) ([]byte, error) {
	subtle := getSubtle()
	genDEKOpts := jsObject.New()
	genDEKOpts.Set("name", "AES-GCM")
	genDEKOpts.Set("length", 256)
	usagesDEK := js.Global().Get("Array").New("encrypt", "decrypt")
	tempDEK, err := await.Promise(subtle.Call("generateKey", genDEKOpts, true, usagesDEK))
	if err != nil {
		return nil, keyring.Wrap("keyring/browser: generate DEK", err)
	}
	wrappedAB, err := await.Promise(subtle.Call("wrapKey", "raw", tempDEK, kek, "AES-KW"))
	if err != nil {
		return nil, keyring.Wrap("keyring/browser: wrap DEK", err)
	}
	return arrayBufferToSlice(wrappedAB), nil
}
```

and in `ensureKeys`:

```go
	wrappedDEK, err := newWrappedDEK(deviceKEK)
	if err != nil {
		return js.Undefined(), err
	}
```

`browser/db.go`, after `putKEKRecordFull`:

```go
// deleteKEKRecord deletes the key record id; deleting one that is absent is not an error.
func deleteKEKRecord(id string) error {
	db, err := openDB()
	if err != nil {
		return err
	}
	tx := db.Call("transaction", storeKEK, "readwrite")
	_, err = await.Request(tx.Call("objectStore", storeKEK).Call("delete", id))
	return err
}
```

`browser/passkey.go`, `RevokePasskey` body becomes `return deleteKEKRecord(recordPasskey)`, and the record ids get
names (no string literals in logic), in `browser/db.go`:

```go
const (
	recordDevice  = "device"  // the device KEK and the default data key of Set/Get
	recordPasskey = "passkey" // the passkey KEK's wrapped copy of that data key
	recordSealer  = "sealer\x00" // prefix: a Sealer's data key, wrapped by the device KEK (sealer\x00<name>)
)
```

Every `"device"` and `"passkey"` literal in `browser/*.go` becomes `recordDevice` / `recordPasskey`
(`grep -n '"device"\|"passkey"' browser/*.go` → only the two constants).

## Stage 2 — `Sealer` (apply exactly)

`browser/errors.go`, in the `const` block:

```go
	ErrSealerName   keyring.Error = "keyring: a sealer needs a name (who it belongs to, e.g. the app and the person)"
	ErrSealedShort  keyring.Error = "keyring: the sealed value is too short to have been sealed"
	ErrCannotOpen   keyring.Error = "keyring: the value was not sealed by this sealer, or its key was destroyed"
```

New `browser/sealer.go`:

```go
//go:build wasm

package browser

import (
	"syscall/js"

	"webtyp.com/keyring"
)

const (
	ivSize  = 12 // AES-GCM nonce, prepended to every sealed value
	tagSize = 16 // AES-GCM authentication tag, appended by WebCrypto
)

// Sealer encrypts and decrypts bytes with one data key of this device: AES-GCM, non-extractable (no script can read
// the key out of the page), wrapped by the device key. Seal and Open block on WebCrypto: call them from a goroutine.
//
//	s, err := browser.OpenSealer("mjosefa-cms-" + userID)
//	sealed, err := s.Seal([]byte("motivo de consulta"))
//	plain, err := s.Open(sealed)
type Sealer struct {
	dek js.Value
}

// OpenSealer returns the sealer called name, creating its data key the first time. After DestroySealer(name) it
// creates a new key: what the old one sealed stays unreadable.
func OpenSealer(name string) (*Sealer, error) {
	if name == "" {
		return nil, ErrSealerName
	}
	if err := checkAvailable(); err != nil {
		return nil, err
	}
	if _, err := ensureKeys(); err != nil { // creates the device KEK on first use
		return nil, keyring.Wrap("keyring/browser: ensureKeys", err)
	}
	device, err := getKEKRecord(recordDevice)
	if err != nil {
		return nil, keyring.Wrap("keyring/browser: device key", err)
	}
	id := recordSealer + name
	rec, err := getKEKRecord(id)
	if err != nil {
		wrapped, err := newWrappedDEK(device.Key)
		if err != nil {
			return nil, err
		}
		if err := putKEKRecord(id, js.Undefined(), wrapped); err != nil {
			return nil, keyring.Wrap("keyring/browser: store sealer key", err)
		}
		rec = &KEKRecord{ID: id, WrappedDEK: wrapped}
	}
	dek, err := unwrapDEK(rec.WrappedDEK, device.Key, false)
	if err != nil {
		return nil, keyring.Wrap("keyring/browser: unwrap sealer key", err)
	}
	return &Sealer{dek: dek}, nil
}

// Seal encrypts plain: a fresh random nonce followed by the ciphertext and its tag.
func (s *Sealer) Seal(plain []byte) ([]byte, error) {
	iv := make([]byte, ivSize)
	jsCrypto.Call("getRandomValues", sliceToUint8Array(iv))
	ct, err := encryptAESGCM(s.dek, iv, plain)
	if err != nil {
		return nil, keyring.Wrap("keyring/browser: seal", err)
	}
	return append(iv, ct...), nil
}

// Open decrypts what Seal returned with this sealer's key.
func (s *Sealer) Open(sealed []byte) ([]byte, error) {
	if len(sealed) < ivSize+tagSize {
		return nil, ErrSealedShort
	}
	plain, err := decryptAESGCM(s.dek, sealed[:ivSize], sealed[ivSize:])
	if err != nil {
		return nil, ErrCannotOpen
	}
	return plain, nil
}

// DestroySealer deletes the data key of the sealer called name: everything it sealed can never be opened again
// (crypto-shredding). A Sealer already open keeps working until the page reloads; destroying an absent one is not an
// error. The caller must first make sure nothing sealed by it exists only on this device (writes still waiting to
// reach the server): those would be lost.
func DestroySealer(name string) error {
	if name == "" {
		return ErrSealerName
	}
	if err := checkAvailable(); err != nil {
		return err
	}
	return deleteKEKRecord(recordSealer + name)
}
```

(`putKEKRecordFull` already skips `key` when it is not truthy, so a sealer record stores only `wrappedDEK`.)

## Stage 3 — tests (run in the browser by `gotest`'s wasm pass)

New `tests/sealer_wasm_test.go`:

```go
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
```

and, same file, with exact values:

| Test | Setup → call | Expected |
|---|---|---|
| `TestSealer_ReopenedKeepsTheKey` | `OpenSealer(n)` seals `"x"`; a second `OpenSealer(n)` opens it | `"x"`, nil |
| `TestSealer_DestroyedCannotOpen` | seal `"x"` with `OpenSealer(n)`; `DestroySealer(n)`; a new `OpenSealer(n)` opens it | `ErrCannotOpen` |
| `TestSealer_NameRequired` | `OpenSealer("")`, `DestroySealer("")` | `ErrSealerName` both |
| `TestSealer_ShortValue` | `Open([]byte{1, 2, 3})` | `ErrSealedShort` |

`docs/TESTS.md` (create it if missing, header `| Test | Rule |`): one row per test, link to
`../tests/sealer_wasm_test.go`. If `gotest` does not run `//go:build wasm` tests of `tests/` in a browser for this repo,
write in «Bloqueos» what it printed; do not move the tests to another package.

## Stage 4 — documentation

- `README.md` «The browser backend», after the KEK table: a short section «Sealing bytes for one person» with the
  `OpenSealer` / `Seal` / `Open` / `DestroySealer` example of the type comment and one sentence: «one data key per
  name, wrapped by the device KEK; `DestroySealer` makes everything that key sealed unreadable».
- `docs/BROWSER_SECURITY.md` «Key hierarchy»: add to the diagram `├── sealer\x00<name>  one DEK per person, wrapped by
  the device KEK only` and a paragraph: sealers are for device copies of server data, so they have no passkey copy and
  no recovery; losing the key loses only a cache **provided the caller destroys it only when nothing sealed by it is
  still waiting to reach the server** (an offline queue is not a cache).

## Delivery check

```bash
gotest                                                  # in keyring/ ✅ (native and wasm)
grep -n '"device"\|"passkey"' browser/*.go               # → only the constants in db.go
grep -n "func newWrappedDEK\|func deleteKEKRecord\|func OpenSealer\|func DestroySealer" browser/*.go  # → 4 lines
```
