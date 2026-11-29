package configuration

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"reassay/internal/kernel/access"
	"reassay/internal/kernel/id"
	"reassay/internal/kernel/journal"
)

var (
	storeLocksMu sync.Mutex
	storeLocks   = make(map[*journal.Store]*sync.Mutex)
)

func lockForStore(st *journal.Store) *sync.Mutex {
	storeLocksMu.Lock()
	defer storeLocksMu.Unlock()
	lock := storeLocks[st]
	if lock == nil {
		lock = &sync.Mutex{}
		storeLocks[st] = lock
	}
	return lock
}

type Service struct {
	st             *journal.Store
	mu             sync.Mutex
	configurations map[string]*configurationState
	order          []string
}

func New(st *journal.Store) (*Service, error) {
	if st == nil {
		return nil, errors.New("configuration: store is required")
	}
	s := &Service{
		st:             st,
		configurations: make(map[string]*configurationState),
	}
	defer s.lockState()()
	if err := s.reloadLocked(context.Background()); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Service) Create(ctx context.Context, caller access.Caller, name string, initial RevisionInput) (Configuration, error) {
	if err := requestAllowed(ctx, caller, "create"); err != nil {
		return Configuration{}, err
	}
	clean, err := cleanName(name)
	if err != nil {
		return Configuration{}, err
	}
	revisionInput, err := validateRevisionInput(initial)
	if err != nil {
		return Configuration{}, err
	}
	configurationID, err := id.New(configurationIDPrefix)
	if err != nil {
		return Configuration{}, fmt.Errorf("configuration: generate ID: %w", err)
	}

	defer s.lockState()()
	if err := s.reloadLocked(ctx); err != nil {
		return Configuration{}, err
	}
	record, err := s.st.Append(ctx, createdKind, configurationAggregate, configurationID, configurationEventPayload{
		Name:     &clean,
		Revision: encodeRevision(1, revisionInput),
	})
	if err != nil {
		return Configuration{}, fmt.Errorf("configuration: append configuration.created: %w", err)
	}
	if err := applyRecord(s.configurations, &s.order, record); err != nil {
		return Configuration{}, err
	}
	return cloneConfiguration(*s.configurations[configurationID]), nil
}

func (s *Service) Get(ctx context.Context, caller access.Caller, configurationID string) (Configuration, error) {
	if err := requestAllowed(ctx, caller, "read"); err != nil {
		return Configuration{}, err
	}

	defer s.lockInstance()()
	if err := s.reloadLocked(ctx); err != nil {
		return Configuration{}, err
	}
	state, ok := s.configurations[configurationID]
	if !ok {
		return Configuration{}, fmt.Errorf("%w: configuration %s", ErrNotFound, configurationID)
	}
	return cloneConfiguration(*state), nil
}

func (s *Service) List(ctx context.Context, caller access.Caller) ([]Configuration, error) {
	if err := requestAllowed(ctx, caller, "list"); err != nil {
		return nil, err
	}

	defer s.lockInstance()()
	if err := s.reloadLocked(ctx); err != nil {
		return nil, err
	}
	configurations := make([]Configuration, 0, len(s.order))
	for _, configurationID := range s.order {
		state, ok := s.configurations[configurationID]
		if !ok {
			return nil, fmt.Errorf("%w: configuration list references missing configuration", journal.ErrCorrupt)
		}
		configurations = append(configurations, cloneConfiguration(*state))
	}
	return configurations, nil
}

func (s *Service) AddRevision(ctx context.Context, caller access.Caller, configurationID string, in RevisionInput) (Configuration, error) {
	if err := requestAllowed(ctx, caller, "add revision"); err != nil {
		return Configuration{}, err
	}
	revisionInput, err := validateRevisionInput(in)
	if err != nil {
		return Configuration{}, err
	}

	defer s.lockState()()
	if err := s.reloadLocked(ctx); err != nil {
		return Configuration{}, err
	}
	state, ok := s.configurations[configurationID]
	if !ok {
		return Configuration{}, fmt.Errorf("%w: configuration %s", ErrNotFound, configurationID)
	}
	number := len(state.Revisions) + 1
	record, err := s.st.Append(ctx, revisionAddedKind, configurationAggregate, configurationID, configurationEventPayload{
		Revision: encodeRevision(number, revisionInput),
	})
	if err != nil {
		return Configuration{}, fmt.Errorf("configuration: append configuration.revision_added: %w", err)
	}
	if err := applyRecord(s.configurations, &s.order, record); err != nil {
		return Configuration{}, err
	}
	return cloneConfiguration(*state), nil
}

func (s *Service) ResolveRevision(ctx context.Context, caller access.Caller, configurationID string, number int) (Revision, error) {
	if err := requestAllowed(ctx, caller, "resolve revision"); err != nil {
		return Revision{}, err
	}

	defer s.lockInstance()()
	if err := s.reloadLocked(ctx); err != nil {
		return Revision{}, err
	}
	state, ok := s.configurations[configurationID]
	if !ok {
		return Revision{}, fmt.Errorf("%w: configuration %s", ErrNotFound, configurationID)
	}
	if number < 1 || number > len(state.Revisions) {
		return Revision{}, fmt.Errorf("%w: revision %d of configuration %s", ErrNotFound, number, configurationID)
	}
	return cloneRevision(state.Revisions[number-1]), nil
}

func (s *Service) lockState() func() {
	lock := lockForStore(s.st)
	lock.Lock()
	s.mu.Lock()
	return func() {
		s.mu.Unlock()
		lock.Unlock()
	}
}

func (s *Service) lockInstance() func() {
	s.mu.Lock()
	return s.mu.Unlock
}

func requestAllowed(ctx context.Context, caller access.Caller, operation string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !caller.Admin {
		return fmt.Errorf("%w: %s requires admin", ErrForbidden, operation)
	}
	return nil
}
