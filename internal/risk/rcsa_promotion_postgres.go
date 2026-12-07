//go:build postgres

package risk

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
)

// PromoteRCSAResidual writes the approved rating and risk history in the
// caller's cycle completion transaction.
func PromoteRCSAResidual(ctx context.Context, tx pgx.Tx, scope Scope, riskID string, version int64, likelihood, impact int, cycleID, responseID, matterID, actor string, at time.Time) error {
	current, err := scanRisk(tx.QueryRow(ctx, riskReadSQL(true), scope.TenantID, scope.LegalEntityID, riskID))
	if err != nil {
		return err
	}
	if current.Version != version || current.Status != StatusActive {
		return ErrVersionConflict
	}
	if likelihood < 1 || likelihood > 5 || impact < 1 || impact > 5 {
		return ErrInvalid
	}
	dimensions, err := json.Marshal(map[string]int{"likelihood": likelihood, "impact": impact})
	if err != nil {
		return err
	}
	basis, err := json.Marshal([]map[string]string{{"rcsa_cycle_id": cycleID, "response_revision_id": responseID, "challenge_matter_id": matterID}})
	if err != nil {
		return err
	}
	id, err := newID()
	if err != nil {
		return err
	}
	assessment := Assessment{ID: id, RiskID: riskID, RiskVersion: version + 1, Kind: AssessmentResidual,
		MethodCode: "QUAL-5X5", MethodVersion: "v1", Dimensions: dimensions, Assumptions: json.RawMessage("{}"),
		EvidenceReferences: basis, AppetitePosition: AppetiteUnknown, AssessedBy: actor, AssessedAt: at, CreatedAt: at}
	event, err := riskEventWithVersion(current, version+1, EventRiskAssessed, actor, assessment, at)
	if err != nil {
		return err
	}
	_, _, err = addAssessmentInTx(ctx, tx, current, version, assessment, event)
	return err
}
