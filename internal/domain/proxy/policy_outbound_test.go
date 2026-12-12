package proxy

import "testing"

func TestPolicy_ShouldForwardOutbound(t *testing.T) {
	p := DefaultPolicy()

	cases := []struct {
		action string
		want   bool
	}{
		{ActionSetChargingProfile, false},
		{ActionClearChargingProfile, false},
		{ActionRemoteStartTransaction, true},
		{ActionRemoteStopTransaction, true},
		{ActionGetConfiguration, true},
		{"NoSuchAction", false},
	}

	for _, c := range cases {
		if got := p.ShouldForwardOutbound(c.action); got != c.want {
			t.Errorf("ShouldForwardOutbound(%s) = %v, want %v", c.action, got, c.want)
		}
	}
}

func TestPolicy_IsOutboundAction(t *testing.T) {
	p := DefaultPolicy()
	if !p.IsOutboundAction(ActionSetChargingProfile) {
		t.Error("SetChargingProfile should be a known outbound action")
	}
	if p.IsOutboundAction(ActionBootNotification) {
		t.Error("BootNotification is inbound, not an outbound action")
	}
	if p.IsOutboundAction("NoSuchAction") {
		t.Error("an unknown action is not an outbound action")
	}
}
