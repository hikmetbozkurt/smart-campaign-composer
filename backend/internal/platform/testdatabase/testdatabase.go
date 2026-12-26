// Package testdatabase gives every test its own empty PostgreSQL database.
package testdatabase

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

const serverVariable = "TEST_DATABASE_URL"

// Create makes an empty database, removes it after the test and returns its address.
func Create(t *testing.T) string {
	t.Helper()
	serverURL := os.Getenv(serverVariable)
	if serverURL == "" {
		t.Fatalf("%s is not set; run the tests with make test", serverVariable)
	}
	databaseURL, err := url.Parse(serverURL)
	if err != nil {
		t.Fatalf("parse %s: %v", serverVariable, err)
	}
	databaseName := "test_" + strings.ToLower(rand.Text())
	execute(t, serverURL, "CREATE DATABASE "+databaseName)
	t.Cleanup(func() { execute(t, serverURL, "DROP DATABASE "+databaseName+" WITH (FORCE)") })
	databaseURL.Path = "/" + databaseName
	return databaseURL.String()
}

func execute(t *testing.T, serverURL, statement string) {
	t.Helper()
	// Not t.Context(): it is already cancelled while the test cleans up.
	ctx := context.Background()
	connection, err := pgx.Connect(ctx, serverURL)
	if err != nil {
		t.Fatalf("connect to the test server: %v", err)
	}
	defer connection.Close(ctx)
	if _, err := connection.Exec(ctx, statement); err != nil {
		t.Fatalf("%s: %v", statement, err)
	}
}
