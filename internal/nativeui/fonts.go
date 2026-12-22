package nativeui

import (
	"embed"
	"fmt"
	"sync"

	"gioui.org/font"
	"gioui.org/font/opentype"
)

//go:embed fonts/*.woff fonts/*-OFL.txt
var fontAssets embed.FS

type fontFamily struct {
	name, file string
}

var fontFamilies = []fontFamily{
	{name: "Segoe UI"},
	{name: "Manrope", file: "manrope"},
	{name: "Inter", file: "inter"},
	{name: "Geist", file: "geist"},
	{name: "Open Sans", file: "opensans"},
}

type fontWeight struct {
	name   string
	weight font.Weight
}

var fontWeights = []fontWeight{
	{name: "400", weight: font.Normal},
	{name: "500", weight: font.Medium},
	{name: "600", weight: font.SemiBold},
	{name: "700", weight: font.Bold},
}

type fontChoice struct {
	family    font.Typeface
	navWeight font.Weight
}

func defaultFontChoice() fontChoice {
	return fontChoice{family: "Segoe UI", navWeight: font.Medium}
}

// Статические веса загружаются один раз и могут использоваться разными шейперами.
var loadFontFaces = sync.OnceValues(func() ([]font.FontFace, error) {
	var collection []font.FontFace
	for _, family := range fontFamilies {
		if family.file == "" {
			continue
		}
		for _, weight := range fontWeights {
			path := fmt.Sprintf("fonts/%s-%s.woff", family.file, weight.name)
			data, err := fontAssets.ReadFile(path)
			if err != nil {
				return nil, err
			}
			faces, err := opentype.ParseCollection(data)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", path, err)
			}
			if len(faces) != 1 || faces[0].Font.Weight != weight.weight {
				return nil, fmt.Errorf("unexpected font weight in %s", path)
			}
			faces[0].Font.Typeface = font.Typeface(family.name)
			collection = append(collection, faces[0])
		}
	}
	return collection, nil
})
