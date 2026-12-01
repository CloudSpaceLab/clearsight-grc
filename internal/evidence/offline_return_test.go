//go:build postgres

package evidence

import (
	"encoding/json"
	"testing"
	"time"
)

func TestOfflineResponseIdentityAndDeclaration(t *testing.T) {
	now := time.Now().UTC()
	value := OfflineResponse{PackageID: "package", RecipientID: "recipient", FormRevision: 3}
	value.Confirmation.Name = "Vendor contact"
	value.Confirmation.Acknowledged = true
	value.Confirmation.SubmittedAt = now
	raw, _ := json.Marshal(value)
	if _, err := validateOfflineResponse(raw, "package", "recipient", 3, "Vendor contact", now); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name, pkg, recipient string
		revision             int64
	}{
		{"wrong package", "other", "recipient", 3}, {"wrong recipient", "package", "other", 3}, {"wrong revision", "package", "recipient", 4},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := validateOfflineResponse(raw, test.pkg, test.recipient, test.revision, "Vendor contact", now); err == nil {
				t.Fatal("accepted mismatched response")
			}
		})
	}
	value.Confirmation.Acknowledged = false
	raw, _ = json.Marshal(value)
	if _, err := validateOfflineResponse(raw, "package", "recipient", 3, "Vendor contact", now); err == nil {
		t.Fatal("accepted missing declaration")
	}
}
