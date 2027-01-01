package appaccel

import (
	"encoding/binary"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var (
	ErrNotTLS    = errors.New("not a TLS ClientHello")
	ErrTruncated = errors.New("truncated ClientHello")
	ErrNoSNI     = errors.New("ClientHello has no SNI")
)

// ParseClientHelloSNI extracts the SNI hostname from a TLS ClientHello record.
// It parses only the handshake prefix; it never reads more than len(b).
// A malformed or non-TLS payload returns one of the sentinel errors above.
func ParseClientHelloSNI(b []byte) (string, error) {
	if len(b) < 5 || b[0] != 0x16 { // TLS handshake record
		return "", ErrNotTLS
	}
	recLen := int(binary.BigEndian.Uint16(b[3:5]))
	if recLen <= 0 || 5+recLen > len(b) {
		// We may have only a partial record; that's fine as long as the
		// handshake header and SNI are present within the bytes we have.
		if len(b) < 9 {
			return "", ErrTruncated
		}
	}
	// handshake header: type(1) + length(3)
	if len(b) < 9 || b[5] != 0x01 {
		return "", ErrNotTLS
	}
	hsLen := int(b[6])<<16 | int(b[7])<<8 | int(b[8])
	if hsLen <= 0 {
		return "", ErrTruncated
	}
	p := 9
	end := p + hsLen
	if end > len(b) {
		end = len(b) // tolerate partial capture as long as SNI is present
	}
	// skip legacy_version (2) + random (32)
	p += 2 + 32
	if p > end {
		return "", ErrTruncated
	}
	// session_id
	if p >= end {
		return "", ErrTruncated
	}
	sidLen := int(b[p])
	p++
	p += sidLen
	if p+2 > end {
		return "", ErrTruncated
	}
	// cipher suites
	csLen := int(binary.BigEndian.Uint16(b[p : p+2]))
	p += 2
	p += csLen
	if p+1 > end {
		return "", ErrTruncated
	}
	// compression methods
	cmLen := int(b[p])
	p++
	p += cmLen
	if p+2 > end {
		return "", ErrTruncated
	}
	// extensions
	extTotal := int(binary.BigEndian.Uint16(b[p : p+2]))
	p += 2
	extEnd := p + extTotal
	if extEnd > end {
		extEnd = end
	}
	for p+4 <= extEnd {
		extType := binary.BigEndian.Uint16(b[p : p+2])
		extLen := int(binary.BigEndian.Uint16(b[p+2 : p+4]))
		p += 4
		if p+extLen > extEnd {
			break
		}
		if extType == 0x0000 { // server_name
			// server_name_list length(2), then entries: type(1) + len(2) + name
			if extLen < 5 {
				return "", ErrNoSNI
			}
			q := p + 2
			if q+3 > p+extLen {
				return "", ErrNoSNI
			}
			nameType := b[q]
			nameLen := int(binary.BigEndian.Uint16(b[q+1 : q+3]))
			q += 3
			if nameType != 0 || nameLen <= 0 || q+nameLen > p+extLen {
				return "", ErrNoSNI
			}
			return string(b[q : q+nameLen]), nil
		}
		p += extLen
	}
	return "", ErrNoSNI
}

// IsGitHubHost reports whether a SNI host belongs to the GitHub family we accelerate.
func IsGitHubHost(host string, extra []string) bool {
	h := stringsLower(stringsTrimSpace(stringsTrimPort(host)))
	builtin := []string{
		"github.com", "www.github.com", "api.github.com", "raw.githubusercontent.com",
		"gist.github.com", "codeload.github.com", "objects.githubusercontent.com",
		"uploads.github.com", "githubusercontent.com", "github.io",
	}
	for _, s := range builtin {
		if h == s || stringsHasSuffix(h, "."+s) {
			return true
		}
	}
	for _, s := range extra {
		s = stringsLower(stringsTrimSpace(s))
		if s != "" && (h == s || stringsHasSuffix(h, "."+s)) {
			return true
		}
	}
	return false
}

// small string helpers kept local to avoid an import cycle / extra deps.
func stringsLower(s string) string     { return lower(s) }
func stringsTrimSpace(s string) string { return trimSpace(s) }
func stringsTrimPort(s string) string {
	if i := lastIndexByte(s, ':'); i >= 0 {
		// avoid stripping IPv6 colons; only strip when the suffix is numeric
		if _, err := strconvAtoi(s[i+1:]); err == nil {
			return s[:i]
		}
	}
	return s
}
func stringsHasSuffix(s, suffix string) bool { return hasSuffix(s, suffix) }

// aliases to stdlib strings to keep the helpers above readable.
func lower(s string) string              { return strings.ToLower(s) }
func trimSpace(s string) string          { return strings.TrimSpace(s) }
func hasSuffix(s, suffix string) bool    { return strings.HasSuffix(s, suffix) }
func lastIndexByte(s string, b byte) int { return strings.LastIndexByte(s, b) }
func strconvAtoi(s string) (int, error)  { return strconv.Atoi(s) }

var _ = fmt.Sprintf // fmt retained for future diagnostics
