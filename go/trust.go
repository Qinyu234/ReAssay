package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// trustAnchorName is the chain-outside commitment file (P1, §5.9 / §9.3 #13).
// It binds the registry state and the latest journal checkpoint to a file the
// journal's own sha256 chain cannot recompute, so a tampered registry.json or
// checkpoint is detected fail-closed on load. A same-disk anchor is not a
// cryptographic trust root: it raises tamper-detection cost and closes the
// v0.6.28 registry.json injection gap. An external signature / WORM hook point
// remains the future hardening path.
const trustAnchorName = "trust.anchor"

// ErrTrustAnchorMismatch means the on-disk trust anchor does not match the
// current state: a tampered registry.json or journal checkpoint was detected.
var ErrTrustAnchorMismatch = fmt.Errorf("trust anchor mismatch: state was altered outside the journal")

type TrustAnchor struct {
	RegistryHash string `json:"registry_hash"`
	CheckpointID string `json:"checkpoint_id"`
	CommittedAt  int64  `json:"committed_at"`
}

func computeRegistryHash(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

func currentCheckpointID(j *Journal) string {
	if snap, ok := j.LatestSnapshot(); ok {
		return snap.ID
	}
	return ""
}

func buildAnchor(registryPath string, j *Journal, now int64) (TrustAnchor, error) {
	rh, err := computeRegistryHash(registryPath)
	if err != nil {
		return TrustAnchor{}, err
	}
	return TrustAnchor{
		RegistryHash: rh,
		CheckpointID: currentCheckpointID(j),
		CommittedAt:  now,
	}, nil
}

func writeTrustAnchor(root, registryPath string, j *Journal, now int64) error {
	a, err := buildAnchor(registryPath, j, now)
	if err != nil {
		return err
	}
	b, err := json.Marshal(a)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(root, "trust-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, filepath.Join(root, trustAnchorName))
}

// verifyTrustAnchor checks the anchor. It returns (bootstrap, error).
// bootstrap == true means no anchor exists yet and one should be written from
// the current state. A mismatch returns ErrTrustAnchorMismatch (fail-closed).
func verifyTrustAnchor(root, registryPath string, j *Journal) (bool, error) {
	path := filepath.Join(root, trustAnchorName)
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	var stored TrustAnchor
	if err := json.Unmarshal(b, &stored); err != nil {
		return false, fmt.Errorf("trust anchor: corrupt: %w", err)
	}
	a, err := buildAnchor(registryPath, j, stored.CommittedAt)
	if err != nil {
		return false, err
	}
	if a.RegistryHash != stored.RegistryHash || a.CheckpointID != stored.CheckpointID {
		return false, ErrTrustAnchorMismatch
	}
	return false, nil
}
