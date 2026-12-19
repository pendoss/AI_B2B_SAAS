package wb

import (
	"context"
	"errors"
	"testing"
	"time"
)

// В остальных тестах клиента пауза подменена. Здесь проверяется настоящая:
// она ждет заданное время и прерывается отменой контекста.
func TestSleepCtx(t *testing.T) {
	if err := sleepCtx(context.Background(), 0); err != nil {
		t.Fatalf("нулевая пауза: %v", err)
	}
	start := time.Now()
	if err := sleepCtx(context.Background(), 30*time.Millisecond); err != nil || time.Since(start) < 30*time.Millisecond {
		t.Fatalf("пауза 30 мс: err = %v, прошло %v", err, time.Since(start))
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := sleepCtx(ctx, 0); !errors.Is(err, context.Canceled) {
		t.Fatalf("отмененный контекст, нулевая пауза: %v", err)
	}
	start = time.Now()
	if err := sleepCtx(ctx, time.Minute); !errors.Is(err, context.Canceled) || time.Since(start) > time.Second {
		t.Fatalf("отмененный контекст: err = %v, прошло %v", err, time.Since(start))
	}

	ctx, cancel = context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	start = time.Now()
	if err := sleepCtx(ctx, time.Minute); !errors.Is(err, context.DeadlineExceeded) || time.Since(start) > time.Second {
		t.Fatalf("дедлайн: err = %v, прошло %v", err, time.Since(start))
	}
}
