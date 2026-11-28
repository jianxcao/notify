package logger

import (
	"encoding/json"
	"strings"
	"sync"
)

// 日志广播实现，供 SSE 等实时订阅使用
const bufferSize = 500

var (
	subscribersMu sync.Mutex
	subscribers   = make(map[chan string]struct{})
	logBuffer     = make([]string, 0, bufferSize)
)

// Subscribe 创建一个新的日志订阅通道，并将缓冲区历史日志按序放入通道
func Subscribe() chan string {
	ch := make(chan string, bufferSize+100)

	subscribersMu.Lock()
	if len(logBuffer) > 0 {
		historyMsg := createArrayMessage(logBuffer)
		ch <- historyMsg
	}
	subscribers[ch] = struct{}{}
	subscribersMu.Unlock()

	return ch
}

// createArrayMessage 创建日志数组消息
func createArrayMessage(logs []string) string {
	logArray := make([]json.RawMessage, len(logs))
	for i, log := range logs {
		logArray[i] = json.RawMessage(log)
	}

	result, err := json.Marshal(logArray)
	if err != nil {
		return "[]"
	}
	return string(result)
}

// Unsubscribe 取消订阅并关闭通道
func Unsubscribe(ch chan string) {
	subscribersMu.Lock()
	if _, ok := subscribers[ch]; ok {
		delete(subscribers, ch)
		close(ch)
	}
	subscribersMu.Unlock()
}

// broadcast 向所有订阅者发送日志，并维护固定大小的环形缓冲区（避免底层切片泄漏）
func broadcast(logMsg string) {
	trimmed := strings.TrimSpace(logMsg)
	if trimmed == "" {
		return
	}

	subscribersMu.Lock()
	if len(logBuffer) >= bufferSize {
		copy(logBuffer, logBuffer[1:])
		logBuffer[bufferSize-1] = trimmed
	} else {
		logBuffer = append(logBuffer, trimmed)
	}

	// 无活跃订阅者时跳过 JSON 序列化开销
	if len(subscribers) == 0 {
		subscribersMu.Unlock()
		return
	}

	logArray := []json.RawMessage{json.RawMessage(trimmed)}
	arrayMsg, err := json.Marshal(logArray)
	if err != nil {
		arrayMsg = []byte("[]")
	}
	msgStr := string(arrayMsg)

	for ch := range subscribers {
		select {
		case ch <- msgStr:
		default:
			// 如果订阅者的缓冲已满，则丢弃该条消息，避免阻塞
		}
	}
	subscribersMu.Unlock()
}

// ChannelWriter 自定义 writer，供 slog JSONHandler 写入实时日志流
type ChannelWriter struct{}

func (cw *ChannelWriter) Write(p []byte) (n int, err error) {
	broadcast(string(p))
	return len(p), nil
}
