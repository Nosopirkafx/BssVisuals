package nativeui

import (
	"testing"

	"gioui.org/font"
	"gioui.org/io/system"
	"gioui.org/layout"
)

func TestFontChoices(t *testing.T) {
	faces, err := loadFontFaces()
	if err != nil {
		t.Fatal(err)
	}
	if len(faces) != (len(fontFamilies)-1)*len(fontWeights) {
		t.Fatalf("unexpected number of embedded font faces: %d", len(faces))
	}
	for _, family := range fontFamilies[1:] {
		for _, weight := range fontWeights {
			found := false
			for _, face := range faces {
				if face.Font.Typeface == font.Typeface(family.name) && face.Font.Weight == weight.weight {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("missing %s %s", family.name, weight.name)
			}
		}
	}
	s := newShell(nil)
	for _, family := range fontFamilies {
		choice := fontChoice{family: font.Typeface(family.name), navWeight: font.SemiBold}
		s.setFont(choice)
		if s.theme.Face != choice.family || s.navWeight != choice.navWeight {
			t.Fatalf("font choice %s did not apply", family.name)
		}
	}
}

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
