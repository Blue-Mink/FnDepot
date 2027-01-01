package proxy

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"net"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/ghpp/ghpp/internal/config"
)

// ---- helpers ----

func fsniCert(t *testing.T, names ...string) (tls.Certificate, *x509.Certificate) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(time.Now().UnixNano()),
		Subject:               pkix.Name{CommonName: names[0]},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IsCA:                  true,
		BasicConstraintsValid: true,
	}
	for _, n := range names {
		if ip := net.ParseIP(n); ip != nil {
			tmpl.IPAddresses = append(tmpl.IPAddresses, ip)
		} else {
			tmpl.DNSNames = append(tmpl.DNSNames, n)
		}
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	parsed, _ := x509.ParseCertificate(der)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, parsed
}

// fsniServer 起一个 TLS 服务，记录每次握线的 SNI；可按 SNI 选证书。
type fsniServer struct {
	ln   net.Listener
	addr string
	mu   sync.Mutex
	snis []string
}

func fsniStartServer(t *testing.T, certFor func(sni string) tls.Certificate) *fsniServer {
	t.Helper()
	s := &fsniServer{}
	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		GetConfigForClient: func(chi *tls.ClientHelloInfo) (*tls.Config, error) {
			s.mu.Lock()
			s.snis = append(s.snis, chi.ServerName)
			s.mu.Unlock()
			return &tls.Config{Certificates: []tls.Certificate{certFor(chi.ServerName)}}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	s.ln, s.addr = ln, ln.Addr().String()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				tc := c.(*tls.Conn)
				if err := tc.Handshake(); err != nil {
					c.Close()
					return
				}
				c.Write([]byte("HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\nok"))
				c.Close()
			}(c)
		}
	}()
	return s
}

func (s *fsniServer) close() { s.ln.Close() }

func (s *fsniServer) allSNIs() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.snis...)
}

// 反向/盲点：exclude 子域与相似域名；端口；大小写；SNI 空仍启用；VerifyHost 透传。
func TestFakeSNIForEdgeCases(t *testing.T) {
	e := &Engine{hosts: map[string]config.GHHost{
		"github.com": {}, "raw.githubusercontent.com": {}, "githubusercontent.com": {},
	}}
	cfg := &config.Config{FakeSNI: config.FakeSNIConfig{
		Enabled: true, SNI: "www.baidu.com", VerifyHost: false,
		Exclude: []string{" raw.githubusercontent.com ", "api.github.com"},
	}}
	cases := []struct {
		host string
		want bool
	}{
		{"github.com:443", true},
		{"GITHUB.COM", true},
		{"gist.github.com", true},
		{"raw.githubusercontent.com", false},     // exclude 命中（带空格应 trim）
		{"api.github.com", false},                // exclude 命中
		{"xapi.github.com", true},                // 相似域名不被 exclude 误伤
		{"notgithub.com", false},                 // 非受管
		{"github.com.evil.test", false},          // 非受管（后缀不是 .github.com）
		{"evil-raw.githubusercontent.com", true}, // 受 githubusercontent.com 管辖
	}
	for _, c := range cases {
		got := e.fakeSNIFor(cfg, c.host)
		if (got != nil) != c.want {
			t.Errorf("host=%q enabled=%v want=%v", c.host, got != nil, c.want)
		}
		if got != nil && (got.SNI != "www.baidu.com" || got.VerifyHost) {
			t.Errorf("host=%q cfg 透传错误: %+v", c.host, got)
		}
	}
	// SNI 为空仍应启用（显式不发 SNI 是有效配置）
	cfg2 := &config.Config{FakeSNI: config.FakeSNIConfig{Enabled: true, SNI: ""}}
	if got := e.fakeSNIFor(cfg2, "github.com"); got == nil {
		t.Fatal("SNI 为空仍应启用伪装")
	}
}

// 反向（安全核心）：VerifyHost=false 时，即便 SNI 用 decoy，对端若只回 decoy 证书也必须被拒
// —— 证书按【连接主机】而非 decoy 校验，防止中间人用 decoy 证书骗过。
func TestFakeSNIRejectsDecoyCert(t *testing.T) {
	decoy := "www.baidu.com"
	decoyTLS, decoyParsed := fsniCert(t, decoy)
	pool := x509.NewCertPool()
	pool.AddCert(decoyParsed)
	orig := fakeSNISystemRoots
	fakeSNISystemRoots = func() *x509.CertPool { return pool }
	defer func() { fakeSNISystemRoots = orig }()

	srv := fsniStartServer(t, func(sni string) tls.Certificate { return decoyTLS })
	defer srv.close()

	client := &http.Client{Transport: newFakeSNITransport(http.DefaultTransport.(*http.Transport).Clone())}
	ctx := withFakeSNI(context.Background(), &config.FakeSNIConfig{
		Enabled: true, SNI: decoy, VerifyHost: false,
	})
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://"+srv.addr+"/", nil)
	if _, err := client.Do(req); err == nil {
		t.Fatal("VerifyHost=false 时 decoy 证书应被拒绝（真实主机名校验失败）")
	}
	found := false
	for _, sni := range srv.allSNIs() {
		if sni == decoy {
			found = true
		}
	}
	if !found {
		t.Fatal("未观测到 decoy SNI（伪装未出现在握线上）")
	}
}

// 正向（盲点）：VerifyHost=false 时，对端用【真实连接主机】证书应答 → 必须成功，
// 且 SNI 仍是 decoy。证明"SNI 与证书校验分离"在真链路上成立（不是只会拒绝）。
func TestFakeSNIRealHostCertAccepted(t *testing.T) {
	decoy := "www.baidu.com"
	realCert, realParsed := fsniCert(t, "127.0.0.1")
	pool := x509.NewCertPool()
	pool.AddCert(realParsed)
	orig := fakeSNISystemRoots
	fakeSNISystemRoots = func() *x509.CertPool { return pool }
	defer func() { fakeSNISystemRoots = orig }()

	srv := fsniStartServer(t, func(sni string) tls.Certificate { return realCert })
	defer srv.close()

	client := &http.Client{Transport: newFakeSNITransport(http.DefaultTransport.(*http.Transport).Clone())}
	ctx := withFakeSNI(context.Background(), &config.FakeSNIConfig{
		Enabled: true, SNI: decoy, VerifyHost: false,
	})
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://"+srv.addr+"/", nil)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("真实主机名证书应被接受: %v", err)
	}
	resp.Body.Close()
	found := false
	for _, sni := range srv.allSNIs() {
		if sni == decoy {
			found = true
		}
	}
	if !found {
		t.Fatal("未观测到 decoy SNI")
	}
}

// 反向（高风险模式）：VerifyHost=true 时证书按 decoy 校验，真实主机名证书应被拒。
func TestFakeSNIVerifyHostTrueRejectsRealCert(t *testing.T) {
	decoy := "www.baidu.com"
	realCert, realParsed := fsniCert(t, "127.0.0.1")
	pool := x509.NewCertPool()
	pool.AddCert(realParsed)
	orig := fakeSNISystemRoots
	fakeSNISystemRoots = func() *x509.CertPool { return pool }
	defer func() { fakeSNISystemRoots = orig }()

	srv := fsniStartServer(t, func(sni string) tls.Certificate { return realCert })
	defer srv.close()

	client := &http.Client{Transport: newFakeSNITransport(http.DefaultTransport.(*http.Transport).Clone())}
	ctx := withFakeSNI(context.Background(), &config.FakeSNIConfig{
		Enabled: true, SNI: decoy, VerifyHost: true,
	})
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://"+srv.addr+"/", nil)
	if resp, err := client.Do(req); err == nil {
		resp.Body.Close()
		t.Fatal("VerifyHost=true 时真实主机名证书应被拒（按 decoy 校验失败）")
	}
}

// 并发隔离（盲点）：同一 transport 上两个请求各带不同 decoy SNI，
// 断言各自发出各自的 SNI —— context value 无串扰（并发串扰是隐蔽 bug）。
func TestFakeSNIConcurrentNoCrosstalk(t *testing.T) {
	decoyA, decoyB := "a.example.com", "b.example.com"
	_, decoyCertA := fsniCert(t, decoyA)
	_, decoyCertB := fsniCert(t, decoyB)
	pool := x509.NewCertPool()
	pool.AddCert(decoyCertA)
	pool.AddCert(decoyCertB)
	orig := fakeSNISystemRoots
	fakeSNISystemRoots = func() *x509.CertPool { return pool }
	defer func() { fakeSNISystemRoots = orig }()

	srv := fsniStartServer(t, func(sni string) tls.Certificate {
		if sni == decoyB {
			// 返回可用证书，客户端侧会按 127.0.0.1 校验失败，但握线已发生、SNI 已记录
			b, _ := fsniCert(t, decoyB, "127.0.0.1")
			return b
		}
		a, _ := fsniCert(t, decoyA, "127.0.0.1")
		return a
	})
	defer srv.close()

	client := &http.Client{Transport: newFakeSNITransport(http.DefaultTransport.(*http.Transport).Clone())}
	var wg sync.WaitGroup
	for _, decoy := range []string{decoyA, decoyB} {
		wg.Add(1)
		go func(d string) {
			defer wg.Done()
			ctx := withFakeSNI(context.Background(), &config.FakeSNIConfig{
				Enabled: true, SNI: d, VerifyHost: false,
			})
			req, _ := http.NewRequestWithContext(ctx, "GET", "https://"+srv.addr+"/", nil)
			if resp, err := client.Do(req); err == nil {
				resp.Body.Close()
			}
		}(decoy)
	}
	wg.Wait()

	seen := map[string]bool{}
	for _, sni := range srv.allSNIs() {
		seen[sni] = true
	}
	if !seen[decoyA] || !seen[decoyB] {
		t.Fatalf("并发 context 串扰：期望同时看到两个 decoy SNI，实际=%v", seen)
	}
}

// 热切换（盲点）：同一 Engine 上改 config.Enabled 立即生效，无需重建引擎。
func TestFakeSNIHotToggle(t *testing.T) {
	e := &Engine{hosts: map[string]config.GHHost{"github.com": {}}}
	cfg := &config.Config{FakeSNI: config.FakeSNIConfig{Enabled: false, SNI: "www.baidu.com"}}
	if e.fakeSNIFor(cfg, "github.com") != nil {
		t.Fatal("默认关闭时不应伪装")
	}
	cfg.FakeSNI.Enabled = true
	if e.fakeSNIFor(cfg, "github.com") == nil {
		t.Fatal("开启后应立即伪装（热切换）")
	}
	cfg.FakeSNI.Enabled = false
	if e.fakeSNIFor(cfg, "github.com") != nil {
		t.Fatal("再次关闭后应立即停止伪装")
	}
}
