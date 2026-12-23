package nativeui

import (
	"image"
	"testing"

	"gioui.org/font"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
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
	for i := range s.overviewUI.shortcuts {
		shortcut := &s.overviewUI.shortcuts[i]
		s.selectTab(0)
		shortcut.click.Click()
		if action := s.update(gtx); action != 0 || s.selected != shortcut.tab {
			t.Fatalf("Overview shortcut %d did not activate its tab", i)
		}
		if sections := s.sections[s.selected]; len(sections) != 0 && sections[s.sectionSelection[s.selected]].id != shortcut.id {
			t.Fatalf("Overview shortcut %d did not activate its section", i)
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

func TestSectionNavigation(t *testing.T) {
	s := newShell(nil)
	s.selectTab(1)
	gtx := layout.Context{}
	for _, tabIndex := range []int{1, 2, 3} {
		s.selectTab(tabIndex)
		for i := range s.sections[tabIndex] {
			s.sections[tabIndex][i].click.Click()
			s.update(gtx)
			if s.selected != tabIndex || s.sectionSelection[tabIndex] != i {
				t.Fatalf("tab %d did not select section %d", tabIndex, i)
			}
		}
	}
	s.selectTab(1)
	if s.sectionSelection[1] != len(s.sections[1])-1 {
		t.Fatal("Visuals did not remember its last section")
	}
	s.selectTab(2)
	if s.sectionSelection[2] != len(s.sections[2])-1 {
		t.Fatal("Tools did not remember its last section")
	}
	s.selectTab(3)
	if s.sectionSelection[3] != len(s.sections[3])-1 {
		t.Fatal("Settings did not remember its last section")
	}
}

func TestSectionLayout(t *testing.T) {
	s := newShell(nil)
	var ops op.Ops
	for _, width := range []int{900, 1040} {
		gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(width, 620-int(headerHeight)))}
		for _, tabIndex := range []int{1, 2, 3} {
			for i := range s.sections[tabIndex] {
				ops.Reset()
				s.selectSection(tabIndex, i)
				if got := s.workspace(gtx, tabIndex, i, true, 0).Size; got != gtx.Constraints.Max {
					t.Fatalf("%s / %s workspace = %v, want %v", s.tabs[tabIndex].name, s.sections[tabIndex][i].title, got, gtx.Constraints.Max)
				}
			}
		}
	}
}

func TestNavigationFitsMinWidth(t *testing.T) {
	s := newShell(nil)
	if s.theme.Face != "Geist" || s.navWeight != font.SemiBold {
		t.Fatal("expected Geist 600 as default navigation font")
	}
	var ops op.Ops
	gtx := layout.Context{
		Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Constraints{Max: image.Pt(4096, int(headerHeight)-14)},
	}
	for _, family := range fontFamilies {
		for _, weight := range fontWeights {
			ops.Reset()
			s.setFont(fontChoice{family: font.Typeface(family.name), navWeight: weight.weight})
			// Полная ширина неподвижных элементов шапки с отступами и разделителями.
			width := s.brand(gtx).Size.X + s.profile(gtx).Size.X + 26 + 14 + 10 + 2 + 6 + 12 + 6 + 2*34
			for i := range s.tabs {
				dims := s.navContent(gtx, i, black.text)
				width += dims.Size.X + 3
				if dims.Size.Y < int(navIconSize+2*navPaddingY) || dims.Size.Y > int(headerHeight)-14 {
					t.Fatalf("%s %s tab height = %d", family.name, weight.name, dims.Size.Y)
				}
			}
			if width > int(nativeMinWidth) {
				t.Fatalf("%s %s header requires %d dp, minimum window is %d dp", family.name, weight.name, width, int(nativeMinWidth))
			}
			if family.name == "Geist" && weight.weight == font.SemiBold {
				t.Logf("Geist 600: header content %d dp of %d dp", width, int(nativeMinWidth))
			}
		}
	}
}
