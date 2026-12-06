package periods

import (
	"context"
	"errors"
	"testing"
)

// covers: FIN-56, FIN-57
func TestCloseRequiresAdminRole(t *testing.T) {
	svc := &Service{}
	for _, role := range []string{"", "viewer", "approver"} {
		actor := Actor{Type: "human", ID: "user-1", Role: role}
		if _, err := svc.Close(context.Background(), "period-1", actor); !errors.Is(err, ErrAdminRequired) {
			t.Errorf("Close with role %q error = %v, want ErrAdminRequired", role, err)
		}
	}
}

// covers: FIN-56, FIN-57
func TestCloseRequiresHumanActor(t *testing.T) {
	svc := &Service{}
	for _, actor := range []Actor{
		{Type: "system", ID: "matcher"},
		{Type: "agent", ID: "model"},
		{Type: "human", ID: ""},
		{Type: "human", ID: "user name"},
	} {
		if _, err := svc.Close(context.Background(), "period-1", actor); err == nil {
			t.Errorf("Close with actor {%q,%q} = nil error, want an actor validation error",
				actor.Type, actor.ID)
		}
	}
}
