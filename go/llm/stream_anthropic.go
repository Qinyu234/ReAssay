package llm

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

func (d *decoder) anthropic(body io.Reader) error {
	return readSSE(body, func(ev sseEvent) error {
		if strings.TrimSpace(ev.Data) == "" {
			return nil
		}
		var e struct {
			Type    string `json:"type"`
			Message *struct {
				Model string         `json:"model"`
				Usage anthropicUsage `json:"usage"`
			} `json:"message"`
			Delta *struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"delta"`
			Usage *anthropicUsage `json:"usage"`
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(ev.Data), &e); err != nil {
			return fmt.Errorf("cannot decode a frame in the stream: %w (%s)", err, snippet([]byte(ev.Data)))
		}
		if e.Error != nil {
			return streamError(e.Error.Message)
		}
		switch e.Type {
		case "message_start":
			if e.Message != nil {
				d.model = e.Message.Model
				d.usage = mergeAnthropic(d.usage, e.Message.Usage)
			}
		case "content_block_delta":
			if e.Delta != nil && e.Delta.Type == "text_delta" {
				d.delta(e.Delta.Text)
			}
		case "message_delta":
			if e.Usage != nil {
				d.usage = mergeAnthropic(d.usage, *e.Usage)
			}
		}
		return nil
	})
}
func mergeAnthropic(cur Usage, u anthropicUsage) (result1 Usage) {
	__ractx := &_rae6c4c984Ctx{v0: cur, v1: u}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_rae6c4c984RecoverReturn(value)
	}()
	defer func() {
		_rae6c4c984RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rae6c4c984Ctx struct {
	v0     Usage
	v1     anthropicUsage
	t2     Usage
	defers []func()
}

func (__ractx *_rae6c4c984Ctx) _rae6c4c984Cond2() bool {
	return __ractx.v1.InputTokens != nil
}
func (__ractx *_rae6c4c984Ctx) _rae6c4c984Step4() {
	__ractx.v0.Input = *__ractx.v1.InputTokens
}
func (__ractx *_rae6c4c984Ctx) _rae6c4c984Then3() {
	__ractx._rae6c4c984Step4()
}
func (__ractx *_rae6c4c984Ctx) _rae6c4c984If1() {
	if __ractx._rae6c4c984Cond2() {
		__ractx._rae6c4c984Then3()
	}
}
func (__ractx *_rae6c4c984Ctx) _rae6c4c984Cond6() bool {
	return __ractx.v1.OutputTokens != nil
}
func (__ractx *_rae6c4c984Ctx) _rae6c4c984Step8() {
	__ractx.v0.Output = *__ractx.v1.OutputTokens
}
func (__ractx *_rae6c4c984Ctx) _rae6c4c984Then7() {
	__ractx._rae6c4c984Step8()
}
func (__ractx *_rae6c4c984Ctx) _rae6c4c984If5() {
	if __ractx._rae6c4c984Cond6() {
		__ractx._rae6c4c984Then7()
	}
}
func (__ractx *_rae6c4c984Ctx) _rae6c4c984Cond10() bool {
	return __ractx.v1.CacheReadInputTokens != nil
}
