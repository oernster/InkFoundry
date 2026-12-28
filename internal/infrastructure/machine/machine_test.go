package machine

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSleepEndsWithItsContext(t *testing.T) {
	t.Parallel()
	ctx, stop := context.WithCancel(t.Context())
	stop()
	if err := (Clock{}).Sleep(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v", err)
	}
	began := Clock{}.Now()
	if err := (Clock{}).Sleep(t.Context(), time.Millisecond); err != nil || Clock.Now(Clock{}).Before(began) {
		t.Errorf("got %v", err)
	}
}

func TestTheNetworksAreUsable(t *testing.T) {
	t.Parallel()
	own, err := Networks{}.Own()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range own {
		if !p.Addr().Is4() || p.Addr().IsLoopback() {
			t.Errorf("%v is not one to look on", p)
		}
	}
}
