package proxy

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/ghpp/ghpp/internal/config"
)

type fakeSNIKey struct{}

// withFakeSNI 在请求 context 上挂 SNI 伪装参数；nil 表示不启用。
func withFakeSNI(ctx context.Context, cfg *config.FakeSNIConfig) context.Context {
	if cfg == nil || !cfg.Enabled {
		return ctx
	}
	return context.WithValue(ctx, fakeSNIKey{}, *cfg)
}

func fakeSNIFrom(ctx context.Context) (*config.FakeSNIConfig, bool) {
	v, ok := ctx.Value(fakeSNIKey{}).(config.FakeSNIConfig)
	if !ok {
		return nil, false
	}
	return &v, true
}

// newFakeSNITransport 基于 base 克隆出一个 context 感知的 transport：
// 只有请求 context 上挂了 SNI 参数（见 withFakeSNI）才改写 ClientHello 的 SNI，
// 否则走普通 TLS 拨号。这样配置热切换无需重建引擎，且非受管域名完全不受影响。
func newFakeSNITransport(base *http.Transport) *http.Transport {
	tr := base.Clone()
	baseDial := base.DialContext
	if baseDial == nil {
		fallback := &net.Dialer{Timeout: 10 * time.Second}
		baseDial = fallback.DialContext
	}
	tr.DialTLSContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, _, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		fc, ok := fakeSNIFrom(ctx)

		// 原始 TCP 连接复用 base 的拨号逻辑（保留用户配置的连接超时）。
		raw, err := baseDial(ctx, network, addr)
		if err != nil {
			return nil, err
		}

		decoy, verifyName := host, host
		if ok {
			decoy = strings.TrimSpace(fc.SNI)
			verifyName = host
			if fc.VerifyHost {
				verifyName = decoy // 高风险模式：证书也按伪装域名校验
			}
		}

		tlsCfg := &tls.Config{
			ServerName: decoy,
			MinVersion: tls.VersionTLS12,
			NextProtos: []string{"http/1.1"},
		}
		if ok {
			// SNI 与证书校验分离：ClientHello 发 decoy，证书按真实域名校验。
			tlsCfg.InsecureSkipVerify = true
			tlsCfg.VerifyConnection = func(cs tls.ConnectionState) error {
				return verifyPeerCert(cs, verifyName)
			}
		}

		tlsConn := tls.Client(raw, tlsCfg)
		if err := tlsConn.HandshakeContext(ctx); err != nil {
			_ = raw.Close()
			return nil, err
		}
		return tlsConn, nil
	}
	return tr
}

// verifyPeerCert 按 verifyName 校验证书链与主机名（使用系统根证书池）。
func verifyPeerCert(cs tls.ConnectionState, verifyName string) error {
	if len(cs.PeerCertificates) == 0 {
		return errors.New("fake-SNI: 对端未提供证书")
	}
	roots := fakeSNISystemRoots()
	if roots == nil {
		roots = x509.NewCertPool()
	}
	inter := x509.NewCertPool()
	for _, c := range cs.PeerCertificates[1:] {
		inter.AddCert(c)
	}
	_, err := cs.PeerCertificates[0].Verify(x509.VerifyOptions{
		Roots:         roots,
		Intermediates: inter,
		DNSName:       verifyName,
		KeyUsages:     []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	})
	return err
}

// fakeSNISystemRoots 可被单测替换以注入自签根证书；默认取系统根证书池。
var fakeSNISystemRoots = func() *x509.CertPool {
	roots, _ := x509.SystemCertPool()
	return roots
}
