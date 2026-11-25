package kernel

func (k *K) Reconcile(m Meta) (SyncReceipt, error) {
	if m.Actor == "" {
		return SyncReceipt{}, ErrNoActor
	}
	var out SyncReceipt
	err := k.withLock(func() error {
		var err error
		out, err = k.reconcileLocked(m)
		return err
	})
	return out, err
}
