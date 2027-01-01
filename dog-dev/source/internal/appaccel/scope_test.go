package appaccel

import "testing"

// TestGitHubScopeIsNarrow guards the safety invariant: the interception scope
// must stay limited to GitHub-family hosts. Broadening this list would risk
// intercepting arbitrary HTTPS (e.g. banking) and breaking it via MITM.
func TestGitHubScopeIsNarrow(t *testing.T) {
	mustNot := []string{
		"baidu.com", "qq.com", "taobao.com", "alipay.com", "microsoft.com",
		"apple.com", "google.com", "cloudflare.com", "github.com.cn.evil.com",
		"api.github.com.attacker.net", "raw.githubusercontent.com.attacker.net",
	}
	for _, h := range mustNot {
		if IsGitHubHost(h, nil) {
			t.Fatalf("scope too broad: %q must not be intercepted", h)
		}
	}
	must := []string{
		"github.com", "gist.github.com", "api.github.com", "raw.githubusercontent.com",
		"objects.githubusercontent.com", "codeload.github.com", "uploads.github.com",
	}
	for _, h := range must {
		if !IsGitHubHost(h, nil) {
			t.Fatalf("scope too narrow: %q must be intercepted", h)
		}
	}
}

func TestDefaultOffPosture(t *testing.T) {
	// A freshly constructed manager with no Enable call must never apply rules.
	r := &recRunner{}
	m := NewManagerWithRunner(r, "37712", true, nil)
	if m.Status().Enabled || m.Status().RulesActive {
		t.Fatal("default posture must be off")
	}
	if len(r.calls) != 0 {
		t.Fatalf("default manager must not invoke iptables: %v", r.calls)
	}
}
