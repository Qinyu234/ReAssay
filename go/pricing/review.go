package pricing

// 验收：价格数据从「拉到」到「能用」之间必须隔着一个人。
//
// 拉取和抽取是机器能做的；判断「这个数对不对、这一档是什么单位」只有人能做。
// 所以本包的模式是：脚本产出 Pending（待验收），人逐条 accept/reject，
// 只有 accepted 的 id 会被 Load 接受。
//
// 被 reject 的条目不丢掉：拒绝本身是判断，比价格值钱。
//
// 为什么不做「自动写入生效区」：脚本抽错一个数，钱就悄悄算错，
// 而算钱错了不会报错——它只会给出一个看起来正常的错误数字。

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Verdict 是人对一条价格的判断。
type Verdict string

const (
	// Accepted 表示人看过并认可，可以用于计算。
	Accepted Verdict = "accepted"
	// Rejected 表示人看过但不认可（例如单位错了、档位错了）。
	Rejected Verdict = "rejected"
	// Superseded 表示被更新的条目取代。不参与计算，但留档。
	Superseded Verdict = "superseded"
)

// PendingModel 是脚本抽出来、等人验收的一条价格。
type PendingModel struct {
	// ID 是稳定标识：vendor/model/validity，同一条价格的多次抓取共用它。
	ID      string `json:"id"`
	Vendor  string `json:"vendor"`
	ModelID string `json:"model_id"`
	// Currency 与 Rates 是从页面抽出的原始结果。
	Currency Currency `json:"currency"`
	Rates    []Rate   `json:"rates"`
	Windows  []Window `json:"windows,omitempty"`
	// CalendarLocation 判断节假日用。
	CalendarLocation string     `json:"calendar_location,omitempty"`
	Validity         Validity   `json:"validity,omitempty"`
	Source           string     `json:"source"`
	// RawExcerpt 是抽取所依据的页面原文片段。抽查时对着它看。
	RawExcerpt string    `json:"raw_excerpt"`
	ScrapedAt  time.Time `json:"scraped_at"`
	// Verdict 为空表示还没人看过。
	Verdict Verdict `json:"verdict,omitempty"`
	// Note 是验收时的说明：为什么 accept、为什么 reject。
	Note      string    `json:"note,omitempty"`
	DecidedAt time.Time `json:"decided_at,omitempty"`
}

// Pending 是待验收区，按 ID 索引。
type Pending map[string]PendingModel

// Diff 描述一次抓取相对上一次的变化。
type Diff struct {
	ID     string
	Kind   string // "new" / "changed" / "unchanged"
	Fields []string
}

// Compare 比较两份待验收区，给出需要人看的变化。
//
// 只报「人需要判断」的差异：新条目、数字变了、档位变了。
// 抓取时间变了不算变化。
func Compare(before, after Pending) []Diff {
	var out []Diff
	ids := map[string]bool{}
	for id := range before {
		ids[id] = true
	}
	for id := range after {
		ids[id] = true
	}

	ordered := make([]string, 0, len(ids))
	for id := range ids {
		ordered = append(ordered, id)
	}
	sort.Strings(ordered)

	for _, id := range ordered {
		old, hadOld := before[id]
		cur, hadCur := after[id]
		switch {
		case !hadOld && hadCur:
			out = append(out, Diff{ID: id, Kind: "new"})
		case hadOld && !hadCur:
			out = append(out, Diff{ID: id, Kind: "changed", Fields: []string{"(消失)"}})
		default:
			changed := changedFields(old, cur)
			if len(changed) > 0 {
				out = append(out, Diff{ID: id, Kind: "changed", Fields: changed})
			}
		}
	}
	return out
}

func changedFields(a, b PendingModel) []string {
	var out []string
	if a.Currency != b.Currency {
		out = append(out, "currency")
	}
	if !sameRates(a.Rates, b.Rates) {
		out = append(out, "rates")
	}
	if len(a.Windows) != len(b.Windows) {
		out = append(out, "windows")
	}
	if a.CalendarLocation != b.CalendarLocation {
		out = append(out, "calendar_location")
	}
	return out
}

func sameRates(a, b []Rate) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Component != b[i].Component || a[i].Tier != b[i].Tier {
			return false
		}
		if len(a[i].Brackets) != len(b[i].Brackets) {
			return false
		}
		for j := range a[i].Brackets {
			if a[i].Brackets[j] != b[i].Brackets[j] {
				return false
			}
		}
	}
	return true
}

// Decide 记录一次验收判断。
//
// reject 必须带说明——「不对」不构成可复查的理由，而下一个人需要知道哪里不对。
func Decide(p Pending, id string, verdict Verdict, note string, at time.Time) error {
	cur, ok := p[id]
	if !ok {
		return fmt.Errorf("没有待验收条目 %s", id)
	}
	if verdict == Rejected && note == "" {
		return fmt.Errorf("拒绝 %s 时必须写清原因", id)
	}
	if cur.Verdict == Accepted && verdict == Rejected {
		// 撤销已生效的价格要显式：它会改变已经发生过的事的解释。
		return fmt.Errorf("%s 已验收，撤销请先 supersede", id)
	}
	cur.Verdict = verdict
	cur.Note = note
	cur.DecidedAt = at.UTC()
	p[id] = cur
	return nil
}

// Load 把已验收的条目转成可计算的 Model。
//
// 没验收的一律跳过而不是报错：一整套价格里有一个陈旧条目不该挡住全部计算。
// 但调用方要拿到被跳过的名单，好告诉用户「这个模型暂时没价格」。
func Load(p Pending) (map[string]Model, []string) {
	models := map[string]Model{}
	var skipped []string
	for id, entry := range p {
		if entry.Verdict != Accepted {
			skipped = append(skipped, id)
			continue
		}
		models[id] = Model{
			Vendor:           entry.Vendor,
			ModelID:          entry.ModelID,
			Currency:         entry.Currency,
			Rates:            entry.Rates,
			Windows:          entry.Windows,
			CalendarLocation: entry.CalendarLocation,
			Validity:         entry.Validity,
			Source:           entry.Source,
			ScrapedAt:        entry.ScrapedAt,
			AcceptedBy:       entry.Verdict.String(),
			}
	}
	sort.Strings(skipped)
	return models, skipped
}

func (v Verdict) String() string { return string(v) }

// Save 原子写入待验收区。
func Save(path string, p Pending) error {
	data, err := json.MarshalIndent(p, "", "\t")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Read 读入待验收区。文件不存在时返回空集合（第一次跑就应当是空的）。
func Read(path string) (Pending, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return Pending{}, nil
	}
	if err != nil {
		return nil, err
	}
	var p Pending
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("%s 不是合法的待验收区：%w", path, err)
	}
	return p, nil
}
