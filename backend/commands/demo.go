package commands

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"go.laravel.com/console"
)

// IsDemoEnabled reports whether public demo mode (DEMO_RESET=true) is active.
func IsDemoEnabled() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("DEMO_RESET")), "true")
}

// DemoEnabled is a schedule predicate checking whether demo auto-reset is enabled.
func DemoEnabled(context.Context) (bool, error) {
	return IsDemoEnabled(), nil
}

// DemoReset wipes uploaded demo files and resets the SQLite database back to seeded state.
// Refuses to run unless DEMO_RESET=true so real deployments cannot lose data.
type DemoReset struct{}

func (*DemoReset) Name() string        { return "demo:reset" }
func (*DemoReset) Description() string { return "Restore the public demo to its seeded state" }

func (*DemoReset) Run(ctx context.Context, c *console.Console) error {
	if !IsDemoEnabled() {
		return errors.New("demo:reset refuses to run unless DEMO_RESET=true")
	}

	if err := os.RemoveAll(filepath.Join("storage", "uploads")); err != nil {
		return err
	}

	self, err := os.Executable()
	if err != nil {
		return err
	}
	fresh := exec.CommandContext(ctx, self, "migrate:fresh", "--seed", "--force")
	fresh.Stdout, fresh.Stderr = os.Stdout, os.Stderr
	if err := fresh.Run(); err != nil {
		return err
	}

	c.Line("Demo restored.")
	return nil
}
