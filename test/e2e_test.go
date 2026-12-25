// Package test runs the tests of test/run.vim in Vim and Neovim, with the
// binary of test/goda.
//
//	go test -count=1 ./test
//
// (-count=1: go does not see that the Vim script changed.)
// An editor that is not installed is skipped.
package test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestE2E(t *testing.T) {
	godaDir := goOutput(t, "list", "-m", "-f", "{{.Dir}}", "github.com/Shougo/goda.vim")
	bin := filepath.Join(t.TempDir(), "goda-kasane-test")
	goOutput(t, "build", "-o", bin, "./goda")

	for editor, args := range map[string][]string{
		"vim":  {"-N", "-u", "NONE", "-i", "NONE", "-es", "-S", "run.vim"},
		"nvim": {"--clean", "--headless", "-S", "run.vim"},
	} {
		t.Run(editor, func(t *testing.T) {
			path, err := exec.LookPath(editor)
			if err != nil {
				t.Skipf("%s is not installed", editor)
			}
			result := filepath.Join(t.TempDir(), "result.txt")
			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, path, args...)
			cmd.Env = append(os.Environ(),
				"GODA_KASANE_RESULT="+result,
				"GODA_KASANE_GODA="+godaDir,
				"GODA_KASANE_BIN="+bin,
			)
			out, err := cmd.CombinedOutput()
			data, rerr := os.ReadFile(result)
			if rerr != nil {
				t.Fatalf("no result (the editor failed to run the tests: %v)\n%s", err, out)
			}
			lines := strings.Split(strings.TrimSpace(string(data)), "\n")
			last := len(lines) - 1
			for _, e := range lines[:last] {
				t.Error(e)
			}
			if ran, _ := strconv.Atoi(strings.TrimPrefix(lines[last], "# ")); ran == 0 {
				t.Fatal("no test ran")
			}
			t.Log(lines[last], "tests")
		})
	}
}

// goOutput runs the go command in the directory of the test.
func goOutput(t *testing.T, args ...string) string {
	t.Helper()
	cmd := exec.Command("go", args...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, stderr.String())
	}
	return strings.TrimSpace(string(out))
}
