package core

import "errors"

// Safety switches in Settings (issue #49).

var (
	errReadOnly   = errors.New("changes to switches are turned off in Settings → Safety")
	errNoBulk     = errors.New("changes to several switches at once are turned off in Settings → Safety")
	errNoFirmware = errors.New("firmware updates are turned off in Settings → Safety")
)

// mayChange says why nothing may be sent to a switch, or nil.
func (m *Manager) mayChange(switches int) error {
	set := m.st.Settings()
	if set.ReadOnly {
		return errReadOnly
	}
	if switches > 1 && set.NoBulkChanges {
		return errNoBulk
	}
	return nil
}

func (m *Manager) mayUpgrade(switches int) error {
	if err := m.mayChange(switches); err != nil {
		return err
	}
	if m.st.Settings().NoFirmware {
		return errNoFirmware
	}
	return nil
}
