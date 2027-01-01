package proxy

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/ghpp/ghpp/internal/mirror"
)

// TestAbortMatch 覆盖 dev-sidecar 借鉴的快速失败清单：精确、通配、大小写、
// 去端口、空清单、以及不误伤相邻域名。
func TestAbortMatch(t *testing.T) {
	patterns := []string{"bad.example.com", "*.blocked.test", "  "}
	cases := []struct {
		host string
		want bool
	}{
		{"bad.example.com", true},
		{"BAD.EXAMPLE.COM", true},           // 大小写不敏感
		{"bad.example.com:443", true},       // 去端口
		{"a.blocked.test", true},            // 通配命中
		{"b.c.blocked.test", true},          // 多级通配
		{"blocked.test", false},             // 通配不应命中裸后缀本身（suffix 前带点）
		{"notbad.example.com", false},       // 不能子串误伤
		{"bad.example.com.evil.net", false}, // 不能后缀误伤
		{"", false},                         // 空 host
	}
	for _, c := range cases {
		if got := abortMatch(c.host, patterns); got != c.want {
			t.Errorf("abortMatch(%q) = %v, want %v", c.host, got, c.want)
		}
	}
	if abortMatch("anything.com", nil) {
		t.Error("空清单不应命中任何 host")
	}
}

// TestWriteProblemJSON 是 literal-\n 修复的回归：problem+json 必须是合法 JSON，
// 且不得在对象后面残留字面 "\\n"（此前 raw string + "\\n" 会产出非法 JSON）。
func TestWriteProblemJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	writeProblemJSON(rec, "request aborted by policy", "host is on the abort deny-list", 403)

	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/problem+json") {
		t.Errorf("Content-Type = %q, want problem+json", ct)
	}
	if rec.Code != 403 {
		t.Errorf("status = %d, want 403", rec.Code)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", rec.Header().Get("Cache-Control"))
	}
	body := rec.Body.String()
	if strings.Contains(body, `\n`) {
		t.Errorf("problem+json body 含字面 \\n: %q", body)
	}
	var p struct {
		Type   string `json:"type"`
		Title  string `json:"title"`
		Status int    `json:"status"`
		Detail string `json:"detail"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
		t.Fatalf("problem+json 非法 JSON: %v, body=%q", err, body)
	}
	if p.Status != 403 || p.Title != "request aborted by policy" || p.Detail == "" {
		t.Errorf("problem+json 字段不符: %+v", p)
	}
	if cl := rec.Header().Get("Content-Length"); cl != strconv.Itoa(rec.Body.Len()) {
		t.Errorf("Content-Length = %q, body len=%d", cl, rec.Body.Len())
	}
}

// timeoutErr 实现 net.Error 且 Timeout()=true，验证 classifyFault 走接口分支。
type timeoutErr struct{}

func (timeoutErr) Error() string   { return "some opaque net failure" }
func (timeoutErr) Timeout() bool   { return true }
func (timeoutErr) Temporary() bool { return true }

// TestClassifyFault 覆盖失败分型：软故障（客户端取消）与硬故障（连接/超时/TLS）
// 映射到正确 FaultKind。
func TestClassifyFault(t *testing.T) {
	cases := []struct {
		err  error
		want mirror.FaultKind
	}{
		{nil, mirror.FaultUnknown},
		{errors.New("client aborted the request"), mirror.FaultClientAbort},
		{errors.New("context canceled"), mirror.FaultClientAbort},
		{errors.New("tls: failed to verify certificate"), mirror.FaultTLSVerify},
		{errors.New("x509: certificate signed by unknown authority"), mirror.FaultTLSVerify},
		{errors.New("Get x: i/o timeout"), mirror.FaultTimeoutTTF},
		{errors.New("dial tcp: deadline exceeded"), mirror.FaultTimeoutTTF},
		{timeoutErr{}, mirror.FaultTimeoutTTF}, // 经 net.Error 接口识别
		{errors.New("connection refused"), mirror.FaultConnect},
		{errors.New("something new"), mirror.FaultConnect},
	}
	for _, c := range cases {
		if got := classifyFault(c.err); got != c.want {
			t.Errorf("classifyFault(%v) = %q, want %q", c.err, got, c.want)
		}
	}
}
