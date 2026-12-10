//go:build wasm

package browser

import "webtyp.com/keyring"

const (
	ErrPasskeyUnsupported keyring.Error = "keyring: authenticator does not support the prf extension"
	ErrPasskeyNotEnrolled keyring.Error = "keyring: no passkey enrolled for this keyring"
	ErrSealerName         keyring.Error = "keyring: a sealer needs a name (who it belongs to, e.g. the app and the person)"
	ErrSealedShort        keyring.Error = "keyring: the sealed value is too short to have been sealed"
	ErrCannotOpen         keyring.Error = "keyring: the value was not sealed by this sealer, or its key was destroyed"
)
