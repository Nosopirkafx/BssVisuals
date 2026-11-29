package splash

import (
	_ "embed"
	"fmt"
	"strings"
	"time"
)

//go:embed banner.txt
var banner string

type palette struct {
	on    bool
	reset string
	honey string
	dim   string
	text  string
}

// Printer печатает заставку и строки лога.
type Printer struct {
	p           palette
	Interactive bool
	Delay       time.Duration
}

// New создаёт принтер. color включает ANSI-цвета, interactive — паузы между строками.
func New(color, interactive bool, delay time.Duration) *Printer {
	p := palette{}
	if color {
		p = palette{
			on:    true,
			reset: "\x1b[0m",
			honey: "\x1b[38;2;255;200;44m",
			dim:   "\x1b[38;2;122;122;122m",
			text:  "\x1b[38;2;200;200;200m",
		}
	}
	return &Printer{p: p, Interactive: interactive, Delay: delay}
}

// Banner печатает ASCII-лого и версию.
func (pr *Printer) Banner(version string) {
	if pr.p.on {
		fmt.Print("\x1b[2J\x1b[H")
	}

	for _, row := range strings.Split(strings.TrimRight(banner, "\n"), "\n") {
		fmt.Printf("  %s%s%s\n", pr.p.honey, row, pr.p.reset)
	}

	fmt.Printf("\n  %sbss visuals%s  %s·%s  %sv%s%s\n\n",
		pr.p.text, pr.p.reset, pr.p.dim, pr.p.reset, pr.p.dim, version, pr.p.reset)
}

// Step печатает строку лога с тегом.
func (pr *Printer) Step(tag, message string) {
	fmt.Printf("  %s%-9s%s %s%s%s\n",
		pr.p.dim, "["+tag+"]", pr.p.reset, pr.p.text, message, pr.p.reset)
	if pr.Interactive {
		time.Sleep(pr.Delay)
	}
}

// Note печатает приглушённую строку без тега.
func (pr *Printer) Note(message string) {
	fmt.Printf("  %s%s%s\n", pr.p.dim, message, pr.p.reset)
}

// Ready печатает акцентную строку готовности.
func (pr *Printer) Ready(message string) {
	fmt.Printf("\n  %s%s%s\n", pr.p.honey, message, pr.p.reset)
}
