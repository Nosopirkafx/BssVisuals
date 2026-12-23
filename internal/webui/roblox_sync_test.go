package webui

import (
	"bssvisuals/internal/appearance"
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
)

func TestRobloxSyncAPI(t *testing.T) {
	s, err := Start("", nil, 100, nil, nil, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	state := appearance.RobloxSyncState{Status: appearance.SyncReady}
	s.SetRobloxSync(func() appearance.RobloxSyncState { return state }, func(enabled bool) error {
		if enabled {
			state = appearance.RobloxSyncState{Status: appearance.SyncActive, Started: 123}
		} else {
			state = appearance.RobloxSyncState{Status: appearance.SyncReady}
		}
		s.SetSessionStarted(state.Started)
		return nil
	})
	request := func(method, origin, body string, want int) appearance.RobloxSyncState {
		t.Helper()
		req, _ := http.NewRequest(method, s.URL()+"/api/roblox-sync", bytes.NewBufferString(body))
		req.Header.Set("Origin", origin)
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != want {
			t.Fatalf("status %d want %d", resp.StatusCode, want)
		}
		var result appearance.RobloxSyncState
		if want == http.StatusOK {
			if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
				t.Fatal(err)
			}
		}
		return result
	}
	if got := request("GET", "", "", 200); got.Status != appearance.SyncReady {
		t.Fatal(got)
	}
	request("PUT", "https://example.invalid", `{"enabled":true}`, 403)
	request("PUT", s.URL(), `{}`, 400)
	if got := request("PUT", s.URL(), `{"enabled":true}`, 200); got.Status != appearance.SyncActive || s.Watermark().Started != 123 {
		t.Fatal(got)
	}
	if got := request("PUT", s.URL(), `{"enabled":false}`, 200); got.Status != appearance.SyncReady || s.Watermark().Started != 0 {
		t.Fatal(got)
	}
}
