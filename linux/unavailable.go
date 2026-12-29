package linux

import (
	"errors"
	"fmt"
	"strings"

	"webtyp.com/dbus"
	"webtyp.com/keyring"
)

// D-Bus answers with these names when nobody on the bus keeps secrets: a CI runner, a server without a desktop.
const (
	dbusNoSuchService = "org.freedesktop.DBus.Error.ServiceUnknown"
	dbusNoOwner       = "org.freedesktop.DBus.Error.NameHasNoOwner"
	dbusNoReply       = "org.freedesktop.DBus.Error.NoReply"
	dbusCannotStart   = "org.freedesktop.DBus.Error.Spawn." // prefix: the service exists but could not be started
)

// failed names the step that failed. Every error of this backend goes through here, so a machine without a
// credential store always answers keyring.ErrUnavailable, whichever call noticed it first.
func failed(step string, err error) error {
	if storeIsMissing(err) && !errors.Is(err, keyring.ErrUnavailable) {
		err = fmt.Errorf("%w: %w", keyring.ErrUnavailable, err)
	}
	return keyring.Wrap("keyring/linux: "+step, err)
}

func storeIsMissing(err error) bool {
	var call *dbus.CallError
	if errors.As(err, &call) {
		return call.Name == dbusNoSuchService || call.Name == dbusNoOwner || call.Name == dbusNoReply ||
			strings.HasPrefix(call.Name, dbusCannotStart)
	}
	return errors.Is(err, dbus.ErrClosed) || errors.Is(err, dbus.ErrCallTimeout)
}

// cannotConnect is the answer when there is no session bus to ask.
func cannotConnect(err error) error {
	return failed("NewSecretService", fmt.Errorf("%w: %w", keyring.ErrUnavailable, err))
}
