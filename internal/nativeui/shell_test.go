package nativeui

import (
	"testing"

	"gioui.org/io/system"
	"gioui.org/layout"
)

func TestShellNavigation(t *testing.T) {
	s := newShell(nil)
	gtx := layout.Context{}
	if s.selected != 0 || s.tabs[s.selected].name != "Overview" {
		t.Fatal("Overview must be the initial tab")
	}
	for i := range s.tabs {
		s.tabs[i].click.Click()
		if action := s.update(gtx); action != 0 || s.selected != i {
			t.Fatalf("tab %s did not activate", s.tabs[i].name)
		}
	}
	for i := range s.shortcuts {
		s.selectTab(0)
		s.shortcuts[i].Click()
		if action := s.update(gtx); action != 0 || s.selected != i+1 {
			t.Fatalf("Overview shortcut %d did not activate its tab", i)
		}
	}
	s.minimize.Click()
	if action := s.update(gtx); action != system.ActionMinimize {
		t.Fatalf("minimize action = %v", action)
	}
	s.close.Click()
	if action := s.update(gtx); action != system.ActionClose {
		t.Fatalf("close action = %v", action)
	}
}
