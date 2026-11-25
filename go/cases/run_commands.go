package cases

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

func runCommands(ctx context.Context, dir string, plan Plan, variant Variant, out io.Writer, report *Report) error {
	for _, command := range variant.Commands {
		result := CommandResult{Name: command.Name, Program: command.Argv[0]}
		if command.Optional {
			if _, err := exec.LookPath(command.Argv[0]); err != nil {
				result.Status = "skipped"
				result.Output = "tsc is not installed"
				report.Commands = append(report.Commands, result)
				if out != nil {
					fmt.Fprintln(out, "  skip "+command.Name+": tsc is not installed")
				}
				continue
			}
		}
		if out != nil {
			fmt.Fprintf(out, "  run %s: %s\n", command.Name, strings.Join(command.Argv, " "))
		}
		exitCode, output, runErr := execute(ctx, dir, command)
		result.ExitCode = exitCode
		result.Output = tail(output)
		if runErr != nil {
			result.Status = "failed"
			report.Commands = append(report.Commands, result)
			return commandError(plan, command.Name, runErr, result.Output)
		}
		result.Status = "passed"
		report.Commands = append(report.Commands, result)
	}
	return nil
}
