// Command apikey lists teams using an existing API key.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/hotaisle/hotaisle-go"
	"github.com/hotaisle/hotaisle-go/api"
)

func run() (err error) {
	token := os.Getenv("HOTAISLE_API_KEY")
	if token == "" {
		return errors.New("set HOTAISLE_API_KEY")
	}
	client, err := hotaisle.NewClient()
	if err != nil {
		return err
	}
	client.SetTimeout(30 * time.Second)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	session, err := client.AuthenticateAPIKey(ctx, api.APIToken(token))
	if err != nil {
		return err
	}
	defer func() {
		if endErr := session.End(ctx); err == nil {
			err = endErr
		}
	}() // API-key sessions do not revoke the key.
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
