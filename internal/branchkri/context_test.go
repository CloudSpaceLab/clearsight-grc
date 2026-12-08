package branchkri

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestContextPreservesQuestionSourcesAndAdditionalContext(t *testing.T) {
	c := ReturnContext{Source: "common", Sources: map[string]string{"powerHours": "source-log"}, Details: map[string]ExceptionDetail{"powerHours": {Context: "Four teller terminals affected"}}}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	raw, err := encodeContext(c)
	if err != nil {
		t.Fatal(err)
	}
	var restored ReturnContext
	if err = json.Unmarshal(raw, &restored); err != nil {
		t.Fatal(err)
	}
	if restored.Sources["powerHours"] != "source-log" || restored.Details["powerHours"].Context != "Four teller terminals affected" {
		t.Fatal("context lost")
	}
	c.Sources["powerHours"] = strings.Repeat("x", 1001)
	if c.Validate() == nil {
		t.Fatal("unbounded source accepted")
	}
	c.Sources = nil
	c.Details["powerHours"] = ExceptionDetail{Context: strings.Repeat("x", 4001)}
	if c.Validate() == nil {
		t.Fatal("unbounded context accepted")
	}
}
