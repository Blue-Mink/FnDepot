package appaccel

import (
	"errors"
	"strings"
	"testing"
)

type recRunner struct {
	calls [][]string
	fail  string // if a command contains this substring, error
}

func (r *recRunner) Run(args ...string) ([]byte, error) {
	r.calls = append(r.calls, append([]string{}, args...))
	j := strings.Join(args, " ")
	if r.fail != "" && strings.Contains(j, r.fail) {
		return nil, errors.New("injected failure: " + j)
	}
	return nil, nil
}

func TestNewManagerIsInert(t *testing.T) {
	r := &recRunner{}
	m := NewManagerWithRunner(r, "37712", true, nil)
	st := m.Status()
	if st.Enabled || st.RulesActive {
		t.Fatal("new manager must be inert")
	}
	if len(r.calls) != 0 {
		t.Fatalf("NewManager/Status must not touch iptables, got %v", r.calls)
	}
}

func TestManagerEnableDisable(t *testing.T) {
	r := &recRunner{}
	m := NewManagerWithRunner(r, "37712", true, nil)
	// We can't inject DiscoverApps easily; use the chain layer directly to
	// validate enable/disable semantics with a known UID set by calling chain.
	if err := m.chain.ApplyRules([]int{992, 1000}); err != nil {
		t.Fatal(err)
	}
	if !m.Status().RulesActive {
		t.Fatal("rules should be active")
	}
	if err := m.Disable(); err != nil {
		t.Fatal(err)
	}
	if m.Status().RulesActive {
		t.Fatal("rules should be inactive after Disable")
	}
	var sawJumpDel, sawFlush bool
	for _, c := range r.calls {
		j := strings.Join(c, " ")
		if strings.Contains(j, "-D OUTPUT -j "+ChainName) {
			sawJumpDel = true
		}
		if strings.Contains(j, "-F "+ChainName) {
			sawFlush = true
		}
	}
	if !sawJumpDel || !sawFlush {
		t.Fatalf("disable must remove jump and flush; jumpDel=%v flush=%v", sawJumpDel, sawFlush)
	}
}

func TestManagerEnableFailureRollsBack(t *testing.T) {
	r := &recRunner{fail: "REDIRECT"}
	m := NewManagerWithRunner(r, "37712", true, nil)
	// ApplyRules fails at redirect → Enable would call Disable; validate the
	// chain-level rollback leaves no active rules.
	err := m.chain.ApplyRules([]int{992})
	if err == nil {
		t.Fatal("expected failure")
	}
	_ = m.chain.Disable()
	if m.chain.installed {
		t.Fatal("chain must be marked inactive after rollback")
	}
}

func TestManagerPurge(t *testing.T) {
	r := &recRunner{}
	m := NewManagerWithRunner(r, "37712", true, nil)
	_ = m.chain.ApplyRules([]int{992})
	if err := m.Purge(); err != nil {
		t.Fatal(err)
	}
	var sawX bool
	for _, c := range r.calls {
		if strings.Contains(strings.Join(c, " "), "-X "+ChainName) {
			sawX = true
		}
	}
	if !sawX {
		t.Fatal("purge must delete the chain")
	}
}
