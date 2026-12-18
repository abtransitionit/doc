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
	custom     func() string
	freeform   func(string) string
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

type actionScope int

const (
	scopeTarget actionScope = iota // operates on the currently selected item
	scopeGroup                     // operates on all items of this kind
)

type action struct {
	label string
	argv  func(item string) []string
	scope actionScope
}

func runCmd(name string, args ...string) {
	cmd := exec.Command(name, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	_ = cmd.Run()
}

func runResource(kind string, p *picker, acts []action) {
	kindLower := strings.ToLower(kind)
	kindPluralLower := strings.ToLower(kind + "s") // simple English plural; fine for our two kinds

outer:
	for {
		item, ok := p.pick()
		if !ok {
			return
		}
		for {
			fmt.Println()
			fmt.Printf("=== %s Management ===\n", kind)
			fmt.Println()
			fmt.Printf("Selected %s: %s\n", kindLower, item)
			fmt.Println()

			// Render menu grouped by scope, continuous numbering.
			var ordered []action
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
					fmt.Printf("--- Specific %s ---\n", kindLower)
				} else {
					fmt.Printf("--- All %s ---\n", kindPluralLower)
				}
				for _, a := range inScope {
					ordered = append(ordered, a)
					fmt.Printf("%d) %s\n", len(ordered), a.label)
				}
				fmt.Println()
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
			if perr != nil || n < 1 || n > len(ordered) {
				fmt.Println("Invalid")
				continue
			}
			argv := ordered[n-1].argv(item)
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
	{"start", func(s string) []string { return []string{"sudo", "systemctl", "start", s} }, scopeTarget},
	{"stop", func(s string) []string { return []string{"sudo", "systemctl", "stop", s} }, scopeTarget},
	{"restart", func(s string) []string { return []string{"sudo", "systemctl", "restart", s} }, scopeTarget},
	{"is-active", func(s string) []string { return []string{"systemctl", "is-active", s} }, scopeTarget},
	{"is-enabled", func(s string) []string { return []string{"systemctl", "is-enabled", s} }, scopeTarget},
	{"is-failed", func(s string) []string { return []string{"systemctl", "is-failed", s} }, scopeTarget},
	{"status", func(s string) []string { return []string{"sudo", "systemctl", "status", "--no-pager", s} }, scopeTarget},
	{"logs", func(s string) []string { return []string{"sudo", "journalctl", "-u", s, "-n", "30", "--no-pager"} }, scopeTarget},
	{"reset-failed", func(s string) []string { return []string{"sudo", "systemctl", "reset-failed", s} }, scopeTarget},
	{"list all services", func(_ string) []string {
		return []string{"systemctl", "list-units", "--type=service", "--all", "--no-pager"}
	}, scopeGroup},
	{"list running services", func(_ string) []string {
		return []string{"systemctl", "list-units", "--type=service", "--state=running", "--no-pager"}
	}, scopeGroup},
	{"list failed services", func(_ string) []string {
		return []string{"systemctl", "list-units", "--type=service", "--state=failed", "--no-pager"}
	}, scopeGroup},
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
}

var actionsKernelModule = []action{
	{"Load", func(m string) []string { return []string{"sudo", "modprobe", m} }, scopeTarget},
	{"Unload", func(m string) []string { return []string{"sudo", "modprobe", "-r", m} }, scopeTarget},
	{"Info", func(m string) []string { return []string{"modinfo", m} }, scopeTarget},
	{"Is-loaded", func(m string) []string {
		return []string{"sh", "-c", `lsmod | grep -w -- "$1" || echo "(not loaded)"`, "sh", m}
	}, scopeTarget},
	{"List loaded modules", func(_ string) []string { return []string{"lsmod"} }, scopeGroup},
	{"List installed modules", func(_ string) []string {
		return []string{"sh", "-c", `ls /lib/modules/$(uname -r)/kernel | head -50`}
	}, scopeGroup},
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
			runResource("Service", servicePicker, actionsService)
		case "2":
			runResource("Kernel Module", kernelModulePicker, actionsKernelModule)
		default:
			fmt.Println("Invalid")
		}
	}
}
