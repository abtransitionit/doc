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

func prompt(label string) (string, error) {
	fmt.Print(label)
	line, err := reader.ReadString('\n')
	return strings.TrimSpace(line), err
}

// ---- generic picker ----

type pickEntry struct {
	label   string
	resolve func() string
}

type picker struct {
	title      string
	promptText string
	defaultVal string
	entries    []pickEntry
	custom     func() string       // nil => no "custom" option
	freeform   func(string) string // nil => pass through
}

func (p *picker) pick() (string, bool) {
	fmt.Println()
	fmt.Printf("=== %s ===\n", p.title)
	for i, e := range p.entries {
		fmt.Printf("%d) %s\n", i+1, e.label)
	}
	customIdx := len(p.entries) + 1
	if p.custom != nil {
		fmt.Printf("%d) custom\n", customIdx)
	}
	fmt.Println("b) back")
	fmt.Println("q) quit")

	choice, _ := prompt(p.promptText + ": ")
	switch choice {
	case "":
		return p.defaultVal, true
	case "q":
		os.Exit(0)
	case "b":
		return "", false
	}
	if n, err := strconv.Atoi(choice); err == nil {
		if n >= 1 && n <= len(p.entries) {
			return p.entries[n-1].resolve(), true
		}
		if p.custom != nil && n == customIdx {
			return p.custom(), true
		}
	}
	if p.freeform != nil {
		choice = p.freeform(choice)
	}
	return choice, true
}

// ---- generic action ----

type action struct {
	label string
	argv  func(item string) []string
}

func runCmd(name string, args ...string) {
	cmd := exec.Command(name, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	_ = cmd.Run()
}
func shCmd(script string, args ...string) []string {
	return append([]string{"sh", "-c", script + ` "$@"`, "sh"}, args...)
}

func runResource(kind string, p *picker, acts []action) {
outer:
	for {
		item, ok := p.pick()
		if !ok {
			return // back to main
		}
		for {
			fmt.Println()
			fmt.Printf("=== %s: %s ===\n", kind, item)
			for i, a := range acts {
				fmt.Printf("%d) %s\n", i+1, a.label)
			}
			fmt.Printf("b) back -> pick another %s\n", kind)
			fmt.Println("q) quit")

			c, err := prompt("Choice: ")
			if err == io.EOF {
				fmt.Println()
				return
			}
			switch c {
			case "q":
				os.Exit(0)
			case "b":
				continue outer // re-pick item of same type
			}
			n, perr := strconv.Atoi(c)
			if perr != nil || n < 1 || n > len(acts) {
				fmt.Println("Invalid")
				continue
			}
			argv := acts[n-1].argv(item)
			runCmd(argv[0], argv[1:]...)
		}
	}
}

// ---- service config ----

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

var actionsService = []action{
	{"list services", func(_ string) []string {
		return []string{"systemctl", "list-units", "--type=service", "--all", "--no-pager"}
	}},
	{"list running services", func(_ string) []string {
		return []string{"systemctl", "list-units", "--type=service", "--state=running", "--no-pager"}
	}},
	{"list failed services", func(_ string) []string {
		return []string{"systemctl", "list-units", "--type=service", "--state=failed", "--no-pager"}
	}},
	{"start", func(s string) []string { return []string{"sudo", "systemctl", "start", s} }},
	{"stop", func(s string) []string { return []string{"sudo", "systemctl", "stop", s} }},
	{"restart", func(s string) []string { return []string{"sudo", "systemctl", "restart", s} }},
	{"is-active", func(s string) []string { return []string{"systemctl", "is-active", s} }},
	{"is-enabled", func(s string) []string { return []string{"systemctl", "is-enabled", s} }},
	{"is-failed", func(s string) []string { return []string{"systemctl", "is-failed", s} }},
	{"status", func(s string) []string { return []string{"sudo", "systemctl", "status", "--no-pager", s} }},
	{"logs", func(s string) []string { return []string{"sudo", "journalctl", "-u", s, "-n", "30", "--no-pager"} }},
	{"reset-failed", func(s string) []string { return []string{"sudo", "systemctl", "reset-failed", s} }},
}

// ---- kernel module config ----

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
	// freeform: nil => pass through unchanged
}

var actionsKernelModule = []action{
	{"list loaded (in memory)", func(_ string) []string { return []string{"lsmod"} }},
	{"list installed (on disk)", func(_ string) []string { return []string{"find /lib/modules/$(uname -r)/ -type f"} }},
	{"load", func(m string) []string { return []string{"sudo", "modprobe", m} }},
	{"unload", func(m string) []string { return []string{"sudo", "modprobe", "-r", m} }},
	{"info", func(m string) []string { return []string{"modinfo", m} }},
	{"isloaded", func(m string) []string { return shCmd("lsmod | grep -w --", m) }},
}

// ---- main ----

func main() {
	for {
		fmt.Println()
		fmt.Println("=== Main ===")
		fmt.Println("1) service")
		fmt.Println("2) kernel module")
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
			runResource("service", servicePicker, actionsService)
		case "2":
			runResource("kernel module", kernelModulePicker, actionsKernelModule)
		default:
			fmt.Println("Invalid")
		}
	}
}
