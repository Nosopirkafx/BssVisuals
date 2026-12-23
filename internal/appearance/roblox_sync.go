package appearance

const (
	SyncNotDetected   = "not_detected"
	SyncReady         = "ready"
	SyncConnecting    = "connecting"
	SyncActive        = "synced"
	SyncDisconnecting = "disconnecting"
)

// RobloxSyncState — состояние игрового подключения, одинаковое в Gio и WebUI.
type RobloxSyncState struct {
	Status  string `json:"status"`
	Started int64  `json:"started"`
	Message string `json:"message,omitempty"`
}

func (s RobloxSyncState) Enabled() bool         { return s.Status == SyncConnecting || s.Status == SyncActive }
func (s RobloxSyncState) ToggleAvailable() bool { return s.Status == SyncReady || s.Enabled() }
