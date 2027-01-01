package proxy

import (
	"bufio"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"syscall"
	"time"
	"unsafe"

	"github.com/ghpp/ghpp/internal/appaccel"
	"github.com/ghpp/ghpp/internal/certtrack"
)

// SO_ORIGINAL_DST is a Linux-only getsockopt used with iptables REDIRECT/NAT.
// It returns the pre-NAT destination so a transparent proxy knows the real target.
const soOriginalDst = 80

// originalDst returns the original (pre-REDIRECT) destination IP and port of an
// accepted connection. Only IPv4 is supported (fnOS app traffic is IPv4); IPv6
// returns an error and the caller closes cleanly rather than misrouting.
func originalDst(c net.Conn) (net.IP, int, error) {
	tc, ok := c.(*net.TCPConn)
	if !ok {
		return nil, 0, fmt.Errorf("not a TCP connection")
	}
	raw, err := tc.SyscallConn()
	if err != nil {
		return nil, 0, err
	}
	var ip net.IP
	var port int
	var sockErr error
	err = raw.Control(func(fd uintptr) {
		var addr syscall.RawSockaddrInet4
		socklen := uint32(unsafe.Sizeof(addr))
		_, _, errno := syscall.Syscall6(
			syscall.SYS_GETSOCKOPT, fd,
			uintptr(syscall.SOL_IP), uintptr(soOriginalDst),
			uintptr(unsafe.Pointer(&addr)), uintptr(unsafe.Pointer(&socklen)), 0,
		)
		if errno != 0 {
			sockErr = errno
			return
		}
		ip = make(net.IP, 4)
		copy(ip, addr.Addr[:])
		port = int(addr.Port)
	})
	if err != nil {
		return nil, 0, err
	}
	if sockErr != nil {
		return nil, 0, sockErr
	}
	return ip, port, nil
}

// StartTransparent starts the transparent HTTPS listener used by per-app
// acceleration. It is a no-op if addr is empty. The listener is fully inert
// until something REDIRECTs traffic to it (i.e. until appaccel rules are applied).
func (e *Engine) StartTransparent(addr string) error {
	if addr == "" {
		return nil
	}
	// 幂等重启：旧实现先 net.Listen 再关旧监听，重复开启按应用加速时
	// addr 仍被我们自己的旧透明监听占着，net.Listen 直接 EADDRINUSE 早退，
	// 导致 SetAppAccel 在建 nat 规则/写 config 之前失败（界面「点了没反应」）。
	// 修法：先尝试绑定；仅当端口确实被占用且旧监听是我们自己时，先释放它再重试一次。
	// 用 mu 串行化整个「探测→释放→重绑→替换」，避免并发 Start 互相踩踏。
	e.transparentMu.Lock()
	ln, err := net.Listen("tcp", addr)
	if err != nil && errors.Is(err, syscall.EADDRINUSE) && e.transparentLn != nil {
		_ = e.transparentLn.Close()
		e.transparentLn = nil
		ln, err = net.Listen("tcp", addr)
	}
	if err != nil {
		e.transparentMu.Unlock()
		return fmt.Errorf("透明监听 %s: %w", addr, err)
	}
	// 新 listener 已绑定成功；若还留着旧监听（例如换端口重启），一并关闭。
	if e.transparentLn != nil {
		_ = e.transparentLn.Close()
	}
	e.transparentLn = ln
	e.transparentMu.Unlock()

	e.logf("info", "按应用加速透明监听已启动: %s", addr)
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				select {
				case <-e.transparentStop:
					return
				default:
					return
				}
			}
			go e.handleTransparentConn(conn)
		}
	}()
	return nil
}

// StopTransparent closes the transparent listener. In-flight connections are
// left to finish; no rules are touched here (that is appaccel's job).
func (e *Engine) StopTransparent() {
	e.transparentMu.Lock()
	ln := e.transparentLn
	e.transparentLn = nil
	e.transparentMu.Unlock()
	if ln != nil {
		_ = ln.Close()
	}
}

// handleTransparentConn handles one REDIRECTed connection:
//   - reads the original destination via SO_ORIGINAL_DST;
//   - sniffs the TLS ClientHello SNI from the first record;
//   - GitHub hosts go through the existing MITM/tunnel path (accelerated);
//   - all other hosts are relayed verbatim to the original destination
//     (lossless passthrough, so enabling rules never breaks non-GitHub traffic).
func (e *Engine) handleTransparentConn(c net.Conn) {
	defer func() {
		if r := recover(); r != nil {
			e.logf("error", "透明连接处理异常: %v", r)
			_ = c.Close()
		}
	}()
	_ = c.SetReadDeadline(time.Now().Add(15 * time.Second))

	dstIP, dstPort, err := originalDst(c)
	if err != nil {
		e.logf("debug", "透明连接读取原始目标失败: %v", err)
		_ = c.Close()
		return
	}
	origAddr := net.JoinHostPort(dstIP.String(), strconv.Itoa(dstPort))

	br := bufio.NewReaderSize(c, 8192)
	peek, _ := br.Peek(5)
	rc := &replayConn{Conn: c, r: br}

	var host string
	if len(peek) >= 5 && peek[0] == 0x16 { // TLS handshake
		recLen := int(binary.BigEndian.Uint16(peek[3:5]))
		want := 5 + recLen
		if want > 16384 {
			want = 16384
		}
		hello, _ := br.Peek(want)
		if h, sniErr := appaccel.ParseClientHelloSNI(hello); sniErr == nil {
			host = h
		}
	}
	_ = c.SetReadDeadline(time.Time{})

	cfg := e.cfg()
	if host != "" && e.isManagedHost(host) {
		// GitHub traffic: reuse the existing accelerated path.
		e.bumpCategory(categoryOf(e.hosts, host))
		if e.mitmAllowed(cfg) {
			if err := e.serveMITM(cfg, rc, host); err == nil {
				return
			} else {
				certtrack.MarkUntrusted(remoteIP(c), host)
				e.logf("debug", "透明 %s 中间人失败，降级透传: %v", host, err)
			}
		}
		// CA unavailable/untrusted: tunnel to the ORIGINAL destination.
		e.relayTransparent(rc, origAddr)
		return
	}

	// Non-GitHub (or unparseable) traffic: verbatim relay to original destination.
	// This is the lossless guarantee that makes enabling rules safe.
	e.relayTransparent(rc, origAddr)
}

// relayTransparent dials the original destination and relays bytes both ways,
// starting from the replay connection so peeked ClientHello bytes are preserved.
func (e *Engine) relayTransparent(client net.Conn, target string) {
	dialer := &net.Dialer{
		Timeout:   15 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	upstream, err := dialer.Dial("tcp", target)
	if err != nil {
		e.logf("warn", "透明透传 %s 建连失败: %v", target, err)
		_ = client.Close()
		return
	}
	done := make(chan struct{}, 2)
	go func() {
		n, _ := io.Copy(upstream, client)
		e.metrics.BytesIn.Add(n)
		done <- struct{}{}
	}()
	go func() {
		n, _ := io.Copy(client, upstream)
		e.metrics.BytesOut.Add(n)
		done <- struct{}{}
	}()
	<-done
	_ = upstream.Close()
	_ = client.Close()
}
