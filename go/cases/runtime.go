package cases

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

func selectVariant(ctx context.Context, plan Plan) (Variant, string) {
	var reasons []string
	for _, variant := range plan.variants() {
		if !probeAvailable(ctx, variant) {
			reasons = append(reasons, variant.Name+": capability probe failed")
			continue
		}
		ready := true
		for _, command := range variant.Commands {
			if command.Optional {
				continue
			}
			if _, err := exec.LookPath(command.Argv[0]); err != nil {
				ready = false
				reasons = append(reasons, variant.Name+": "+command.Argv[0]+" is unavailable")
				break
			}
		}
		if !ready {
			continue
		}
		if reason := raceToolchainMissing(variant); reason != "" {
			reasons = append(reasons, reason)
			continue
		}
		return variant, ""
	}
	if len(reasons) == 0 {
		return Variant{}, "no runtime variants"
	}
	return Variant{}, strings.Join(reasons, "; ")
}

func probeAvailable(ctx context.Context, variant Variant) bool {
	if len(variant.Probe) == 0 {
		return true
	}
	if _, err := exec.LookPath(variant.Probe[0]); err != nil {
		return false
	}
	probeCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(probeCtx, variant.Probe[0], variant.Probe[1:]...)
	cmd.Env = commandEnv(Command{}, "")
	return cmd.Run() == nil
}
