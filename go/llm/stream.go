package llm

// 流式：只在 openai-chat 上实现。
//
// 理由不是懒，是没法验：只有 DeepSeek 这一把 key 能实测，Anthropic 和 Gemini
// 的 SSE 形状（event: 行 + 多种 delta 类型 / alt=sse）写完只能靠读文档，
// 那不是「实现了」，那是「看起来实现了」。等有 key 再加。
//
// 其余 wire 走 Stream 时会退化成 Call：拿得到结果，TTFT 为 0（未测）。

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

// Stream 发一条消息，边收边把文本片段交给 onDelta。
//
// 返回的 Response.TTFT 是第一个非空片段的到达时间。
// 中途断开不回退：已经交出去的片段收不回来，所以这里返回错误，
// 调用方不该把半截回答当成一轮记进日志。
func Stream(ctx context.Context, c *Client, req Request, onDelta func(string)) (*Response, error) {
	v, httpReq, err := prepare(ctx, c, req, true)
	if err != nil {
		return nil, err
	}
	if v.Wire != OpenAIChat {
		// 没实现流式的形状：老老实实整段拿。
		return Call(ctx, c, req)
	}

	hc := httpClient(c)
	resp, err := hc.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode/100 != 2 {
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
		return nil, fmt.Errorf("%s %s: %s", req.Provider, resp.Status, snippet(raw))
	}
	return readChatStream(resp.Body, onDelta)
}

// readChatStream 解析 openai-chat 的 SSE。
//
// 帧格式：一行一个 `data: {...}`，最后是 `data: [DONE]`。
// usage 在最后一帧（要求了 include_usage 才有）。
func readChatStream(body io.Reader, onDelta func(string)) (*Response, error) {
	start := time.Now()

	var (
		text  strings.Builder
		model string
		usage openAIChatUsage
		ttft  time.Duration
	)

	sc := bufio.NewScanner(body)
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "data:") {
			continue // 空行、注释行、event: 行都不管
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "[DONE]" {
			break
		}
		if payload == "" {
			continue
		}

		var chunk struct {
			Model   string `json:"model"`
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
			} `json:"choices"`
			Usage *openAIChatUsage `json:"usage"`
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(payload), &chunk); err != nil {
			return nil, fmt.Errorf("流里有一帧读不出来：%w（%s）", err, snippet([]byte(payload)))
		}
		if chunk.Error != nil {
			return nil, fmt.Errorf("流里报错：%s", chunk.Error.Message)
		}
		if chunk.Model != "" {
			model = chunk.Model
		}
		if chunk.Usage != nil {
			usage = *chunk.Usage
		}
		for _, ch := range chunk.Choices {
			if ch.Delta.Content == "" {
				continue
			}
			if ttft == 0 {
				ttft = time.Since(start)
			}
			text.WriteString(ch.Delta.Content)
			if onDelta != nil {
				onDelta(ch.Delta.Content)
			}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if text.Len() == 0 {
		return nil, fmt.Errorf("流结束了但没有收到任何文本")
	}

	return &Response{
		Text:  text.String(),
		Model: model,
		TTFT:  ttft,
		Usage: usage.usage(),
	}, nil
}
