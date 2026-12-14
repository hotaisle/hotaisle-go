// Command email waits for browser approval and lists the authenticated user's teams.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/hotaisle/hotaisle-go"
)

func run() (err error) {
	email := os.Getenv("HOTAISLE_EMAIL")
	if email == "" {
		return errors.New("set HOTAISLE_EMAIL")
	}
	client, err := hotaisle.NewClient()
	if err != nil {
		return err
	}
	client.SetTimeout(30 * time.Second)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	login, err := client.BeginEmailLogin(ctx, email)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(
		os.Stdout, "Compare request code %s on the emailed page, then approve only this sign-in.\n",
		login.Fingerprint(),
	); err != nil {
		return err
	}
	for {
		approved, err := login.Wait(ctx)
		if err != nil {
			return err
		}
		if approved {
			break
		}
	}
	session, err := login.Complete(ctx)
	if err != nil {
		return err
	}
	defer func() {
		logoutCtx, logoutCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer logoutCancel()
		if logoutErr := session.End(logoutCtx); err == nil {
			err = logoutErr
		}
	}()
	teams, err := session.ListTeams(ctx)
	if err != nil {
		return err
	}
	for _, team := range teams {
		if _, err := fmt.Fprintln(os.Stdout, team.Handle); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
