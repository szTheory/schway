package testsupport

import (
	"context"
	"errors"
	"os/exec"
	"testing"
	"time"
)

// TestCLIStreamCeilingBoundary is D-02-06's boundary falsifier: writing
// exactly MaxCLIStreamBytes must not overflow, and writing one byte more
// must, proving the tightened ceiling (D-02-06) is exact rather than merely
// "roughly right."
func TestCLIStreamCeilingBoundary(t *testing.T) {
	t.Run("exact", func(t *testing.T) {
		var writer boundedWriter
		data := make([]byte, MaxCLIStreamBytes)
		if _, err := writer.Write(data); err != nil {
			t.Fatal(err)
		}
		if writer.overflowed() {
			t.Fatalf("exactly MaxCLIStreamBytes reported overflow: total=%d", writer.total)
		}
		if len(writer.bytes()) != MaxCLIStreamBytes {
			t.Fatalf("captured %d bytes, want %d", len(writer.bytes()), MaxCLIStreamBytes)
		}
	})
	t.Run("one over", func(t *testing.T) {
		var writer boundedWriter
		data := make([]byte, MaxCLIStreamBytes+1)
		if _, err := writer.Write(data); err != nil {
			t.Fatal(err)
		}
		if !writer.overflowed() {
			t.Fatalf("MaxCLIStreamBytes+1 did not report overflow: total=%d", writer.total)
		}
	})
	t.Run("split writes across the boundary", func(t *testing.T) {
		var writer boundedWriter
		if _, err := writer.Write(make([]byte, MaxCLIStreamBytes)); err != nil {
			t.Fatal(err)
		}
		if _, err := writer.Write([]byte{'x'}); err != nil {
			t.Fatal(err)
		}
		if !writer.overflowed() {
			t.Fatal("split writes crossing the boundary did not report overflow")
		}
	})
}

func TestRunBoundedFailures(t *testing.T) {
	run := func(script string, timeout, waitDelay time.Duration) error {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		command := exec.CommandContext(ctx, "sh", "-c", script)
		command.WaitDelay = waitDelay
		_, _, err := RunBounded(command)
		return err
	}
	t.Run("nonzero exit", func(t *testing.T) {
		var exit *exec.ExitError
		if err := run("exit 7", 10*time.Second, 0); !errors.As(err, &exit) || exit.ExitCode() != 7 {
			t.Fatalf("err = %v, want exit status 7", err)
		}
	})
	t.Run("overflow keeps the exit status", func(t *testing.T) {
		err := run("head -c 9000000 /dev/zero; exit 7", 30*time.Second, 0)
		var cli *CLIError
		var exit *exec.ExitError
		if !errors.As(err, &cli) || cli.Code != "testsupport.run_stdout_truncated" || !errors.As(err, &exit) || exit.ExitCode() != 7 {
			t.Fatalf("err = %v, want truncation joined with exit status 7", err)
		}
	})
	t.Run("grandchild holding the pipes", func(t *testing.T) {
		start := time.Now()
		if err := run("sleep 8; true", 500*time.Millisecond, 500*time.Millisecond); err == nil {
			t.Fatal("a command past its deadline reported success")
		}
		if elapsed := time.Since(start); elapsed > 5*time.Second {
			t.Fatalf("returned after %s; the wait delay did not bound it", elapsed)
		}
	})
}
