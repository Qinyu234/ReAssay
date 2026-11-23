package subagent

import (
	"fmt"

	"reassay/perm"
)

const DefaultMaxDepth = 2

func Attenuate(parent perm.Capability, childSession string, delegate bool) (perm.Capability, error) {
	if !parent.Delegate() {
		return perm.Capability{}, fmt.Errorf("子代理不可用：父能力没有 delegate 权限")
	}
	child, err := parent.Narrow(childSession, delegate)
	if err != nil {
		return perm.Capability{}, fmt.Errorf("子代理能力衰减失败：%w", err)
	}
	return child, nil
}

func CheckDepth(parentDepth, maxDepth int) error {
	if parentDepth < 0 {
		return fmt.Errorf("深度不合法：父会话深度 %d 不能为负", parentDepth)
	}
	if maxDepth < 0 {
		return fmt.Errorf("深度不合法：最大深度 %d 不能为负", maxDepth)
	}
	if parentDepth >= maxDepth {
		return fmt.Errorf("深度已到上限：父会话深度 %d，最大深度 %d", parentDepth, maxDepth)
	}
	return nil
}
