package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"sorak/commands"
)

func TestDemoModeFlagAndResetGuard(t *testing.T) {
	t.Setenv("DEMO_RESET", "false")
	if commands.IsDemoEnabled() {
		t.Fatal("expected IsDemoEnabled to be false")
	}

	cmd := &commands.DemoReset{}
	if err := cmd.Run(context.Background(), nil); err == nil {
		t.Fatal("expected demo:reset to refuse when DEMO_RESET=false")
	}

	c := testClient(t)
	res := c.GetJSON("/api/public/profile")
	res.AssertOK()
	var payload struct {
		Demo        bool `json:"demo"`
		SampleCodes []struct {
			Code   string `json:"code"`
			Status string `json:"status"`
		} `json:"sample_codes"`
	}
	if err := json.Unmarshal([]byte(res.Body), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Demo || len(payload.SampleCodes) > 0 {
		t.Fatal("expected demo=false and empty sample_codes when DEMO_RESET=false")
	}

	t.Setenv("DEMO_RESET", "true")
	if !commands.IsDemoEnabled() {
		t.Fatal("expected IsDemoEnabled to be true")
	}
	res = c.GetJSON("/api/public/profile")
	res.AssertOK()
	if err := json.Unmarshal([]byte(res.Body), &payload); err != nil {
		t.Fatal(err)
	}
	if !payload.Demo || len(payload.SampleCodes) == 0 {
		t.Fatalf("expected demo=true and sample_codes, got %+v", payload)
	}

	for _, sample := range payload.SampleCodes {
		c.GetJSON("/api/public/orders?q=" + url.QueryEscape(sample.Code)).AssertStatus(http.StatusOK)
	}
	// Also verify ticket code lookup (TIX-...)
	c.GetJSON("/api/public/orders?q=TIX-260101A").AssertStatus(http.StatusOK)
}
