//go:build windows

package metrics

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
	"unsafe"

	"bssvisuals/internal/winapi"
)

const (
	icmpTimeout = 500 * time.Millisecond
	tcpTimeout  = 700 * time.Millisecond
)

type pingSampler struct {
	pid uint32

	endpoint      string
	endpointUntil time.Time

	logAddr  uint32
	logValid bool
	logUntil time.Time

	logged sync.Once
}

func newPingSampler(pid uint32) *pingSampler {
	return &pingSampler{pid: pid}
}

var (
	serverIDRe = regexp.MustCompile(`serverId:\s*([0-9a-fA-F:.]+)\|(\d+)`)
	udmuxRe    = regexp.MustCompile(`UDMUX Address = ([0-9a-fA-F:.]+), Port = (\d+)`)
	acceptedRe = regexp.MustCompile(`Connection accepted from ([0-9a-fA-F:.]+)\|(\d+)`)
)

// serverAddrFromLog — fallback, если UDP-таблица не показывает remote
// (Roblox использует unconnected RbxTransport-сокеты). Лог читается локально,
// сеть не используется.
func (p *pingSampler) serverAddrFromLog() (uint32, bool) {
	now := time.Now()
	if now.Before(p.logUntil) {
		return p.logAddr, p.logValid
	}
	p.logAddr, p.logValid = readLogServer()
	p.logUntil = now.Add(5 * time.Second)
	return p.logAddr, p.logValid
}

func readLogServer() (uint32, bool) {
	path := latestPlayerLog()
	if path == "" {
		return 0, false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}

	var addr uint32
	connected := false
	for _, line := range strings.Split(string(data), "\n") {
		if strings.Contains(line, "Client:Disconnect") ||
			strings.Contains(line, "Closing connection to ") {
			addr = 0
			connected = false
			continue
		}

		var ipText string
		switch {
		case serverIDRe.MatchString(line):
			ipText = serverIDRe.FindStringSubmatch(line)[1]
		case udmuxRe.MatchString(line):
			ipText = udmuxRe.FindStringSubmatch(line)[1]
		case acceptedRe.MatchString(line):
			ipText = acceptedRe.FindStringSubmatch(line)[1]
		default:
			continue
		}

		if a, ok := parseLogIP(ipText); ok {
			addr = a
			connected = true
		}
	}

	if !connected || addr == 0 {
		return 0, false
	}
	return addr, true
}

func latestPlayerLog() string {
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		return ""
	}
	base := filepath.Join(localAppData, "Roblox", "logs")
	entries, err := os.ReadDir(base)
	if err != nil {
		return ""
	}

	best := ""
	var bestTime time.Time
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.Contains(name, "Player_") ||
			strings.Contains(name, "CrashHandler") ||
			!strings.HasSuffix(name, ".log") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if info.ModTime().After(bestTime) {
			bestTime = info.ModTime()
			best = filepath.Join(base, name)
		}
	}
	return best
}

func parseLogIP(s string) (uint32, bool) {
	ip := net.ParseIP(s)
	if ip == nil {
		return 0, false
	}
	v4 := ip.To4()
	if v4 == nil || ip.IsLoopback() || ip.IsUnspecified() || ip.IsPrivate() {
		return 0, false
	}
	return uint32(v4[0]) |
		uint32(v4[1])<<8 |
		uint32(v4[2])<<16 |
		uint32(v4[3])<<24, true
}

// sample возвращает (ms, netFallback, ok).
func (p *pingSampler) sample() (int, bool, bool) {
	addr, ok := p.serverAddr()
	if ok {
		if ms, err := icmpPing(addr); err == nil {
			p.logged.Do(func() {
				fmt.Printf("  [metrics] ping target %s\n", ipFromNetwork(addr))
			})
			return ms, false, true
		}
	}

	if ms, err := p.tcpPing(); err == nil {
		return ms, true, true
	}
	return 0, false, false
}

// serverAddr возвращает IP игрового сервера из локального лога Roblox.
// UDP-таблица Windows (UDP_TABLE_OWNER_PID) не содержит remote-адреса:
// MIB_UDPROW_OWNER_PID — это только локальный адрес/порт и PID. Таблица
// используется как проверка, что у процесса ещё есть IPv4 UDP-сокет; сам IP
// берётся из лога. Пакеты на игровой порт не отправляются.
func (p *pingSampler) serverAddr() (uint32, bool) {
	if !p.hasUDPEndpoint() {
		return 0, false
	}
	return p.serverAddrFromLog()
}

// hasUDPEndpoint проверяет, что PID Roblox владеет хотя бы одним IPv4
// UDP-сокетом. При ошибке API возвращает true: лог всё равно может быть
// актуальным, и терять пинг из-за сбоя таблицы не нужно.
func (p *pingSampler) hasUDPEndpoint() bool {
	var size uint32
	r, _, _ := winapi.GetExtendedUdpTable.Call(
		0,
		uintptr(unsafe.Pointer(&size)),
		0,
		winapi.AF_INET,
		winapi.UDP_TABLE_OWNER_PID,
		0,
	)
	if r != 0 && r != winapi.ERROR_INSUFFICIENT_BUFFER {
		return true
	}
	if size < 4 {
		return true
	}

	var buf []byte
	for attempt := 0; attempt < 3; attempt++ {
		buf = make([]byte, size)
		r, _, _ = winapi.GetExtendedUdpTable.Call(
			uintptr(unsafe.Pointer(&buf[0])),
			uintptr(unsafe.Pointer(&size)),
			0,
			winapi.AF_INET,
			winapi.UDP_TABLE_OWNER_PID,
			0,
		)
		if r == 0 {
			break
		}
		if r != winapi.ERROR_INSUFFICIENT_BUFFER {
			return true
		}
	}
	if r != 0 || len(buf) < 4 {
		return true
	}

	n := *(*uint32)(unsafe.Pointer(&buf[0]))
	rowSize := int(unsafe.Sizeof(winapi.MIBUDPROWOWNERPID{}))
	for i := 0; i < int(n); i++ {
		off := 4 + i*rowSize
		if off+rowSize > len(buf) {
			break
		}
		row := (*winapi.MIBUDPROWOWNERPID)(unsafe.Pointer(&buf[off]))
		if row.OwningPid == p.pid {
			return true
		}
	}
	return false
}

func (p *pingSampler) tcpPing() (int, error) {
	now := time.Now()
	if p.endpoint == "" || now.After(p.endpointUntil) {
		ips, err := net.LookupHost("www.roblox.com")
		if err != nil {
			return 0, err
		}
		if len(ips) == 0 {
			return 0, fmt.Errorf("no addresses for www.roblox.com")
		}
		host := ips[0]
		for _, ip := range ips {
			if parsed := net.ParseIP(ip); parsed != nil && parsed.To4() != nil {
				host = ip
				break
			}
		}
		p.endpoint = net.JoinHostPort(host, "443")
		p.endpointUntil = now.Add(time.Minute)
	}

	start := time.Now()
	conn, err := net.DialTimeout("tcp", p.endpoint, tcpTimeout)
	if err != nil {
		return 0, err
	}
	ms := int(time.Since(start).Milliseconds())
	conn.Close()
	return ms, nil
}

func icmpPing(addr uint32) (int, error) {
	h, _, callErr := winapi.IcmpCreateFile.Call()
	if h == 0 || h == ^uintptr(0) {
		return 0, fmt.Errorf("IcmpCreateFile: %v", callErr)
	}
	defer winapi.IcmpCloseHandle.Call(h)

	var request [32]byte
	reply := make([]byte, 128)

	r, _, callErr := winapi.IcmpSendEcho.Call(
		h,
		uintptr(addr),
		uintptr(unsafe.Pointer(&request[0])),
		uintptr(len(request)),
		0,
		uintptr(unsafe.Pointer(&reply[0])),
		uintptr(len(reply)),
		uintptr(icmpTimeout/time.Millisecond),
	)
	if r == 0 {
		return 0, fmt.Errorf("IcmpSendEcho: %v", callErr)
	}

	replyStruct := (*winapi.ICMPEchoReply)(unsafe.Pointer(&reply[0]))
	if replyStruct.Status != winapi.IP_SUCCESS {
		return 0, fmt.Errorf("icmp status %d", replyStruct.Status)
	}
	return int(replyStruct.RoundTripTime), nil
}

// Адрес в UDP-таблице хранится в сетевом порядке; на little-endian
// младший байт — первый октет IP.
func ipFromNetwork(addr uint32) net.IP {
	return net.IPv4(
		byte(addr),
		byte(addr>>8),
		byte(addr>>16),
		byte(addr>>24),
	)
}
