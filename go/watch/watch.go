package watch

// 计价页守着看，不做计算。
//
// 为什么不做计算：厂商承诺的是**账单上那个数**，不是「按这个公式应该算出那个数」。
// 自己算一遍只会制造假的确定性——算对了没有额外价值，算错了更难发现。
// 所以这里只回答一个问题：页面变了没有。
//
// 变了就提醒，人看一眼决定要不要动。决策权在人。

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Page 是一个要守着的页面。
type Page struct {
	// ID 是稳定标识，例如 "deepseek/pricing"。
	ID string `json:"id"`
	// URL 是官方页面。
	URL string `json:"url"`
	// Notes 是给人看的说明，例如「这张表第三节是输出价」。
	Notes string `json:"notes,omitempty"`

	// Hash 是上一次看到的正文哈希。空表示从没看过。
	Hash string `json:"hash,omitempty"`
	// SeenAt 是上次检查的时刻。
	SeenAt time.Time `json:"seen_at,omitempty"`
	// Status 是最近一次检查的结论。
	Status Status `json:"status"`

	// FirstSeen 是第一次发现变化的时刻，用于告诉人「这件事挂了多久」。
	FirstSeen time.Time `json:"first_seen,omitempty"`
}

// Status 是页面的观察状态。只有三种，没有「疑似」。
type Status string

const (
	// Unseen 表示还没成功检查过。
	Unseen Status = "unseen"
	// Same 表示和上次一样。
	Same Status = "same"
	// Changed 表示内容变了，等人看。
	Changed Status = "changed"
)

// Observation 是一次检查的原始结果。
type Observation struct {
	ID   string
	Body []byte
	Err  error
	At   time.Time
}

// Closet 是一组被守着的页面。
type Closet map[string]Page

// Load 读入看守名单。文件不存在时返回空。
func Load(path string) (Closet, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return Closet{}, nil
	}
	if err != nil {
		return nil, err
	}
	var c Closet
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("%s 不是合法的看守名单：%w", path, err)
	}
	return c, nil
}

// Save 原子写入。
func Save(path string, c Closet) error {
	data, err := json.MarshalIndent(c, "", "\t")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Rule 说这个 URL 该怎么比对。
type Rule func(body []byte) []byte

// Normalize 去掉会天天变、但不代表内容变化的东西（时间戳、构建号）。
//
// 不做这一步的话，每个页面每天都会「变化」，提醒就没用了。
func Normalize(body []byte) []byte {
	text := string(body)
	for _, pattern := range volatilePatterns {
		text = pattern.ReplaceAllString(text, " ")
	}
	// 把空白压平：格式化差异不算内容变化。
	text = strings.Join(strings.Fields(text), " ")
	return []byte(text)
}

// Observe 把一次抓取结果折进名单，返回新的名单。
//
// 注意：抓到错误时**不改状态**。一次网络失败不代表页面没变，
// 把它记成「没变」是最糟的——监护静默失效了，而人以为一切正常。
func Observe(c Closet, obs Observation) (Closet, error) {
	if obs.Err != nil {
		return c, fmt.Errorf("%s: %w", obs.ID, obs.Err)
	}
	page, ok := c[obs.ID]
	if !ok {
		return c, fmt.Errorf("名单里没有 %s", obs.ID)
	}
	if len(obs.Body) == 0 {
		return c, fmt.Errorf("%s 抓回来是空的；空响应不算「没变」", obs.ID)
	}

	digest := hash(Normalize(obs.Body))
	if page.Hash == "" {
		// 第一次看：记下基准，不说「变了」。
		page.Hash = digest
		page.SeenAt = obs.At.UTC()
		page.Status = Same
		c[obs.ID] = page
		return c, nil
	}

	page.SeenAt = obs.At.UTC()
	if page.Hash == digest {
		// 变回来了（或者人确认过之后又改回来）：清掉待办。
		page.Status = Same
		page.FirstSeen = time.Time{}
	} else {
		if page.Status != Changed {
			page.FirstSeen = obs.At.UTC()
		}
		page.Status = Changed
		// Hash 不更新：等下一轮还是拿旧基准比，直到人确认。
	}
	c[obs.ID] = page
	return c, nil
}

// Accept 记下「人看过了，就用这一版」。
//
// 这是唯一把 Changed 变回 Same 的手工动作。
// 它同时也意味着：以后和**这次**的内容比，而不是和几个月前那版比。
func Accept(c Closet, id string, body []byte, at time.Time) error {
	page, ok := c[id]
	if !ok {
		return fmt.Errorf("名单里没有 %s", id)
	}
	page.Hash = hash(Normalize(body))
	page.SeenAt = at.UTC()
	page.Status = Same
	page.FirstSeen = time.Time{}
	c[id] = page
	return nil
}

// Todo 是一条待办。
type Todo struct {
	ID        string
	URL       string
	Notes     string
	FirstSeen time.Time
	// Age 是这件事挂了多久。
	Age time.Duration
}

// Todos 返回所有需要人看的页面，最久的在前。
func Todos(c Closet, now time.Time) []Todo {
	var out []Todo
	for _, p := range c {
		if p.Status != Changed {
			continue
		}
		age := now.Sub(p.FirstSeen)
		if age < 0 {
			age = 0
		}
		out = append(out, Todo{
			ID:        p.ID,
			URL:       p.URL,
			Notes:     p.Notes,
			FirstSeen: p.FirstSeen,
			Age:       age,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Age > out[j].Age })
	return out
}

// Unchecked 返回今天没检查成功的页面。
//
// 这条和 Todos 一样重要：**没检查上**不是「没问题」。
// 静默失败的监护比没有监护更危险，因为它让人以为有个东西在看着。
func Unchecked(c Closet, now time.Time, stale time.Duration) []string {
	var out []string
	for id, p := range c {
		if p.SeenAt.IsZero() || now.Sub(p.SeenAt) > stale {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

func hash(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}
