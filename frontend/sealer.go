package frontend

import (
	"webtyp.com/js"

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
		return nil, keyring.Wrap("keyring/frontend: ensureKeys", err)
	}
	device, err := getKEKRecord(recordDevice)
	if err != nil {
		return nil, keyring.Wrap("keyring/frontend: device key", err)
	}
	id := recordSealer + name
	rec, err := getKEKRecord(id)
	switch {
	case err == nil:
	case err == keyring.ErrNotFound:
		wrapped, err := newWrappedDEK(device.Key)
		if err != nil {
			return nil, err
		}
		if err := putKEKRecord(id, js.Undefined(), wrapped); err != nil {
			return nil, keyring.Wrap("keyring/frontend: store sealer key", err)
		}
		rec = &KEKRecord{ID: id, WrappedDEK: wrapped}
	default:
		return nil, keyring.Wrap("keyring/frontend: sealer key", err)
	}
	dek, err := unwrapDEK(rec.WrappedDEK, device.Key, false)
	if err != nil {
		return nil, keyring.Wrap("keyring/frontend: unwrap sealer key", err)
	}
	return &Sealer{dek: dek}, nil
}

// Seal encrypts plain: a fresh random nonce followed by the ciphertext and its tag.
func (s *Sealer) Seal(plain []byte) ([]byte, error) {
	iv := make([]byte, ivSize)
	jsCrypto.Call("getRandomValues", sliceToUint8Array(iv))
	ct, err := encryptAESGCM(s.dek, iv, plain)
	if err != nil {
		return nil, keyring.Wrap("keyring/frontend: seal", err)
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

// HasSealer reports whether this browser keeps the key of the sealer called name.
//
//	ok, err := browser.HasSealer("mjosefa-cms-" + userID)
func HasSealer(name string) (bool, error) {
	if name == "" {
		return false, ErrSealerName
	}
	if err := checkAvailable(); err != nil {
		return false, err
	}
	_, err := getKEKRecord(recordSealer + name)
	switch {
	case err == nil:
		return true, nil
	case err == keyring.ErrNotFound:
		return false, nil
	}
	return false, err
}
