package tablet

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

// server stands in for a tablet's SSH. It carries out each command with a real shell, on a
// folder laid out as a tablet is, where systemd and the interface are small scripts.
type server struct {
	t      *testing.T
	root   string // the folder, as this computer names it
	shell  string
	signer ssh.Signer

	mu       sync.Mutex
	password string
	lines    map[net.Conn]bool
	tried    []string // each login that was tried, by its kind
	named    int      // how often anybody gave a user's name
	mute     bool     // it accepts a line and says nothing
	deaf     bool     // it is connected and answers no more
	commands []string
}

// bash finds the shell: on Windows the one that Git brings, since the first on the path may
// be another system's.
func bash(t *testing.T) string {
	t.Helper()
	if runtime.GOOS != "windows" {
		return "/bin/bash"
	}
	out, err := exec.Command("git", "--exec-path").Output()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(strings.TrimSpace(string(out)), "..", "..", "..", "usr", "bin", "bash.exe")
}

// inShell names a path as the shell does: C:\a is /c/a there.
func inShell(path string) string {
	path = filepath.ToSlash(path)
	if drive, rest, ok := strings.Cut(path, ":"); ok {
		return "/" + strings.ToLower(drive) + rest
	}
	return path
}

func newSecret(t *testing.T) ed25519.PrivateKey {
	t.Helper()
	_, secret, err := ed25519.GenerateKey(rand.Reader)
	must(t, err)
	return secret
}

func newSigner(t *testing.T) ssh.Signer {
	t.Helper()
	signer, err := ssh.NewSignerFromKey(newSecret(t))
	must(t, err)
	return signer
}

func (s *server) identity() string { return ssh.FingerprintSHA256(s.signer.PublicKey()) }

// accept greets one line. A real tablet says a word before the SSH greeting.
func (s *server) accept(line net.Conn) {
	defer func() { _ = line.Close() }()
	s.mu.Lock()
	mute := s.mute
	s.lines[line] = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.lines, line)
	}()
	if mute {
		_, _ = io.Copy(io.Discard, line)
		return
	}
	if _, err := io.WriteString(line, "unlocked\r\n"); err != nil {
		return
	}
	config := &ssh.ServerConfig{
		PasswordCallback: func(_ ssh.ConnMetadata, given []byte) (*ssh.Permissions, error) {
			return s.judge("password", string(given) == s.password)
		},
		PublicKeyCallback: func(_ ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
			kept, _ := os.ReadFile(filepath.Join(s.root, "home", ".ssh", "authorized_keys"))
			line := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(key)))
			return s.judge("key", strings.Contains(string(kept), line))
		},
	}
	// Called for every try, also the one with no proof that only gives a user's name.
	config.AuthLogCallback = func(ssh.ConnMetadata, string, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.named++
	}
	config.AddHostKey(s.signer)
	wire, channels, requests, err := ssh.NewServerConn(line, config)
	if err != nil {
		return
	}
	go func() {
		for r := range requests {
			if r.WantReply && !s.isDeaf() {
				_ = r.Reply(false, nil)
			}
		}
	}()
	for asked := range channels {
		if s.isDeaf() {
			continue
		}
		channel, wants, err := asked.Accept()
		if err != nil {
			break
		}
		go s.session(channel, wants)
	}
	_ = wire.Wait()
}

// isDeaf tells whether it leaves whatever it is asked without an answer, as a tablet asleep does.
func (s *server) isDeaf() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.deaf
}

func (s *server) judge(how string, right bool) (*ssh.Permissions, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tried = append(s.tried, how)
	if !right {
		return nil, errors.New("not accepted")
	}
	return nil, nil
}

// session runs one command. Like the tablet it lets the command finish when its line goes.
func (s *server) session(channel ssh.Channel, wants <-chan *ssh.Request) {
	defer func() { _ = channel.Close() }()
	for r := range wants {
		var what struct{ Command string }
		if r.Type != "exec" || ssh.Unmarshal(r.Payload, &what) != nil {
			_ = r.Reply(false, nil)
			continue
		}
		// Noted before it is answered: a test may count the commands as soon as the answer is there.
		s.mu.Lock()
		s.commands = append(s.commands, what.Command)
		s.mu.Unlock()
		_ = r.Reply(true, nil)
		command := exec.Command(s.shell, "-c", what.Command)
		command.Dir = s.root
		command.Env = append(os.Environ(), "FAKE="+inShell(s.root), "PATH="+inShell(filepath.Join(s.root, "bin"))+":/usr/bin:/bin")
		command.Stdout, command.Stderr = channel, channel.Stderr()
		// A pipe of its own: waiting must not hang on input that never comes.
		input, err := command.StdinPipe()
		if err == nil {
			err = command.Start()
		}
		if err != nil {
			return
		}
		go func() {
			_, _ = io.Copy(input, channel)
			_ = input.Close()
		}()
		status := 0
		var exit *exec.ExitError
		if err := command.Wait(); errors.As(err, &exit) {
			status = exit.ExitCode()
		}
		_, _ = channel.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{uint32(status)}))
		return
	}
}

// cut ends every line at once.
func (s *server) cut() {
	s.mu.Lock()
	defer s.mu.Unlock()
	for line := range s.lines {
		_ = line.Close()
	}
}

func (s *server) set(change func(s *server)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	change(s)
}

func (s *server) logins() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.tried...)
}

// listen leads every address to the server.
func (s *server) listen() func(context.Context, string, time.Duration) (net.Conn, error) {
	s.t.Helper()
	door, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		s.t.Fatal(err)
	}
	s.t.Cleanup(func() { _ = door.Close(); s.cut() })
	go func() {
		for {
			line, err := door.Accept()
			if err != nil {
				return
			}
			go s.accept(line)
		}
	}()
	return func(ctx context.Context, _ string, patience time.Duration) (net.Conn, error) {
		return (&net.Dialer{Timeout: patience}).DialContext(ctx, "tcp", door.Addr().String())
	}
}
