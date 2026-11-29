package journal

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"reassay/internal/alt/kernel/access"
	"reassay/internal/alt/kernel/clock"
	"reassay/internal/alt/kernel/id"
)

const (
	journalName  = "events.jsonl"
	lockName     = "journal.lock"
	maxLineBytes = 16 << 20
)

var (
	ErrClosed      = errors.New("journal closed")
	ErrCorrupt     = errors.New("corrupt journal")
	ErrSequenceGap = errors.New("journal sequence gap")
	ErrFailed      = errors.New("journal failed")
	ErrInUse       = errors.New("journal in use")
)

type Record struct {
	Seq           uint64          `json:"seq"`
	Timestamp     clock.Timestamp `json:"timestamp"`
	Kind          string          `json:"kind"`
	AggregateType string          `json:"aggregate_type"`
	AggregateID   string          `json:"aggregate_id"`
	Payload       json.RawMessage `json:"payload"`
	Checksum      string          `json:"checksum,omitempty"`
}

type Filter struct {
	AfterSeq      uint64
	Limit         int
	Kinds         []string
	AggregateType string
	AggregateID   string
}

type Store struct {
	mu       sync.RWMutex
	file     *os.File
	path     string
	dir      string
	lockPath string
	clock    *clock.Clock
	records  []Record
	lastSeq  uint64
	offset   int64
	closed   bool
	failed   error
}

func Open(root string) (*Store, error) {
	if strings.TrimSpace(root) == "" {
		return nil, errors.New("journal: data directory is required")
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		return nil, errors.New("journal: invalid data directory")
	}
	if filepath.Base(absolute) != ".reassay" {
		absolute = filepath.Join(absolute, ".reassay")
	}
	if err := os.MkdirAll(absolute, 0o700); err != nil {
		return nil, sanitizeError("create data directory", err)
	}
	canonical, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return nil, sanitizeError("resolve data directory", err)
	}
	info, err := os.Lstat(canonical)
	if err != nil || !info.IsDir() {
		return nil, ErrCorrupt
	}
	if err := SecurePath(canonical, true); err != nil {
		return nil, sanitizeError("secure data directory", err)
	}
	lockPath := filepath.Join(canonical, lockName)
	lock, err := os.OpenFile(lockPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return nil, ErrInUse
		}
		return nil, sanitizeError("acquire journal ownership", err)
	}
	if err := SecurePath(lockPath, false); err != nil {
		_ = lock.Close()
		_ = os.Remove(lockPath)
		return nil, sanitizeError("secure ownership lock", err)
	}
	if err := lock.Close(); err != nil {
		_ = os.Remove(lockPath)
		return nil, sanitizeError("close ownership lock", err)
	}
	path := filepath.Join(canonical, journalName)
	if existing, err := os.Lstat(path); err == nil {
		if !existing.Mode().IsRegular() {
			_ = os.Remove(lockPath)
			return nil, ErrCorrupt
		}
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
	if err != nil || !opened.Mode().IsRegular() {
		_ = file.Close()
		_ = os.Remove(lockPath)
		return nil, ErrCorrupt
	}
	if err := SecurePath(path, false); err != nil {
		_ = file.Close()
		_ = os.Remove(lockPath)
		return nil, sanitizeError("secure journal", err)
	}
	node, err := id.New("node")
	if err != nil {
		_ = file.Close()
		_ = os.Remove(lockPath)
		return nil, err
	}
	hlc, err := clock.New(node)
	if err != nil {
		_ = file.Close()
		_ = os.Remove(lockPath)
		return nil, err
	}
	store := &Store{file: file, path: path, dir: canonical, lockPath: lockPath, clock: hlc}
	if err := store.replay(); err != nil {
		_ = file.Close()
		_ = os.Remove(lockPath)
		return nil, err
	}
	store.offset = opened.Size()
	return store, nil
}

func (s *Store) Append(ctx context.Context, kind, aggregateType, aggregateID string, payload any) (Record, error) {
	records, err := s.AppendBatch(ctx, []Event{{Kind: kind, AggregateType: aggregateType, AggregateID: aggregateID, Payload: payload}})
	if err != nil {
		return Record{}, err
	}
	return records[0], nil
}

type Event struct {
	Kind          string
	AggregateType string
	AggregateID   string
	Payload       any
}

func (s *Store) AppendBatch(ctx context.Context, events []Event) ([]Record, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(events) == 0 {
		return nil, errors.New("journal: empty batch")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, ErrClosed
	}
	if s.failed != nil {
		return nil, s.failed
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := s.clock.Err(); err != nil {
		s.failed = fmt.Errorf("%w: %v", ErrFailed, err)
		return nil, s.failed
	}
	info, err := s.file.Stat()
	if err != nil || info.Size() != s.offset {
		s.failed = fmt.Errorf("%w: journal changed outside the store", ErrFailed)
		return nil, s.failed
	}
	records := make([]Record, len(events))
	var encoded bytes.Buffer
	for index, event := range events {
		if strings.TrimSpace(event.Kind) == "" || strings.TrimSpace(event.AggregateType) == "" || strings.TrimSpace(event.AggregateID) == "" {
			return nil, errors.New("journal: event identity is required")
		}
		payload, err := json.Marshal(event.Payload)
		if err != nil || len(payload) == 0 || payload[0] != '{' {
			return nil, errors.New("journal: payload must be a JSON object")
		}
		if err := rejectDuplicateKeys(payload); err != nil {
			return nil, ErrCorrupt
		}
		if s.lastSeq == math.MaxUint64 {
			s.failed = fmt.Errorf("%w: sequence exhausted", ErrFailed)
			return nil, s.failed
		}
		timestamp := s.clock.Now()
		if err := s.clock.Err(); err != nil {
			s.failed = fmt.Errorf("%w: %v", ErrFailed, err)
			return nil, s.failed
		}
		record := Record{
			Seq:           s.lastSeq + uint64(index) + 1,
			Timestamp:     timestamp,
			Kind:          event.Kind,
			AggregateType: event.AggregateType,
			AggregateID:   event.AggregateID,
			Payload:       payload,
		}
		record.Checksum = checksum(record)
		line, err := json.Marshal(record)
		if err != nil || len(line)+1 > maxLineBytes {
			return nil, errors.New("journal: record exceeds the size limit")
		}
		line = append(line, '\n')
		encoded.Write(line)
		records[index] = record
	}
	written, err := s.file.Write(encoded.Bytes())
	if err != nil || written != encoded.Len() {
		s.failed = fmt.Errorf("%w: journal write was not confirmed", ErrFailed)
		return nil, s.failed
	}
	if err := s.file.Sync(); err != nil {
		s.failed = fmt.Errorf("%w: journal sync failed", ErrFailed)
		return nil, s.failed
	}
	s.records = append(s.records, records...)
	s.lastSeq = records[len(records)-1].Seq
	s.offset += int64(written)
	return records, nil
}

func (s *Store) Read(ctx context.Context, filter Filter) ([]Record, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return nil, ErrClosed
	}
	items := make([]Record, 0)
	for _, record := range s.records {
		if record.Seq <= filter.AfterSeq {
			continue
		}
		if filter.AggregateType != "" && record.AggregateType != filter.AggregateType {
			continue
		}
		if filter.AggregateID != "" && record.AggregateID != filter.AggregateID {
			continue
		}
		if len(filter.Kinds) > 0 && !contains(filter.Kinds, record.Kind) {
			continue
		}
		items = append(items, cloneRecord(record))
		if filter.Limit > 0 && len(items) >= filter.Limit {
			break
		}
	}
	return items, nil
}

func (s *Store) Replay(fn func(Record) error) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed {
		return ErrClosed
	}
	for _, record := range s.records {
		if err := fn(cloneRecord(record)); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) PurgeWithPledge(ctx context.Context, receipt access.BreakGlassReceipt) (Record, error) {
	if err := access.VerifyReceipt(receipt); err != nil {
		return Record{}, err
	}
	if receipt.TargetAction != "purge_journal" && receipt.TargetAction != "force_purge_quarantine" {
		return Record{}, access.ErrInvalidPledge
	}
	return s.Append(ctx, "journal.break_glass", "journal", receipt.TargetID, map[string]string{
		"challenge_id":  receipt.ChallengeID,
		"target_action": receipt.TargetAction,
	})
}

func (s *Store) LastSequence() uint64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.lastSeq
}

func (s *Store) Path() string {
	return s.path
}

func (s *Store) Dir() string {
	return s.dir
}

func (s *Store) Clock() *clock.Clock {
	return s.clock
}

func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	closeErr := s.file.Close()
	if s.failed == nil {
		if err := os.Remove(s.lockPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return sanitizeError("release journal ownership", err)
		}
	}
	if closeErr != nil {
		return sanitizeError("close journal", closeErr)
	}
	return nil
}

func (s *Store) replay() error {
	reader := bufio.NewReaderSize(s.file, 64<<10)
	var previous clock.Timestamp
	var lineNumber uint64
	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			if errors.Is(err, io.EOF) && len(line) == 0 {
				break
			}
			if errors.Is(err, io.EOF) {
				return fmt.Errorf("%w: truncated final record", ErrCorrupt)
			}
			return ErrCorrupt
		}
		lineNumber++
		if len(line) > maxLineBytes {
			return fmt.Errorf("%w: record too large", ErrCorrupt)
		}
		line = bytes.TrimSuffix(line, []byte{'\n'})
		if len(line) == 0 || line[len(line)-1] == '\r' {
			return fmt.Errorf("%w: invalid record framing", ErrCorrupt)
		}
		if err := rejectDuplicateKeys(line); err != nil {
			return fmt.Errorf("%w: duplicate JSON key", ErrCorrupt)
		}
		var record Record
		if err := json.Unmarshal(line, &record); err != nil {
			return fmt.Errorf("%w: invalid record", ErrCorrupt)
		}
		if record.Seq != lineNumber || record.Kind == "" || record.AggregateType == "" || record.AggregateID == "" {
			return fmt.Errorf("%w: invalid record identity", ErrSequenceGap)
		}
		if err := record.Timestamp.Validate(); err != nil {
			return fmt.Errorf("%w: invalid timestamp", ErrCorrupt)
		}
		if lineNumber > 1 && record.Timestamp.Before(previous) {
			return fmt.Errorf("%w: timestamp moved backwards", ErrCorrupt)
		}
		if len(record.Payload) == 0 || record.Payload[0] != '{' {
			return fmt.Errorf("%w: invalid payload", ErrCorrupt)
		}
		if record.Checksum != "" && !strings.EqualFold(record.Checksum, checksum(record)) {
			return fmt.Errorf("%w: checksum mismatch", ErrCorrupt)
		}
		if err := s.clock.Observe(record.Timestamp); err != nil {
			return fmt.Errorf("%w: timestamp replay failed", ErrCorrupt)
		}
		s.records = append(s.records, cloneRecord(record))
		s.lastSeq = record.Seq
		previous = record.Timestamp
	}
	return nil
}

func checksum(record Record) string {
	payload := Record{
		Seq:           record.Seq,
		Timestamp:     record.Timestamp,
		Kind:          record.Kind,
		AggregateType: record.AggregateType,
		AggregateID:   record.AggregateID,
		Payload:       record.Payload,
	}
	encoded, _ := json.Marshal(payload)
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:])
}

func cloneRecord(record Record) Record {
	record.Payload = append(json.RawMessage(nil), record.Payload...)
	return record
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func rejectDuplicateKeys(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := scanJSONValue(decoder, 0); err != nil {
		return err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return errors.New("trailing JSON value")
	}
	return nil
}

func scanJSONValue(decoder *json.Decoder, depth int) error {
	if depth > 64 {
		return errors.New("JSON nesting is too deep")
	}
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
				return errors.New("invalid object key")
			}
			if _, exists := seen[key]; exists {
				return errors.New("duplicate object key")
			}
			seen[key] = struct{}{}
			if err := scanJSONValue(decoder, depth+1); err != nil {
				return err
			}
		}
		closing, err := decoder.Token()
		if err != nil || closing != json.Delim('}') {
			return errors.New("invalid object")
		}
	case '[':
		for decoder.More() {
			if err := scanJSONValue(decoder, depth+1); err != nil {
				return err
			}
		}
		closing, err := decoder.Token()
		if err != nil || closing != json.Delim(']') {
			return errors.New("invalid array")
		}
	default:
		return errors.New("invalid JSON delimiter")
	}
	return nil
}

func sanitizeError(action string, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, fs.ErrPermission) {
		return fmt.Errorf("journal: %s: permission denied", action)
	}
	return fmt.Errorf("journal: %s failed", action)
}
