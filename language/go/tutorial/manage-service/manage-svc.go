// mxtest.go
package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

var reader = bufio.NewReader(os.Stdin)

// prompt prints label and reads one line from stdin.
// On EOF it returns the partial line plus the error so callers can decide.
func prompt(label string) (string, error) {
	fmt.Print(label)
	line, err := reader.ReadString('\n')
	return strings.TrimSpace(line), err
}

func pickService() string {
	fmt.Println()
	fmt.Println("=== Select service ===")
	fmt.Println("1) mxtest.service (default)")
	fmt.Println("2) custom name")
	fmt.Println("q) quit")

	choice, _ := prompt("Service [1]: ")
	if choice == "" {
		choice = "1"
	}

	switch choice {
	case "q":
		os.Exit(0)
	case "1":
		return "mxtest.service"
	case "2":
		name, _ := prompt("Enter service name: ")
		name = strings.TrimSuffix(name, ".service")
		if name == "" {
			name = "mxtest"
		}
		return name + ".service"
	default:
		name := strings.TrimSuffix(choice, ".service")
		return name + ".service"
	}
	return "" // unreachable; satisfies the compiler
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
		fmt.Println("1) start")
		fmt.Println("2) stop")
		fmt.Println("3) restart")
		fmt.Println("4) is-active")
		fmt.Println("5) is-enabled")
		fmt.Println("6) is-failed")
		fmt.Println("7) status")
		fmt.Println("8) logs")
		fmt.Println("9) reset-failed")
		fmt.Println("10) change service")
		fmt.Println("q) quit")

		c, err := prompt("Choice: ")
		if err == io.EOF {
			fmt.Println()
			return
		}

		switch c {
		case "1":
			runCmd("sudo", "systemctl", "start", svc)
		case "2":
			runCmd("sudo", "systemctl", "stop", svc)
		case "3":
			runCmd("sudo", "systemctl", "restart", svc)
		case "4":
			runCmd("systemctl", "is-active", svc)
		case "5":
			runCmd("systemctl", "is-enabled", svc)
		case "6":
			runCmd("systemctl", "is-failed", svc)
		case "7":
			runCmd("sudo", "systemctl", "status", "--no-pager", svc)
		case "8":
			runCmd("sudo", "journalctl", "-u", svc, "-n", "30", "--no-pager")
		case "9":
			runCmd("sudo", "systemctl", "reset-failed", svc)
		case "10":
			svc = pickService()
		case "q":
			return
		default:
			fmt.Println("Invalid")
		}
	}
}
