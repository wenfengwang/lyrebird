package routeb

import (
	"context"
	"strings"
	"testing"

	"github.com/wenfengwang/lyrebird/internal/definition"
)

func TestRunnerUsesIsolatedWorkDirAndEnv(t *testing.T) {
	t.Setenv("LYREBIRD_SHOULD_NOT_LEAK", "secret")
	tool := definition.Tool{
		Name:  "shell-fixture",
		Route: definition.RouteExec,
		Exec:  &definition.Exec{AllowedCommands: []string{"sh"}},
	}

	result, err := (&Runner{}).Run(context.Background(), tool, "sh", "-c", "printf 'pwd=%s\nhome=%s\ntmp=%s\nleak=%s\n' \"$PWD\" \"$HOME\" \"$TMPDIR\" \"$LYREBIRD_SHOULD_NOT_LEAK\"")
	if err != nil {
		t.Fatal(err)
	}
	out := string(result.Stdout)
	if strings.Contains(out, "leak=secret") {
		t.Fatalf("runner leaked parent environment:\n%s", out)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 4 {
		t.Fatalf("unexpected output:\n%s", out)
	}
	pwd := strings.TrimPrefix(lines[0], "pwd=")
	home := strings.TrimPrefix(lines[1], "home=")
	tmp := strings.TrimPrefix(lines[2], "tmp=")
	if pwd == "" || home == "" || tmp == "" {
		t.Fatalf("missing isolated paths:\n%s", out)
	}
	if !strings.HasPrefix(home, pwd) || tmp != pwd {
		t.Fatalf("HOME/TMPDIR are not scoped to workdir:\n%s", out)
	}
}
