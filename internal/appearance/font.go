package appearance

import (
	"embed"
	"encoding/base64"
	"fmt"
	"strings"
)

//go:embed InterVariable.woff2
var Inter []byte

//go:embed *.ttf
var fonts embed.FS

var fontNames = []string{"roboto", "nunito", "spacegrotesk", "cormorantgaramond", "jetbrainsmono"}

func Font(name string) ([]byte, error) { return fonts.ReadFile(name + ".ttf") }

func ValidFont(name string) bool {
	switch name {
	case FontInter, FontSegoe, FontArial:
		return true
	}
	for _, candidate := range fontNames {
		if candidate == name {
			return true
		}
	}
	return false
}

// FontCSS используется обеими поверхностями, с локальными URL или data URI.
func FontCSS(inline bool) string {
	var css strings.Builder
	for _, name := range fontNames {
		url := "/fonts/" + name + ".ttf"
		if inline {
			data, _ := Font(name)
			url = "data:font/ttf;base64," + base64.StdEncoding.EncodeToString(data)
		}
		fmt.Fprintf(&css, "@font-face{font-family:%s;src:url('%s') format('truetype');font-weight:100 900;font-display:swap;}\n", name, url)
		fmt.Fprintf(&css, "[data-font='%s']{font-family:%s,Inter,sans-serif;}\n", name, name)
	}
	return css.String()
}
