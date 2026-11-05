// `-smoke`：把阶段 1 的四块判据各跑一次，失败即返回非零。
//
// 这不是测试套件（本项目当前不写测试），是一次**可执行的自检**：
// 每个断言对应 ROADMAP 里一条"完成判据"，跑不通就等于那一条没做到。
package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func runSmoke(now func() int64) error {
	if err := smokeSeeded(now); err != nil {
		return fmt.Errorf("seeded world: %w", err)
	}
	if err := smokeWorldDrift(now); err != nil {
		return fmt.Errorf("world drift: %w", err)
	}
	fmt.Println("\nall checks passed")
	return nil
}

// scratch 建一个临时目录。**不能只信 os.TempDir()**：这台机器的系统 TEMP
// 建不了目录（`Access is denied`），所以失败时退到当前目录下一个点开头的名字，
// 由调用方的 defer 删掉，并且已经在 .gitignore 里。
func scratch(prefix string) (string, error) {
	dir, err := os.MkdirTemp("", prefix)
	if err == nil {
		return dir, nil
	}
	return os.MkdirTemp(".", "."+prefix)
}

// smokeSeeded 用内置样本世界验：换工具 → diff → 归因，以及三条拒绝。
func smokeSeeded(now func() int64) error {
	root, err := scratch("reassay-seeded-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)

	server, err := OpenServer(root, "", now)
	if err != nil {
		return err
	}

	// 1. 换一个变量：read@1 -> read@2。
	report, err := server.runBacktest(backtestRequest{Variant: "read@2", Mode: "replay"})
	if err != nil {
		return fmt.Errorf("replay read@2: %w", err)
	}
	if report.Reproducibility != ReproducibilityVerified {
		return fmt.Errorf("replay must reproduce a freshly seeded world")
	}
	if report.Conclusion == nil {
		return fmt.Errorf("swapping read@1 -> read@2 must produce a diff")
	}
	if report.Conclusion.Claim != ClaimAttribution {
		return fmt.Errorf("claim must be %q, got %q", ClaimAttribution, report.Conclusion.Claim)
	}
	if report.Arms[0].Executed {
		return fmt.Errorf("replay must reuse the recorded baseline arm, not re-run it")
	}
	if !report.Arms[1].Executed {
		return fmt.Errorf("the variant arm must actually run")
	}
	if len(report.Diff) != len(report.Arms[0].Obs) {
		return fmt.Errorf("every key should differ, got %d of %d", len(report.Diff), len(report.Arms[0].Obs))
	}
	fmt.Printf("replay read@1 -> read@2: %d/%d differ, claim=%s\n",
		len(report.Diff), len(report.Arms[0].Obs), report.Conclusion.Claim)

	// 2. 同一份历史，换另一个变量：read@1 -> read@3。
	if _, err := server.runBacktest(backtestRequest{Variant: "read@3", Mode: "replay"}); err != nil {
		return fmt.Errorf("replay read@3: %w", err)
	}

	// 3. 表外变体必须被拒（否则这条路由就是远程代码执行）。
	if _, err := server.runBacktest(backtestRequest{Variant: "rm -rf", Mode: "replay"}); !errors.Is(err, ErrUnknownVar) {
		return fmt.Errorf("unknown variant must be rejected, got %v", err)
	}
	fmt.Println("unknown variant rejected: OK")

	// 4. claim=selection 必须被拒：运行时只给证据。
	bad := Conclusion{Claim: "selection", Diverged: true}
	if err := bad.Validate(); !errors.Is(err, ErrClaim) {
		return fmt.Errorf("claim=selection must be rejected, got %v", err)
	}
	fmt.Println("claim=selection rejected: OK")

	// 5. 时间因果：签发于 checkpoint 之后的授权解释不了它。
	snapshot, ok := server.Journal.LatestSnapshot()
	if !ok {
		return fmt.Errorf("no snapshot")
	}
	late := Grant{
		GrantID:    "g-late",
		Capability: CapabilityRead,
		Version:    "read@2",
		IssuedBy:   "human:local",
		IssuedAt:   snapshot.At + 1,
	}
	var denied Denied
	if err := late.Authorize(readUpper{}, snapshot.At, snapshot.At+1); !errors.As(err, &denied) ||
		denied.Denial != DenialNotCausal {
		return fmt.Errorf("grant issued after the checkpoint must be not_causal, got %v", err)
	}
	fmt.Println("not_causal enforced: OK")

	// 6. 两臂同版本 = 没有换变量，必须拒绝。
	same := Backtest{
		Checkpoint: snapshot.ID,
		Mode:       ModeReplay,
		Inputs:     InputSet{Origin: OriginPin, Obs: []Observation{{Key: "a", In: snapshot.ID}}},
		Baseline:   readEcho{},
		Variant:    readEcho{},
		Store:      server.Store,
	}
	if _, err := same.Run(); !errors.Is(err, ErrSameTool) {
		return fmt.Errorf("swapping a tool for itself must be refused, got %v", err)
	}
	fmt.Println("no_variable_changed enforced: OK")

	// 7. 重开一次：磁盘上的记录能独立读回来（持久化 + 格式版本号）。
	reopened, err := OpenServer(root, "", now)
	if err != nil {
		return fmt.Errorf("reopen: %w", err)
	}
	if len(reopened.Journal.Snapshots()) != 1 {
		return fmt.Errorf("snapshot count after reopen: %d", len(reopened.Journal.Snapshots()))
	}
	if len(reopened.Journal.Conclusions()) == 0 {
		return fmt.Errorf("conclusions must survive a restart")
	}
	fmt.Printf("reopen: %d snapshots, %d run records, %d conclusions (format v%d)\n",
		len(reopened.Journal.Snapshots()), len(reopened.Journal.Runs()),
		len(reopened.Journal.Conclusions()), FormatVersion)
	return nil
}

// smokeWorldDrift 验 F8：世界变了，replay 必须显式报"不可复现"并且**不下结论**。
func smokeWorldDrift(now func() int64) error {
	root, err := scratch("reassay-state-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(root)

	worldDir, err := scratch("reassay-world-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(worldDir)

	if err := os.WriteFile(filepath.Join(worldDir, "note.md"), []byte("first\n"), 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(worldDir, "todo.md"), []byte("second\n"), 0o644); err != nil {
		return err
	}

	server, err := OpenServer(root, worldDir, now)
	if err != nil {
		return err
	}

	// explore：现取输入，两臂都跑，并把这轮的基线记成事实臂——
	// 之后的 replay 就钉在这一次观察上。
	explore, err := server.runBacktest(backtestRequest{Variant: "read@2", Mode: "explore"})
	if err != nil {
		return fmt.Errorf("explore: %w", err)
	}
	if !explore.Arms[0].Executed || !explore.Arms[1].Executed {
		return fmt.Errorf("explore must run both arms")
	}
	if explore.InputOrigin != OriginAcquire {
		return fmt.Errorf("explore must acquire its inputs, got origin %q", explore.InputOrigin)
	}
	if explore.Reproducibility != ReproducibilityNotClaimed {
		return fmt.Errorf("explore must not claim reproducibility, got %q", explore.Reproducibility)
	}
	fmt.Printf("explore: both arms ran over %d acquired input(s), %d differ\n",
		len(explore.Arms[0].Obs), len(explore.Diff))

	// 世界还冻结时 replay 必须成功。
	frozen, err := server.runBacktest(backtestRequest{Variant: "read@2", Mode: "replay"})
	if err != nil {
		return fmt.Errorf("replay on a frozen world: %w", err)
	}
	if frozen.Reproducibility != ReproducibilityVerified {
		return fmt.Errorf("replay on an unchanged world must reproduce: %+v", frozen.Divergences)
	}

	// 改一个字，世界就不再冻结。
	if err := os.WriteFile(filepath.Join(worldDir, "note.md"), []byte("first, edited\n"), 0o644); err != nil {
		return err
	}

	drifted, err := server.runBacktest(backtestRequest{Variant: "read@2", Mode: "replay"})
	if err != nil {
		return fmt.Errorf("replay on a drifted world: %w", err)
	}
	if drifted.Reproducibility == ReproducibilityVerified {
		return fmt.Errorf("replay must notice that a file changed")
	}
	if drifted.Conclusion != nil {
		return fmt.Errorf("a diverged replay must not attribute")
	}
	foundDrift := false
	for _, divergence := range drifted.Divergences {
		if divergence.Kind == DivergenceWorldDrift {
			foundDrift = true
		}
	}
	if !foundDrift {
		return fmt.Errorf("expected a world_drift divergence, got %+v", drifted.Divergences)
	}
	fmt.Printf("replay after edit: %d divergence(s), %s\n", len(drifted.Divergences), strings.TrimSpace(drifted.Warning))

	// 换成 explore 就能继续：它重新取输入，本来就不承诺世界没变。
	resumed, err := server.runBacktest(backtestRequest{Variant: "read@2", Mode: "explore"})
	if err != nil {
		return fmt.Errorf("explore after drift: %w", err)
	}
	if resumed.Conclusion == nil {
		return fmt.Errorf("explore after drift should still be able to compare")
	}
	fmt.Println("explore after drift: still compares (no reproducibility claim): OK")
	return nil
}
