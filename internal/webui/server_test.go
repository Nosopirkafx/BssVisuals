package webui

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestBSSVConfigMigration(t *testing.T) {
	dir := t.TempDir()
	start := func() *Session {
		t.Helper()
		s, err := Start("", nil, 100, nil, nil, dir, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(s.Close)
		return s
	}
	session := start()
	session.Close()
	current := filepath.Join(dir, "Current.bssv")
	profiles := filepath.Join(dir, "Profiles")
	defaultPath := filepath.Join(profiles, "Default.bssv")
	data, err := os.ReadFile(current)
	if err != nil {
		t.Fatal(err)
	}
	defaultData, err := os.ReadFile(defaultPath)
	if err != nil {
		t.Fatal(err)
	}
	var config savedConfig
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	config.Text = "Legacy current"
	legacyData, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(current, filepath.Join(dir, "Current.json")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "Current.json"), legacyData, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(defaultPath, filepath.Join(profiles, "Default.json")); err != nil {
		t.Fatal(err)
	}
	// Два одноимённых профиля должны сохраниться с разными именами.
	for name, content := range map[string][]byte{
		"Farm.bssv": data, "Farm.json": legacyData, "notes.json": []byte(`{"note":"keep"}`),
	} {
		if err := os.WriteFile(filepath.Join(profiles, name), content, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"Usage.json", "CraftingInventory.json"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	migrated := start()
	if migrated.Watermark().Text != "Legacy current" {
		t.Fatal("legacy Current.json was not loaded")
	}
	migrated.Close()
	for path, want := range map[string][]byte{
		current: legacyData, defaultPath: defaultData, filepath.Join(profiles, "Farm.bssv"): data,
		filepath.Join(profiles, "Farm (legacy 1).bssv"): legacyData,
		filepath.Join(profiles, "notes.json"):           []byte(`{"note":"keep"}`),
		filepath.Join(dir, "Usage.json"):                []byte("{}"), filepath.Join(dir, "CraftingInventory.json"): []byte("{}"),
	} {
		got, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(got, want) {
			t.Fatalf("unexpected migrated data in %s: %v", filepath.Base(path), err)
		}
	}
	for _, path := range []string{filepath.Join(dir, "Current.json"), filepath.Join(profiles, "Default.json"), filepath.Join(profiles, "Farm.json")} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("legacy config was not renamed: %s (%v)", path, err)
		}
	}
	restarted := start()
	if restarted.Watermark().Text != "Legacy current" {
		t.Fatal("BSSV current was not restored")
	}
	restarted.Close()
	// Старый EXE мог снова создать Current.json; текущий BSSV имеет приоритет.
	legacyCurrent := filepath.Join(dir, "Current.json")
	if err := os.WriteFile(legacyCurrent, data, 0600); err != nil {
		t.Fatal(err)
	}
	if got := start().Watermark().Text; got != "Legacy current" {
		t.Fatalf("legacy duplicate replaced current BSSV: %s", got)
	}
	if got, err := os.ReadFile(legacyCurrent); err != nil || !bytes.Equal(got, data) {
		t.Fatal("legacy duplicate was modified")
	}
}

func TestSharedLibraryMigration(t *testing.T) {
	dir := t.TempDir()
	const photon = "data:image/webp;base64,AA=="
	const pixel = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+aP1sAAAAASUVORK5CYII="
	builtins := map[string]string{"Photon Bee": photon}
	start := func() *Session {
		t.Helper()
		session, err := Start("", nil, 100, nil, builtins, dir, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(session.Close)
		return session
	}
	session := start()
	if name := session.ProfileName(); name != defaultProfileName {
		t.Fatalf("new profile name = %s", name)
	}
	request := func(method, path, body string, want int) {
		t.Helper()
		req, err := http.NewRequest(method, session.URL()+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", session.URL())
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != want {
			b, _ := io.ReadAll(resp.Body)
			t.Fatalf("%s %s: %d %s", method, path, resp.StatusCode, b)
		}
	}
	request("PUT", "/api/library", `{"name":"Pixel.png","src":"`+pixel+`"}`, 200)
	request("PUT", "/api/library", `{"id":"custom-1","pin":true}`, 200)
	if name := session.ProfileName(); name != currentConfigName {
		t.Fatalf("changed image profile name = %s", name)
	}
	request("POST", "/api/profiles/create", `{"name":"Farm.bssv"}`, 204)
	if name := session.ProfileName(); name != "Farm.bssv" {
		t.Fatalf("saved profile name = %s", name)
	}
	session.Close()
	currentPath := filepath.Join(dir, currentConfigName)
	data, err := os.ReadFile(currentPath)
	if err != nil {
		t.Fatal(err)
	}
	var config savedConfig
	if err := json.Unmarshal(data, &config); err != nil {
		t.Fatal(err)
	}
	// Воспроизводим старый формат до переноса библиотеки.
	config.Images = []savedImage{{ID: "Photon Bee", Name: "Photon Bee"}, {ID: "custom-1", Name: "Pixel.png"}}
	config.NextID = 1
	data, err = json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(currentPath, data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(dir, "library", "index.json")); err != nil {
		t.Fatal(err)
	}
	session = start()
	if snapshot := session.LibrarySnapshot(); len(snapshot.Images) != 2 || snapshot.Pinned != "custom-1" || snapshot.Sticker != pixel {
		t.Fatalf("migration lost library: %+v", snapshot)
	}
	if name := session.ProfileName(); name != "Farm.bssv" {
		t.Fatalf("restarted profile name = %s", name)
	}
	checkConfig := func(path string) []byte {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil || bytes.Contains(data, []byte(`"images"`)) || bytes.Contains(data, []byte(`"nextImageId"`)) || bytes.Contains(data, []byte("data:image")) {
			t.Fatalf("library metadata in %s: %s (%v)", path, data, err)
		}
		return data
	}
	current := checkConfig(currentPath)
	checkConfig(filepath.Join(dir, "Profiles", "Farm.bssv"))
	request("PUT", "/api/library", `{"name":"Other.png","src":"`+pixel+`"}`, 200)
	if !bytes.Equal(current, checkConfig(currentPath)) {
		t.Fatal("unselected upload rewrote the current config")
	}
	if name := session.ProfileName(); name != "Farm.bssv" {
		t.Fatalf("unselected upload altered profile name = %s", name)
	}
	request("PUT", "/api/watermark", `{"glow":true}`, 200)
	if name := session.ProfileName(); name != currentConfigName {
		t.Fatalf("edited profile name = %s", name)
	}
	request("PUT", "/api/watermark", `{"glow":false}`, 200)
	if name := session.ProfileName(); name != "Farm.bssv" {
		t.Fatalf("restored profile name = %s", name)
	}
	request("POST", "/api/profiles/rename", `{"name":"Farm.bssv","newName":"Red.bssv"}`, 204)
	if name := session.ProfileName(); name != "Red.bssv" {
		t.Fatalf("renamed profile name = %s", name)
	}
	request("POST", "/api/profiles/load", `{"name":"Default.bssv"}`, 200)
	if snapshot := session.LibrarySnapshot(); len(snapshot.Images) != 3 || snapshot.Sticker != photon {
		t.Fatalf("profile load changed shared library: %+v", snapshot)
	}
	request("DELETE", "/api/library?id=custom-1", "", 200)
	request("POST", "/api/profiles/load", `{"name":"Red.bssv"}`, 200)
	if snapshot := session.LibrarySnapshot(); len(snapshot.Images) != 2 || snapshot.Pinned != "Photon Bee" || snapshot.Sticker != photon {
		t.Fatalf("missing image fallback: %+v", snapshot)
	}
	session.Close()
	session = start()
	if snapshot := session.LibrarySnapshot(); len(snapshot.Images) != 2 || snapshot.Pinned != "Photon Bee" {
		t.Fatalf("restart lost shared library: %+v", snapshot)
	}
	if name := session.ProfileName(); name != currentConfigName {
		t.Fatalf("unavailable image profile name = %s", name)
	}
	request("POST", "/api/profiles/save", `{"name":"Red.bssv"}`, 204)
	if name := session.ProfileName(); name != "Red.bssv" {
		t.Fatalf("resaved fallback profile name = %s", name)
	}
	request("POST", "/api/profiles/delete", `{"name":"Red.bssv"}`, 204)
	if name := session.ProfileName(); name != currentConfigName {
		t.Fatalf("deleted profile name = %s", name)
	}
	session.Close()
	session = start()
	if name := session.ProfileName(); name != currentConfigName {
		t.Fatalf("deleted profile name after restart = %s", name)
	}
}

func TestFeatureUsage(t *testing.T) {
	dir := t.TempDir()
	start := func() *Session {
		t.Helper()
		session, err := Start("", nil, 100, nil, nil, dir, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(session.Close)
		return session
	}
	session := start()
	post := func(origin, body string) int {
		t.Helper()
		req, err := http.NewRequest("POST", session.URL()+"/api/usage", strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", origin)
		req.Header.Set("Content-Type", "application/json")
		client := &http.Client{Timeout: time.Second}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		return resp.StatusCode
	}
	if code := post("https://example.com", `{"feature":"visuals/hud"}`); code != http.StatusForbidden {
		t.Fatalf("foreign origin: HTTP %d", code)
	}
	if code := post(session.URL(), `{"feature":"unknown"}`); code != http.StatusBadRequest {
		t.Fatalf("invalid feature: HTTP %d", code)
	}
	if code := post(session.URL(), `{"feature":"visuals/hud"}`); code != http.StatusNoContent {
		t.Fatalf("valid feature: HTTP %d", code)
	}
	if err := session.RecordFeatureUse("visuals/hud"); err != nil {
		t.Fatal(err)
	}
	if err := session.RecordFeatureUse("config"); err != nil {
		t.Fatal(err)
	}
	counts := session.UsageCounts()
	if counts["visuals/hud"] != 2 || counts["config"] != 1 || len(counts) != 2 {
		t.Fatalf("unexpected usage: %v", counts)
	}
	counts["config"] = 100
	if session.UsageCounts()["config"] != 1 {
		t.Fatal("snapshot must not expose mutable counters")
	}
	session.Close()
	restored := start().UsageCounts()
	if restored["visuals/hud"] != 2 || restored["config"] != 1 || len(restored) != 2 {
		t.Fatalf("usage was not restored: %v", restored)
	}
}

func TestWatermarkSession(t *testing.T) {
	configDir := t.TempDir()
	builtins := map[string]string{
		"Bee": "data:image/webp;base64,AA==", "Bear": "data:image/webp;base64,AQ==",
	}
	opened := make(chan string, 1)
	session, err := Start("data:image/webp;base64,AA==", []byte("logo"), 58, nil, builtins, configDir, func(path string) bool {
		opened <- path
		return true
	})
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	profilesDir := filepath.Join(configDir, "Profiles")
	for _, folder := range []string{profilesDir, filepath.Join(configDir, "library")} {
		if info, err := os.Stat(folder); err != nil || !info.IsDir() {
			t.Fatalf("first launch did not create %s: %v", folder, err)
		}
	}

	client := &http.Client{Timeout: time.Second}
	request := func(method, path, origin, body string) (int, string) {
		t.Helper()
		req, err := http.NewRequest(method, session.URL()+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", origin)
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatal(err)
		}
		return resp.StatusCode, string(data)
	}

	if code, body := request("GET", "/", "", ""); code != 200 || !strings.Contains(body, "Show watermark") || strings.Contains(body, "website latency") || strings.Contains(body, "Display mode") || strings.Contains(body, "Checklist") {
		t.Fatalf("settings page unavailable: HTTP %d", code)
	}
	if code, _ := request("POST", "/api/native/open", session.URL(), "{}"); code != http.StatusServiceUnavailable {
		t.Fatalf("native UI without opener: HTTP %d", code)
	}
	nativeOpened := make(chan struct{}, 1)
	session.SetNativeOpener(func() { nativeOpened <- struct{}{} })
	if code, _ := request("POST", "/api/native/open", "https://example.com", "{}"); code != http.StatusForbidden {
		t.Fatalf("native UI accepted a foreign origin: HTTP %d", code)
	}
	if code, _ := request("POST", "/api/native/open", session.URL(), "{}"); code != http.StatusNoContent {
		t.Fatalf("native UI could not be opened: HTTP %d", code)
	}
	select {
	case <-nativeOpened:
	default:
		t.Fatal("native UI opener was not invoked")
	}
	if code, body := request("GET", "/api/profiles", "", ""); code != 200 || !strings.Contains(body, "Default.bssv") {
		t.Fatalf("first profile not listed: HTTP %d %s", code, body)
	}
	if code, _ := request("POST", "/api/profiles/open", session.URL(), "{}"); code != 204 {
		t.Fatalf("open profiles folder failed: HTTP %d", code)
	}
	if got := <-opened; got != profilesDir {
		t.Fatalf("opened wrong folder: %s", got)
	}
	initial, err := os.ReadFile(filepath.Join(profilesDir, "Default.bssv"))
	if err != nil {
		t.Fatal(err)
	}
	var alternate savedConfig
	if err := json.Unmarshal(initial, &alternate); err != nil {
		t.Fatal(err)
	}
	alternate.Text = "Other profile"
	alternate.Blocks = []string{"clock", "latency", "text"}
	alternate.BuffPanel.Mode = "checklist"
	alternate.BuffPanel.Enabled = true
	alternate.BuffPanel.RedBoost = true
	alternate.BuffPanel.ShowStacks = true
	alternate.BuffPanel.BearMorph = true
	alternateData, err := json.Marshal(alternate)
	if err != nil {
		t.Fatal(err)
	}
	alternatePath := filepath.Join(profilesDir, "Other.bssv")
	if err := os.WriteFile(alternatePath, alternateData, 0600); err != nil {
		t.Fatal(err)
	}
	if code, _ := request("POST", "/api/profiles/load", session.URL(), `{"name":"../Other.bssv"}`); code != 400 {
		t.Fatalf("out-of-folder profile accepted: HTTP %d", code)
	}
	if code, _ := request("POST", "/api/profiles/load", session.URL(), `{"name":"Other.bssv"}`); code != 200 ||
		session.Watermark().Text != "Other profile" || strings.Join(session.Watermark().Blocks, ",") != "clock,text" {
		t.Fatalf("profile not loaded: HTTP %d", code)
	}
	if panel := session.Watermark().BuffPanel; !panel.Enabled || !panel.RedBoost || !panel.Precision || !panel.ShowStacks || !panel.BearMorph || panel.Focus || panel.Stinger {
		t.Fatalf("old Checklist selection not preserved: %+v", panel)
	}
	if code, _ := request("POST", "/api/profiles/create", session.URL(), `{"name":"Farm.bssv"}`); code != 204 {
		t.Fatalf("create profile: HTTP %d", code)
	}
	if code, _ := request("POST", "/api/profiles/create", session.URL(), `{"name":"Farm.bssv"}`); code != 409 {
		t.Fatalf("duplicate profile accepted: HTTP %d", code)
	}
	if code, _ := request("POST", "/api/profiles/rename", session.URL(), `{"name":"Farm.bssv","newName":"Other.bssv"}`); code != 409 {
		t.Fatalf("rename overwrote a profile: HTTP %d", code)
	}
	if code, _ := request("POST", "/api/profiles/rename", session.URL(), `{"name":"Default.bssv","newName":"Starter.bssv"}`); code != 204 {
		t.Fatalf("rename default profile: HTTP %d", code)
	}
	if code, _ := request("POST", "/api/profiles/save", session.URL(), `{"name":"Starter.bssv"}`); code != 204 {
		t.Fatalf("save renamed profile: HTTP %d", code)
	}
	renamed, err := os.ReadFile(filepath.Join(profilesDir, "Starter.bssv"))
	if err != nil || !strings.Contains(string(renamed), "Other profile") {
		t.Fatalf("saved profile has wrong data: %v", err)
	}
	if code, _ := request("POST", "/api/profiles/delete", session.URL(), `{"name":"Starter.bssv"}`); code != 204 {
		t.Fatalf("delete renamed profile: HTTP %d", code)
	}
	if !session.Watermark().Visible {
		t.Fatal("watermark must start enabled")
	}
	if code, _ := request("PUT", "/api/watermark", "https://example.com", `{"visible":false}`); code != 403 {
		t.Fatalf("cross-origin change: HTTP %d", code)
	}
	if code, _ := request("PUT", "/api/watermark", session.URL(), `{}`); code != 400 {
		t.Fatalf("missing visible setting: HTTP %d", code)
	}
	if code, _ := request("PUT", "/api/watermark", session.URL(), `{"visible":false}`); code != 200 || session.Watermark().Visible {
		t.Fatalf("watermark not disabled: HTTP %d", code)
	}
	if code, body := request("GET", "/api/watermark", "", ""); code != 200 || !strings.Contains(body, `"visible":false`) {
		t.Fatalf("state not updated: HTTP %d %s", code, body)
	}
	if code, _ := request("PUT", "/api/watermark", session.URL(), `{"visible":true,"text":"Flower run","top":74}`); code != 200 || !session.Watermark().Visible {
		t.Fatalf("watermark not restored: HTTP %d", code)
	}
	if settings := session.Watermark(); settings.Text != "Flower run" || settings.Top != 74 {
		t.Fatalf("editor settings not applied: %+v", settings)
	}
	if code, _ := request("PUT", "/api/watermark", session.URL(), `{"top":256}`); code != 400 || session.Watermark().Top != 74 {
		t.Fatalf("invalid offset accepted: HTTP %d", code)
	}
	if code, _ := request("PUT", "/api/watermark", session.URL(), `{"text":" "}`); code != 400 || session.Watermark().Text != "Flower run" {
		t.Fatalf("empty text accepted: HTTP %d", code)
	}
	if code, _ := request("PUT", "/api/watermark", session.URL(), `{"font":"segoe","accent":"mint"}`); code != 200 {
		t.Fatalf("appearance update failed: HTTP %d", code)
	}
	if settings := session.Watermark(); settings.Font != "segoe" || settings.Accent != "mint" || settings.Top != 74 {
		t.Fatalf("unexpected appearance: %+v", settings)
	}
	if code, _ := request("PUT", "/api/watermark", session.URL(), `{"font":"unknown","accent":"lilac"}`); code != 400 || session.Watermark().Accent != "mint" {
		t.Fatalf("invalid appearance accepted: HTTP %d", code)
	}
	if code, _ := request("PUT", "/api/watermark", session.URL(), `{"glow":true}`); code != 200 || !session.Watermark().Glow {
		t.Fatalf("glow not enabled: HTTP %d", code)
	}
	if code, _ := request("PUT", "/api/watermark", session.URL(), `{"glow":false}`); code != 200 || session.Watermark().Glow {
		t.Fatalf("glow not disabled: HTTP %d", code)
	}
	if code, body := request("PUT", "/api/watermark", session.URL(), `{"blocks":["clock","image","text","session"]}`); code != 200 ||
		!strings.Contains(body, `"blocks":["clock","image","text","session"]`) {
		t.Fatalf("block order not applied: HTTP %d %s", code, body)
	}
	if code, _ := request("PUT", "/api/watermark", session.URL(), `{"blocks":["latency"]}`); code != 400 {
		t.Fatalf("removed latency block accepted: HTTP %d", code)
	}
	if code, _ := request("PUT", "/api/watermark", session.URL(), `{"blocks":["clock","clock"]}`); code != 400 {
		t.Fatalf("duplicate block accepted: HTTP %d", code)
	}
	if code, _ := request("PUT", "/api/library", session.URL(), `{"id":"Bee","enabled":false}`); code != 400 || session.Watermark().Sticker != "" {
		t.Fatalf("random selection setting accepted: HTTP %d", code)
	}
	if code, _ := request("PUT", "/api/library", session.URL(), `{"id":"Bee","pin":true}`); code != 200 ||
		session.Watermark().Sticker != "data:image/webp;base64,AA==" {
		t.Fatalf("pinned image was not selected: HTTP %d", code)
	}
	if code, body := request("PUT", "/api/library", session.URL(), `{"name":"Pixel.png","src":"data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+aP1sAAAAASUVORK5CYII="}`); code != 200 ||
		!strings.Contains(body, "Pixel.png") {
		t.Fatalf("custom image was not added: HTTP %d %s", code, body)
	}
	if code, _ := request("PUT", "/api/library", session.URL(), `{"id":"custom-1","pin":true}`); code != 200 {
		t.Fatalf("custom image not selected: HTTP %d", code)
	}
	if code, body := request("DELETE", "/api/library?id=custom-1", session.URL(), ""); code != 200 ||
		strings.Contains(body, "Pixel.png") || strings.Contains(session.Watermark().Sticker, "image/png") {
		t.Fatalf("selected image not removed: HTTP %d %s", code, body)
	}
	if _, err := os.Stat(filepath.Join(configDir, "library", "custom-1.bin")); !os.IsNotExist(err) {
		t.Fatalf("removed image copy still present: %v", err)
	}
	const image = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+aP1sAAAAASUVORK5CYII="
	if code, _ := request("PUT", "/api/library", session.URL(), `{"name":"Kept.png","src":"`+image+`"}`); code != 200 {
		t.Fatalf("upload for restart test: HTTP %d", code)
	}
	if code, _ := request("PUT", "/api/library", session.URL(), `{"id":"custom-2","pin":true}`); code != 200 {
		t.Fatalf("pin for restart test: HTTP %d", code)
	}
	if code, _ := request("PUT", "/api/watermark", session.URL(), `{"watermarkPosition":{"custom":true,"x":100,"y":70}}`); code != 400 {
		t.Fatalf("protected HUD position accepted: HTTP %d", code)
	}
	if code, _ := request("PUT", "/api/watermark", session.URL(), `{"watermarkPosition":{"custom":true,"x":1000,"y":420},"buffPosition":{"custom":true,"x":1290,"y":630}}`); code != 200 {
		t.Fatalf("custom HUD position rejected: HTTP %d", code)
	}
	if code, _ := request("PUT", "/api/watermark", session.URL(), `{"buffPanel":{"mode":"checklist","enabled":true}}`); code != 400 {
		t.Fatalf("removed display mode accepted: HTTP %d", code)
	}
	if code, _ := request("PUT", "/api/watermark", session.URL(), `{"buffPanel":{"enabled":true,"showStacks":true,"hideMaxStacks":true,"focus":true,"precision":true,"stinger":true,"bearMorph":true}}`); code != 200 {
		t.Fatalf("White preset rejected: HTTP %d", code)
	}
	if code, _ := request("POST", "/api/profiles/save", session.URL(), `{"name":"Farm.bssv"}`); code != 204 {
		t.Fatalf("save stack display profile: HTTP %d", code)
	}
	if code, _ := request("PUT", "/api/watermark", session.URL(), `{"visible":false,"glow":true,"bottom":true,"scale":117,"bssStyle":true}`); code != 200 {
		t.Fatalf("save before restart: HTTP %d", code)
	}
	if code, _ := request("POST", "/api/exit", session.URL(), `{}`); code != 204 {
		t.Fatalf("exit failed: HTTP %d", code)
	}
	select {
	case <-session.Exit():
	case <-time.After(time.Second):
		t.Fatal("exit signal not delivered")
	}
	session.Close()
	restarted, err := Start("", nil, 58, nil, builtins, configDir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer restarted.Close()
	if state := restarted.Watermark(); !state.Visible || !state.Glow || state.Text != "Flower run" ||
		state.Font != "segoe" || state.Accent != "mint" || state.Top != 74 || !state.Bottom || !state.BSSStyle || !state.BuffPanel.Enabled || !state.BuffPanel.ShowStacks || !state.BuffPanel.HideMaxStacks || state.BuffPanel.RedBoost || !state.BuffPanel.Focus || !state.BuffPanel.Precision || !state.BuffPanel.Stinger || !state.BuffPanel.BearMorph || state.WatermarkPosition.X != 1000 || state.BuffPosition.Y != 630 || state.Scale != 117 || state.Sticker != image ||
		strings.Join(state.Blocks, ",") != "clock,image,text,session" {
		t.Fatalf("wrong state after restart: %+v", state)
	}
	session = restarted
	if code, _ := request("PUT", "/api/watermark", restarted.URL(), `{"buffPanel":{"enabled":true,"showStacks":false,"hideMaxStacks":false,"focus":true,"precision":true,"stinger":false,"bearMorph":false}}`); code != 200 || restarted.Watermark().BuffPanel.ShowStacks || restarted.Watermark().BuffPanel.HideMaxStacks || restarted.Watermark().BuffPanel.Stinger || restarted.Watermark().BuffPanel.BearMorph {
		t.Fatalf("could not disable stack display: HTTP %d", code)
	}
	if code, _ := request("POST", "/api/profiles/load", restarted.URL(), `{"name":"Farm.bssv"}`); code != 200 || !restarted.Watermark().BuffPanel.ShowStacks || !restarted.Watermark().BuffPanel.HideMaxStacks || !restarted.Watermark().BuffPanel.Stinger || !restarted.Watermark().BuffPanel.BearMorph {
		t.Fatalf("could not restore stack display profile: HTTP %d", code)
	}
	profile, err := os.ReadFile(filepath.Join(configDir, "Current.bssv"))
	if err != nil || strings.Contains(string(profile), "data:image") || strings.Contains(string(profile), "visible") || strings.Contains(string(profile), "checklist") || !strings.Contains(string(profile), `"mode": "dynamic"`) {
		t.Fatalf("invalid file separation: %v", err)
	}
	if _, err := os.Stat(filepath.Join(profilesDir, "Default.bssv")); !os.IsNotExist(err) {
		t.Fatalf("default profile recreated after restart: %v", err)
	}
}
