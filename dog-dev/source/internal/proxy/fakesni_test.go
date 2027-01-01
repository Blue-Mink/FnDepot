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
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/ghpp/ghpp/internal/config"
)

// TestFakeSNIContext 验证 withFakeSNI 只在 enabled 时注入，且可正确取回。
func TestFakeSNIContext(t *testing.T) {
	ctx := context.Background()
	if _, ok := fakeSNIFrom(ctx); ok {
		t.Fatal("空 context 不应带 SNI 配置")
	}
	off := &config.FakeSNIConfig{Enabled: false, SNI: "x.example"}
	if got := withFakeSNI(ctx, off); got != ctx {
		t.Fatal("Enabled=false 时不应改变 context")
	}
	on := &config.FakeSNIConfig{Enabled: true, SNI: "www.baidu.com", VerifyHost: false}
	ctx2 := withFakeSNI(ctx, on)
	got, ok := fakeSNIFrom(ctx2)
	if !ok {
		t.Fatal("Enabled=true 应注入 SNI 配置")
	}
	if got.SNI != "www.baidu.com" || got.VerifyHost {
		t.Fatalf("取回配置不符: %+v", got)
	}
}

// TestFakeSNIForManagedOnly 验证只有受管 GitHub 域名且未被 exclude 时才启用伪装。
func TestFakeSNIForManagedOnly(t *testing.T) {
	e := &Engine{hosts: map[string]config.GHHost{"github.com": {}, "raw.githubusercontent.com": {}}}
	cfg := &config.Config{FakeSNI: config.FakeSNIConfig{Enabled: true, SNI: "www.baidu.com"}}
	cases := []struct {
		host string
		want bool
	}{
		{"github.com", true},
		{"GITHUB.COM:443", true},
		{"api.github.com", true},
		{"raw.githubusercontent.com", true},
		{"example.com", false},
		{"notgithub.com", false},
	}
	for _, c := range cases {
		got := e.fakeSNIFor(cfg, c.host)
		if (got != nil) != c.want {
			t.Errorf("host=%s: got enabled=%v, want %v", c.host, got != nil, c.want)
		}
	}
	// exclude 命中后禁用
	cfg.FakeSNI.Exclude = []string{"api.github.com"}
	if got := e.fakeSNIFor(cfg, "api.github.com"); got != nil {
		t.Fatal("exclude 命中的域名不应启用伪装")
	}
	// 全局关闭
	cfg.FakeSNI.Enabled = false
	if got := e.fakeSNIFor(cfg, "github.com"); got != nil {
		t.Fatal("Enabled=false 不应启用伪装")
	}
}

// TestFakeSNITransportPlain 验证没有 SNI context 时，transport 仍正常工作（普通 TLS）。
func TestFakeSNITransportPlain(t *testing.T) {
	// 用 httptest 的 TLS 服务（自签证书，这里只验证未注入 SNI 时走默认校验会失败，
	// 证明 plain 分支没有跳过证书校验）。
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	base := http.DefaultTransport.(*http.Transport).Clone()
	tr := newFakeSNITransport(base)
	client := &http.Client{Transport: tr}

	// 自签证书 + 默认校验 => 应报错（说明 plain 分支未跳过证书校验）
	_, err := client.Get(srv.URL)
	if err == nil {
		t.Fatal("plain 分支不应跳过证书校验（自签证书应失败）")
	}
}

// TestVerifyPeerCertMissing 验证空证书链被拒绝。
func TestVerifyPeerCertMissing(t *testing.T) {
	if err := verifyPeerCert(tls.ConnectionState{}, "github.com"); err == nil {
		t.Fatal("空证书链应返回错误")
	}
}

// TestFakeSNITransportUsesTLS 验证注入 SNI 后确实走了自定义 TLS 拨号（到 httptest 自签服务会握手失败，
// 且失败原因与 plain 不同——证明走了不同分支）。此用例主要保证不 panic、不无限挂起。
func TestFakeSNITransportUsesTLS(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	base := http.DefaultTransport.(*http.Transport).Clone()
	tr := newFakeSNITransport(base)
	client := &http.Client{Transport: tr}
	cfg := &config.FakeSNIConfig{Enabled: true, SNI: "www.baidu.com"}
	ctx := withFakeSNI(context.Background(), cfg)
	req, err := http.NewRequestWithContext(ctx, "GET", srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Do(req)
	// 自签证书 + 自定义校验仍应失败（证明未 InsecureSkipVerify 放行）
	if err == nil {
		t.Fatal("伪装 SNI 分支不应放行自签证书")
	}
}

// TestFakeSNIWire 用自定义 TLS 服务端抓取 ClientHello 的 ServerName，
// 证明伪装 SNI 确实出现在握线上（不是只改了内存配置）。
func TestFakeSNIWire(t *testing.T) {
	// 生成自签证书，CN/SAN 均为 decoy 名（VerifyHost=true 时按 decoy 校验才能通过）。
	decoy := "www.baidu.com"
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: decoy},
		DNSNames:              []string{decoy},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IsCA:                  true,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert := tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}

	// 注入自签根证书，使 verifyPeerCert 能校验通过（不削弱生产路径的安全语义）。
	origRoots := fakeSNISystemRoots
	pool := x509.NewCertPool()
	pool.AddCert(&x509.Certificate{Raw: der})
	fakeSNISystemRoots = func() *x509.CertPool { return pool }
	defer func() { fakeSNISystemRoots = origRoots }()

	var mu sync.Mutex
	var gotSNI string
	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		Certificates: []tls.Certificate{cert},
		GetConfigForClient: func(chi *tls.ClientHelloInfo) (*tls.Config, error) {
			mu.Lock()
			gotSNI = chi.ServerName
			mu.Unlock()
			return nil, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			conn, err := ln.Accept()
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
			}(conn)
		}
	}()

	base := http.DefaultTransport.(*http.Transport).Clone()
	client := &http.Client{Transport: newFakeSNITransport(base)}
	// VerifyHost=true：证书按 decoy 校验（服务端证书就是 decoy），握手应成功。
	cfg := &config.FakeSNIConfig{Enabled: true, SNI: decoy, VerifyHost: true}
	ctx := withFakeSNI(context.Background(), cfg)
	req, _ := http.NewRequestWithContext(ctx, "GET", "https://"+ln.Addr().String()+"/", nil)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("握手应成功: %v", err)
	}
	resp.Body.Close()
	mu.Lock()
	sn := gotSNI
	mu.Unlock()
	if sn != decoy {
		t.Fatalf("握线 SNI = %q, want %q", sn, decoy)
	}
}
