//go:build windows

package processrouter

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/amamiyakokoro/kokorobox-service/internal/winfirewall"
)

func TestFirewallPolicyIsScopedToTheRouterAndTCPRelay(t *testing.T) {
	path := "C:/Program Files/KokoroBox Service/process-router/kokorobox-process-router.exe"
	rules := routerFirewallRules(path)
	want := winfirewall.Rule{
		Name: "KokoroBox Application Routing TCP Relay", Group: "KokoroBox Application Routing",
		Application: path, Protocol: 6, LocalPorts: "34010", RemotePorts: "*",
		LocalAddresses: "*", RemoteAddresses: "*", Direction: 1, Action: 1,
		Profiles: winfirewall.AllProfiles, InterfaceTypes: "All", Enabled: true,
	}
	if len(rules) != 1 || rules[0] != want {
		t.Fatalf("unexpected relay policy: %+v", rules)
	}
	if legacyUDPRelayRule != "KokoroBox Application Routing UDP Relay" {
		t.Fatal("cleanup must use the old display name")
	}
}

func TestFirewallRejectsInvalidPathsBeforeAccessingPolicy(t *testing.T) {
	for _, path := range []string{"kokorobox-process-router.exe", "C:/router/other.exe", "C:/router/kokorobox-process-router.exe" + string(rune(0))} {
		if err := (windowsFirewall{}).Ensure(path); err == nil {
			t.Fatalf("ensure accepted %q", path)
		}
		if err := (windowsFirewall{}).Check(path); err == nil {
			t.Fatalf("check accepted %q", path)
		}
	}
	dir := filepath.Join(t.TempDir(), "kokorobox-process-router.exe")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := validateFirewallBinaryPath(dir); err == nil {
		t.Fatal("accepted directory")
	}
	file := filepath.Join(t.TempDir(), "kokorobox-process-router.exe")
	if err := os.WriteFile(file, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := validateFirewallBinaryPath(file); err != nil {
		t.Fatal(err)
	}
}
