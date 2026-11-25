package cases

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

func Run(ctx context.Context, dir string, out io.Writer) (Report, error) {
	plan, err := Load(dir)
	if err != nil {
		return Report{}, err
	}
	started := time.Now()
	report := Report{ID: plan.ID, Lang: plan.Lang, Title: plan.Title, Status: "failed"}
	finish := func(runErr error) (Report, error) {
		report.Elapsed = time.Since(started)
		return report, runErr
	}
	work, err := os.MkdirTemp("", "reassay-case-")
	if err != nil {
		return finish(fmt.Errorf("%s: create workspace: %w", plan.ID, err))
	}
	defer os.RemoveAll(work)
	if err := copyTree(dir, work); err != nil {
		return finish(fmt.Errorf("%s: copy fixture: %w", plan.ID, err))
	}
	if out != nil {
		fmt.Fprintf(out, "%s (%s): %s\n", plan.ID, plan.Lang, plan.Title)
	}
	runCtx, cancel := context.WithTimeout(ctx, plan.Timeout())
	defer cancel()
	variant, unavailable := selectVariant(runCtx, plan)
	if unavailable != "" {
		report.Status = "skipped"
		return finish(fmt.Errorf("%w: %s: %s", ErrSkipped, plan.ID, unavailable))
	}
	report.Variant = variant.Name
	if err := runCommands(runCtx, work, plan, variant, out, &report); err != nil {
		return finish(err)
	}
	report.Status = "passed"
	if out != nil {
		fmt.Fprintf(out, "  passed in %s\n", report.Elapsed.Round(time.Millisecond))
	}
	return finish(nil)
}

func commandError(plan Plan, name string, err error, output string) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%s: command %s timed out\n%s", plan.ID, name, indent(output))
	}
	return fmt.Errorf("%s: command %s failed: %w\n%s", plan.ID, name, err, indent(output))
}
