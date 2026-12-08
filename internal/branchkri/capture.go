package branchkri

import (
	"context"
	"time"
)

type Capture struct {
	Context        ReturnContext
	ContextVersion int64
	BranchID       string
	FormID         string
	FormVersion    int64
	ReturnVersion  int64
	Deadline       time.Time
}

type CaptureReader interface {
	Capture(context.Context, Scope, string) (Capture, error)
}
