// Package command runs external programs. It is the one place exec is used.
// It does not log; callers log with their own context.
package command

import (
	"bytes"
	"os/exec"
)

// RunParams holds the arguments for Run.
type RunParams struct {
	Bin  string
	Args []string
}

// Output is what a program wrote.
type Output struct {
	Stdout string
	Stderr string
}

// Run executes Bin with Args and returns its stdout and stderr.
func Run(params RunParams) (Output, error) {
	cmd := exec.Command(params.Bin, params.Args...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return Output{Stdout: stdout.String(), Stderr: stderr.String()}, err
}
