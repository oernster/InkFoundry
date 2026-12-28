package tablet

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"

	"inkfoundry/internal/application"
)

const (
	// commandFor is how long one command may take, a copy apart. Stopping a step is the
	// longest: systemd gives it a minute and a half.
	commandFor = 2 * time.Minute
	// maxAnswer is the longest answer that is read.
	maxAnswer = 1 << 20
)

var errAnswerTooLong = errors.New("the tablet's answer is too long")

// pulse keeps a tablet awake and notices when it has gone: every beat it is asked for a
// sign of life, which it has patience to give.
type pulse struct{ beat, patience time.Duration }

func steady() pulse { return pulse{beat: 10 * time.Second, patience: 20 * time.Second} }

// stayAwake holds off the tablet's sleep at each line it is sent. The hold ends by itself
// after 30 seconds, so a tablet is never kept awake by a connection that has gone.
const stayAwake = `while read -r _; do echo "inkfoundry 30000000000" > {lock}; done 2>/dev/null`

// conn is one open connection.
type conn struct {
	client *ssh.Client
	log    application.Log
	layout layout
	awake  io.Writer
	gone   chan struct{}
}

func newConn(client *ssh.Client, d *Dialer) (*conn, error) {
	c := &conn{client: client, log: d.log, layout: d.layout, gone: make(chan struct{})}
	session, err := client.NewSession()
	if err != nil {
		return nil, err
	}
	if c.awake, err = session.StdinPipe(); err != nil {
		return nil, err
	}
	if err := session.Start(fill(stayAwake, "lock", d.layout.power+"/wake_lock")); err != nil {
		return nil, err
	}
	go func() {
		_ = client.Wait()
		close(c.gone)
	}()
	go c.tend(d.pulse)
	return c, nil
}

// Close ends the connection; closing it again does nothing.
func (c *conn) Close() { _ = c.client.Close() }

// tend runs for as long as the connection does. One that gives no sign of life is closed, so
// whatever waits on it ends as lost.
func (c *conn) tend(p pulse) {
	next := time.NewTicker(p.beat)
	defer next.Stop()
	for {
		alive := make(chan struct{})
		go func() {
			_, _ = io.WriteString(c.awake, "\n")
			if _, _, err := c.client.SendRequest("keepalive@openssh.com", true, nil); err == nil {
				close(alive)
			}
		}()
		select {
		case <-alive:
		case <-c.gone:
			return
		case <-time.After(p.patience):
			c.Close()
			return
		}
		select {
		case <-next.C:
		case <-c.gone:
			return
		}
	}
}

// failed is a command that the tablet ran and that did not work.
type failed struct {
	status int
	said   string
}

func (f failed) Error() string {
	if f.said == "" {
		return fmt.Sprintf("a command on the tablet failed (%d)", f.status)
	}
	return "the tablet said: " + f.said
}

// ask runs a command and gives what it prints.
func (c *conn) ask(ctx context.Context, command string) (string, error) {
	return c.run(ctx, commandFor, command, nil)
}

// do runs a command for what it does.
func (c *conn) do(ctx context.Context, command string) error {
	_, err := c.ask(ctx, command)
	return err
}

// run runs a command with input to read. A connection that goes meanwhile gives ErrLost: the
// command may have been carried out all the same. No limit lets it take as long as it must.
func (c *conn) run(ctx context.Context, limit time.Duration, command string, input io.Reader) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	running, stop := context.WithCancel(ctx)
	defer stop()
	var out, complaint answer
	ended := make(chan error, 1)
	// A tablet that sleeps does not even answer that a command may begin, so that is waited for
	// here as well, where it can be called off.
	go func() {
		session, err := c.client.NewSession()
		if err != nil {
			ended <- application.ErrLost
			return
		}
		context.AfterFunc(running, func() { _ = session.Close() })
		session.Stdin, session.Stdout, session.Stderr = input, &out, &complaint
		ended <- session.Run(command)
	}()
	var late <-chan time.Time
	if limit > 0 {
		timer := time.NewTimer(limit)
		defer timer.Stop()
		late = timer.C
	}
	var err error
	select {
	case err = <-ended:
	case <-ctx.Done():
		return "", ctx.Err()
	case <-late:
		return "", application.ErrTimedOut
	}
	var exit *ssh.ExitError
	switch {
	case err == nil && out.cut:
		return "", errAnswerTooLong
	case err == nil:
		return out.String(), nil
	case errors.As(err, &exit):
		return "", failed{status: exit.ExitStatus(), said: strings.TrimSpace(complaint.String())}
	}
	return "", application.ErrLost
}

// answer keeps what the tablet sends, up to a length. The buffer is not embedded: its own way
// of reading everything would go round the limit.
type answer struct {
	kept bytes.Buffer
	cut  bool
}

func (a *answer) String() string { return a.kept.String() }

func (a *answer) Write(p []byte) (int, error) {
	if room := maxAnswer - a.kept.Len(); len(p) > room {
		a.cut = true
		a.kept.Write(p[:room])
		return len(p), nil
	}
	return a.kept.Write(p)
}
