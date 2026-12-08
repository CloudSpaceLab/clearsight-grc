//go:build postgres

package branchkri

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"testing"
)

func TestSavedStagingReturnRead(t *testing.T) {
	connection := os.Getenv("CLEARSIGHT_BRANCH_KRI_TEST_DATABASE")
	if connection == "" {
		t.Skip("isolated staging database required")
	}
	config, err := pgxpool.ParseConfig(connection)
	if err != nil || config.ConnConfig.Database != "clearsight_risk_losses_20261203" {
		t.Fatal("unexpected database")
	}
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	items, err := NewPostgresRepository(pool).ListReturns(context.Background(), Scope{
		TenantID: "00000000-0000-4000-8000-000000000001", LegalEntityID: "00000000-0000-4000-8000-000000000002",
		ActorID: "00000000-0000-4000-8000-000000000107",
	}, "01a23b39-3e37-7cf7-aa15-c802902949d3", "01a254a8-6cb3-7daf-b697-1b35a6416632")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Expected == nil {
		t.Fatal("missing return coverage")
	}
}
