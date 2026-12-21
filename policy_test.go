package main

import (
	"context"
	"testing"
)

func TestMissingAuthIsBlocked(t *testing.T) {
	e := &DefaultPolicyEngine{}
	d := e.Evaluate(context.Background(), PolicyRequest{
		OrganisationID: 1,
		AISystemID:     1,
		Prompt:         "hello",
		HasAuthHeader:  false,
	})
	if d.Action != ActionBlock || d.Rule != "missing_auth" {
		t.Fatalf("expected block/missing_auth, got %+v", d)
	}
}

func TestMissingAuthBlockedEvenWithSensitiveData(t *testing.T) {
	e := &DefaultPolicyEngine{}
	d := e.Evaluate(context.Background(), PolicyRequest{
		OrganisationID: 1,
		AISystemID:     1,
		Prompt:         "my email is test@example.no",
		HasAuthHeader:  false,
	})
	if d.Action != ActionBlock || d.Rule != "missing_auth" {
		t.Fatalf("auth must be checked first, got %+v", d)
	}
}
