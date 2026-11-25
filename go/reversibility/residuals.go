package reversibility

import (
	"fmt"

	"reassay/world"
)

func irreversibleResidual(op world.Op) string {
	if op.Path == "" {
		return string(op.Kind)
	}
	return fmt.Sprintf("%s: %s", op.Kind, op.Path)
}

func conditionalResidual(op world.Op) string {
	if op.Path == "" {
		return fmt.Sprintf("conditional: %s", op.Kind)
	}
	return fmt.Sprintf("conditional: %s %s", op.Kind, op.Path)
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}
