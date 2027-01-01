// Package appaccel implements "per-app acceleration": transparent HTTPS
// interception scoped to selected apps by UID, with a wholly default-off
// posture. Nothing in this package touches iptables, listeners, or the network
// unless explicitly enabled and a rule set is applied.
package appaccel

import (
	"bufio"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

// AppInfo is one appcenter app with a resolvable service UID.
type AppInfo struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	UID         int    `json:"uid"`
	HasUID      bool   `json:"has_uid"`
}

// commandRunner is injectable so discovery can be unit-tested without appcenter-cli.
type commandRunner func(name string, args ...string) ([]byte, error)

var runCommand commandRunner = func(name string, args ...string) ([]byte, error) {
	return exec.Command(name, args...).Output()
}

// appNameRE matches the first token of an appcenter-cli list row. We deliberately
// accept several table shapes (with/without leading markers) by taking the first
// plain identifier that looks like an app name.
var appNameRE = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// ParseAppcenterList parses the textual output of `appcenter-cli list`.
// It returns unique candidate app names in encounter order. It tolerates
// header rows, separators and box-drawing characters.
func ParseAppcenterList(out string) []string {
	seen := map[string]bool{}
	var names []string
	sc := bufio.NewScanner(strings.NewReader(out))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.Contains(line, "NAME") && strings.Contains(line, "STATUS") {
			continue
		}
		// split on 2+ spaces or a table pipe to get the first column.
		fields := regexp.MustCompile(`\s{2,}|[|│┃]`).Split(line, -1)
		first := ""
		for _, f := range fields {
			clean := strings.Trim(strings.TrimSpace(f), "│┃*• ")
			if clean != "" {
				first = clean
				break
			}
		}
		if appNameRE.MatchString(first) && !seen[first] {
			// skip obvious column headers
			switch strings.ToLower(first) {
			case "name", "app", "appname", "status", "version", "state", "id":
				continue
			}
			seen[first] = true
			names = append(names, first)
		}
	}
	return names
}

// ResolveUID resolves the numeric UID of an app's service account via `id -u`.
// Returns (0,false) when the account does not exist (e.g. Docker apps), so the
// caller can exclude it from UID-based rules.
func ResolveUID(app string) (int, bool) {
	b, err := runCommand("id", "-u", app)
	if err != nil {
		return 0, false
	}
	u, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil || u < 0 {
		return 0, false
	}
	return u, true
}

// DiscoverApps enumerates appcenter apps and resolves their UIDs. Only apps
// that have a dedicated service account are usable for UID-based interception.
func DiscoverApps() ([]AppInfo, error) {
	b, err := runCommand("appcenter-cli", "list")
	if err != nil {
		return nil, fmt.Errorf("appcenter-cli list: %w", err)
	}
	var out []AppInfo
	for _, n := range ParseAppcenterList(string(b)) {
		uid, ok := ResolveUID(n)
		out = append(out, AppInfo{Name: n, DisplayName: n, UID: uid, HasUID: ok})
	}
	return out, nil
}
