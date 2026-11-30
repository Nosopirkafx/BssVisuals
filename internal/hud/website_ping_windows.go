//go:build windows

package hud

import (
	"context"
	"fmt"
	"net"
	"slices"
	"strconv"
	"time"

	"bssvisuals/internal/appearance"
	webview2 "github.com/jchv/go-webview2"
)

func updateWebsitePing(target uintptr, ready, stop <-chan struct{}, w webview2.WebView, watermark func() appearance.Watermark) {
	select {
	case <-stop:
		return
	case <-ready:
	}

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
		}
		state := watermark()
		if !state.Visible || !slices.Contains(state.Blocks, "latency") || !alive(target) || !isForeground(target) {
			continue
		}
		label := websitePingLabel()
		select {
		case <-stop:
			return
		default:
		}
		w.Dispatch(func() {
			w.Eval("window.setWebsitePing(" + strconv.Quote(label) + ")")
		})
	}
}

func websitePingLabel() string {
	const host = "www.roblox.com"
	const timeout = 700 * time.Millisecond

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	addresses, err := net.DefaultResolver.LookupNetIP(ctx, "ip4", host)
	if err != nil || len(addresses) == 0 {
		return "N/A"
	}

	start := time.Now()
	conn, err := net.DialTimeout("tcp4", net.JoinHostPort(addresses[0].String(), "443"), timeout)
	if err != nil {
		return "N/A"
	}
	elapsed := time.Since(start)
	conn.Close()
	if elapsed < time.Millisecond {
		return "N/A"
	}
	return fmt.Sprintf("%d ms", elapsed.Round(time.Millisecond).Milliseconds())
}
