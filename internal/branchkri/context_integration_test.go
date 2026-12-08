//go:build postgres

package branchkri

import (
	"context"
	"encoding/json"
	"github.com/CloudSpaceLab/clearsight-grc/internal/formcontract"
	"github.com/jackc/pgx/v5"
	"os"
	"testing"
)

func TestSavedContextPolicy(t *testing.T) {
	url := os.Getenv("CLEARSIGHT_BRANCH_KRI_TEST_DATABASE")
	if url == "" {
		t.Skip("isolated database required")
	}
	config, err := pgx.ParseConfig(url)
	if err != nil || config.Database != "clearsight_risk_losses_20261203" {
		t.Fatal("unexpected database")
	}
	conn, err := pgx.ConnectConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(context.Background())
	var fields, sections, profile, answers, payload []byte
	err = conn.QueryRow(context.Background(), `
 SELECT q.fields,q.sections,q.score_profile,d.answers,a.draft_context
 FROM branch_kri_returns a JOIN capture_requests q ON q.subject_id=a.id::text AND q.subject_type='BRANCH_KRI_RETURN'
 JOIN capture_response_drafts d ON d.request_id=q.id AND d.principal_id=a.respondent_principal_id
 WHERE a.id='01a254bc-cc6a-71cf-9042-c0c55d37a330'
 ORDER BY d.updated_at DESC LIMIT 1`).Scan(&fields, &sections, &profile, &answers, &payload)
	if err != nil {
		t.Fatal(err)
	}
	c := formcontract.Contract{ScoringMode: formcontract.ScoringRisk}
	a := map[string]formcontract.AnswerValue{}
	var details ReturnContext
	json.Unmarshal(fields, &c.Fields)
	json.Unmarshal(sections, &c.Sections)
	json.Unmarshal(profile, &c.ScoreProfile)
	json.Unmarshal(answers, &a)
	json.Unmarshal(payload, &details)
	if details.Validate() != nil || details.Source == "" || details.Remarks == "" {
		t.Fatal("missing common context")
	}
	result, err := formcontract.EvaluateScoreProfile(*c.ScoreProfile, c, a)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range result.ContributionResults {
		if item.Points == 100 {
			d := details.Details[item.ID]
			if d.Summary == "" || d.Impact == "" || d.Owner == "" || d.Due == "" || d.Action == "" {
				t.Errorf("incomplete exception context for %s", item.ID)
			}
		}
	}
}
