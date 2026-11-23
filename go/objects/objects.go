package objects

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

type Kind string

const (
	KindWorkspace  Kind = "workspace"
	KindProject    Kind = "project"
	KindExperiment Kind = "experiment"
)

type Status string

const (
	StatusDraft     Status = "draft"
	StatusRunning   Status = "running"
	StatusDone      Status = "done"
	StatusAbandoned Status = "abandoned"
)

var (
	ErrNotFound = errors.New("objects: not found")
	ErrConflict = errors.New("objects: version conflict")
	ErrInvalid  = errors.New("objects: invalid object")
)

type ValidationError struct {
	Field  string
	Reason string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("objects: invalid %s: %s", e.Field, e.Reason)
}

func (e *ValidationError) Unwrap() error {
	return ErrInvalid
}

type Object struct {
	ID                        string   `json:"id"`
	Kind                      Kind     `json:"kind"`
	Name                      string   `json:"name"`
	Version                   int64    `json:"version"`
	CreatedAt                 int64    `json:"createdAt"`
	UpdatedAt                 int64    `json:"updatedAt"`
	Root                      string   `json:"root,omitempty"`
	WorkspaceID               string   `json:"workspaceId,omitempty"`
	DefaultConfigurationID    string   `json:"defaultConfigurationId,omitempty"`
	SessionIDs                []string `json:"sessionIds,omitempty"`
	ProjectID                 string   `json:"projectId,omitempty"`
	CandidateConfigurationIDs []string `json:"candidateConfigurationIds,omitempty"`
	ScenarioSessionIDs        []string `json:"scenarioSessionIds,omitempty"`
	Status                    Status   `json:"status,omitempty"`
}

type Store struct {
	path    string
	mu      sync.RWMutex
	objects map[string]Object
}

type storeFile struct {
	Objects []Object `json:"objects"`
}

func Open(path string) (*Store, error) {
	if strings.TrimSpace(path) == "" {
		return nil, &ValidationError{Field: "path", Reason: "must not be empty"}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("objects: create directory: %w", err)
	}
	s := &Store{path: path, objects: make(map[string]Object)}
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		if err := s.persistLocked(); err != nil {
			return nil, err
		}
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("objects: read %s: %w", path, err)
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		if err := s.persistLocked(); err != nil {
			return nil, err
		}
		return s, nil
	}
	var file storeFile
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, fmt.Errorf("objects: decode %s: %w", path, err)
	}
	for _, obj := range file.Objects {
		if obj.ID == "" {
			return nil, fmt.Errorf("objects: decode %s: object with empty id", path)
		}
		if _, exists := s.objects[obj.ID]; exists {
			return nil, fmt.Errorf("objects: decode %s: duplicate id %s", path, obj.ID)
		}
		s.objects[obj.ID] = cloneObject(obj)
	}
	return s, nil
}

func (s *Store) List(kind Kind) ([]Object, error) {
	if !kind.valid() {
		return nil, &ValidationError{Field: "kind", Reason: fmt.Sprintf("unknown kind %q", kind)}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Object, 0)
	for _, obj := range s.objects {
		if obj.Kind == kind {
			out = append(out, cloneObject(obj))
		}
	}
	sortObjects(out)
	return out, nil
}

func (s *Store) Get(id string) (Object, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	obj, ok := s.objects[id]
	if !ok {
		return Object{}, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	return cloneObject(obj), nil
}

func (s *Store) Create(obj Object) (Object, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !obj.Kind.valid() {
		return Object{}, &ValidationError{Field: "kind", Reason: fmt.Sprintf("unknown kind %q", obj.Kind)}
	}
	if obj.ID == "" {
		id, err := s.newIDLocked(obj.Kind)
		if err != nil {
			return Object{}, err
		}
		obj.ID = id
	} else if _, exists := s.objects[obj.ID]; exists {
		return Object{}, fmt.Errorf("%w: object %s already exists", ErrConflict, obj.ID)
	}
	obj.Version = 1
	now := time.Now().UnixMilli()
	obj.CreatedAt = now
	obj.UpdatedAt = now
	obj = cloneObject(obj)
	if err := validateObject(&obj); err != nil {
		return Object{}, err
	}
	s.objects[obj.ID] = obj
	if err := s.persistLocked(); err != nil {
		delete(s.objects, obj.ID)
		return Object{}, err
	}
	return cloneObject(obj), nil
}

func (s *Store) Update(id string, expectedVersion int64, mutate func(*Object) error) (Object, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.objects[id]
	if !ok {
		return Object{}, fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	if current.Version != expectedVersion {
		return Object{}, fmt.Errorf("%w: %s has version %d, expected %d", ErrConflict, id, current.Version, expectedVersion)
	}
	next := cloneObject(current)
	if err := mutate(&next); err != nil {
		return Object{}, err
	}
	next.ID = current.ID
	next.Kind = current.Kind
	next.CreatedAt = current.CreatedAt
	next.Version = current.Version
	if err := validateObject(&next); err != nil {
		return Object{}, err
	}
	next.Version = current.Version + 1
	next.UpdatedAt = time.Now().UnixMilli()
	next = cloneObject(next)
	s.objects[id] = next
	if err := s.persistLocked(); err != nil {
		s.objects[id] = current
		return Object{}, err
	}
	return cloneObject(next), nil
}

func (s *Store) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, ok := s.objects[id]
	if !ok {
		return fmt.Errorf("%w: %s", ErrNotFound, id)
	}
	delete(s.objects, id)
	if err := s.persistLocked(); err != nil {
		s.objects[id] = current
		return err
	}
	return nil
}

func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return nil
}

func (s *Store) newIDLocked(kind Kind) (string, error) {
	for {
		var raw [8]byte
		if _, err := rand.Read(raw[:]); err != nil {
			return "", fmt.Errorf("objects: generate id: %w", err)
		}
		id := string(kind) + "_" + hex.EncodeToString(raw[:])
		if _, exists := s.objects[id]; !exists {
			return id, nil
		}
	}
}

func (s *Store) persistLocked() error {
	objects := make([]Object, 0, len(s.objects))
	for _, obj := range s.objects {
		objects = append(objects, cloneObject(obj))
	}
	sortObjects(objects)
	data, err := json.MarshalIndent(storeFile{Objects: objects}, "", "  ")
	if err != nil {
		return fmt.Errorf("objects: encode %s: %w", s.path, err)
	}
	data = append(data, '\n')
	dir := filepath.Dir(s.path)
	tmp, err := os.CreateTemp(dir, ".objects-*.tmp")
	if err != nil {
		return fmt.Errorf("objects: create temp file: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return fmt.Errorf("objects: set temp file mode: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("objects: write temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return fmt.Errorf("objects: sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("objects: close temp file: %w", err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		return fmt.Errorf("objects: replace %s: %w", s.path, err)
	}
	return nil
}

func validateObject(obj *Object) error {
	if !obj.Kind.valid() {
		return &ValidationError{Field: "kind", Reason: fmt.Sprintf("unknown kind %q", obj.Kind)}
	}
	if strings.TrimSpace(obj.Name) == "" {
		return &ValidationError{Field: "name", Reason: "must not be empty"}
	}
	if utf8.RuneCountInString(obj.Name) > 80 {
		return &ValidationError{Field: "name", Reason: "must be at most 80 characters"}
	}
	for _, r := range obj.Name {
		if unicode.IsControl(r) {
			return &ValidationError{Field: "name", Reason: "must not contain control characters"}
		}
	}
	switch obj.Kind {
	case KindWorkspace:
		if obj.Root == "" {
			return &ValidationError{Field: "root", Reason: "must not be empty"}
		}
		if !filepath.IsAbs(obj.Root) {
			return &ValidationError{Field: "root", Reason: "must be an absolute path"}
		}
	case KindExperiment:
		if obj.Status == "" {
			obj.Status = StatusDraft
		}
		if !obj.Status.valid() {
			return &ValidationError{Field: "status", Reason: fmt.Sprintf("unknown status %q", obj.Status)}
		}
	}
	return nil
}

func (k Kind) valid() bool {
	switch k {
	case KindWorkspace, KindProject, KindExperiment:
		return true
	default:
		return false
	}
}

func (s Status) valid() bool {
	switch s {
	case StatusDraft, StatusRunning, StatusDone, StatusAbandoned:
		return true
	default:
		return false
	}
}

func cloneObject(obj Object) Object {
	obj.SessionIDs = append([]string(nil), obj.SessionIDs...)
	obj.CandidateConfigurationIDs = append([]string(nil), obj.CandidateConfigurationIDs...)
	obj.ScenarioSessionIDs = append([]string(nil), obj.ScenarioSessionIDs...)
	return obj
}

func sortObjects(objects []Object) {
	sort.Slice(objects, func(i, j int) bool {
		if objects[i].CreatedAt != objects[j].CreatedAt {
			return objects[i].CreatedAt < objects[j].CreatedAt
		}
		return objects[i].ID < objects[j].ID
	})
}
