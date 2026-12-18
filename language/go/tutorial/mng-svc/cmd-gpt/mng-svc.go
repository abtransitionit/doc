package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

var (
	reader  = bufio.NewReader(os.Stdin)
	errQuit = errors.New("quit")
)

// prompt reads one line. A final line without a trailing newline is valid.
func prompt(label string) (string, error) {
	fmt.Print(label)

	line, err := reader.ReadString('\n')
	if err != nil {
		if len(line) == 0 {
			return "", err
		}
	}
	return strings.TrimSpace(line), nil
}

// ---- picker ----

type pickEntry struct {
	label string
	value string
}

type picker struct {
	title      string
	promptText string
	defaultVal string
	entries    []pickEntry
	custom     func() (string, error)
	freeform   func(string) string
}

func (p *picker) pick(allowGroup bool) (item string, group, back bool, err error) {
	fmt.Println()
	fmt.Printf("=== %s ===\n", p.title)

	for i, entry := range p.entries {
		fmt.Printf("%d) %s\n", i+1, entry.label)
	}

	customIndex := len(p.entries) + 1
	if p.custom != nil {
		fmt.Printf("%d) custom\n", customIndex)
	}
	if allowGroup {
		fmt.Println("g) group")
	}
	fmt.Println("b) back")
	fmt.Println("q) quit")

	choice, err := prompt(p.promptText + ": ")
	if err != nil {
		return "", false, false, err
	}

	switch choice {
	case "":
		return p.defaultVal, false, false, nil
	case "q":
		return "", false, false, errQuit
	case "b":
		return "", false, true, nil
	case "g":
		if allowGroup {
			return "", true, false, nil
		}
	}

	if n, convErr := strconv.Atoi(choice); convErr == nil {
		if n >= 1 && n <= len(p.entries) {
			return p.entries[n-1].value, false, false, nil
		}
		if p.custom != nil && n == customIndex {
			item, err := p.custom()
			return item, false, false, err
		}
	}

	if p.freeform != nil {
		choice = p.freeform(choice)
	}
	return choice, false, false, nil
}

// ---- actions ----

type actionScope int

const (
	scopeTarget actionScope = iota
	scopeGroup
)

type commandBuilder func(item string) ([]string, error)

type way struct {
	label string
	argv  commandBuilder
}

type action struct {
	label string
	ways  []way
	scope actionScope
}

func args(build func(string) []string) commandBuilder {
	return func(item string) ([]string, error) {
		return build(item), nil
	}
}

func act(label string, scope actionScope, build commandBuilder) action {
	return action{label: label, ways: []way{{argv: build}}, scope: scope}
}

func actMulti(label string, scope actionScope, ways ...way) action {
	return action{label: label, ways: ways, scope: scope}
}

// shCmd passes values as positional parameters instead of interpolating them
// into the shell script.
func shCmd(script string, args ...string) []string {
	return append([]string{"sh", "-c", script, "sh"}, args...)
}

func runCmd(argv []string) error {
	if len(argv) == 0 {
		return nil // An empty command means the user cancelled the action.
	}

	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func runWay(w way, item string) error {
	argv, err := w.argv(item)
	if err != nil {
		return err
	}
	if err := runCmd(argv); err != nil {
		fmt.Fprintf(os.Stderr, "Command failed: %v\n", err)
	}
	return nil
}

func selectAndRun(label string, ways []way, item string) error {
	if len(ways) == 0 {
		return fmt.Errorf("%s has no configured commands", label)
	}
	if len(ways) == 1 {
		return runWay(ways[0], item)
	}

	for {
		fmt.Println()
		fmt.Printf("=== %s — choose a way ===\n", label)
		for i, w := range ways {
			name := w.label
			if name == "" {
				name = fmt.Sprintf("way %d", i+1)
			}
			fmt.Printf("%d) %s\n", i+1, name)
		}
		fmt.Println("b) back")

		choice, err := prompt("Way: ")
		if err != nil {
			return err
		}
		if choice == "b" || choice == "" {
			return nil
		}

		n, err := strconv.Atoi(choice)
		if err != nil || n < 1 || n > len(ways) {
			fmt.Println("Invalid")
			continue
		}
		if err := runWay(ways[n-1], item); err != nil {
			return err
		}
	}
}

func orderedActions(actions []action) []action {
	ordered := make([]action, 0, len(actions))
	for _, scope := range []actionScope{scopeTarget, scopeGroup} {
		for _, a := range actions {
			if a.scope == scope {
				ordered = append(ordered, a)
			}
		}
	}
	return ordered
}

func runResource(kind string, p *picker, actions []action) error {
	kindLower := strings.ToLower(kind)
	kindPlural := kindLower + "s"
	ordered := orderedActions(actions)

	hasGroupActions := false
	for _, a := range ordered {
		if a.scope == scopeGroup {
			hasGroupActions = true
			break
		}
	}

	// The outer loop returns to the picker after the action menu's Back option.
	for {
		item, group, back, err := p.pick(hasGroupActions)
		if err != nil {
			return err
		}
		if back {
			return nil
		}

		for {
			fmt.Println()
			fmt.Printf("=== %s Management ===\n\n", kind)

			choices := make(map[int]action)
			lastScope := actionScope(-1)

			for i, a := range ordered {
				if group && a.scope != scopeGroup {
					continue
				}
				if a.scope != lastScope {
					if a.scope == scopeTarget {
						fmt.Printf("--- Specific %s → %s ---\n", kindLower, item)
					} else {
						fmt.Printf("--- All %s ---\n", kindPlural)
					}
					lastScope = a.scope
				}

				choiceNumber := i + 1
				fmt.Printf("%d) %s\n", choiceNumber, a.label)
				choices[choiceNumber] = a
			}
			fmt.Println()
			fmt.Println("b) Back")
			fmt.Println("q) Quit")

			choice, err := prompt("Choice: ")
			if err != nil {
				return err
			}

			switch choice {
			case "q":
				return errQuit
			case "b":
				break
			default:
				n, convErr := strconv.Atoi(choice)
				selected, ok := choices[n]
				if convErr != nil || !ok {
					fmt.Println("Invalid")
					continue
				}
				if err := selectAndRun(selected.label, selected.ways, item); err != nil {
					return err
				}
				continue
			}
			break
		}
	}
}

// ---- services ----

func normalizeService(name string) string {
	name = strings.TrimSuffix(name, ".service")
	if name == "" {
		name = "mxtest"
	}
	return name + ".service"
}

var servicePicker = &picker{
	title:      "Select service",
	promptText: "Service [1]",
	defaultVal: "mxtest.service",
	entries: []pickEntry{
		{"mxtest.service (default)", "mxtest.service"},
		{"nginx.service", "nginx.service"},
		{"ssh.service", "ssh.service"},
	},
	custom: func() (string, error) {
		name, err := prompt("Enter service name: ")
		if err != nil {
			return "", err
		}
		return normalizeService(name), nil
	},
	freeform: normalizeService,
}

var actionsService = []action{
	act("start", scopeTarget, args(func(s string) []string { return []string{"sudo", "systemctl", "start", s} })),
	act("stop", scopeTarget, args(func(s string) []string { return []string{"sudo", "systemctl", "stop", s} })),
	act("restart", scopeTarget, args(func(s string) []string { return []string{"sudo", "systemctl", "restart", s} })),
	act("is-active", scopeTarget, args(func(s string) []string { return []string{"systemctl", "is-active", s} })),
	act("is-enabled", scopeTarget, args(func(s string) []string { return []string{"systemctl", "is-enabled", s} })),
	act("is-failed", scopeTarget, args(func(s string) []string { return []string{"systemctl", "is-failed", s} })),
	act("status", scopeTarget, args(func(s string) []string { return []string{"sudo", "systemctl", "status", "--no-pager", s} })),
	act("logs", scopeTarget, args(func(s string) []string { return []string{"sudo", "journalctl", "-u", s, "-n", "30", "--no-pager"} })),
	act("reset-failed", scopeTarget, args(func(s string) []string { return []string{"sudo", "systemctl", "reset-failed", s} })),
	actMulti("list all services", scopeGroup,
		way{"systemctl list-units (native)", args(func(string) []string {
			return []string{"systemctl", "list-units", "--type=service", "--all", "--no-pager"}
		})},
		way{"service --status-all (sysv)", args(func(string) []string {
			return shCmd(`service --status-all`)
		})},
	),
	act("list running services", scopeGroup, args(func(string) []string {
		return []string{"systemctl", "list-units", "--type=service", "--state=running", "--no-pager"}
	})),
	act("list failed services", scopeGroup, args(func(string) []string {
		return []string{"systemctl", "list-units", "--type=service", "--state=failed", "--no-pager"}
	})),
}

// ---- kernel modules ----

var kernelModulePicker = &picker{
	title:      "Select kernel module",
	promptText: "Module [1]",
	defaultVal: "nvidia",
	entries: []pickEntry{
		{"nvidia (default)", "nvidia"},
		{"kvm", "kvm"},
		{"vboxdrv", "vboxdrv"},
	},
	custom: func() (string, error) {
		name, err := prompt("Enter module name: ")
		if err != nil {
			return "", err
		}
		if name == "" {
			name = "nvidia"
		}
		return name, nil
	},
}

var actionsKernelModule = []action{
	act("Load", scopeTarget, args(func(m string) []string { return []string{"sudo", "modprobe", m} })),
	act("Unload", scopeTarget, args(func(m string) []string { return []string{"sudo", "modprobe", "-r", m} })),
	act("Info", scopeTarget, args(func(m string) []string { return []string{"modinfo", m} })),
	act("Is-loaded", scopeTarget, args(func(m string) []string {
		return shCmd(`lsmod | grep -w -- "$1" || echo "(not loaded)"`, m)
	})),
	act("List loaded modules", scopeGroup, args(func(string) []string { return []string{"lsmod"} })),
	actMulti("List installed modules", scopeGroup,
		way{"find + sed (clean list, paged)", args(func(string) []string {
			return shCmd(`find /lib/modules/$(uname -r)/kernel -type f -name '*.ko*' | sed 's|.*/||;s|\.ko.*||' | sort | ${PAGER:-less}`)
		})},
		way{"ls -R (raw tree)", args(func(string) []string {
			return shCmd(`ls -R /lib/modules/$(uname -r)/`)
		})},
	),
}

// ---- kernel parameters ----

var kernelParamPicker = &picker{
	title:      "Select kernel parameter",
	promptText: "Parameter [1]",
	defaultVal: "vm.swappiness",
	entries: []pickEntry{
		{"vm.swappiness (default)", "vm.swappiness"},
		{"net.ipv4.ip_forward", "net.ipv4.ip_forward"},
		{"net.core.somaxconn", "net.core.somaxconn"},
		{"kernel.sysrq", "kernel.sysrq"},
		{"fs.inotify.max_user_watches", "fs.inotify.max_user_watches"},
	},
	custom: func() (string, error) {
		name, err := prompt("Enter parameter name (e.g. net.ipv4.tcp_syncookies): ")
		if err != nil {
			return "", err
		}
		if name == "" {
			name = "vm.swappiness"
		}
		return name, nil
	},
}

var actionsKernelParam = []action{
	act("Get current value", scopeTarget, args(func(k string) []string {
		return []string{"sysctl", k}
	})),
	act("Set (runtime only)", scopeTarget, func(k string) ([]string, error) {
		value, err := prompt("New value: ")
		if err != nil {
			return nil, err
		}
		if value == "" {
			return nil, nil
		}
		return []string{"sudo", "sysctl", "-w", k + "=" + value}, nil
	}),
	act("Set (persistent)", scopeTarget, func(k string) ([]string, error) {
		value, err := prompt("New value: ")
		if err != nil {
			return nil, err
		}
		if value == "" {
			return nil, nil
		}
		return shCmd(`printf '%s = %s\n' "$1" "$2" | sudo tee "/etc/sysctl.d/99-zz-custom-$1.conf" >/dev/null && sudo sysctl --system`, k, value), nil
	}),
	act("Remove persistent override", scopeTarget, args(func(k string) []string {
		return shCmd(`sudo rm -f "/etc/sysctl.d/99-zz-custom-$1.conf" && sudo sysctl --system`, k)
	})),
	act("Show in config files", scopeTarget, args(func(k string) []string {
		return shCmd(`grep -rHn -- "$1" /etc/sysctl.conf /etc/sysctl.d/ 2>/dev/null || echo "(no config entries)"`, k)
	})),
	act("List all (current)", scopeGroup, args(func(string) []string {
		return shCmd(`sysctl -a 2>/dev/null | ${PAGER:-less}`)
	})),
	act("List matching", scopeGroup, func(string) ([]string, error) {
		pattern, err := prompt("Pattern (e.g. net.ipv4): ")
		if err != nil {
			return nil, err
		}
		if pattern == "" {
			return nil, nil
		}
		return shCmd(`sysctl -a 2>/dev/null | grep -- "$1" | ${PAGER:-less}`, pattern), nil
	}),
	act("Show all config files", scopeGroup, args(func(string) []string {
		return shCmd(`for f in /etc/sysctl.conf /etc/sysctl.d/*.conf; do [ -f "$f" ] && echo "=== $f ===" && cat "$f"; done`)
	})),
	act("List drop-in files", scopeGroup, args(func(string) []string {
		return shCmd(`ls -la /etc/sysctl.d/ 2>/dev/null || echo "(no drop-ins)"`)
	})),
	act("Reload all config files", scopeGroup, args(func(string) []string {
		return []string{"sudo", "sysctl", "--system"}
	})),
}

// ---- main ----

func main() {
	if err := run(); err != nil && !errors.Is(err, errQuit) && !errors.Is(err, io.EOF) {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run() error {
	for {
		fmt.Println()
		fmt.Println("=== Main ===")
		fmt.Println("1) service")
		fmt.Println("2) kernel module")
		fmt.Println("3) kernel parameter")
		fmt.Println("q) quit")

		choice, err := prompt("Choice: ")
		if err != nil {
			return err
		}

		switch choice {
		case "q":
			return nil
		case "1":
			err = runResource("Service", servicePicker, actionsService)
		case "2":
			err = runResource("Kernel Module", kernelModulePicker, actionsKernelModule)
		case "3":
			err = runResource("Kernel Parameter", kernelParamPicker, actionsKernelParam)
		default:
			fmt.Println("Invalid")
			continue
		}

		if err != nil {
			return err
		}
	}
}
