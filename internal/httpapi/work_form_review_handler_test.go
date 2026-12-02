package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/CloudSpaceLab/clearsight-grc/internal/commandauth"
	"github.com/CloudSpaceLab/clearsight-grc/internal/identity"
)

func TestActorFormReviewsClearsAfterExactReviewerApproves(t *testing.T) {
	programs, _, _, service, form, _, resolver := monitoringFormAuthorityFixture(t)
	guard, err := commandauth.New(resolver, commandauth.ModeEnforce, slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	service.ConfigureCommandGuard(guard)
	handler := func(principal string) http.Handler {
		return New(Dependencies{
			Logger:     slog.New(slog.NewTextHandler(io.Discard, nil)),
			Identity:   identity.NewDevelopmentAuthenticator("bank", principal, "entity-a"),
			Monitoring: service, Continuity: programs, Authority: resolver, CommandGuard: guard,
		})
	}
	queue := func(actor string) []workReviewItem {
		t.Helper()
		response := httptest.NewRecorder()
		handler(actor).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/work/form-reviews", nil))
		var body struct {
			Items []workReviewItem
			Scope map[string]string
		}
		if err := json.Unmarshal(response.Body.Bytes(), &body); response.Code != http.StatusOK ||
			err != nil || body.Scope["principal_id"] != actor || body.Scope["legal_entity_id"] != "entity-a" {
			t.Fatalf("queue response: %d %s (%v)", response.Code, response.Body, err)
		}
		return body.Items
	}

	if items := queue("maker-a"); len(items) != 0 {
		t.Fatalf("maker review queue: %+v", items)
	}
	if items := queue("reviewer-delegate"); len(items) != 1 || items[0].ID != form.ID || items[0].Version != form.Version {
		t.Fatalf("delegate review queue: %+v", items)
	}
	response := httptest.NewRecorder()
	handler("reviewer-delegate").ServeHTTP(response, httptest.NewRequest(http.MethodPost,
		"/api/v1/forms/templates/"+form.ID+"/transition", bytes.NewBufferString(`{"expected_version":2,"to":"ACTIVE"}`)))
	if response.Code != http.StatusOK {
		t.Fatalf("approval: %d %s", response.Code, response.Body)
	}
	if items := queue("reviewer-delegate"); len(items) != 0 {
		t.Fatalf("queue after approval: %+v", items)
	}
	if items := queue("reviewer-form-b"); len(items) != 1 || items[0].ID != "form-b" {
		t.Fatalf("independent review queue: %+v", items)
	}
}
