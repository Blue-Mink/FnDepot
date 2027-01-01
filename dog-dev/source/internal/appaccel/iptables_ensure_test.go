package appaccel

import (
	"fmt"
	"strings"
	"testing"
)

// chainProbeRunner 只认标准检查命令 "-t nat -L <chain> -n"。
// 旧实现误用 "-t nat -n <chain>"（iptables 报 no command specified），
// 链已存在时会错误地走到 -N 并因 Chain already exists 失败。
type chainProbeRunner struct {
	exists bool
	calls  [][]string
}

func (r *chainProbeRunner) Run(args ...string) ([]byte, error) {
	r.calls = append(r.calls, args)
	s := strings.Join(args, " ")
	if strings.Contains(s, "-L") && strings.Contains(s, ChainName) {
		if r.exists {
			return nil, nil
		}
		return nil, fmt.Errorf("No chain/target/match by that name")
	}
	if strings.Contains(s, "-N") && strings.Contains(s, ChainName) {
		if r.exists {
			return nil, fmt.Errorf("Chain already exists")
		}
		r.exists = true
		return nil, nil
	}
	if strings.Contains(s, "-n") && !strings.Contains(s, "-L") && strings.Contains(s, ChainName) {
		return nil, fmt.Errorf("no command specified")
	}
	return nil, nil
}

func TestEnsureChainIdempotentWhenExists(t *testing.T) {
	r := &chainProbeRunner{exists: true}
	m := NewChainManager(r, "37712")
	if err := m.ensureChain(); err != nil {
		t.Fatalf("链已存在时 ensureChain 应幂等成功，实际: %v", err)
	}
}

func TestEnsureChainCreatesWhenMissing(t *testing.T) {
	r := &chainProbeRunner{exists: false}
	m := NewChainManager(r, "37712")
	if err := m.ensureChain(); err != nil {
		t.Fatalf("链不存在时 ensureChain 应创建成功，实际: %v", err)
	}
	if !r.exists {
		t.Fatal("链不存在时应创建链")
	}
}
