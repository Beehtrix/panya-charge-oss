package ocpp

import (
	"context"
	"strings"
	"testing"

	"github.com/xBlaz3kx/ocpp-go/ocpp1.6/core"

	"github.com/chiabcc/panya-charge-oss/internal/domain/proxy"
)

// The AGENTS.md invariant says SetChargingProfile and ClearChargingProfile are
// local-only and must never reach the upstream vendor cloud. Before this guard
// the invariant rested on DefaultPolicy's table alone: nothing stopped a caller
// from passing such an action to Forward, which sent it on.
func TestUpstreamRelay_ForwardRefusesLocalOnlyOutboundActions(t *testing.T) {
	cases := []string{proxy.ActionSetChargingProfile, proxy.ActionClearChargingProfile}

	for _, action := range cases {
		t.Run(action, func(t *testing.T) {
			relay := NewUpstreamRelay(newFakeConfigRepo(), discardedLogger())
			cp := &stubCP{}
			injectStub(relay, "CP-1", cp)

			// The payload type is one the relay knows how to send, so only the
			// action name can keep this off the wire.
			err := relay.Forward(context.Background(), "CP-1", action, &core.HeartbeatRequest{})
			if err == nil {
				t.Fatalf("Forward(%s) = nil, want a refusal: a local-only action reached the upstream client", action)
			}
			if !strings.Contains(err.Error(), "local-only") {
				t.Errorf("error = %q, want it to name the local-only rule", err)
			}

			cp.mu.Lock()
			calls := cp.heartbeatCalls
			cp.mu.Unlock()
			if calls != 0 {
				t.Errorf("upstream client called %d times, want 0", calls)
			}
		})
	}
}

func TestUpstreamRelay_ForwardStillSendsActionsThePolicyAllows(t *testing.T) {
	relay := NewUpstreamRelay(newFakeConfigRepo(), discardedLogger())
	cp := &stubCP{}
	injectStub(relay, "CP-1", cp)

	if err := relay.Forward(context.Background(), "CP-1", proxy.ActionHeartbeat, &core.HeartbeatRequest{}); err != nil {
		t.Fatalf("Forward(Heartbeat): %v", err)
	}
	cp.mu.Lock()
	defer cp.mu.Unlock()
	if cp.heartbeatCalls != 1 {
		t.Errorf("heartbeatCalls = %d, want 1", cp.heartbeatCalls)
	}
}
