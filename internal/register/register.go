package register

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/ourorg/goui/pkg/domain"
	"github.com/ourorg/goui/pkg/execx"
	"github.com/ourorg/goui/pkg/service"
	"github.com/ourorg/goui/pkg/spec"
)

const (
	StateListPackages = iota
	StateShowPackage
	StateSearchResults
	StateUpgradable
	StateActionLog
	StatePinsTable
	StatePolicyText
)

func RegisterStates(reg *service.RegistryFacade) {
	reg.AddStates(
		domain.State{
			ID:            StateListPackages,
			ShortNameTmpl: "APT Packages",
			LayoutKind:    domain.DisplayTable,
			Args: map[string]interface{}{
				"title":       "Installed Packages",
				"headers":     []string{"Name", "Version", "Installed"},
				"arg_col":     0,
				"id_col":      0,
				"on_enter_alias":  "apt_show",
				"enter_label":     "enter show package",
				"on_delete_alias": "apt_remove_one",
				"delete_label":    "ctrl+k remove one",
				// bulk keybindings used by TUI (see patch below)
				"bulk_keys": map[string]string{
					"i": "apt_install_selected",
					"r": "apt_remove_selected",
					"g": "apt_upgrade_selected",
					"p": "apt_policy_selected",
				},
				"bulk_labels": []string{
					"i install selected",
					"r remove selected",
					"g upgrade selected",
					"p policy selected",
				},
			},
		},
		domain.State{
			ID:            StateShowPackage,
			ShortNameTmpl: "Package {{.Name}}",
			LayoutKind:    domain.DisplayText,
			Args:          map[string]interface{}{},
		},
		domain.State{
			ID:            StateSearchResults,
			ShortNameTmpl: "Search",
			LayoutKind:    domain.DisplayTable,
			Args: map[string]interface{}{
				"title":   "Search Results",
				"headers": []string{"Name", "Summary"},
				"arg_col": 0,
				"id_col":  0,
				"on_enter_alias": "apt_show",
				"enter_label":    "enter show package",
				"bulk_keys": map[string]string{
					"i": "apt_install_selected",
					"p": "apt_policy_selected",
				},
				"bulk_labels": []string{
					"i install selected",
					"p policy selected",
				},
			},
		},
		domain.State{
			ID:            StateUpgradable,
			ShortNameTmpl: "Upgrades",
			LayoutKind:    domain.DisplayTable,
			Args: map[string]interface{}{
				"title":   "Upgradable Packages",
				"headers": []string{"Name", "New", "Old"},
				"arg_col": 0,
				"id_col":  0,
				"bulk_keys": map[string]string{
					"g": "apt_upgrade_selected",
					"p": "apt_policy_selected",
				},
				"bulk_labels": []string{
					"g upgrade selected",
					"p policy selected",
				},
			},
		},
		domain.State{
			ID:            StateActionLog,
			ShortNameTmpl: "APT Action",
			LayoutKind:    domain.DisplayText,
			Args:          map[string]interface{}{},
		},
		domain.State{
			ID:            StatePinsTable,
			ShortNameTmpl: "APT Pins",
			LayoutKind:    domain.DisplayTable,
			Args: map[string]interface{}{
				"title":   "APT Pin Rules",
				"headers": []string{"Package", "Pin", "Priority", "File"},
				"arg_col": 0,
				"id_col":  0,
			},
		},
		domain.State{
			ID:            StatePolicyText,
			ShortNameTmpl: "APT Policy",
			LayoutKind:    domain.DisplayText,
			Args:          map[string]interface{}{},
		},
	)
}

func sudoWrap(mode execx.Mode, argv ...string) []string {
	// For demo we do not sudo and we do not run real commands
	if mode == execx.ModeDemo {
		return append([]string{"echo"}, strings.Join(argv, " "))
	}
	return append([]string{"sudo"}, argv...)
}

func RegisterCommands(reg *service.RegistryFacade) {
	reg.AddCommands(
		// 1. Refresh lists and populate installed table
		&domain.Command{
			Aliases:    []string{"apt_update", "au"},
			CmdTmpl:    "apt-get update",
			FromStates: []int{domain.StateAny},
			ToStates:   []int{StateActionLog},
			Handler: func(ctx *domain.Ctx, _ []string) (string, error) {
				out := runOrMock(ctx, sudoWrap(ctx.ExecMode, "apt-get", "update")...)
				ctx.State.SetNextState(StateActionLog, func(a map[string]interface{}) {
					a["text"] = out
				})
				return "Indexes updated", nil
			},
		},
		&domain.Command{
			Aliases:    []string{"apt_list_installed", "lp"},
			CmdTmpl:    "dpkg-query -W",
			FromStates: []int{domain.StateAny},
			ToStates:   []int{StateListPackages},
			Handler: func(ctx *domain.Ctx, _ []string) (string, error) {
				entries := listInstalled(ctx)
				ctx.State.SetNextState(StateListPackages, func(a map[string]interface{}) {
					a["entries"] = entries
				})
				return fmt.Sprintf("Fetched %d packages", len(entries)), nil
			},
		},

		// 2. Upgradable
		&domain.Command{
			Aliases:    []string{"apt_list_upgradable", "lu"},
			CmdTmpl:    "apt list --upgradable",
			FromStates: []int{domain.StateAny},
			ToStates:   []int{StateUpgradable},
			Handler: func(ctx *domain.Ctx, _ []string) (string, error) {
				entries := listUpgradable(ctx)
				ctx.State.SetNextState(StateUpgradable, func(a map[string]interface{}) {
					a["entries"] = entries
				})
				return fmt.Sprintf("Found %d upgradable", len(entries)), nil
			},
		},

		// 3. Search
		&domain.Command{
			Aliases:    []string{"apt_search", "as"},
			CmdTmpl:    "apt-cache search {{term}}",
			FromStates: []int{domain.StateAny},
			ToStates:   []int{StateSearchResults},
			Handler: func(ctx *domain.Ctx, args []string) (string, error) {
				if len(args) == 0 {
					return "Usage: apt_search TERM", nil
				}
				entries := search(ctx, args[0])
				ctx.State.SetNextState(StateSearchResults, func(a map[string]interface{}) {
					a["entries"] = entries
				})
				return fmt.Sprintf("Search found %d", len(entries)), nil
			},
		},

		// 4. Show
		&domain.Command{
			Aliases:    []string{"apt_show", "sp"},
			CmdTmpl:    "apt show {{name}}",
			FromStates: []int{domain.StateAny},
			ToStates:   []int{StateShowPackage},
			Handler: func(ctx *domain.Ctx, args []string) (string, error) {
				if len(args) == 0 {
					return "Usage: apt_show NAME", nil
				}
				name := args[0]
				body := showPkg(ctx, name)
				ctx.State.SetNextState(StateShowPackage, func(a map[string]interface{}) {
					a["Name"] = name
					a["text"] = body
				})
				return "OK", nil
			},
		},

		// 5. Install, remove, purge, autoremove
		&domain.Command{
			Aliases:    []string{"apt_install_selected", "ai_sel"},
			CmdTmpl:    "apt-get install -y ...",
			FromStates: []int{StateListPackages, StateSearchResults},
			ToStates:   []int{StateActionLog},
			Handler: func(ctx *domain.Ctx, names []string) (string, error) {
				if len(names) == 0 {
					return "No selection", nil
				}
				out := installMany(ctx, names)
				ctx.State.SetNextState(StateActionLog, func(a map[string]interface{}) { a["text"] = out })
				return fmt.Sprintf("Installed %d", len(names)), nil
			},
		},
		&domain.Command{
			Aliases:    []string{"apt_remove_selected", "ar_sel"},
			CmdTmpl:    "apt-get remove -y ...",
			FromStates: []int{StateListPackages},
			ToStates:   []int{StateActionLog},
			Handler: func(ctx *domain.Ctx, names []string) (string, error) {
				if len(names) == 0 {
					return "No selection", nil
				}
				out := removeMany(ctx, names, false)
				ctx.State.SetNextState(StateActionLog, func(a map[string]interface{}) { a["text"] = out })
				return fmt.Sprintf("Removed %d", len(names)), nil
			},
		},
		&domain.Command{
			Aliases:    []string{"apt_upgrade_selected", "ug_sel"},
			CmdTmpl:    "apt-get install -y <names>",
			FromStates: []int{StateUpgradable, StateListPackages},
			ToStates:   []int{StateActionLog},
			Handler: func(ctx *domain.Ctx, names []string) (string, error) {
				if len(names) == 0 {
					return "No selection", nil
				}
				out := installMany(ctx, names) // install upgrades packages
				ctx.State.SetNextState(StateActionLog, func(a map[string]interface{}) { a["text"] = out })
				return fmt.Sprintf("Upgraded %d", len(names)), nil
			},
		},
		&domain.Command{
			Aliases:    []string{"apt_remove_one", "ar1"},
			CmdTmpl:    "apt-get remove -y {{name}}",
			FromStates: []int{domain.StateAny},
			ToStates:   []int{domain.StateSame},
			Handler: func(ctx *domain.Ctx, args []string) (string, error) {
				if len(args) == 0 { return "Usage: apt_remove_one NAME", nil }
				out := removeMany(ctx, []string{args[0]}, false)
				return firstLine(out), nil
			},
		},
		&domain.Command{
			Aliases:    []string{"apt_purge_selected", "ap_sel"},
			CmdTmpl:    "apt-get purge -y ...",
			FromStates: []int{StateListPackages},
			ToStates:   []int{StateActionLog},
			Handler: func(ctx *domain.Ctx, names []string) (string, error) {
				if len(names) == 0 { return "No selection", nil }
				out := removeMany(ctx, names, true)
				ctx.State.SetNextState(StateActionLog, func(a map[string]interface{}) { a["text"] = out })
				return fmt.Sprintf("Purged %d", len(names)), nil
			},
		},
		&domain.Command{
			Aliases:    []string{"apt_autoremove", "aar"},
			CmdTmpl:    "apt-get autoremove -y",
			FromStates: []int{domain.StateAny},
			ToStates:   []int{StateActionLog},
			Handler: func(ctx *domain.Ctx, _ []string) (string, error) {
				out := runOrMock(ctx, sudoWrap(ctx.ExecMode, "apt-get", "autoremove", "-y")...)
				ctx.State.SetNextState(StateActionLog, func(a map[string]interface{}) { a["text"] = out })
				return "Autoremove done", nil
			},
		},

		// 6. Upgrade all
		&domain.Command{
			Aliases:    []string{"apt_upgrade_all", "uga"},
			CmdTmpl:    "apt-get upgrade -y",
			FromStates: []int{domain.StateAny},
			ToStates:   []int{StateActionLog},
			Handler: func(ctx *domain.Ctx, _ []string) (string, error) {
				out := runOrMock(ctx, sudoWrap(ctx.ExecMode, "apt-get", "upgrade", "-y")...)
				ctx.State.SetNextState(StateActionLog, func(a map[string]interface{}) { a["text"] = out })
				return "System upgraded", nil
			},
		},

		// 7. Hold and unhold
		&domain.Command{
			Aliases:    []string{"apt_hold", "ah"},
			CmdTmpl:    "apt-mark hold ...",
			FromStates: []int{StateListPackages, StateUpgradable},
			ToStates:   []int{StateActionLog},
			Handler: func(ctx *domain.Ctx, names []string) (string, error) {
				if len(names) == 0 { return "No selection", nil }
				args := append([]string{"apt-mark", "hold"}, names...)
				out := runOrMock(ctx, sudoWrap(ctx.ExecMode, args...)...)
				ctx.State.SetNextState(StateActionLog, func(a map[string]interface{}) { a["text"] = out })
				return "Hold set", nil
			},
		},
		&domain.Command{
			Aliases:    []string{"apt_unhold", "auh"},
			CmdTmpl:    "apt-mark unhold ...",
			FromStates: []int{StateListPackages, StateUpgradable},
			ToStates:   []int{StateActionLog},
			Handler: func(ctx *domain.Ctx, names []string) (string, error) {
				if len(names) == 0 { return "No selection", nil }
				args := append([]string{"apt-mark", "unhold"}, names...)
				out := runOrMock(ctx, sudoWrap(ctx.ExecMode, args...)...)
				ctx.State.SetNextState(StateActionLog, func(a map[string]interface{}) { a["text"] = out })
				return "Hold cleared", nil
			},
		},

		// List pins
		&domain.Command{
			Aliases:    []string{"apt_pins_list", "pins"},
			CmdTmpl:    "show pin rules",
			FromStates: []int{domain.StateAny},
			ToStates:   []int{StatePinsTable},
			Handler: func(ctx *domain.Ctx, _ []string) (string, error) {
				es := gatherPins(ctx)
				ctx.State.SetNextState(StatePinsTable, func(a map[string]interface{}) { a["entries"] = es })
				return fmt.Sprintf("Loaded %d pin rules", len(es)), nil
			},
		},

		// Policy text for one package, or global if no args
		&domain.Command{
			Aliases:    []string{"apt_policy", "policy"},
			CmdTmpl:    "apt-cache policy {{name}}",
			FromStates: []int{domain.StateAny},
			ToStates:   []int{StatePolicyText},
			Handler: func(ctx *domain.Ctx, args []string) (string, error) {
				name := ""
				if len(args) > 0 {
					name = args[0]
				}
				body := policyText(ctx, name)
				title := "APT Policy"
				if name != "" {
					title = "Policy for " + name
				}
				ctx.State.SetNextState(StatePolicyText, func(a map[string]interface{}) {
					a["text"] = title + "\n\n" + body
				})
				return "OK", nil
			},
		},

		// Quick policy for selected, uses first selected name
		&domain.Command{
			Aliases:    []string{"apt_policy_selected", "policy_sel"},
			CmdTmpl:    "apt-cache policy <first-selected>",
			FromStates: []int{StateListPackages, StateSearchResults, StateUpgradable},
			ToStates:   []int{StatePolicyText},
			Handler: func(ctx *domain.Ctx, names []string) (string, error) {
				if len(names) == 0 {
					return "No selection", nil
				}
				name := names[0]
				body := policyText(ctx, name)
				ctx.State.SetNextState(StatePolicyText, func(a map[string]interface{}) {
					a["text"] = "Policy for " + name + "\n\n" + body
				})
				return "OK", nil
			},
		},

		// Small table summary for many selected packages
		&domain.Command{
			Aliases:    []string{"apt_policy_summary_selected", "policy_sum_sel"},
			CmdTmpl:    "apt-cache policy <selected...> summary",
			FromStates: []int{StateListPackages, StateSearchResults, StateUpgradable},
			ToStates:   []int{StatePinsTable}, // reuse table state, we override headers
			Handler: func(ctx *domain.Ctx, names []string) (string, error) {
				if len(names) == 0 {
					return "No selection", nil
				}
				es := make([]spec.Entry, 0, len(names))
				for _, n := range names {
					inst, cand := policySummary(ctx, n)
					es = append(es, spec.Entry{ID: n, Values: []string{n, inst, cand, ""}})
				}
				ctx.State.SetNextState(StatePinsTable, func(a map[string]interface{}) {
					a["title"] = "Policy Summary"
					a["headers"] = []string{"Name", "Installed", "Candidate", ""}
					a["entries"] = es
				})
				return fmt.Sprintf("Summarized %d", len(es)), nil
			},
		},
	)
}

// helpers and parsers

func runOrMock(ctx *domain.Ctx, argv ...string) string {
	if ctx.ExecMode == execx.ModeDemo {
		return "demo: " + strings.Join(argv, " ")
	}
	res, _ := ctx.Exec.Run(argv...)
	if res.Stdout == "" && res.Stderr != "" {
		return res.Stderr
	}
	return res.Stdout
}

func listInstalled(ctx *domain.Ctx) []spec.Entry {
	if ctx.ExecMode == execx.ModeDemo {
		return []spec.Entry{
			{ID: "bash", Values: []string{"bash", "5.2", "2024-01-01"}},
			{ID: "curl", Values: []string{"curl", "7.88", "2024-02-10"}},
		}
	}
	// note: date is best effort, ok to keep empty
	cmd := `bash -lc 'dpkg-query -W -f="${Package}\t${Version}\n"'`
	res, _ := ctx.Exec.Run("sh", "-c", cmd)
	lines := strings.Split(strings.TrimSpace(res.Stdout), "\n")
	out := make([]spec.Entry, 0, len(lines))
	for _, ln := range lines {
		p := strings.SplitN(ln, "\t", 2)
		if len(p) != 2 { continue }
		out = append(out, spec.Entry{ID: p[0], Values: []string{p[0], p[1], ""}})
	}
	return out
}

var upgRe = regexp.MustCompile(`^([^/]+)/\S+\s+(\S+)\s+\[upgradable from: (\S+)\]`)

func listUpgradable(ctx *domain.Ctx) []spec.Entry {
	if ctx.ExecMode == execx.ModeDemo {
		return []spec.Entry{
			{ID: "openssl", Values: []string{"openssl", "3.0.12", "3.0.11"}},
		}
	}
	res, _ := ctx.Exec.Run("sh", "-c", `apt list --upgradable 2>/dev/null | tail -n +2`)
	out := []spec.Entry{}
	for _, ln := range strings.Split(strings.TrimSpace(res.Stdout), "\n") {
		m := upgRe.FindStringSubmatch(strings.TrimSpace(ln))
		if len(m) == 4 {
			out = append(out, spec.Entry{ID: m[1], Values: []string{m[1], m[2], m[3]}})
		}
	}
	return out
}

func search(ctx *domain.Ctx, term string) []spec.Entry {
	if ctx.ExecMode == execx.ModeDemo {
		return []spec.Entry{
			{ID: "htop", Values: []string{"htop", "interactive process viewer"}},
			{ID: "jq", Values: []string{"jq", "command line JSON processor"}},
		}
	}
	res, _ := ctx.Exec.Run("apt-cache", "search", term)
	out := []spec.Entry{}
	for _, ln := range strings.Split(strings.TrimSpace(res.Stdout), "\n") {
		if ln == "" { continue }
		p := strings.SplitN(ln, " - ", 2)
		name := strings.Fields(p[0])[0]
		sum := ""
		if len(p) == 2 { sum = p[1] }
		out = append(out, spec.Entry{ID: name, Values: []string{name, sum}})
	}
	return out
}

func showPkg(ctx *domain.Ctx, name string) string {
	if ctx.ExecMode == execx.ModeDemo {
		return "Package: " + name + "\nVersion: 1.2.3\nDepends: libc6\nDescription: demo body"
	}
	res, _ := ctx.Exec.Run("apt", "show", name)
	if res.Stdout != "" { return res.Stdout }
	return res.Stderr
}

func installMany(ctx *domain.Ctx, names []string) string {
	args := append([]string{"apt-get", "install", "-y",
		"-o", "Dpkg::Options::=--force-confdef",
		"-o", "Dpkg::Options::=--force-confold"}, names...)
	return runOrMock(ctx, sudoWrap(ctx.ExecMode, args...)...)
}

func removeMany(ctx *domain.Ctx, names []string, purge bool) string {
	action := "remove"
	if purge { action = "purge" }
	args := append([]string{"apt-get", action, "-y"}, names...)
	return runOrMock(ctx, sudoWrap(ctx.ExecMode, args...)...)
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 { return s[:i] }
	return s
}

// ===== helpers for pins and policy =====

var (
	rePkg = regexp.MustCompile(`(?i)^Package:\s*(.+)$`)
	rePin = regexp.MustCompile(`(?i)^Pin:\s*(.+)$`)
	rePri = regexp.MustCompile(`(?i)^Pin-Priority:\s*(.+)$`)
)

func readFile(ctx *domain.Ctx, path string) (string, bool) {
	if ctx.ExecMode == execx.ModeDemo {
		if strings.Contains(path, "preferences") {
			return `Package: nginx
Pin: version 1.24.*
Pin-Priority: 1001

Package: openssh-server
Pin: release o=Debian
Pin-Priority: 500
`, true
		}
		return "", false
	}
	r, _ := ctx.Exec.Run("bash", "-lc", fmt.Sprintf(`test -r %q && cat %q || true`, path, path))
	return r.Stdout, r.Stdout != ""
}

func listPrefFiles(ctx *domain.Ctx) []string {
	if ctx.ExecMode == execx.ModeDemo {
		return []string{"/etc/apt/preferences", "/etc/apt/preferences.d/demo.pref"}
	}
	r, _ := ctx.Exec.Run("bash", "-lc", `ls -1 /etc/apt/preferences /etc/apt/preferences.d/* 2>/dev/null | sed -e 's/[[:space:]]\+$//'`)
	out := []string{}
	for _, ln := range strings.Split(strings.TrimSpace(r.Stdout), "\n") {
		if ln != "" {
			out = append(out, ln)
		}
	}
	return out
}

func parsePinsFrom(file, body string) []spec.Entry {
	body = strings.ReplaceAll(body, "\r\n", "\n")
	stanzas := strings.Split(strings.TrimSpace(body), "\n\n")
	out := []spec.Entry{}
	for _, st := range stanzas {
		pkg, pin, pri := "", "", ""
		for _, ln := range strings.Split(st, "\n") {
			ln = strings.TrimSpace(ln)
			if m := rePkg.FindStringSubmatch(ln); len(m) == 2 { pkg = strings.TrimSpace(m[1]) }
			if m := rePin.FindStringSubmatch(ln); len(m) == 2 { pin = strings.TrimSpace(m[1]) }
			if m := rePri.FindStringSubmatch(ln); len(m) == 2 { pri = strings.TrimSpace(m[1]) }
		}
		if pkg == "" && pin == "" && pri == "" {
			continue
		}
		id := pkg
		if id == "" {
			id = fmt.Sprintf("%s:%d", file, len(out))
		}
		out = append(out, spec.Entry{ID: id, Values: []string{pkg, pin, pri, file}})
	}
	return out
}

func gatherPins(ctx *domain.Ctx) []spec.Entry {
	entries := []spec.Entry{}
	for _, f := range listPrefFiles(ctx) {
		if body, ok := readFile(ctx, f); ok {
			entries = append(entries, parsePinsFrom(f, body)...)
		}
	}
	return entries
}

func policyText(ctx *domain.Ctx, name string) string {
	if ctx.ExecMode == execx.ModeDemo {
		if name == "" {
			return `Package files:
  100 /var/lib/dpkg/status
     release a=now
Pinned packages:
  nginx -> 1.24.0-1 with priority 1001`
		}
		return "Installed: 1.2.3\nCandidate: 1.2.4\nVersion table:\n   1.2.4 500\n      500 http://deb.example stable/main amd64 Packages\n *** 1.2.3 100\n      100 /var/lib/dpkg/status"
	}
	if name == "" {
		r, _ := ctx.Exec.Run("apt-cache", "policy")
		if r.Stdout != "" { return r.Stdout }
		return r.Stderr
	}
	r, _ := ctx.Exec.Run("apt-cache", "policy", name)
	if r.Stdout != "" { return r.Stdout }
	return r.Stderr
}

func policySummary(ctx *domain.Ctx, name string) (installed, candidate string) {
	txt := policyText(ctx, name)
	for _, ln := range strings.Split(txt, "\n") {
		ln = strings.TrimSpace(ln)
		if strings.HasPrefix(ln, "Installed:") {
			installed = strings.TrimSpace(strings.TrimPrefix(ln, "Installed:"))
		}
		if strings.HasPrefix(ln, "Candidate:") {
			candidate = strings.TrimSpace(strings.TrimPrefix(ln, "Candidate:"))
		}
	}
	return
}