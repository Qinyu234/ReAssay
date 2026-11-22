package modelserver

// Client 是 modelserver 的客户端。contextserver 用它在「context → exec」这一步问模型。
//
// 它只发一次非流式调用：这一层要的是「这次该执行什么」，增量文本对驱动没有
// 用。流式交给界面；服务之间的协议保持一个 JSON 请求、一个 JSON 回执。

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client 是 modelserver 的客户端。
type Client struct {
	BaseURL string       // 例如 http://127.0.0.1:8790
	Token   string       // modelserver 的 Bearer 令牌
	HTTP    *http.Client // 为 nil 时用 http.DefaultClient
}

// maxErrorBody 是读错误回应时的上限。错误只需要一小段，别让一个坏服务把
// 内存打满。
const maxErrorBody = 8 << 10

// maxErrorChars 是回给调用方的错误摘要长度。它进日志、进 HTTP 回应，太长
// 会把真正的原因挤到看不见的地方。
const maxErrorChars = 400

// NewRequestID 生成一次调用的幂等键：16 字节随机数的 hex。
//
// 比 store.NewID 长，因为它是 modelserver 计费去重的键：同一毫秒里两个并发的
// 调用也必须不同。random 读不出来时退回时间戳——宁可理论上可能撞一次，
// 也不要让「拿不到随机数」把整次执行卡死。
func NewRequestID() string {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return fmt.Sprintf("%016x%08x", time.Now().UnixNano(), time.Now().Unix())
	}
	return hex.EncodeToString(raw[:])
}

// Chat 发一次调用。它是非流式的：这一层要的是「这次该执行什么」，
// 增量文本对驱动没有用。
func (c *Client) Chat(ctx context.Context, req ChatRequest) (*ChatResponse, error) {
	if c == nil || strings.TrimSpace(c.BaseURL) == "" {
		return nil, errors.New("modelserver: 没有配置模型服务地址")
	}
	if strings.TrimSpace(req.ID) == "" {
		return nil, errors.New("modelserver: 请求必须带 id（它是幂等键，没有它重发可能被计两次费）")
	}
	// 不管调用方传了什么，这一层只收整段回执：SSE 在这里没有用，收到半截
	// 流反而要自己拼。
	req.Stream = false

	raw, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("modelserver: 请求序列化失败：%w", err)
	}
	url := strings.TrimRight(c.BaseURL, "/") + "/v1/chat"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("modelserver: 拼请求失败：%w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if c.Token != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.Token)
	}

	client := c.HTTP
	if client == nil {
		client = http.DefaultClient
	}
	response, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("modelserver: 调 %s 失败：%w", url, err)
	}
	defer response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		// 非 2xx 不返回半个回执：调用方拿到的那份要么是完整的，要么什么
		// 都没有。
		body, _ := io.ReadAll(io.LimitReader(response.Body, maxErrorBody))
		return nil, fmt.Errorf("modelserver: /v1/chat 返回 %s：%s", response.Status, errorSnippet(body))
	}

	var reply ChatResponse
	if err := json.NewDecoder(response.Body).Decode(&reply); err != nil {
		return nil, fmt.Errorf("modelserver: 回执不是合法 JSON：%w", err)
	}
	return &reply, nil
}

// errorSnippet 从错误回应里取出能给人看的一句话。
//
// modelserver 的形状是 {"error":"…"}；厂商或代理层可能回别的，所以解析失败就
// 退回去掉空白的原文。截断按 rune 算，别把一个汉字劈成半个。
func errorSnippet(body []byte) string {
	message := ""
	var payload struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(body, &payload); err == nil {
		message = payload.Error
	}
	if strings.TrimSpace(message) == "" {
		message = strings.TrimSpace(string(body))
	}
	if message == "" {
		message = "（没有错误正文）"
	}
	runes := []rune(message)
	if len(runes) > maxErrorChars {
		return string(runes[:maxErrorChars]) + "…"
	}
	return message
}
