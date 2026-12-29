package linux

import (
	"bufio"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"webtyp.com/keyring"
)

// busWithoutSecrets starts a private D-Bus with no service at all, like the one of a GitHub Actions runner.
func busWithoutSecrets(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("dbus-daemon"); err != nil {
		t.Skip("dbus-daemon is not installed")
	}
	dir := t.TempDir()
	conf := filepath.Join(dir, "bus.conf")
	if err := os.WriteFile(conf, []byte(`<busconfig><type>session</type><listen>unix:path=`+dir+`/bus</listen>
<policy context="default"><allow send_destination="*" eavesdrop="true"/><allow eavesdrop="true"/><allow own="*"/></policy></busconfig>`), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("dbus-daemon", "--config-file="+conf, "--nofork", "--print-address")
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	addr, err := bufio.NewReader(out).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(addr)
}

func TestMachineWithoutCredentialStoreIsUnavailable(t *testing.T) {
	// Every address here is private: an empty one would fall back to the session bus of whoever runs the tests, and
	// Set and DeleteAll would write to their real keyring.
	buses := map[string]string{
		"bus without the secrets service": busWithoutSecrets(t),
		"bus that does not answer":        "unix:path=" + filepath.Join(t.TempDir(), "nobody"),
	}
	for name, addr := range buses {
		t.Run(name, func(t *testing.T) {
			t.Setenv("DBUS_SESSION_BUS_ADDRESS", addr)
			p := New()
			_, getErr := p.Get("app", "KEY")
			for call, err := range map[string]error{
				"Get": getErr, "Set": p.Set("app", "KEY", "value"),
				"Delete": p.Delete("app", "KEY"), "DeleteAll": p.DeleteAll("app"),
			} {
				if !errors.Is(err, keyring.ErrUnavailable) {
					t.Errorf("%s = %v, want ErrUnavailable", call, err)
				}
			}
		})
	}
}
