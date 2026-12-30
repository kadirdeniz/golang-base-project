//go:build integration

package database_test

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/kadirdeniz/golang-base-project/test/postgres"
)

var server *postgres.Server

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	started, stop, err := postgres.Start(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	defer stop()

	server = started

	return m.Run()
}
