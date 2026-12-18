package main

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type Scenario struct {
	Name     string
	Input    string
	Expected []string
	NotFound []string
}

// GIVEN: A compiled CLI binary and a set of scripted stdin interactions
// WHEN: [TestCLI] invokes the binary with each script
// THEN: Each script produces the expected output and none of the unwanted output
func TestCLI_Valid(t *testing.T) {
	t.Parallel()

	// GIVEN
	binary := "/tmp/mng-svc-linux"
	// binary := os.Getenv("CLI_BIN")
	// if binary == "" {
	// 	t.Fatal("Set CLI_BIN to the compiled binary path")
	// }

	scenarios := []Scenario{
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
		{
			Name:  "Return to service selection",
			Input: "1\nb\n4\ncron\n7\nq\n",
			Expected: []string{
				"mxtest.service",
				"Select service",
				"cron.service",
			},
		},
	}

	for _, tc := range scenarios {
		tc := tc
		t.Run(tc.Name, func(t *testing.T) {
			t.Parallel()
			// GIVEN
			ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
			defer cancel()

			// cmd := exec.CommandContext(ctx, binary)
			cmd := exec.CommandContext(ctx, "ssh", "o1u", binary)
			cmd.Stdin = strings.NewReader(tc.Input)

			var stdout bytes.Buffer
			var stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr

			// WHEN
			err := cmd.Run()
			obtained := stdout.String() + stderr.String()

			// THEN
			assert.NoError(t, ctx.Err(), tc.Name+": Execution timed out")
			assert.NoError(t, err, tc.Name+": Execution failed\n"+obtained)

			for _, expected := range tc.Expected {
				assert.Contains(t, obtained, expected, tc.Name+": Missing "+expected)
			}
			for _, unwanted := range tc.NotFound {
				assert.NotContains(t, obtained, unwanted, tc.Name+": Unexpected "+unwanted)
			}
		})
	}
}
