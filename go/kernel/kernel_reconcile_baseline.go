package kernel

import "reassay/world"

func (k *K) createBaselineLocked() (SyncReceipt, error) {
	after, err := k.world.Capture()
	if err != nil {
		return SyncReceipt{}, err
	}
	at, err := k.world.SaveBaseline(after)
	if err != nil {
		return SyncReceipt{}, err
	}
	return SyncReceipt{Created: true, Time: at}, nil
}

func (k *K) saveReconciledBaseline(after *world.Snapshot, out SyncReceipt) (SyncReceipt, error) {
	at, err := k.world.SaveBaseline(after)
	if err != nil {
		return out, err
	}
	out.Time = at
	return out, k.chain.End()
}
