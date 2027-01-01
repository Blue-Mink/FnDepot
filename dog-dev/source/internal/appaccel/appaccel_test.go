package appaccel

import (
	"encoding/binary"
	"errors"
	"strings"
	"testing"
)

var errNotFound = errors.New("not found")

// buildClientHello builds a minimal valid TLS ClientHello with the given SNI.
func buildClientHello(sni string) []byte {
	var hs []byte
	hs = append(hs, 0x03, 0x03)             // legacy version
	hs = append(hs, make([]byte, 32)...)    // random
	hs = append(hs, 0x00)                   // session id len
	hs = append(hs, 0x00, 0x02, 0x13, 0x01) // cipher suites
	hs = append(hs, 0x01, 0x00)             // compression
	// server_name extension
	var sniExt []byte
	sniExt = append(sniExt, 0x00) // host_name type
	sniExt = append(sniExt, byte(len(sni)>>8), byte(len(sni)))
	sniExt = append(sniExt, []byte(sni)...)
	var sniList []byte
	sniList = append(sniList, byte(len(sniExt)>>8), byte(len(sniExt)))
	sniList = append(sniList, sniExt...)
	var ext []byte
	ext = append(ext, 0x00, 0x00, byte(len(sniList)>>8), byte(len(sniList)))
	ext = append(ext, sniList...)
	// total extensions length
	hs = append(hs, byte(len(ext)>>8), byte(len(ext)))
	hs = append(hs, ext...)
	// handshake header
	var rec []byte
	rec = append(rec, 0x01, byte(len(hs)>>16), byte(len(hs)>>8), byte(len(hs)))
	rec = append(rec, hs...)
	// record header
	out := []byte{0x16, 0x03, 0x01, byte(len(rec) >> 8), byte(len(rec))}
	out = append(out, rec...)
	return out
}

func TestParseClientHelloSNI(t *testing.T) {
	cases := []string{"github.com", "raw.githubusercontent.com", "api.github.com"}
	for _, host := range cases {
		got, err := ParseClientHelloSNI(buildClientHello(host))
		if err != nil {
			t.Fatalf("SNI %s: unexpected error %v", host, err)
		}
		if got != host {
			t.Fatalf("SNI %s: got %q", host, got)
		}
	}
}

func TestParseClientHelloSNIInvalid(t *testing.T) {
	if _, err := ParseClientHelloSNI([]byte{0x00, 0x01, 0x02}); err == nil {
		t.Fatal("expected error for non-TLS input")
	}
	// TLS record that is not a handshake (e.g. application data 0x17)
	if _, err := ParseClientHelloSNI([]byte{0x17, 0x03, 0x03, 0x00, 0x01, 0xff}); err == nil {
		t.Fatal("expected error for non-handshake record")
	}
	// ClientHello with no SNI extension
	noSNI := []byte{0x16, 0x03, 0x01, 0x00, 0x0b, 0x01, 0x00, 0x00, 0x07, 0x03, 0x03}
	noSNI = append(noSNI, make([]byte, 32)...)
	noSNI = append(noSNI, 0x00, 0x00, 0x02, 0x13, 0x01, 0x01, 0x00, 0x00, 0x00)
	if _, err := ParseClientHelloSNI(noSNI); err == nil {
		t.Fatal("expected ErrNoSNI for ClientHello without SNI")
	}
}

func TestIsGitHubHost(t *testing.T) {
	yes := []string{"github.com", "www.github.com", "raw.githubusercontent.com", "api.github.com:443", "gist.github.com", "codeload.github.com"}
	no := []string{"baidu.com", "github.com.evil.com", "notgithub.com", ""}
	for _, h := range yes {
		if !IsGitHubHost(h, nil) {
			t.Fatalf("expected GitHub host %q to match", h)
		}
	}
	for _, h := range no {
		if IsGitHubHost(h, nil) {
			t.Fatalf("expected %q NOT to match", h)
		}
	}
	if !IsGitHubHost("my-mirror.example.com", []string{"my-mirror.example.com"}) {
		t.Fatal("extra host not honored")
	}
}

func TestParseAppcenterList(t *testing.T) {
	out := "Name      Status   Version\n" +
		"kspeeder  running  0.8.9\n" +
		"dog-dev   running  1.3.20\n" +
		"moo       stopped  0.6.15\n" +
		"moo       stopped  0.6.15\n"
	got := ParseAppcenterList(out)
	if len(got) != 3 {
		t.Fatalf("expected 3 unique app names, got %v", got)
	}
	if got[0] != "kspeeder" || got[1] != "dog-dev" || got[2] != "moo" {
		t.Fatalf("unexpected order/content: %v", got)
	}
}

func TestParseAppcenterListPipe(t *testing.T) {
	out := "│ app      │ status │\n│ KmsActivator │ running │\n"
	got := ParseAppcenterList(out)
	found := false
	for _, n := range got {
		if n == "KmsActivator" {
			found = true
		}
	}
	if !found {
		t.Fatalf("pipe table not parsed: %v", got)
	}
}

// fakeIPTRunner records all invocations.
type fakeIPTRunner struct {
	calls [][]string
	// checkErr maps a joined arg string to an error (simulates -C miss / -n miss).
	checkErr map[string]error
}

func (f *fakeIPTRunner) Run(args ...string) ([]byte, error) {
	cp := append([]string{}, args...)
	f.calls = append(f.calls, cp)
	if f.checkErr != nil {
		if e, ok := f.checkErr[strings.Join(args, " ")]; ok {
			return nil, e
		}
	}
	return nil, nil
}

func TestChainManagerApplyRules(t *testing.T) {
	f := &fakeIPTRunner{checkErr: map[string]error{
		"-t nat -C OUTPUT -j " + ChainName: errNotFound,
		"-t nat -n " + ChainName:           errNotFound,
	}}
	// Simulate: -C OUTPUT jump misses (so it will add), chain -n misses (so it will create)
	m := NewChainManager(f, "37712")
	if err := m.ApplyRules([]int{992, 1000}); err != nil {
		t.Fatalf("ApplyRules: %v", err)
	}
	if !m.installed {
		t.Fatal("manager not marked installed")
	}
	// Verify the jump and two REDIRECT rules were emitted.
	var redirects int
	var jumpAdded bool
	for _, c := range f.calls {
		j := strings.Join(c, " ")
		if strings.Contains(j, "-A OUTPUT -j "+ChainName) {
			jumpAdded = true
		}
		if strings.Contains(j, "-A "+ChainName) && strings.Contains(j, "REDIRECT") {
			redirects++
			if !strings.Contains(j, "--uid-owner") || !strings.Contains(j, "--dport 443") || !strings.Contains(j, "37712") {
				t.Fatalf("malformed redirect rule: %s", j)
			}
		}
	}
	if !jumpAdded {
		t.Fatal("OUTPUT jump not added")
	}
	if redirects != 2 {
		t.Fatalf("expected 2 redirect rules, got %d", redirects)
	}
}

func TestChainManagerDisableAndPurge(t *testing.T) {
	f := &fakeIPTRunner{checkErr: map[string]error{}}
	m := NewChainManager(f, "37712")
	if err := m.Disable(); err != nil {
		t.Fatalf("Disable: %v", err)
	}
	if err := m.Purge(); err != nil {
		t.Fatalf("Purge: %v", err)
	}
	var sawDelete, sawX bool
	for _, c := range f.calls {
		j := strings.Join(c, " ")
		if strings.Contains(j, "-D OUTPUT -j "+ChainName) {
			sawDelete = true
		}
		if strings.Contains(j, "-X "+ChainName) {
			sawX = true
		}
	}
	if !sawDelete || !sawX {
		t.Fatalf("cleanup incomplete: delete=%v x=%v calls=%v", sawDelete, sawX, f.calls)
	}
}

func TestRulesForUIDsPure(t *testing.T) {
	rules := RulesForUIDs("37712", []int{992, 0, -1, 1000})
	if len(rules) != 4 {
		t.Fatalf("expected 4 rule slices (helper does not filter), got %d", len(rules))
	}
	// ApplyRules filters non-positive; verify it skips them
	f := &fakeIPTRunner{checkErr: map[string]error{}}
	m := NewChainManager(f, "37712")
	_ = m.ApplyRules([]int{992, 0, -1, 1000})
	var redirects int
	for _, c := range f.calls {
		if strings.Contains(strings.Join(c, " "), "REDIRECT --to-ports") {
			redirects++
		}
	}
	if redirects != 2 {
		t.Fatalf("ApplyRules should skip uid<=0, expected 2 redirects, got %d", redirects)
	}
}

func TestBuildClientHelloFixture(t *testing.T) {
	b := buildClientHello("github.com")
	if len(b) < 10 || b[0] != 0x16 {
		t.Fatal("bad fixture")
	}
	if got := int(binary.BigEndian.Uint16(b[3:5])); got != len(b)-5 {
		t.Fatalf("record length mismatch: %d vs %d", got, len(b)-5)
	}
}
