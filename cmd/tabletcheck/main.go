// Command tabletcheck reads what InkFoundry needs to know from a real tablet and prints it.
// It is for development: it proves the commands on the tablet's own shell. It changes nothing
// there; the tablet is only held awake while it is asked.
//
//	go run ./cmd/tabletcheck -key <a private key that the tablet knows>
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"inkfoundry/internal/application"
	"inkfoundry/internal/domain"
	"inkfoundry/internal/infrastructure/tablet"
)

// patience is how long the whole check may take.
const patience = 2 * time.Minute

type printed struct{}

func (printed) Line(words string) { fmt.Println("log:", words) }

func main() {
	address := flag.String("address", domain.CableAddress, "where the tablet is")
	key := flag.String("key", "", "the file of a private key that the tablet knows")
	flag.Parse()
	if err := check(*address, *key); err != nil {
		fmt.Fprintln(os.Stderr, "tabletcheck:", err)
		os.Exit(1)
	}
}

func check(address, keyFile string) error {
	ctx, stop := context.WithTimeout(context.Background(), patience)
	defer stop()
	dialer := tablet.NewDialer(printed{})
	identity, err := dialer.Identity(ctx, address)
	if err != nil {
		return fmt.Errorf("read the identity: %w", err)
	}
	fmt.Println("the tablet answers and shows an identity")
	secret, err := os.ReadFile(keyFile)
	if err != nil {
		return fmt.Errorf("read the key: %w", err)
	}
	t, err := dialer.WithKey(ctx, address, identity, application.Key{Private: secret})
	if err != nil {
		return fmt.Errorf("log in: %w", err)
	}
	defer t.Close()
	failed := 0
	for _, one := range questions(ctx, t) {
		began := time.Now()
		answer, err := one.ask()
		if err != nil {
			failed++
			answer = "FAILED: " + err.Error()
		}
		fmt.Printf("%-12s %6d ms  %v\n", one.name, time.Since(began).Milliseconds(), answer)
	}
	if failed > 0 {
		return fmt.Errorf("%d questions had no answer", failed)
	}
	return nil
}

type question struct {
	name string
	ask  func() (any, error)
}

// put makes a question of one of the tablet's readers.
func put[T any](ctx context.Context, name string, read func(context.Context) (T, error)) question {
	return question{name, func() (any, error) { return read(ctx) }}
}

func questions(ctx context.Context, t application.Tablet) []question {
	asked := []question{
		put(ctx, "model", t.Model), put(ctx, "software", t.Software), put(ctx, "free bytes", t.FreeRoom),
		{"Wi-Fi", func() (any, error) {
			said, err := t.WiFiAddress(ctx)
			_, found := domain.ReadAddress(said)
			return fmt.Sprintf("an address was found: %v", found), err
		}},
		put(ctx, "preparation", t.Preparation), put(ctx, "interface", t.Interface),
	}
	apps, err := t.Installed(ctx)
	asked = append(asked, question{"apps", func() (any, error) { return apps, err }})
	for id := range apps {
		if !domain.IsID(id) {
			continue
		}
		asked = append(asked, question{id, func() (any, error) {
			open, err := t.Open(ctx, id)
			if err != nil {
				return nil, err
			}
			settings, err := t.HasSettings(ctx, id)
			if err != nil {
				return nil, err
			}
			held, err := t.Held(ctx, id)
			return fmt.Sprintf("open: %v, has settings: %v, files waiting: %d", open, settings, len(held)), err
		}})
	}
	return asked
}
