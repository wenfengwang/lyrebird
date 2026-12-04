package routeb

import (
	"context"
	"fmt"
	"os/exec"
	"slices"

	"github.com/wenfengwang/lyrebird/internal/audit"
	"github.com/wenfengwang/lyrebird/internal/definition"
)

type Result struct {
	Stdout   []byte
	Stderr   []byte
	ExitCode int
}

type Runner struct {
	Audit *audit.Log
}

func (r *Runner) Run(ctx context.Context, tool definition.Tool, argv ...string) (Result, error) {
	if tool.Route != definition.RouteExec || tool.Exec == nil {
		return Result{}, fmt.Errorf("%s is not an exec-route tool", tool.Name)
	}
	if len(argv) == 0 {
		return Result{}, fmt.Errorf("missing command")
	}
	if !slices.Contains(tool.Exec.AllowedCommands, argv[0]) {
		r.record(audit.Event{
			Tool:     tool.Name,
			Route:    string(definition.RouteExec),
			Command:  append([]string(nil), argv...),
			Decision: "deny",
			Error:    "command is not allowlisted",
		})
		return Result{}, fmt.Errorf("command %q is not allowlisted", argv[0])
	}

	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	stdout, err := cmd.Output()
	result := Result{Stdout: stdout}
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			result.Stderr = exit.Stderr
			result.ExitCode = exit.ExitCode()
		}
		r.record(audit.Event{
			Tool:     tool.Name,
			Route:    string(definition.RouteExec),
			Command:  append([]string(nil), argv...),
			Decision: "error",
			Error:    err.Error(),
		})
		return result, err
	}

	r.record(audit.Event{
		Tool:     tool.Name,
		Route:    string(definition.RouteExec),
		Command:  append([]string(nil), argv...),
		Decision: "allow",
	})
	return result, nil
}

func (r *Runner) record(event audit.Event) {
	if r.Audit != nil {
		r.Audit.Record(event)
	}
}
