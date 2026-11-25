package cases

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
)

func execute(ctx context.Context, dir string, command Command) (int, string, error) {
	cmd := exec.CommandContext(ctx, command.Argv[0], command.Argv[1:]...)
	cmd.Dir = dir
	cmd.Env = commandEnv(command, dir)
	output, err := cmd.CombinedOutput()
	if err == nil {
		return 0, string(output), nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		code := exitErr.ExitCode()
		return code, string(output), fmt.Errorf("exit status %d", code)
	}
	return -1, string(output), err
}
