// Copyright IBM Corp. 2013, 2025
// SPDX-License-Identifier: MPL-2.0

package lxd

import (
	"strings"
	"testing"
)

// A command containing double quotes must reach /bin/sh as a single quoted
// operand. The current wrapper closes its quote at the first embedded ", so
// everything after it is interpreted as a separate shell word.
func TestCommunicatorExecutePreservesQuotedCommand(t *testing.T) {
	c := &Communicator{
		ContainerName: "test",
		CmdWrapper:    func(s string) (string, error) { return s, nil },
	}
	cmd := `echo "inside" && echo after`
	got, err := c.Execute(cmd)
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	joined := strings.Join(got.Args, " ")
	want := `/bin/sh -c lxc exec test -- /bin/sh -c 'echo "inside" && echo after'`
	if joined != want {
		t.Fatalf("command = %q, want %q", joined, want)
	}
}
