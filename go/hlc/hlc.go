package hlc

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"time"
)

const (
	wallDigits    = 13
	counterDigits = 10
	maxCounter    = 4_294_967_295

	DefaultMaxRemoteAhead = 5 * time.Minute
)

type Stamp struct {
	Wall    int64
	Counter uint32
	Node    string
}

func Compare(a, b Stamp) int {
	switch {
	case a.Wall < b.Wall:
		return -1
	case a.Wall > b.Wall:
		return 1
	case a.Counter < b.Counter:
		return -1
	case a.Counter > b.Counter:
		return 1
	case a.Node < b.Node:
		return -1
	case a.Node > b.Node:
		return 1
	default:
		return 0
	}
}

func (s Stamp) String() string {
	return fmt.Sprintf("%013d-%010d-%s", s.Wall, s.Counter, s.Node)
}

func ParseStamp(s string) (Stamp, error) {
	const prefixLen = wallDigits + 1 + counterDigits + 1
	if len(s) < prefixLen {
		return Stamp{}, fmt.Errorf("hlc: 戳 %q 太短，至少需要 %d 字节", s, prefixLen)
	}
	counterStart := wallDigits + 1
	counterEnd := counterStart + counterDigits
	if s[wallDigits] != '-' || s[counterEnd] != '-' {
		return Stamp{}, fmt.Errorf("hlc: 戳 %q 不是 %%013d-%%010d-节点 格式", s)
	}

	wall, err := strconv.ParseInt(s[:wallDigits], 10, 64)
	if err != nil {
		return Stamp{}, fmt.Errorf("hlc: 戳 %q 的 Wall 非法: %w", s, err)
	}
	if wall < 0 {
		return Stamp{}, fmt.Errorf("hlc: 戳 %q 的 Wall 为负，定长编码不支持", s)
	}
	counter, err := strconv.ParseUint(s[counterStart:counterEnd], 10, 32)
	if err != nil {
		return Stamp{}, fmt.Errorf("hlc: 戳 %q 的 Counter 非法: %w", s, err)
	}
	return Stamp{Wall: wall, Counter: uint32(counter), Node: s[counterEnd+1:]}, nil
}

type Options struct {
	MaxRemoteAhead time.Duration
}

var ErrRemoteAhead = errors.New("hlc: remote wall is too far ahead of local physical time")

type Clock struct {
	mu      sync.Mutex
	node    string
	path    string
	wall    int64
	counter uint32
	started bool
	now     func() time.Time

	maxRemoteAhead int64
}

type diskState struct {
	Wall    int64  `json:"wall"`
	Counter uint32 `json:"counter"`
	Node    string `json:"node"`
}

func New(node, path string) (*Clock, error) {
	return NewWithOptions(node, path, Options{})
}

func NewWithOptions(node, path string, opts Options) (*Clock, error) {
	if node == "" {
		return nil, errors.New("hlc: node 不能为空")
	}
	maxRemoteAhead := int64(DefaultMaxRemoteAhead / time.Millisecond)
	switch {
	case opts.MaxRemoteAhead > 0:
		maxRemoteAhead = opts.MaxRemoteAhead.Milliseconds()
	case opts.MaxRemoteAhead < 0:
		maxRemoteAhead = -1
	}
	c := &Clock{node: node, path: path, now: time.Now, maxRemoteAhead: maxRemoteAhead}
	if path == "" {
		return c, nil
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return c, nil
		}
		return nil, fmt.Errorf("hlc: 读取状态 %s: %w", path, err)
	}
	if len(bytes.TrimSpace(data)) == 0 {
		return c, nil
	}

	var st diskState
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("hlc: 解析状态 %s: %w", path, err)
	}
	c.wall = st.Wall
	c.counter = st.Counter
	c.started = st.Wall != 0 || st.Counter != 0
	return c, nil
}

func (c *Clock) Now() Stamp {
	c.mu.Lock()
	defer c.mu.Unlock()

	pt := c.now().UnixMilli()
	var next uint64
	if pt > c.wall {
		c.wall = pt
		next = 0
	} else {
		next = uint64(c.counter) + 1
	}
	return c.advanceLocked(c.wall, next)
}

func (c *Clock) Observe(remote Stamp) (Stamp, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	pt := c.now().UnixMilli()
	if c.maxRemoteAhead >= 0 && remote.Wall > pt {
		if ahead := remote.Wall - pt; ahead > c.maxRemoteAhead {
			return Stamp{}, fmt.Errorf("%w: remote wall %d is %dms ahead of local physical time %d, limit %dms",
				ErrRemoteAhead, remote.Wall, ahead, pt, c.maxRemoteAhead)
		}
	}

	newWall := c.wall
	if remote.Wall > newWall {
		newWall = remote.Wall
	}
	if pt > newWall {
		newWall = pt
	}

	var next uint64
	switch {
	case newWall == c.wall && newWall == remote.Wall:
		next = uint64(max(c.counter, remote.Counter)) + 1
	case newWall == c.wall:
		next = uint64(c.counter) + 1
	case newWall == remote.Wall:
		next = uint64(remote.Counter) + 1
	default:
		next = 0
	}
	return c.advanceLocked(newWall, next), nil
}

func (c *Clock) Save() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.path == "" {
		return errors.New("hlc: 未配置持久化路径")
	}
	data, err := json.Marshal(diskState{
		Wall:    c.wall,
		Counter: c.counter,
		Node:    c.node,
	})
	if err != nil {
		return fmt.Errorf("hlc: 编码状态: %w", err)
	}
	data = append(data, '\n')
	if err := writeFileAtomic(c.path, data); err != nil {
		return fmt.Errorf("hlc: 保存状态 %s: %w", c.path, err)
	}
	return nil
}

func (c *Clock) Last() Stamp {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.started {
		return Stamp{}
	}
	return Stamp{Wall: c.wall, Counter: c.counter, Node: c.node}
}

func (c *Clock) advanceLocked(wall int64, counter uint64) Stamp {
	if counter > maxCounter {
		wall++
		counter = 0
	}
	c.wall = wall
	c.counter = uint32(counter)
	c.started = true
	return Stamp{Wall: c.wall, Counter: c.counter, Node: c.node}
}

func writeFileAtomic(path string, data []byte) (err error) {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer func() {
		if err != nil {
			_ = os.Remove(tmpName)
		}
	}()

	if _, err = tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err = tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Rename(tmpName, path); err != nil {
		return err
	}

	if d, derr := os.Open(dir); derr == nil {
		serr := d.Sync()
		_ = d.Close()
		if serr != nil && runtime.GOOS != "windows" {
			return serr
		}
	}
	return nil
}
