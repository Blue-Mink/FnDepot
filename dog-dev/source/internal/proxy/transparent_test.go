package proxy

import (
	"net"
	"testing"
	"time"

	"github.com/ghpp/ghpp/internal/config"
)

func reserveFreeAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("预留监听地址失败: %v", err)
	}
	addr := l.Addr().String()
	_ = l.Close()
	return addr
}

func newTransparentTestEngine() *Engine {
	return NewEngine(Options{
		Config: func() *config.Config { return &config.Config{} },
		Logf:   func(string, string, ...any) {},
	})
}

// TestStartTransparentIdempotentRestart 咬住「重复开启按应用加速」路径：
// 旧透明监听仍占着 addr 时，第二次 StartTransparent 必须幂等成功，
// 不能 net.Listen 报 address already in use 早退（那会让 SetAppAccel
// 在建 nat 规则/写 config 之前就返回错误，界面表现为「点了没反应」）。
func TestStartTransparentIdempotentRestart(t *testing.T) {
	addr := reserveFreeAddr(t)
	e := newTransparentTestEngine()

	if err := e.StartTransparent(addr); err != nil {
		t.Fatalf("首次启动透明监听失败: %v", err)
	}
	first := e.transparentLn
	if first == nil {
		t.Fatal("首次启动后 transparentLn 应非空")
	}

	// 关键：addr 仍被 first 占用，第二次启动必须幂等成功。
	if err := e.StartTransparent(addr); err != nil {
		t.Fatalf("重复 StartTransparent 应幂等成功，实际: %v（旧监听未先释放）", err)
	}
	second := e.transparentLn
	if second == nil || second == first {
		t.Fatal("重复启动后应替换为新的 listener")
	}

	// 旧 listener 必须已关闭：Accept 立刻返回错误，而不是阻塞。
	ch := make(chan error, 1)
	go func() { _, err := first.Accept(); ch <- err }()
	select {
	case err := <-ch:
		if err == nil {
			t.Fatal("旧透明监听应已关闭，Accept 却成功")
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatal("旧透明监听未关闭（Accept 仍阻塞）")
	}

	// 新 listener 占着端口：外部再绑同 addr 应失败。
	if l, err := net.Listen("tcp", addr); err == nil {
		_ = l.Close()
		t.Fatal("新透明监听应占用 addr，外部却绑定成功")
	}

	// 关闭后地址可重新绑定。
	e.StopTransparent()
	l, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatalf("StopTransparent 后 addr 应可重新绑定，实际: %v", err)
	}
	_ = l.Close()
}

// TestStartTransparentEmptyAddr 空地址为 no-op。
func TestStartTransparentEmptyAddr(t *testing.T) {
	e := newTransparentTestEngine()
	if err := e.StartTransparent(""); err != nil {
		t.Fatalf("空地址应为 no-op，实际: %v", err)
	}
	if e.transparentLn != nil {
		t.Fatal("空地址不应创建 listener")
	}
}
