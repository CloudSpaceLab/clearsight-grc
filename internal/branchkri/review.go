package branchkri

import (
	"context"
	"encoding/json"
	"time"
)

type ReviewRepository interface {
	Advance(context.Context, Scope, string, ReturnCommand) (Return, error)
	ReviewHistory(context.Context, Scope, string, string) ([]ReviewEntry, error)
}

type ReviewEntry struct {
	ActorID      string          `json:"actor_id"`
	Context      ReturnContext   `json:"context"`
	Version      int64           `json:"version"`
	Action       ReturnAction    `json:"action"`
	ActorName    string          `json:"actor_name"`
	ResponseID   string          `json:"response_id"`
	Reason       string          `json:"reason"`
	OccurredAt   time.Time       `json:"occurred_at"`
	Observations json.RawMessage `json:"observations,omitempty"`
}
