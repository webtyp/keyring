package frontend

import (
	"webtyp.com/js"

	"webtyp.com/await"
	"webtyp.com/keyring"
)

func ensureKeys() (js.Value, error) {
	if cachedDEKHandle.Truthy() {
		return cachedDEKHandle, nil
	}

	kekRec, err := getKEKRecord(recordDevice)
	switch {
	case err == nil:
		dek, err := unwrapDEK(kekRec.WrappedDEK, kekRec.Key, false)
		if err != nil {
			return js.Undefined(), keyring.Wrap("keyring/frontend: unwrap device DEK", err)
		}
		cachedDEKHandle = dek
		return dek, nil
	case err != keyring.ErrNotFound:
		return js.Undefined(), err
	}
	// sin llave del equipo: primer uso en este navegador → se crea

	subtle := getSubtle()

	genKEKOpts := jsObject.New()
	genKEKOpts.Set("name", "AES-KW")
	genKEKOpts.Set("length", 256)
	usagesKEK := js.Global().Get("Array").New("wrapKey", "unwrapKey")

	kekPromise := subtle.Call("generateKey", genKEKOpts, false, usagesKEK)
	deviceKEK, err := await.Promise(kekPromise)
	if err != nil {
		return js.Undefined(), keyring.Wrap("keyring/frontend: generate device KEK", err)
	}

	wrappedDEK, err := newWrappedDEK(deviceKEK)
	if err != nil {
		return js.Undefined(), err
	}
	if err := putKEKRecord(recordDevice, deviceKEK, wrappedDEK); err != nil {
		return js.Undefined(), keyring.Wrap("keyring/frontend: putKEKRecord", err)
	}

	dek, err := unwrapDEK(wrappedDEK, deviceKEK, false)
	if err != nil {
		return js.Undefined(), keyring.Wrap("keyring/frontend: unwrap DEK", err)
	}

	cachedDEKHandle = dek
	return dek, nil
}

func unwrapDEK(wrappedDEK []byte, kek js.Value, extractable bool) (js.Value, error) {
	subtle := getSubtle()
	alg := jsObject.New()
	alg.Set("name", "AES-GCM")

	usages := js.Global().Get("Array").New("encrypt", "decrypt")
	wrappedArr := sliceToUint8Array(wrappedDEK)

	unwrapPromise := subtle.Call("unwrapKey", "raw", wrappedArr, kek, "AES-KW", alg, extractable, usages)
	dek, err := await.Promise(unwrapPromise)
	if err != nil {
		return js.Undefined(), err
	}
	return dek, nil
}

func encryptAESGCM(dek js.Value, iv []byte, plaintext []byte) ([]byte, error) {
	subtle := getSubtle()
	alg := jsObject.New()
	alg.Set("name", "AES-GCM")
	alg.Set("iv", sliceToUint8Array(iv))

	promise := subtle.Call("encrypt", alg, dek, sliceToUint8Array(plaintext))
	cipherAB, err := await.Promise(promise)
	if err != nil {
		return nil, err
	}
	return arrayBufferToSlice(cipherAB), nil
}

func decryptAESGCM(dek js.Value, iv []byte, ciphertext []byte) ([]byte, error) {
	subtle := getSubtle()
	alg := jsObject.New()
	alg.Set("name", "AES-GCM")
	alg.Set("iv", sliceToUint8Array(iv))

	promise := subtle.Call("decrypt", alg, dek, sliceToUint8Array(ciphertext))
	plainAB, err := await.Promise(promise)
	if err != nil {
		return nil, keyring.ErrNotFound
	}
	return arrayBufferToSlice(plainAB), nil
}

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
		return nil, keyring.Wrap("keyring/frontend: generate DEK", err)
	}
	wrappedAB, err := await.Promise(subtle.Call("wrapKey", "raw", tempDEK, kek, "AES-KW"))
	if err != nil {
		return nil, keyring.Wrap("keyring/frontend: wrap DEK", err)
	}
	return arrayBufferToSlice(wrappedAB), nil
}
