package periods

import (
	"context"
	"errors"
	"testing"
)

// covers: FIN-56, FIN-57
func TestReopenRequiresAdminRole(t *testing.T) {
	svc := &Service{}
	for _, role := range []string{"", "viewer", "approver", "admin "} {
		actor := Actor{Type: "human", ID: "user-1", Role: role}
		if _, err := svc.Reopen(context.Background(), "period-1", actor, "fix cutoff"); !errors.Is(err, ErrAdminRequired) {
			t.Errorf("Reopen with role %q error = %v, want ErrAdminRequired", role, err)
		}
	}
}

// covers: FIN-56, FIN-57
func TestReopenRequiresHumanActor(t *testing.T) {
	svc := &Service{}
	for _, actor := range []Actor{
		{Type: "system", ID: "matcher", Role: "admin"},
		{Type: "agent", ID: "model", Role: "admin"},
		{Type: "human", ID: "", Role: "admin"},
		{Type: "human", ID: "user name", Role: "admin"},
	} {
		if _, err := svc.Reopen(context.Background(), "period-1", actor, "fix cutoff"); err == nil {
			t.Errorf("Reopen with actor {%q,%q,%q} = nil error, want an actor validation error",
				actor.Type, actor.ID, actor.Role)
		}
	}
}

// covers: FIN-56, FIN-57
func TestReopenRejectsBlankReason(t *testing.T) {
	svc := &Service{}
	admin := Actor{Type: "human", ID: "user-1", Role: "admin"}
	for _, reason := range []string{"", " ", "\t", "\n", "  \t\n  "} {
		if _, err := svc.Reopen(context.Background(), "period-1", admin, reason); !errors.Is(err, ErrInvalidReason) {
			t.Errorf("Reopen with reason %q error = %v, want ErrInvalidReason", reason, err)
		}
	}
}
