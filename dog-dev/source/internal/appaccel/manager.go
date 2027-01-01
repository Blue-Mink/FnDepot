package appaccel

import (
	"fmt"
	"os/exec"
	"strings"
)

// execIPTables is the production runner. It shells out to `iptables`.
type execIPTables struct{}

func (execIPTables) Run(args ...string) ([]byte, error) {
	cmd := exec.Command("iptables", args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return out, fmt.Errorf("iptables %s: %w (%s)", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return out, nil
}

// Status describes the current per-app acceleration state.
type Status struct {
	Enabled      bool      `json:"enabled"`
	RulesActive  bool      `json:"rules_active"`
	Port         string    `json:"port"`
	CAFallback   bool      `json:"ca_fallback"`
	SelectedApps []string  `json:"selected_apps"`
	Apps         []AppInfo `json:"apps"`
	Note         string    `json:"note"`
}

// Manager orchestrates app discovery and the iptables chain. It is wholly
// inert until Enable() is called; NewManager never touches the system.
type Manager struct {
	ipt     IPTablesRunner
	chain   *ChainManager
	enabled bool
	port    string
	caFB    bool
	logf    func(level, format string, args ...any)
}

// NewManager creates a manager with a real iptables runner. No side effects.
func NewManager(port string, caFallback bool, logf func(level, format string, args ...any)) *Manager {
	ipt := execIPTables{}
	return &Manager{ipt: ipt, chain: NewChainManager(ipt, port), port: port, caFB: caFallback, logf: logf}
}

// NewManagerWithRunner is used in tests to inject a fake iptables runner.
func NewManagerWithRunner(ipt IPTablesRunner, port string, caFallback bool, logf func(level, format string, args ...any)) *Manager {
	return &Manager{ipt: ipt, chain: NewChainManager(ipt, port), port: port, caFB: caFallback, logf: logf}
}

// SetCAFallback updates the certificate-fallback posture at runtime.
func (m *Manager) SetCAFallback(v bool) { m.caFB = v }

func (m *Manager) log(level, format string, args ...any) {
	if m.logf != nil {
		m.logf(level, format, args...)
	}
}

// Enable applies UID rules for the named apps. Only apps with a resolvable
// service UID are included; others are skipped and reported. Docker apps have
// no matching UID and are intentionally not covered.
func (m *Manager) Enable(selected []string) (Status, error) {
	apps, err := DiscoverApps()
	if err != nil {
		return m.Status(), err
	}
	want := map[string]bool{}
	for _, s := range selected {
		want[s] = true
	}
	var uids []int
	matched := map[string]bool{}
	for _, a := range apps {
		if want[a.Name] && a.HasUID {
			uids = append(uids, a.UID)
			matched[a.Name] = true
		}
	}
	if err := m.chain.ApplyRules(uids); err != nil {
		// Emergency rollback: if applying fails partially, remove our chain so we
		// never leave the system in a half-configured state.
		_ = m.chain.Disable()
		return m.Status(), err
	}
	m.enabled = true
	m.log("info", "按应用加速已启用：%d 个 UID 规则，端口 %s", len(uids), m.port)
	st := m.Status()
	st.SelectedApps = selected
	return st, nil
}

// Disable removes all rules immediately (emergency off). Always safe to call.
func (m *Manager) Disable() error {
	m.enabled = false
	if err := m.chain.Disable(); err != nil {
		return err
	}
	m.log("info", "按应用加速已停用：DOGDEV_APPS 规则已移除")
	return nil
}

// Purge fully removes our chain — used on app Stop.
func (m *Manager) Purge() error {
	m.enabled = false
	return m.chain.Purge()
}

// Status returns a snapshot. On discovery failure it still returns the
// enabled/rules state with an empty app list and a note, never an error.
func (m *Manager) Status() Status {
	st := Status{
		Enabled:     m.enabled,
		RulesActive: m.chain.installed,
		Port:        m.port,
		CAFallback:  m.caFB,
		Note:        "仅覆盖有独立服务账号的原生应用；Docker 容器流量不受此规则约束。",
	}
	if apps, err := DiscoverApps(); err == nil {
		st.Apps = apps
	} else {
		st.Note = "应用列表读取失败：" + err.Error()
	}
	return st
}
