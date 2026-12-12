//go:build windows

package processrouter

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/amamiyakokoro/kokorobox-service/internal/winfirewall"
)

type windowsFirewall struct{}

const legacyUDPRelayRule = FirewallRuleGroup + " UDP Relay"

func newProcessRouterFirewall() firewallController { return windowsFirewall{} }

func routerFirewallRules(binaryPath string) []winfirewall.Rule {
	return []winfirewall.Rule{
		winfirewall.Inbound(FirewallRuleGroup+" TCP Relay", FirewallRuleGroup, binaryPath, 6, strconv.Itoa(TCPRelayPort)),
	}
}

func (windowsFirewall) Ensure(binaryPath string) error {
	if err := validateFirewallBinaryPath(binaryPath); err != nil {
		return err
	}
	return applyFirewall(winfirewall.Ensure, binaryPath)
}

func (windowsFirewall) Check(binaryPath string) error {
	if err := validateFirewallBinaryPath(binaryPath); err != nil {
		return err
	}
	return applyFirewall(winfirewall.Check, binaryPath)
}

func (windowsFirewall) Remove() error { return applyFirewall(winfirewall.Remove, "") }

// RemoveLegacyUDPFirewallRule also runs on upgrades with routing disabled.
// No router executable or TCP exception is required for this migration.
func RemoveLegacyUDPFirewallRule() error {
	return winfirewall.Apply(FirewallRuleGroup, nil, winfirewall.Remove, true, legacyUDPRelayRule)
}

func applyFirewall(mode winfirewall.Mode, binaryPath string) error {
	if err := winfirewall.Apply(FirewallRuleGroup, routerFirewallRules(binaryPath), mode, true, legacyUDPRelayRule); err != nil {
		return fmt.Errorf("manage application-routing firewall rules: %w", err)
	}
	return nil
}

func validateFirewallBinaryPath(binaryPath string) error {
	if !filepath.IsAbs(binaryPath) || !strings.EqualFold(filepath.Base(binaryPath), "kokorobox-process-router.exe") || strings.ContainsRune(binaryPath, 0) {
		return errors.New("invalid process router path for firewall rule")
	}
	info, err := os.Stat(binaryPath)
	if err != nil {
		return fmt.Errorf("stat process router for firewall rule: %w", err)
	}
	if !info.Mode().IsRegular() {
		return errors.New("process router path is not a regular file")
	}
	return nil
}
