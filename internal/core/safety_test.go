package core

import (
	"testing"

	"github.com/jaba0x/switchdesk/internal/aruba"
	"github.com/jaba0x/switchdesk/internal/store"
)

// Issue #49: the safety switches stop changes before anything is sent.
func TestSafetySwitches(t *testing.T) {
	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a, _ := st.SaveSwitch(store.Switch{Host: "10.9.9.1"})
	b, _ := st.SaveSwitch(store.Switch{Host: "10.9.9.2"})
	m := New(st, nil)
	set := st.Settings()
	set.ReadOnly = true
	st.SaveSettings(set)
	if _, err := m.ApplyVLAN(a.ID, aruba.VLANChange{Action: "create", ID: 20}); err != errReadOnly {
		t.Fatalf("vlan: %v", err)
	}
	if _, err := m.ApplyPortNames(a.ID, aruba.PortNameChange{Names: map[string]string{"1": "x"}}); err != errReadOnly {
		t.Fatalf("names: %v", err)
	}
	if err := m.SaveConfig(a.ID); err != errReadOnly {
		t.Fatalf("save: %v", err)
	}
	if _, err := m.StartUpgrade([]string{a.ID}, "", true, false); err != errReadOnly {
		t.Fatalf("firmware: %v", err)
	}
	set.ReadOnly, set.NoBulkChanges, set.NoFirmware = false, true, true
	st.SaveSettings(set)
	if _, err := m.ApplyVLAN(a.ID, aruba.VLANChange{Action: "create", ID: 20, Network: true}); err != errNoBulk {
		t.Fatalf("network vlan: %v", err)
	}
	if _, err := m.StartUpgrade([]string{a.ID, b.ID}, "", true, false); err != errNoBulk {
		t.Fatalf("firmware batch: %v", err)
	}
	if _, err := m.StartUpgrade([]string{a.ID}, "", true, false); err != errNoFirmware {
		t.Fatalf("firmware: %v", err)
	}
	// one switch at a time still goes through to the usual checks
	if _, err := m.ApplyVLAN(a.ID, aruba.VLANChange{Action: "create", ID: 20}); err == nil || err == errReadOnly || err == errNoBulk {
		t.Fatalf("single vlan: %v", err)
	}
}
