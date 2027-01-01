package mirror

import (
	"errors"
	"testing"
	"time"

	"github.com/ghpp/ghpp/internal/config"
)

// 故障分型：硬故障计入 failStreak，软故障只扣分不熔断。
func TestRecordFaultSoftDoesNotTripBreaker(t *testing.T) {
	p := NewPool()
	m := config.Mirror{ID: "m1", Name: "soft", Enabled: true, Weight: 1, Kind: config.KindPrefix}

	for i := 0; i < 20; i++ {
		p.RecordFault(m.ID, FaultClientAbort, errors.New("client aborted"))
	}
	p.mu.RLock()
	st := p.stats[m.ID]
	streak := st.failStreak
	score := st.score
	p.mu.RUnlock()
	if streak != 0 {
		t.Fatalf("软故障不应递增 failStreak，实际=%d", streak)
	}
	if score >= 1 {
		t.Fatalf("软故障应温和扣分（score*=0.85），实际 score=%v", score)
	}
	if func() bool { ev, _ := p.ShouldEvict(m.ID, 3, time.Minute); return ev }() {
		t.Fatalf("20 次软故障不应触发熔断")
	}
}

func TestRecordFaultHardTripsBreaker(t *testing.T) {
	p := NewPool()
	m := config.Mirror{ID: "m2", Name: "hard", Enabled: true, Weight: 1, Kind: config.KindPrefix}
	for i := 0; i < 3; i++ {
		p.RecordFault(m.ID, FaultConnect, errors.New("dial tcp: connection refused"))
	}
	if !func() bool { ev, _ := p.ShouldEvict(m.ID, 3, time.Minute); return ev }() {
		t.Fatalf("3 次硬故障应触发熔断（阈值 3）")
	}
}

func TestFaultKindHardClassification(t *testing.T) {
	hard := []FaultKind{FaultConnect, FaultTimeoutTTF, FaultHTTP5xx, FaultTLSVerify}
	soft := []FaultKind{FaultClientAbort, FaultWrongContent, FaultUnknown}
	for _, k := range hard {
		if !k.hard() {
			t.Errorf("%s 应判为硬故障", k)
		}
	}
	for _, k := range soft {
		if k.hard() {
			t.Errorf("%s 应判为软故障", k)
		}
	}
}

// RejectCode：停用的源应给出 disabled 拒绝原因，且不在候选集里。
func TestRankedWithRejectsDisabled(t *testing.T) {
	p := NewPool()
	mirrors := []config.Mirror{
		{ID: "on", Name: "on", Enabled: true, Weight: 1, Kind: config.KindPrefix},
		{ID: "off", Name: "off", Enabled: false, Weight: 1, Kind: config.KindPrefix},
	}
	cands, rejects := p.RankedWithRejects(mirrors, config.CatRaw)
	if len(cands) != 1 || cands[0].Name != "on" {
		t.Fatalf("候选应只含 on，实际=%v", cands)
	}
	if rejects["off"] != RejectDisabled {
		t.Fatalf("off 的拒绝原因应为 disabled，实际=%v", rejects["off"])
	}
	if _, ok := rejects["on"]; ok {
		t.Fatalf("on 参与竞争，不应有拒绝原因")
	}
}

// 冷却源应给 cooldown 原因。
func TestRankedWithRejectsCooldown(t *testing.T) {
	p := NewPool()
	m := config.Mirror{ID: "cold", Name: "cold", Enabled: true, Weight: 1, Kind: config.KindPrefix}
	p.mu.Lock()
	p.stats[m.ID] = &stat{id: m.ID, score: 10}
	p.stats[m.ID].cooldown = time.Now().Add(time.Minute)
	p.mu.Unlock()
	_, rejects := p.RankedWithRejects([]config.Mirror{m}, config.CatRaw)
	if rejects["cold"] != RejectCooldown {
		t.Fatalf("冷却源拒绝原因应为 cooldown，实际=%v", rejects["cold"])
	}
}
