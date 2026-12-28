package tablet

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"inkfoundry/internal/application"
)

func TestALineThatIsCut(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.put("bin/rm-ssh-over-wlan", "#!/bin/bash\ntouch \"$FAKE/begun\"\nsleep 1\ntouch \"$FAKE/finished\"\n")
	tablet := w.open()
	go func() {
		eventually(t, "the command began", func() bool { return w.has("begun") })
		w.cut()
	}()
	fails(t, "the command", tablet.AllowWiFi(t.Context()), application.ErrLost)
	_, err := tablet.Model(t.Context())
	fails(t, "the next one", err, application.ErrLost)
	// What the swap of an app rests on: the tablet carries a command through by itself.
	eventually(t, "the command finished", func() bool { return w.has("finished") })
	tablet.Close()
	tablet.Close()
}

// TestATabletThatGoesQuiet is one that fell asleep or whose cable was pulled: nothing ends the
// line, so the pulse must.
func TestATabletThatGoesQuiet(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.dialer.pulse = pulse{beat: 50 * time.Millisecond, patience: 500 * time.Millisecond}
	w.put("bin/rm-ssh-over-wlan", "#!/bin/bash\nsleep 5\n")
	tablet := w.open()
	w.set(func(s *server) { s.deaf = true })
	began := time.Now()
	fails(t, "the command", tablet.AllowWiFi(t.Context()), application.ErrLost)
	if waited := time.Since(began); waited > 4*time.Second {
		t.Errorf("it took %v to notice", waited)
	}
}

// TestACommandIsCalledOff on a line that is dead: the user need not wait for the pulse to notice.
func TestACommandIsCalledOff(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	tablet := w.open()
	w.set(func(s *server) { s.deaf = true })
	asking, stop := context.WithCancel(t.Context())
	time.AfterFunc(100*time.Millisecond, stop)
	began := time.Now()
	_, err := tablet.Model(asking)
	fails(t, "the command", err, context.Canceled)
	if waited := time.Since(began); waited > 2*time.Second {
		t.Errorf("it took %v to let go", waited)
	}
	tablet.Close()
}

// TestALoginIsCalledOff when the tablet falls asleep just after it let this computer in.
func TestALoginIsCalledOff(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.set(func(s *server) { s.deaf = true })
	asking, stop := context.WithCancel(t.Context())
	time.AfterFunc(500*time.Millisecond, stop)
	began := time.Now()
	_, err := w.dialer.WithPassword(asking, "tablet", w.identity(), password)
	fails(t, "the login", err, context.Canceled)
	if waited := time.Since(began); waited > 3*time.Second {
		t.Errorf("it took %v to let go", waited)
	}
}

func TestTheTabletIsKeptAwake(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.dialer.pulse = pulse{beat: 50 * time.Millisecond, patience: 10 * time.Second}
	tablet := w.open()
	held := func() bool { return strings.TrimSpace(w.read("power/wake_lock")) == "inkfoundry 30000000000" }
	eventually(t, "it is held awake", held)
	w.put("power/wake_lock", "")
	eventually(t, "the hold is renewed", held)
	tablet.Close()
	time.Sleep(300 * time.Millisecond)
	w.put("power/wake_lock", "")
	time.Sleep(300 * time.Millisecond)
	same(t, "a hold after the connection closed", w.read("power/wake_lock"), "")
}

func TestCommandsThatDoNotWork(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.put("bin/rm-ssh-over-wlan", "#!/bin/bash\necho 'no such thing' >&2\nexit 3\n")
	tablet := w.open()
	if err := tablet.AllowWiFi(t.Context()); err == nil || !strings.Contains(err.Error(), "no such thing") {
		t.Errorf("the reason is not told: %v", err)
	}
	ctx, stop := context.WithCancel(t.Context())
	stop()
	_, err := tablet.Model(ctx)
	fails(t, "a command after the user stopped", err, context.Canceled)
	c := tablet.(*conn)
	_, err = c.run(t.Context(), 100*time.Millisecond, "sleep 2", nil)
	fails(t, "a command without end", err, application.ErrTimedOut)
	_, err = c.run(t.Context(), commandFor, "head -c 2000000 /dev/zero", nil)
	fails(t, "an answer without end", err, errAnswerTooLong)
	if err := c.do(t.Context(), "exit 4"); !errors.As(err, new(failed)) || !strings.Contains(err.Error(), "4") {
		t.Errorf("got %v", err)
	}
}
