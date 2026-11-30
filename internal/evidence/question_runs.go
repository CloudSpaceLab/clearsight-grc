package evidence

import (
	"context"

	"errors"
	"github.com/CloudSpaceLab/clearsight-grc/internal/identity"
	"github.com/CloudSpaceLab/clearsight-grc/internal/platform/id"
	"time"
)

type QuestionRun struct {
	ID       string           `json:"id"`
	FormID   string           `json:"form_id"`
	FormName string           `json:"form_name"`
	Revision int64            `json:"revision"`
	Field    string           `json:"field"`
	Label    string           `json:"label"`
	Time     time.Time        `json:"time"`
	Result   SourceResolution `json:"result"`
}
type questionRunRepository interface {
	saveQuestionRun(context.Context, identity.Actor, QuestionRun) error
	listQuestionRuns(context.Context, identity.Actor) ([]QuestionRun, error)
}

func (s *Service) runScope(ctx context.Context) (identity.Actor, questionRunRepository, error) {
	actor, err := identity.Require(ctx)
	repo, ok := s.repo.(questionRunRepository)
	if err != nil || !ok || actor.PrincipalID == "" || actor.TenantID == "" || actor.LegalEntityID == "" || actor.LegalEntityID == "*" {
		return actor, nil, errors.New("question run scope unavailable")
	}
	return actor, repo, nil
}
func (s *Service) SaveQuestionRun(ctx context.Context, run QuestionRun) error {
	actor, repo, err := s.runScope(ctx)
	if err != nil {
		return err
	}
	run.ID, err = id.NewUUIDv7()
	if err != nil {
		return err
	}
	run.Time = s.now().UTC()
	run.Result.Value = nil
	run.Result.Records = nil
	return repo.saveQuestionRun(ctx, actor, run)
}
func (s *Service) ListQuestionRuns(ctx context.Context) ([]QuestionRun, error) {
	actor, repo, err := s.runScope(ctx)
	if err != nil {
		return nil, err
	}
	return repo.listQuestionRuns(ctx, actor)
}

type runScopeKey struct{ tenant, entity, principal string }

func (r *MemoryRepository) saveQuestionRun(_ context.Context, a identity.Actor, run QuestionRun) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.questionRuns == nil {
		r.questionRuns = make(map[runScopeKey][]QuestionRun)
	}
	key := runScopeKey{a.TenantID, a.LegalEntityID, a.PrincipalID}
	r.questionRuns[key] = append(r.questionRuns[key], run)
	return nil
}
func (r *MemoryRepository) listQuestionRuns(_ context.Context, a identity.Actor) ([]QuestionRun, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rows := r.questionRuns[runScopeKey{a.TenantID, a.LegalEntityID, a.PrincipalID}]
	out := []QuestionRun{}
	for i := len(rows) - 1; i >= 0 && len(out) < 100; i-- {
		out = append(out, rows[i])
	}
	return out, nil
}
