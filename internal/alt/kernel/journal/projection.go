package journal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
)

type Projection[T any] struct {
	store   *Store
	mu      sync.Mutex
	state   T
	applied uint64
	reduce  func(T, Record) (T, error)
}

func NewProjection[T any](store *Store, initial T, reduce func(T, Record) (T, error)) (*Projection[T], error) {
	if store == nil || reduce == nil {
		return nil, errors.New("journal: projection dependencies are required")
	}
	projection := &Projection[T]{store: store, state: initial, reduce: reduce}
	if err := projection.Refresh(context.Background()); err != nil {
		return nil, err
	}
	return projection, nil
}

func (p *Projection[T]) Refresh(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.refreshLocked(ctx)
}

func (p *Projection[T]) refreshLocked(ctx context.Context) error {
	records, err := p.store.Read(ctx, Filter{AfterSeq: p.applied})
	if err != nil {
		return err
	}
	for _, record := range records {
		next, err := p.reduce(p.state, record)
		if err != nil {
			return fmt.Errorf("journal: invalid projected record: %w", err)
		}
		p.state = next
		p.applied = record.Seq
	}
	return nil
}

func (p *Projection[T]) Commit(ctx context.Context, events []Event, transition func(T) T) (T, error) {
	if transition == nil {
		var zero T
		return zero, errors.New("journal: transition is required")
	}
	return p.CommitWith(ctx, func(state T) ([]Event, T, error) {
		return events, transition(state), nil
	})
}

func (p *Projection[T]) CommitWith(ctx context.Context, prepare func(T) ([]Event, T, error)) (T, error) {
	var zero T
	if err := ctx.Err(); err != nil {
		return zero, err
	}
	if prepare == nil {
		return zero, errors.New("journal: event builder is required")
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.refreshLocked(ctx); err != nil {
		return zero, err
	}
	events, next, err := prepare(p.state)
	if err != nil {
		return zero, err
	}
	validatedState := next
	candidateSeq := p.store.LastSequence()
	for index, event := range events {
		payload, err := json.Marshal(event.Payload)
		if err != nil {
			return zero, err
		}
		candidate := Record{Seq: candidateSeq + uint64(index) + 1, Kind: event.Kind, AggregateType: event.AggregateType, AggregateID: event.AggregateID, Payload: payload}
		validatedState, err = p.reduce(validatedState, candidate)
		if err != nil {
			return zero, fmt.Errorf("journal: rejected transition: %w", err)
		}
	}
	records, err := p.store.AppendBatch(ctx, events)
	if err != nil {
		return zero, err
	}
	for _, record := range records {
		next, err = p.reduce(next, record)
		if err != nil {
			return zero, fmt.Errorf("journal: committed projection failed: %w", err)
		}
		p.applied = record.Seq
	}
	p.state = next
	return cloneState(next), nil
}

func (p *Projection[T]) Snapshot(ctx context.Context) (T, error) {
	var zero T
	if err := p.Refresh(ctx); err != nil {
		return zero, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return cloneState(p.state), nil
}

func cloneState[T any](state T) T {
	switch value := any(state).(type) {
	case []byte:
		return any(append([]byte(nil), value...)).(T)
	default:
		return state
	}
}
