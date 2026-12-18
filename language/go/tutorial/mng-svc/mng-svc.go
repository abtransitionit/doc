package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

var reader = bufio.NewReader(os.Stdin)

// prompt prints label and reads one line from stdin.
// Leading/trailing whitespace and the trailing newline are stripped.
func prompt(label string) (string, error) {
	fmt.Print(label)
	line, err := reader.ReadString('\n')
	return strings.TrimSpace(line), err
}

// ---- generic picker ----

// pickEntry is one numbered option in a picker.
// resolve returns the value (e.g. a service or module name) for that entry.
type pickEntry struct {
	label   string
	resolve func() string
}

// picker describes a reusable "select one item" menu.
type picker struct {
	title      string
	promptText string
	defaultVal string
	entries    []pickEntry
	custom     func() string
	freeform   func(string) string
}

// pick renders the picker menu and returns the chosen value.
//
// Returns:
//   - item:  the selected value (empty in group mode)
//   - group: true if the user chose "g) group" (act on the whole set, no specific item)
//   - ok:    false if the user pressed "b" to go back one level
//
// "q" exits the process; an empty line returns the configured default.
// allowGroup controls whether the "g) group" option is offered.
func (p *picker) pick(allowGroup bool) (item string, group bool, ok bool) {
	fmt.Println()
	fmt.Printf("=== %s ===\n", p.title)
	for i, e := range p.entries {
		fmt.Printf("%d) %s\n", i+1, e.label)
	}
	customIdx := len(p.entries) + 1
	if p.custom != nil {
		fmt.Printf("%d) custom\n", customIdx)
	}
	if allowGroup {
		fmt.Println("g) group")
	}
	fmt.Println("b) back")
	fmt.Println("q) quit")

	choice, _ := prompt(p.promptText + ": ")
	if choice == "g" && allowGroup {
		return "", true, true
	}
	switch choice {
	case "":
		return p.defaultVal, false, true
	case "q":
		os.Exit(0)
	case "b":
		return "", false, false
	}
	if n, err := strconv.Atoi(choice); err == nil {
		if n >= 1 && n <= len(p.entries) {
			return p.entries[n-1].resolve(), false, true
		}
		if p.custom != nil && n == customIdx {
			return p.custom(), false, true
		}
	}
	if p.freeform != nil {
		choice = p.freeform(choice)
	}
	return choice, false, true
}

// ---- generic action ----

// actionScope declares whether an action acts on the currently selected item
// (scopeTarget) or on all items of the resource kind (scopeGroup).
type actionScope int

const (
	scopeTarget actionScope = iota
	scopeGroup
)

// way is one implementation of an action: a label (optional) and an argv builder.
type way struct {
	label string
	argv  func(item string) []string
}

// action is one numbered entry in a resource menu.
// ways holds one or more implementations; when there are several, the user
// is prompted to pick one at invocation time.
type action struct {
	label string
	ways  []way
	scope actionScope
}

// act builds a single-way action (no prompt when invoked).
func act(label string, scope actionScope, argv func(item string) []string) action {
	return action{label, []way{{"", argv}}, scope}
}

// actMulti builds a multi-way action; the user is prompted to choose a way.
func actMulti(label string, scope actionScope, ways ...way) action {
	return action{label, ways, scope}
}

// shCmd wraps a shell script for exec with positional parameters.
// $1, $2, ... are the supplied args and $0 is "sh"; the script must reference
// them explicitly (do not interpolate untrusted data into script text).
func shCmd(script string, args ...string) []string {
	return append([]string{"sh", "-c", script, "sh"}, args...)
}

// runCmd executes a command attached to the terminal so sudo prompts work.
// Errors are intentionally ignored; exit codes are not propagated.
func runCmd(name string, args ...string) {
	cmd := exec.Command(name, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	_ = cmd.Run()
}

// selectAndRun executes the action for the given item.
// Single-way actions run immediately with no prompt.
// Multi-way actions loop on the way selector: after each run the user
// stays in the selector and can try another way, until "b" returns to
// the action menu. Invalid input re-prompts.
func selectAndRun(label string, ways []way, item string) {
	if len(ways) == 1 {
		argv := ways[0].argv(item)
		runCmd(argv[0], argv[1:]...)
		return
	}
	for {
		fmt.Println()
		fmt.Printf("=== %s — choose a way ===\n", label)
		for i, w := range ways {
			l := w.label
			if l == "" {
				l = fmt.Sprintf("way %d", i+1)
			}
			fmt.Printf("%d) %s\n", i+1, l)
		}
		fmt.Println("b) back")

		c, _ := prompt("Way: ")
		if c == "b" || c == "" {
			return
		}
		n, err := strconv.Atoi(c)
		if err != nil || n < 1 || n > len(ways) {
			fmt.Println("Invalid")
			continue
		}
		argv := ways[n-1].argv(item)
		runCmd(argv[0], argv[1:]...)
		// Loop again: stay in the way selector.
	}
}

// runResource drives the select-then-act loop for one resource kind.
//
// Normal mode: shows both the "Specific X → item" and "All X" sections.
// Group mode (user chose "g) group"): shows only the "All X" section with
// the same numbering as in normal mode (so e.g. "list all services" is
// still 10). B in the action menu returns to the picker in both modes.
func runResource(kind string, p *picker, acts []action) {
	kindLower := strings.ToLower(kind)
	kindPluralLower := strings.ToLower(kind + "s")

	// Only offer "g) group" if there are actually group-scoped actions.
	hasGroupActions := false
	for _, a := range acts {
		if a.scope == scopeGroup {
			hasGroupActions = true
			break
		}
	}

outer:
	for {
		item, group, ok := p.pick(hasGroupActions)
		if !ok {
			return
		}
		for {
			fmt.Println()
			fmt.Printf("=== %s Management ===\n", kind)
			fmt.Println()

			// Full menu ordering: all target-scoped first, then all group-scoped.
			// Group mode shows only the group portion but uses the same numbers,
			// so "list all services" is always 10 regardless of mode.
			var fullOrdered []action
			for _, scope := range []actionScope{scopeTarget, scopeGroup} {
				for _, a := range acts {
					if a.scope == scope {
						fullOrdered = append(fullOrdered, a)
					}
				}
			}

			choiceMap := make(map[int]action)

			if group {
				// Group mode: display only group-scoped actions, keeping full numbers.
				fmt.Printf("--- All %s ---\n", kindPluralLower)
				for i, a := range fullOrdered {
					if a.scope == scopeGroup {
						fmt.Printf("%d) %s\n", i+1, a.label)
						choiceMap[i+1] = a
					}
				}
				fmt.Println()
			} else {
				// Normal mode: both sections, sequential numbering.
				num := 0
				for _, scope := range []actionScope{scopeTarget, scopeGroup} {
					var inScope []action
					for _, a := range acts {
						if a.scope == scope {
							inScope = append(inScope, a)
						}
					}
					if len(inScope) == 0 {
						continue
					}
					if scope == scopeTarget {
						fmt.Printf("--- Specific %s → %s ---\n", kindLower, item)
					} else {
						fmt.Printf("--- All %s ---\n", kindPluralLower)
					}
					for _, a := range inScope {
						num++
						fmt.Printf("%d) %s\n", num, a.label)
						choiceMap[num] = a
					}
					fmt.Println()
				}
			}
			fmt.Println("b) Back")
			fmt.Println("q) Quit")

			c, err := prompt("Choice: ")
			if err == io.EOF {
				fmt.Println()
				return
			}
			switch c {
			case "q":
				os.Exit(0)
			case "b":
				continue outer
			}
			n, perr := strconv.Atoi(c)
			a, valid := choiceMap[n]
			if perr != nil || !valid {
				fmt.Println("Invalid")
				continue
			}
			selectAndRun(a.label, a.ways, item)
		}
	}
}

// ---- service ----

// normalizeService strips an optional ".service" suffix and appends it back,
// defaulting to "mxtest.service" when the input is empty.
func normalizeService(name string) string {
	name = strings.TrimSuffix(name, ".service")
	if name == "" {
		name = "mxtest"
	}
	return name + ".service"
}

// servicePicker is the picker used to choose which systemd unit to manage.
var servicePicker = &picker{
	title:      "Select service",
	promptText: "Service [1]",
	defaultVal: "mxtest.service",
	entries: []pickEntry{
		{"mxtest.service (default)", func() string { return "mxtest.service" }},
		{"nginx.service", func() string { return "nginx.service" }},
		{"ssh.service", func() string { return "ssh.service" }},
	},
	custom: func() string {
		name, _ := prompt("Enter service name: ")
		return normalizeService(name)
	},
	freeform: normalizeService,
}

// actionsService lists the actions available for a selected service.
var actionsService = []action{
	act("start", scopeTarget, func(s string) []string { return []string{"sudo", "systemctl", "start", s} }),
	act("stop", scopeTarget, func(s string) []string { return []string{"sudo", "systemctl", "stop", s} }),
	act("restart", scopeTarget, func(s string) []string { return []string{"sudo", "systemctl", "restart", s} }),
	act("is-active", scopeTarget, func(s string) []string { return []string{"systemctl", "is-active", s} }),
	act("is-enabled", scopeTarget, func(s string) []string { return []string{"systemctl", "is-enabled", s} }),
	act("is-failed", scopeTarget, func(s string) []string { return []string{"systemctl", "is-failed", s} }),
	act("status", scopeTarget, func(s string) []string { return []string{"sudo", "systemctl", "status", "--no-pager", s} }),
	act("logs", scopeTarget, func(s string) []string { return []string{"sudo", "journalctl", "-u", s, "-n", "30", "--no-pager"} }),
	act("reset-failed", scopeTarget, func(s string) []string { return []string{"sudo", "systemctl", "reset-failed", s} }),
	actMulti("list all services", scopeGroup,
		way{"systemctl list-units (native)", func(_ string) []string {
			return []string{"systemctl", "list-units", "--type=service", "--all", "--no-pager"}
		}},
		way{"service --status-all (sysv)", func(_ string) []string {
			return shCmd(`service --status-all`)
		}},
	),
	act("list running services", scopeGroup, func(_ string) []string {
		return []string{"systemctl", "list-units", "--type=service", "--state=running", "--no-pager"}
	}),
	act("list failed services", scopeGroup, func(_ string) []string {
		return []string{"systemctl", "list-units", "--type=service", "--state=failed", "--no-pager"}
	}),
}

// ---- kernel module ----

// kernelModulePicker chooses which kernel module to act on.
var kernelModulePicker = &picker{
	title:      "Select kernel module",
	promptText: "Module [1]",
	defaultVal: "nvidia",
	entries: []pickEntry{
		{"nvidia (default)", func() string { return "nvidia" }},
		{"kvm", func() string { return "kvm" }},
		{"vboxdrv", func() string { return "vboxdrv" }},
	},
	custom: func() string {
		name, _ := prompt("Enter module name: ")
		if name == "" {
			name = "nvidia"
		}
		return name
	},
}

// actionsKernelModule lists the actions available for a selected module.
var actionsKernelModule = []action{
	act("Load", scopeTarget, func(m string) []string { return []string{"sudo", "modprobe", m} }),
	act("Unload", scopeTarget, func(m string) []string { return []string{"sudo", "modprobe", "-r", m} }),
	act("Info", scopeTarget, func(m string) []string { return []string{"modinfo", m} }),
	act("Is-loaded", scopeTarget, func(m string) []string {
		return shCmd(`lsmod | grep -w -- "$1" || echo "(not loaded)"`, m)
	}),
	act("List loaded modules", scopeGroup, func(_ string) []string { return []string{"lsmod"} }),
	actMulti("List installed modules", scopeGroup,
		way{"find + sed (clean list, paged)", func(_ string) []string {
			return shCmd(`find /lib/modules/$(uname -r)/kernel -type f -name '*.ko*' | sed 's|.*/||;s|\.ko.*||' | sort | ${PAGER:-less}`)
		}},
		way{"ls -R (raw tree)", func(_ string) []string {
			return shCmd(`ls -R /lib/modules/$(uname -r)/`)
		}},
	),
}

// ---- kernel parameter ----

// kernelParamPicker chooses which sysctl key to inspect or change.
var kernelParamPicker = &picker{
	title:      "Select kernel parameter",
	promptText: "Parameter [1]",
	defaultVal: "vm.swappiness",
	entries: []pickEntry{
		{"vm.swappiness (default)", func() string { return "vm.swappiness" }},
		{"net.ipv4.ip_forward", func() string { return "net.ipv4.ip_forward" }},
		{"net.core.somaxconn", func() string { return "net.core.somaxconn" }},
		{"kernel.sysrq", func() string { return "kernel.sysrq" }},
		{"fs.inotify.max_user_watches", func() string { return "fs.inotify.max_user_watches" }},
	},
	custom: func() string {
		name, _ := prompt("Enter parameter name (e.g. net.ipv4.tcp_syncookies): ")
		if name == "" {
			name = "vm.swappiness"
		}
		return name
	},
}

// actionsKernelParam lists the actions for a selected sysctl key.
// Some actions prompt for a value at selection time inside their argv closure.
var actionsKernelParam = []action{
	act("Get current value", scopeTarget, func(k string) []string {
		return []string{"sysctl", k}
	}),
	act("Set (runtime only)", scopeTarget, func(k string) []string {
		v, _ := prompt("New value: ")
		if v == "" {
			return []string{"echo", "(cancelled)"}
		}
		return []string{"sudo", "sysctl", "-w", k + "=" + v}
	}),
	act("Set (persistent)", scopeTarget, func(k string) []string {
		v, _ := prompt("New value: ")
		if v == "" {
			return []string{"echo", "(cancelled)"}
		}
		return shCmd(`printf '%s = %s\n' "$1" "$2" | sudo tee "/etc/sysctl.d/99-zz-custom-$1.conf" >/dev/null && sudo sysctl --system`, k, v)
	}),
	act("Remove persistent override", scopeTarget, func(k string) []string {
		return shCmd(`sudo rm -f "/etc/sysctl.d/99-zz-custom-$1.conf" && sudo sysctl --system`, k)
	}),
	act("Show in config files", scopeTarget, func(k string) []string {
		return shCmd(`grep -rHn -- "$1" /etc/sysctl.conf /etc/sysctl.d/ 2>/dev/null || echo "(no config entries)"`, k)
	}),
	act("List all (current)", scopeGroup, func(_ string) []string {
		return shCmd(`sysctl -a 2>/dev/null | ${PAGER:-less}`)
	}),
	act("List matching", scopeGroup, func(_ string) []string {
		pat, _ := prompt("Pattern (e.g. net.ipv4): ")
		if pat == "" {
			return []string{"echo", "(cancelled)"}
		}
		return shCmd(`sysctl -a 2>/dev/null | grep -- "$1" | ${PAGER:-less}`, pat)
	}),
	act("Show all config files", scopeGroup, func(_ string) []string {
		return shCmd(`for f in /etc/sysctl.conf /etc/sysctl.d/*.conf; do [ -f "$f" ] && echo "=== $f ===" && cat "$f"; done`)
	}),
	act("List drop-in files", scopeGroup, func(_ string) []string {
		return shCmd(`ls -la /etc/sysctl.d/ 2>/dev/null || echo "(no drop-ins)"`)
	}),
	act("Reload all config files", scopeGroup, func(_ string) []string {
		return []string{"sudo", "sysctl", "--system"}
	}),
}

// ---- main ----

// main runs the top-level menu: choose a resource kind (service, module,
// parameter) and hand off to runResource, or quit.
func main() {
	for {
		fmt.Println()
		fmt.Println("=== Main ===")
		fmt.Println("1) service")
		fmt.Println("2) kernel module")
		fmt.Println("3) kernel parameter")
		fmt.Println("q) quit")

		c, err := prompt("Choice: ")
		if err == io.EOF {
			fmt.Println()
			return
		}

		switch c {
		case "q":
			return
		case "1":
			runResource("Service", servicePicker, actionsService)
		case "2":
			runResource("Kernel Module", kernelModulePicker, actionsKernelModule)
		case "3":
			runResource("Kernel Parameter", kernelParamPicker, actionsKernelParam)
		default:
			fmt.Println("Invalid")
		}
	}
}
