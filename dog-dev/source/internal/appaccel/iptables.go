package appaccel

import (
	"fmt"
	"strings"
)

// Constants for the dedicated, isolated chain. We never touch the built-in
// chains except for one jump in OUTPUT, and we always remove our own jump on
// Disable/Stop. This is what makes enabling/disabling reversible.
const (
	ChainName  = "DOGDEV_APPS"
	OwnerMatch = "owner"
	TargetPort = "443"
)

// IPTablesRunner abstracts iptables so the rule engine can be unit-tested
// without root or iptables. Production injects a runner that calls the binary.
type IPTablesRunner interface {
	// Run executes an iptables command with arguments (without the "iptables" program itself).
	Run(args ...string) ([]byte, error)
}

// ChainManager manages the DOGDEV_APPS chain and its single jump in OUTPUT.
type ChainManager struct {
	ipt       IPTablesRunner
	port      string // transparent listener port to REDIRECT to
	installed bool
}

func NewChainManager(ipt IPTablesRunner, transparentPort string) *ChainManager {
	if transparentPort == "" {
		transparentPort = "37712"
	}
	return &ChainManager{ipt: ipt, port: transparentPort}
}

// ensureChain creates the chain if missing and empties it. Idempotent.
func (m *ChainManager) ensureChain() error {
	// 用 -L <chain> -n 检查链是否存在（存在 rc=0，不存在 rc!=0）。
	// 旧代码误用 "-n <chain>"（无 command），iptables 报 no command specified，
	// 链已存在时会错误走 -N 并因 Chain already exists 早退。
	if _, err := m.ipt.Run("-t", "nat", "-L", ChainName, "-n"); err != nil {
		if _, err2 := m.ipt.Run("-t", "nat", "-N", ChainName); err2 != nil {
			// treat as success only if chain now exists
			if _, e := m.ipt.Run("-t", "nat", "-L", ChainName, "-n"); e != nil {
				return fmt.Errorf("create chain %s: %w", ChainName, err2)
			}
		}
	}
	// flush our own chain only
	if _, err := m.ipt.Run("-t", "nat", "-F", ChainName); err != nil {
		return fmt.Errorf("flush chain %s: %w", ChainName, err)
	}
	return nil
}

// ensureJump adds the single jump from nat OUTPUT to our chain, if absent.
func (m *ChainManager) ensureJump() error {
	spec := []string{"-t", "nat", "-C", "OUTPUT", "-j", ChainName}
	if _, err := m.ipt.Run(spec...); err == nil {
		return nil // already present
	}
	add := []string{"-t", "nat", "-A", "OUTPUT", "-j", ChainName}
	if _, err := m.ipt.Run(add...); err != nil {
		return fmt.Errorf("add OUTPUT jump: %w", err)
	}
	return nil
}

// removeJump removes our OUTPUT jump if present. Safe to call repeatedly.
func (m *ChainManager) removeJump() error {
	spec := []string{"-t", "nat", "-C", "OUTPUT", "-j", ChainName}
	if _, err := m.ipt.Run(spec...); err != nil {
		return nil // not present
	}
	_, err := m.ipt.Run("-t", "nat", "-D", "OUTPUT", "-j", ChainName)
	return err
}

// ruleForUID returns the argument list for one UID's REDIRECT rule.
// We match only TCP dport 443 from a specific UID, excluding loopback.
func (m *ChainManager) ruleForUID(uid int) []string {
	return []string{
		"-t", "nat", "-A", ChainName,
		"-m", OwnerMatch, "--uid-owner", fmt.Sprintf("%d", uid),
		"-p", "tcp", "--dport", TargetPort,
		"!", "-o", "lo",
		"-j", "REDIRECT", "--to-ports", m.port,
	}
}

// ApplyRules atomically (best-effort) rebuilds the chain with rules for uids.
// It first guarantees the chain and jump exist, then flushes and repopulates.
func (m *ChainManager) ApplyRules(uids []int) error {
	if err := m.ensureChain(); err != nil {
		return err
	}
	if err := m.ensureJump(); err != nil {
		return err
	}
	// flush again here so callers can safely re-apply without duplicates
	if _, err := m.ipt.Run("-t", "nat", "-F", ChainName); err != nil {
		return fmt.Errorf("flush before apply: %w", err)
	}
	for _, uid := range uids {
		if uid <= 0 {
			continue
		}
		if _, err := m.ipt.Run(m.ruleForUID(uid)...); err != nil {
			return fmt.Errorf("rule for uid %d: %w", uid, err)
		}
	}
	m.installed = true
	return nil
}

// Disable removes our jump and flushes our chain; the chain itself is kept
// (empty and inert) so re-enabling is cheap. This is the emergency "off" path.
func (m *ChainManager) Disable() error {
	if err := m.removeJump(); err != nil {
		return err
	}
	// best effort flush; ignore errors if chain somehow missing
	_, _ = m.ipt.Run("-t", "nat", "-F", ChainName)
	m.installed = false
	return nil
}

// Purge fully removes our jump and chain — used on Stop so the system is left
// exactly as before installation.
func (m *ChainManager) Purge() error {
	if err := m.removeJump(); err != nil {
		return err
	}
	_, _ = m.ipt.Run("-t", "nat", "-F", ChainName)
	_, _ = m.ipt.Run("-t", "nat", "-X", ChainName)
	m.installed = false
	return nil
}

// RulesForUIDs is a pure helper returning all rule argument slices; useful for
// tests and dry-run output without executing anything.
func RulesForUIDs(port string, uids []int) [][]string {
	m := NewChainManager(&noopRunner{}, port)
	var out [][]string
	for _, uid := range uids {
		out = append(out, m.ruleForUID(uid))
	}
	return out
}

type noopRunner struct{}

func (noopRunner) Run(args ...string) ([]byte, error) { return nil, nil }

// DescribeRule renders a rule for human display in dry-run output.
func DescribeRule(args []string) string {
	return "iptables " + strings.Join(args, " ")
}
