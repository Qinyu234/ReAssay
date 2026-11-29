package journal

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"sync"
	"unicode/utf8"

	"reassay/internal/kernel/clock"
	"reassay/internal/kernel/id"
)

const (
	journalName   = "events.jsonl"
	lockName      = "journal.lock"
	maxLineBytes  = 16 << 20
	replayBufSize = 64 << 10
)

var (
	ErrClosed      = errors.New("store closed")
	ErrCorrupt     = errors.New("corrupt journal")
	ErrSequenceGap = errors.New("journal sequence gap")
	ErrFailed      = errors.New("store failed")
	ErrInUse       = errors.New("journal in use")
)

type Record struct {
	Seq           uint64          `json:"seq"`
	Kind          string          `json:"kind"`
	Aggregate     string          `json:"aggregate_type"`
	AggregateID   string          `json:"aggregate_id"`
	Payload       json.RawMessage `json:"payload"`
	At            clock.Timestamp `json:"timestamp"`
	Timestamp     clock.Timestamp `json:"-"`
	AggregateType string          `json:"-"`
}

func (r Record) AggregateName() string {
	if r.Aggregate != "" {
		return r.Aggregate
	}
	return r.AggregateType
}

type Filter struct {
	AfterSeq      uint64
	After         uint64
	Limit         int
	Kinds         []string
	Aggregate     string
	AggregateType string
	AggregateID   string
}

type journalFile interface {
	Write([]byte) (int, error)
	Sync() error
	Close() error
}

type Store struct {
	mu       sync.RWMutex
	file     journalFile
	path     string
	dir      string
	lockPath string
	clock    *clock.Clock
	records  []Record
	lastSeq  uint64
	closed   bool
	failed   error
}

func Open(dir string) (*Store, error) {
	nodeID, err := id.New("node")
	if err != nil {
		return nil, fmt.Errorf("store: create node ID: %w", err)
	}
	hlc, err := clock.New(nodeID)
	if err != nil {
		return nil, fmt.Errorf("store: create clock: %w", err)
	}

	absolute, err := filepath.Abs(dir)
	if err != nil {
		return nil, sanitizeError("resolve data directory", err)
	}
	if info, err := os.Lstat(absolute); err == nil && info.Mode()&os.ModeSymlink != 0 {
		if _, err := filepath.EvalSymlinks(absolute); err != nil {
			return nil, sanitizeError("resolve data directory link", err)
		}
	}
	if err := os.MkdirAll(absolute, 0o700); err != nil {
		return nil, sanitizeError("create data directory", err)
	}
	canonical, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return nil, sanitizeError("resolve data directory", err)
	}
	info, err := os.Lstat(absolute)
	if err != nil {
		return nil, sanitizeError("inspect data directory", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%w: data directory is not a directory", ErrCorrupt)
	}
	if err := securePath(absolute, true); err != nil {
		return nil, sanitizeError("secure data directory", err)
	}

	lockPath := filepath.Join(canonical, lockName)
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return nil, fmt.Errorf("%w: %s", ErrInUse, lockName)
		}
		return nil, sanitizeError("acquire journal ownership", err)
	}
	if err := lock.Close(); err != nil {
		_ = os.Remove(lockPath)
		return nil, sanitizeError("close ownership lock", err)
	}
	if err := securePath(lockPath, false); err != nil {
		_ = os.Remove(lockPath)
		return nil, sanitizeError("secure ownership lock", err)
	}

	path := filepath.Join(absolute, journalName)
	var preexisting fs.FileInfo
	if info, err := os.Lstat(path); err == nil {
		if !info.Mode().IsRegular() {
			_ = os.Remove(lockPath)
			return nil, fmt.Errorf("%w: journal is not a regular file", ErrCorrupt)
		}
		preexisting = info
	} else if !errors.Is(err, fs.ErrNotExist) {
		_ = os.Remove(lockPath)
		return nil, sanitizeError("inspect journal", err)
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o600)
	if err != nil {
		_ = os.Remove(lockPath)
		return nil, sanitizeError("open journal", err)
	}
	opened, err := file.Stat()
	if err != nil {
		_ = file.Close()
		_ = os.Remove(lockPath)
		return nil, sanitizeError("inspect opened journal", err)
	}
	if !opened.Mode().IsRegular() || (preexisting != nil && !os.SameFile(preexisting, opened)) {
		_ = file.Close()
		_ = os.Remove(lockPath)
		return nil, fmt.Errorf("%w: journal changed during open", ErrCorrupt)
	}
	if err := securePath(path, false); err != nil {
		_ = file.Close()
		_ = os.Remove(lockPath)
		return nil, sanitizeError("secure journal", err)
	}
	if preexisting == nil {
		if err := syncParentDir(canonical); err != nil {
			_ = file.Close()
			_ = os.Remove(lockPath)
			return nil, sanitizeError("sync journal directory", err)
		}
	}

	records, lastSeq, err := replay(file, hlc)
	if err != nil {
		_ = file.Close()
		_ = os.Remove(lockPath)
		return nil, err
	}

	return &Store{
		file:     file,
		path:     path,
		dir:      absolute,
		lockPath: lockPath,
		clock:    hlc,
		records:  records,
		lastSeq:  lastSeq,
	}, nil
}

func (s *Store) Append(ctx context.Context, kind, aggregateType, aggregateID string, payload any) (Record, error) {
	if err := ctx.Err(); err != nil {
		return Record{}, err
	}
	if kind == "" || aggregateType == "" || aggregateID == "" {
		return Record{}, errors.New("store: kind, aggregate_type, and aggregate_id must not be empty")
	}
	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return Record{}, fmt.Errorf("store: marshal payload: %w", err)
	}
	if err := rejectDuplicateKeys(payloadJSON); err != nil {
		return Record{}, fmt.Errorf("%w: payload: %v", ErrCorrupt, err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return Record{}, ErrClosed
	}
	if s.failed != nil {
		return Record{}, s.failed
	}
	if err := ctx.Err(); err != nil {
		return Record{}, err
	}
	if s.clock.Err() != nil {
		return Record{}, fmt.Errorf("store: clock unavailable: %w", s.clock.Err())
	}
	if s.lastSeq == math.MaxUint64 {
		return Record{}, errors.New("store: journal sequence exhausted")
	}

	timestamp := s.clock.Now()
	if err := s.clock.Err(); err != nil {
		return Record{}, fmt.Errorf("store: clock unavailable: %w", err)
	}
	record := Record{
		Seq:           s.lastSeq + 1,
		At:            timestamp,
		Timestamp:     timestamp,
		Kind:          kind,
		Aggregate:     aggregateType,
		AggregateType: aggregateType,
		AggregateID:   aggregateID,
		Payload:       payloadJSON,
	}
	if err := record.Timestamp.Validate(); err != nil {
		return Record{}, fmt.Errorf("store: invalid timestamp: %w", err)
	}
	line, err := json.Marshal(record)
	if err != nil {
		return Record{}, fmt.Errorf("store: marshal record: %w", err)
	}
	line = append(line, '\n')
	if len(line) > maxLineBytes {
		return Record{}, fmt.Errorf("%w: journal line exceeds %d bytes", ErrCorrupt, maxLineBytes)
	}

	n, err := s.file.Write(line)
	if err == nil && n != len(line) {
		err = io.ErrShortWrite
	}
	if err != nil {
		return Record{}, s.failAppend(err)
	}
	if err := s.file.Sync(); err != nil {
		return Record{}, s.failAppend(err)
	}

	s.records = append(s.records, record)
	s.lastSeq = record.Seq
	return cloneRecord(record), nil
}

func (s *Store) failAppend(cause error) error {
	cause = causeWithoutPath(cause)
	s.failed = fmt.Errorf("store: uncertain append: %w: %w", ErrFailed, cause)
	if s.file != nil {
		_ = s.file.Close()
		s.file = nil
	}
	return s.failed
}

func (s *Store) Read(ctx context.Context, filter Filter) ([]Record, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if s.closed {
		return nil, ErrClosed
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if filter.Limit < 0 {
		return nil, errors.New("store: limit must not be negative")
	}

	kinds := make(map[string]struct{}, len(filter.Kinds))
	for _, kind := range filter.Kinds {
		kinds[kind] = struct{}{}
	}
	after := filter.AfterSeq
	if filter.After > after {
		after = filter.After
	}
	aggregate := filter.AggregateType
	if filter.Aggregate != "" {
		aggregate = filter.Aggregate
	}

	var records []Record
	for _, record := range s.records {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if record.Seq <= after {
			continue
		}
		if len(kinds) > 0 {
			if _, ok := kinds[record.Kind]; !ok {
				continue
			}
		}
		if aggregate != "" && record.AggregateName() != aggregate {
			continue
		}
		if filter.AggregateID != "" && record.AggregateID != filter.AggregateID {
			continue
		}

		records = append(records, cloneRecord(record))
		if filter.Limit > 0 && len(records) == filter.Limit {
			break
		}
	}
	return records, nil
}

func (s *Store) LastSequence() uint64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastSeq
}

func (s *Store) LastSeq() uint64 {
	return s.LastSequence()
}

func (s *Store) Replay() ([]Record, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return nil, ErrClosed
	}
	out := make([]Record, len(s.records))
	for i, record := range s.records {
		out[i] = cloneRecord(record)
	}
	return out, nil
}

func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return ErrClosed
	}
	s.closed = true

	var errs []error
	if s.file != nil {
		if err := s.file.Sync(); err != nil {
			errs = append(errs, sanitizeError("sync journal", err))
		}
		if err := s.file.Close(); err != nil {
			errs = append(errs, sanitizeError("close journal", err))
		}
		s.file = nil
	}
	if err := os.Remove(s.lockPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
		errs = append(errs, sanitizeError("release journal ownership", err))
	}
	return errors.Join(errs...)
}

func (s *Store) Path() string { return s.path }

func (s *Store) Dir() string { return s.dir }

func (s *Store) Clock() *clock.Clock { return s.clock }

func replay(file *os.File, hlc *clock.Clock) ([]Record, uint64, error) {
	reader := bufio.NewReaderSize(file, replayBufSize)
	var records []Record
	var expected uint64 = 1
	var line []byte

	for {
		fragment, err := reader.ReadSlice('\n')
		if len(fragment) > 0 {
			if len(line)+len(fragment) > maxLineBytes {
				return nil, 0, fmt.Errorf("%w: journal line exceeds %d bytes", ErrCorrupt, maxLineBytes)
			}
			line = append(line, fragment...)
		}

		switch {
		case err == nil:
			record, decodeErr := decodeRecord(line, expected)
			if decodeErr != nil {
				return nil, 0, fmt.Errorf("store: replay line %d: %w", expected, decodeErr)
			}
			if err := hlc.Observe(record.Timestamp); err != nil {
				return nil, 0, fmt.Errorf("%w: line %d timestamp: %w", ErrCorrupt, expected, err)
			}
			records = append(records, record)
			expected++
			line = line[:0]
		case errors.Is(err, bufio.ErrBufferFull):
			continue
		case errors.Is(err, io.EOF):
			if len(line) > 0 {
				return nil, 0, fmt.Errorf("%w: final record is not newline-terminated", ErrCorrupt)
			}
			return records, expected - 1, nil
		default:
			return nil, 0, sanitizeError("read journal", err)
		}
	}
}

func decodeRecord(line []byte, expected uint64) (Record, error) {
	trimmed := bytes.TrimLeft(line, " \t\r\n")
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return Record{}, fmt.Errorf("%w: record is not a JSON object", ErrCorrupt)
	}
	if !utf8.Valid(line) {
		return Record{}, fmt.Errorf("%w: record is not valid UTF-8", ErrCorrupt)
	}
	if err := rejectDuplicateKeys(trimmed); err != nil {
		return Record{}, fmt.Errorf("%w: duplicate or invalid JSON keys: %v", ErrCorrupt, err)
	}

	var record Record
	if err := json.Unmarshal(trimmed, &record); err != nil {
		return Record{}, fmt.Errorf("%w: invalid JSON: %w", ErrCorrupt, err)
	}
	record.Timestamp = record.At
	record.AggregateType = record.Aggregate
	if record.Seq != expected {
		return Record{}, fmt.Errorf("%w: expected sequence %d, got %d", ErrSequenceGap, expected, record.Seq)
	}
	if err := record.At.Validate(); err != nil {
		return Record{}, fmt.Errorf("%w: invalid timestamp: %w", ErrCorrupt, err)
	}
	if record.Kind == "" || record.Aggregate == "" || record.AggregateID == "" || record.Payload == nil {
		return Record{}, fmt.Errorf("%w: kind, aggregate_type, aggregate_id, and payload are required", ErrCorrupt)
	}
	return record, nil
}

func rejectDuplicateKeys(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := checkJSONValue(decoder); err != nil {
		return err
	}
	var trailing json.RawMessage
	if err := decoder.Decode(&trailing); err == nil {
		return errors.New("trailing JSON value")
	} else if !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

func checkJSONValue(decoder *json.Decoder) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}
	delimiter, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	switch delimiter {
	case '{':
		seen := make(map[string]struct{})
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return err
			}
			key, ok := keyToken.(string)
			if !ok {
				return errors.New("object key is not a string")
			}
			if _, duplicate := seen[key]; duplicate {
				return fmt.Errorf("duplicate JSON key %q", key)
			}
			seen[key] = struct{}{}
			if err := checkJSONValue(decoder); err != nil {
				return err
			}
		}
		_, err := decoder.Token()
		return err
	case '[':
		for decoder.More() {
			if err := checkJSONValue(decoder); err != nil {
				return err
			}
		}
		_, err := decoder.Token()
		return err
	default:
		return fmt.Errorf("unexpected JSON delimiter %q", delimiter)
	}
}

func cloneRecord(record Record) Record {
	record.Payload = append(json.RawMessage(nil), record.Payload...)
	record.AggregateType = record.Aggregate
	record.Timestamp = record.At
	return record
}

func causeWithoutPath(err error) error {
	for err != nil {
		var pathError *os.PathError
		if errors.As(err, &pathError) {
			err = pathError.Err
			continue
		}
		var linkError *os.LinkError
		if errors.As(err, &linkError) {
			err = linkError.Err
			continue
		}
		return err
	}
	return err
}

func sanitizeError(operation string, err error) error {
	return fmt.Errorf("store: %s: %w", operation, causeWithoutPath(err))
}
