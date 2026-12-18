
[//]: # (home)
[home domain]: ../../README.md
[home doc]: ../../../README.md

[↖ Project][home domain] · [↖ Doc][home doc]

[//]: # (doc)
[blue whatis]: /project/blueprj/whatis/ep.md
[agent whatis]: ../whatis/pp1.term.md#agent

<div align="center">

# Project Test — Dashboard

How to test GO binaries

![Status](https://img.shields.io/badge/Status-Draft-yellow)
![Version](https://img.shields.io/badge/Version-v0.1-blue)

</div>




# Definition

# Purpose
- A CLI for testing `Go` modules.
- A CLI for testing `Go` binaries.



# CLI integration testing


You want to:
1. Launch your Go binary.
2. Simulate keyboard input (select service, choose an action, etc.).
3. Capture its terminal output.
4. Check whether specific strings appear.
5. Report PASS or FAIL.


You don't need to compare the entire output. You only need to validate the important parts.

# 1. Tools I recommend

Here are three possibilities:

| Tool | Purpose | Recommendation |
|---|---|---|
| Go os/exec | Execute your binary and capture output | Best starting point |
| testscript | Test CLI commands using scripted input/output | Very interesting |
| go-expect | Simulate interactive terminal input and output | Best for interactive menus |

My recommendation: `go-expect` if your application behaves like a real interactive terminal.

# 2. Example of what I would build

Imagine a test scenario:

Scenario: Check status of mxtest.service

Input sent to your Go binary:
1
7
q


Expected output contains:
mxtest.service
Active: active (running)
Loaded: loaded
disabled


Your test would produce:
Test: mxtest service status
PASS

Expected: mxtest.service

Expected: Active: active (running)

Expected: disabled

3 assertions passed, 0 failed.

3. A simple Go implementation
You can actually start without installing any external library.

Here is an example using Go's standard library:

package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

func main() {
	cmd := exec.Command("/tmp/manage-svc-linux")

	// Simulate user input
	cmd.Stdin = strings.NewReader("1\n7\nq\n")

	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output

	err := cmd.Run()
	if err != nil {
		fmt.Println("Execution error:", err)
		return
	}

	result := output.String()

	// Expected strings
	expected := []string{
		"mxtest.service",
		"Active: active (running)",
		"disabled",
	}

	for _, value := range expected {
		if strings.Contains(result, value) {
			fmt.Println("[PASS]", value)
		} else {
			fmt.Println("[FAIL]", value)
		}
	}
}



Important: This approach works if your binary accepts piped stdin. If it uses terminal-specific input handling, such as raw mode or terminal detection, use go-expect with a pseudo-terminal (PTY).
4. How I would organize your test scenarios
I would make your tests data-driven so you can add dozens of scenarios without duplicating Go code.

For example:
type Scenario struct {
    Name     string
    Input    string
    Expected []string
}

var scenarios = []Scenario{
    {
        Name:  "Check mxtest status",
        Input: "1\n7\nq\n",
        Expected: []string{
            "mxtest.service",
            "Active: active (running)",
            "disabled",
        },
    },
    {
        Name:  "Check cron status",
        Input: "4\ncron\n7\nq\n",
        Expected: []string{
            "cron.service",
            "Active: active (running)",
            "enabled",
        },
    },
}


You can then execute all scenarios automatically.
5. One question before choosing the final solution
Does your Go binary use a standard fmt.Scanln / fmt.Scanf for reading choices, or does it use an interactive terminal library (such as Bubble Tea, tview, survey, etc.)?

If you don't know, that's fine.

This distinction determines whether simple os/exec is enough or whether you need a PTY-based testing tool.