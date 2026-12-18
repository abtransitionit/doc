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
func prompt(label string) (string, error) {
	fmt.Print(label)
	line, err := reader.ReadString('\n')
	return strings.TrimSpace(line), err
}

// serviceAction is one numbered entry in the service picker.
type serviceAction struct {
	label   string
	resolve func() string
}

// serviceActions is the single source of truth for the numbered service
// picker options; the menu and dispatch both iterate it.
var serviceActions = []serviceAction{
	{"mxtest.service (default)", func() string { return "mxtest.service" }},
	{"nginx.service", func() string { return "nginx.service" }},
	{"custom name", func() string {
		name, _ := prompt("Enter service name: ")
		name = strings.TrimSuffix(name, ".service")
		if name == "" {
			name = "mxtest"
		}
		return name + ".service"
	}},
}

func pickService() string {
	fmt.Println()
	fmt.Println("=== Select service ===")
	for i, a := range serviceActions {
		fmt.Printf("%d) %s\n", i+1, a.label)
	}
	fmt.Println("0) quit")

	choice, _ := prompt("Service [1]: ")
	if choice == "" {
		choice = "1"
	}

	if n, err := strconv.Atoi(choice); err == nil {
		switch {
		case n == 0:
			os.Exit(0)
		case n >= 1 && n <= len(serviceActions):
			return serviceActions[n-1].resolve()
		}
	}

	// Freeform fallback: treat the input as a service name.
	name := strings.TrimSuffix(choice, ".service")
	return name + ".service"
}

// action describes one menu entry: its label and how to build its argv
// for a given service name.
type action struct {
	label string
	argv  func(svc string) []string
}

// actions is the single source of truth: it drives both the printed menu
// and the dispatch switch below.
var actions = []action{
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

// runCmd runs a command attached to the terminal so sudo prompts work.
// Errors are intentionally ignored to mirror the script's `|| true`.
func runCmd(name string, args ...string) {
	cmd := exec.Command(name, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	_ = cmd.Run()
}

func main() {
	svc := pickService()

	for {
		fmt.Println()
		fmt.Printf("=== %s ===\n", svc)
		for i, a := range actions {
			fmt.Printf("%d) %s\n", i+1, a.label)
		}
		fmt.Printf("%d) change service\n", len(actions)+1)
		fmt.Println("0) quit")

		c, err := prompt("Choice: ")
		if err == io.EOF {
			fmt.Println()
			return
		}

		n, perr := strconv.Atoi(c)
		if perr != nil {
			fmt.Println("Invalid")
			continue
		}

		switch {
		case n == 0:
			return
		case n >= 1 && n <= len(actions):
			argv := actions[n-1].argv(svc)
			runCmd(argv[0], argv[1:]...)
		case n == len(actions)+1:
			svc = pickService()
		default:
			fmt.Println("Invalid")
		}
	}
}
