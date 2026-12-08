//go:build postgres

package branchkri

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestIsolatedCycleCreationPinsRevisionAndRejectsDuplicates(t *testing.T) {
	url := os.Getenv("CLEARSIGHT_BRANCH_KRI_TEST_DATABASE")
	if url == "" {
		t.Skip("isolated branch KRI database not configured")
	}
	config, err := pgx.ParseConfig(url)
	if err != nil || config.Database != "clearsight_risk_losses_20261203" {
		t.Fatal("expected isolated branch KRI database")
	}
	ctx := context.Background()
	connection, err := pgx.ConnectConfig(ctx, config)
	if err != nil {
		t.Fatal("could not connect to isolated PostgreSQL")
	}
	defer connection.Close(ctx)
	tx, err := connection.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	migration, err := os.ReadFile("../../migrations/000158_branch_kri_assignments.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	ddl := strings.TrimSuffix(strings.TrimPrefix(strings.TrimSpace(string(migration)), "BEGIN;"), "COMMIT;")
	if _, err := tx.Exec(ctx, ddl); err != nil {
		t.Fatal(err)
	}
	const branch = "01a23b39-3e37-7cf7-aa15-c802902949d3"
	const form = "01a2516f-0051-7581-aa92-1d16a58bb214"
	var scope Scope
	var reviewer string
	if err := tx.QueryRow(ctx, `SELECT tenant_id::text,legal_entity_id::text,created_by::text,approved_by::text
        FROM monitoring_form_templates WHERE id::text=$1 AND version=3`, form).
		Scan(&scope.TenantID, &scope.LegalEntityID, &scope.ActorID, &reviewer); err != nil {
		t.Fatal(err)
	}
	input := CycleInput{Name: "Synthetic cycle integration", ReportingMonth: "2026-11", SubmissionDeadline: "2026-12-14",
		FormID: form, FormVersion: 3, Assignments: []Assignment{{BranchID: branch, RespondentID: scope.ActorID, ReviewerID: reviewer}}}
	cycle, err := createInTx(ctx, tx, scope, input)
	if err != nil || cycle.ID == "" || len(cycle.ReturnIDs) != 1 {
		t.Fatalf("cycle creation: %+v %v", cycle, err)
	}
	var version int64
	var eventCount int
	if err := tx.QueryRow(ctx, `SELECT c.form_template_version,
        (SELECT count(*) FROM outbox_events WHERE aggregate_id=c.id AND event_type='BRANCH_KRI_CYCLE_CREATED')
        FROM branch_kri_cycles c WHERE c.id::text=$1`, cycle.ID).Scan(&version, &eventCount); err != nil {
		t.Fatal(err)
	}
	if version != 3 || eventCount != 1 {
		t.Fatalf("version %d, outbox events %d", version, eventCount)
	}
	duplicateTx, err := tx.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = createInTx(ctx, duplicateTx, scope, input)
	if !errors.Is(err, ErrDuplicate) {
		t.Fatalf("duplicate: %v", err)
	}
	if err := duplicateTx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	var cycles int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM branch_kri_cycles`).Scan(&cycles); err != nil || cycles != 1 {
		t.Fatalf("expected one saved cycle after duplicate rollback, got %d: %v", cycles, err)
	}
}
