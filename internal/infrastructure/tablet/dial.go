// Package tablet reaches a reMarkable Paper Pro over SSH and carries out what the
// application asks of it with the tablet's own shell.
package tablet

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"

	"inkfoundry/internal/application"
)

const (
	sshPort = "22"
	user    = "root"
	// lookFor is how long an address may take to be reached when it is only asked who it
	// is, so that a whole network can be asked; reachFor is for a tablet that is expected.
	lookFor  = 2 * time.Second
	reachFor = 5 * time.Second
	// greetFor is how long the two may take to agree on a connection.
	greetFor = 10 * time.Second
)

// hostKeys is the order in which a device is asked for its identity. It is fixed, so the
// same device shows the same one each time.
func hostKeys() []string {
	return []string{ssh.KeyAlgoED25519, ssh.KeyAlgoECDSA256, ssh.KeyAlgoRSASHA256, ssh.KeyAlgoRSASHA512}
}

// Dialer opens connections to tablets.
type Dialer struct {
	log    application.Log
	layout layout
	pulse  pulse
	// reach opens a line to an address. Tests lead every address to a server of their own,
	// so none of them can touch a tablet that happens to be on the cable.
	reach func(ctx context.Context, address string, patience time.Duration) (net.Conn, error)
}

// NewDialer makes one that reports to a log.
func NewDialer(log application.Log) *Dialer {
	return &Dialer{log: log, layout: paperPro(), pulse: steady(), reach: reach}
}

func reach(ctx context.Context, address string, patience time.Duration) (net.Conn, error) {
	return (&net.Dialer{Timeout: patience}).DialContext(ctx, "tcp", net.JoinHostPort(address, sshPort))
}

// errSeen ends a greeting that was only to see the device's identity.
var errSeen = errors.New("the identity was seen")

// Identity reads a device's host key and leaves before saying who is asking.
func (d *Dialer) Identity(ctx context.Context, address string) (string, error) {
	var shown string
	_, err := d.greet(ctx, address, lookFor, nil, func(identity string) error {
		shown = identity
		return errSeen
	})
	if shown == "" {
		return "", err
	}
	return shown, nil
}

// WithKey logs in with this computer's key.
func (d *Dialer) WithKey(ctx context.Context, address, identity string, key application.Key) (application.Tablet, error) {
	signer, err := ssh.ParsePrivateKey(key.Private)
	if err != nil {
		return nil, fmt.Errorf("read this computer's key: %w", err)
	}
	return d.login(ctx, address, identity, ssh.PublicKeys(signer))
}

// WithPassword logs in with the tablet's password, which goes nowhere else.
func (d *Dialer) WithPassword(ctx context.Context, address, identity, password string) (application.Tablet, error) {
	return d.login(ctx, address, identity, ssh.Password(password))
}

func (d *Dialer) login(ctx context.Context, address, identity string, proof ssh.AuthMethod) (application.Tablet, error) {
	client, err := d.greet(ctx, address, reachFor, proof, func(shown string) error {
		if shown != identity {
			return application.ErrStranger
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	// It can fall asleep before the pulse that would notice has begun.
	beginning, done := context.WithTimeout(ctx, greetFor)
	defer done()
	unwatch := context.AfterFunc(beginning, func() { _ = client.Close() })
	c, err := newConn(client, d)
	if unwatch() && err == nil {
		return c, nil
	}
	_ = client.Close()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return nil, application.ErrLost
}

// greet connects and logs in. meet sees the device's identity before anything is sent to it
// and may refuse it. With no proof nobody is logged in.
func (d *Dialer) greet(ctx context.Context, address string, patience time.Duration, proof ssh.AuthMethod, meet func(identity string) error) (*ssh.Client, error) {
	line, err := d.reach(ctx, address, patience)
	if err != nil {
		return nil, noAnswer(ctx)
	}
	// A device can accept a connection and then say nothing.
	_ = line.SetDeadline(time.Now().Add(greetFor))
	unwatch := context.AfterFunc(ctx, func() { _ = line.Close() })
	var refusal error
	met := false
	config := &ssh.ClientConfig{
		User: user, HostKeyAlgorithms: hostKeys(),
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			refusal = meet(ssh.FingerprintSHA256(key))
			met = refusal == nil
			return refusal
		},
	}
	if proof != nil {
		config.Auth = []ssh.AuthMethod{proof}
	}
	wire, channels, requests, err := ssh.NewClientConn(line, address, config)
	if !unwatch() && err == nil {
		_ = wire.Close()
		return nil, ctx.Err()
	}
	switch {
	case err == nil:
		_ = line.SetDeadline(time.Time{})
		return ssh.NewClient(wire, channels, requests), nil
	case refusal != nil:
		return nil, refusal
	case met && notAccepted(err):
		return nil, application.ErrRefused
	}
	_ = line.Close()
	return nil, noAnswer(ctx)
}

func noAnswer(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return application.ErrNoAnswer
}

// notAccepted tells a login that was turned down from a connection that failed. The library
// has no error of its own for it, so its words are read; a test holds them to it.
func notAccepted(err error) bool { return strings.Contains(err.Error(), "unable to authenticate") }
