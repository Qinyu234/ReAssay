package llm

import (
	"bufio"
	"bytes"
	"io"
	"strings"
)

// sseEvent 是一帧。data 可能是多行拼起来的（规范允许）。
type sseEvent struct {
	Event string
	Data  string
}

// readSSE 按 SSE 规范逐帧解析。
//
// 三件事容易写错，这里按规范来（参考 PI 的实现）：
//   - 行尾可能是 \r\n、\n，也可能只有 \r
//   - `data:` 后面的**一个**空格是分隔符，不属于内容
//   - 多行 `data:` 拼成一帧；`:` 开头是注释
//
// 各家的网关、代理、SDK 在换行上并不一致，照规范做反而最短。
func readSSE(r io.Reader, fn func(sseEvent) error) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	sc.Split(scanSSELines)

	var (
		event string
		data  []string
	)
	flush := func() error {
		if event == "" && len(data) == 0 {
			return nil
		}
		ev := sseEvent{Event: event, Data: strings.Join(data, "\n")}
		event, data = "", nil
		return fn(ev)
	}

	for sc.Scan() {
		line := sc.Text()
		if line == "" {
			if err := flush(); err != nil {
				return err
			}
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue // 注释/心跳
		}
		name, value, _ := strings.Cut(line, ":")
		value = strings.TrimPrefix(value, " ")
		switch name {
		case "event":
			event = value
		case "data":
			data = append(data, value)
		}
	}
	if err := sc.Err(); err != nil {
		return err
	}
	return flush()
}

// scanSSELines 按 \r\n、\n、\r 切行。
func scanSSELines(data []byte, atEOF bool) (advance int, token []byte, err error) {
	if i := bytes.IndexAny(data, "\r\n"); i >= 0 {
		// 结尾孤立的一个 \r 可能和下一块的 \n 组成 \r\n，先等等。
		if data[i] == '\r' && i+1 == len(data) && !atEOF {
			return 0, nil, nil
		}
		next := i + 1
		if data[i] == '\r' && i+1 < len(data) && data[i+1] == '\n' {
			next = i + 2
		}
		return next, data[:i], nil
	}
	if atEOF && len(data) > 0 {
		return len(data), data, nil
	}
	return 0, nil, nil
}
