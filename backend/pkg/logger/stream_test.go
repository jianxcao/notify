package logger

import (
	"encoding/json"
	"fmt"
	"sync"
	"testing"
)

func TestSubscribeUnsubscribeRaceAndBufferCap(t *testing.T) {
	var wg sync.WaitGroup

	// 并发写入与频繁订阅/取消订阅，验证不会触发 send on closed channel panic 或竞态
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				broadcast(fmt.Sprintf(`{"level":"INFO","msg":"w-%d-%d"}`, worker, j))
			}
		}(i)
	}

	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				ch := Subscribe()
				select {
				case msg := <-ch:
					var arr []map[string]any
					if err := json.Unmarshal([]byte(msg), &arr); err != nil {
						t.Errorf("invalid json array from Subscribe: %v", err)
					}
				default:
				}
				Unsubscribe(ch)
			}
		}()
	}

	wg.Wait()

	subscribersMu.Lock()
	bufLen := len(logBuffer)
	subscribersMu.Unlock()
	if bufLen > bufferSize {
		t.Fatalf("expected logBuffer length <= %d, got %d", bufferSize, bufLen)
	}
}

func TestConcurrentLoggerInfoNoRace(t *testing.T) {
	Init()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				Info("concurrent log test", "worker", id, "iter", j)
			}
		}(i)
	}
	wg.Wait()
}
