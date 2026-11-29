//go:build windows

// Package metrics собирает настоящий FPS клиента Roblox через ETW и пинг
// игрового сервера по IP из локального лога + ICMP. UDP-таблица используется
// только как проверка сокета. Сеть используется только здесь.
package metrics

import (
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"bssvisuals/internal/roblox"
)

const updateInterval = time.Second

var debug = os.Getenv("BSS_METRICS_DEBUG") == "1"

// Snapshot — одно обновление для HUD.
type Snapshot struct {
	FPS      int
	FPSValid bool

	PingMS    int
	PingValid bool
	// PingNet true означает fallback через TCP до эндпоинта Roblox, а не
	// ICMP до игрового сервера.
	PingNet bool

	At time.Time
}

// Service — фоновый сборщик. Пока HUD скрыт (Roblox не в фокусе), сборщики
// не опрашиваются: FPS-события игнорируются, пинг не отправляется.
type Service struct {
	pid  uint32
	fps  *fpsSampler
	ping *pingSampler

	active   atomic.Bool
	refresh  chan struct{}
	stop     chan struct{}
	done     chan struct{}
	stopDone chan struct{}
	updates  chan Snapshot

	lifecycleMu sync.Mutex
	started     bool
	stopped     bool
}

// New создаёт сервис для окна Roblox. Сам по себе он не запускается.
func New(target uintptr) *Service {
	return &Service{
		pid:      roblox.PID(target),
		refresh:  make(chan struct{}, 1),
		stop:     make(chan struct{}),
		done:     make(chan struct{}),
		stopDone: make(chan struct{}),
		updates:  make(chan Snapshot, 1),
	}
}

// Updates отдаёт последние снимки. Канал закрывается после Stop.
func (s *Service) Updates() <-chan Snapshot {
	return s.updates
}

// SetActive включает/выключает сбор. Вызывается из цикла видимости HUD.
func (s *Service) SetActive(v bool) {
	if s.active.Swap(v) == v {
		return
	}
	if s.fps != nil {
		s.fps.setActive(v)
	}
	if v {
		select {
		case s.refresh <- struct{}{}:
		default:
		}
	}
}

// Start инициализирует ETW и пинг-сэмплер. Ошибка FPS (например, нет прав
// администратора) не фатальна: HUD просто покажет N/A FPS.
func (s *Service) Start() {
	// Start и StopAll сериализуются: либо сервис успевает зарегистрироваться
	// до копирования registry, либо видит shuttingDown и вообще не стартует ETW.
	shutdownMu.Lock()
	if shuttingDown.Load() {
		shutdownMu.Unlock()
		s.Stop()
		return
	}

	s.lifecycleMu.Lock()
	if s.started || s.stopped {
		s.lifecycleMu.Unlock()
		shutdownMu.Unlock()
		return
	}
	s.lifecycleMu.Unlock()

	var fps *fpsSampler
	if s.pid != 0 {
		fps = newFPSSampler(s.pid)
		if err := fps.start(); err != nil {
			fmt.Printf("  [metrics] fps unavailable: %v\n", err)
			fps = nil
		}
	}

	s.lifecycleMu.Lock()
	if s.stopped {
		s.lifecycleMu.Unlock()
		if fps != nil {
			fps.stop()
		}
		shutdownMu.Unlock()
		return
	}
	s.fps = fps
	if s.pid != 0 {
		s.ping = newPingSampler(s.pid)
	}
	s.started = true
	go s.loop()
	s.lifecycleMu.Unlock()

	registryMu.Lock()
	registry[s] = struct{}{}
	registryMu.Unlock()
	shutdownMu.Unlock()
}

// Stop останавливает сбор и закрывает Updates. Идемпотентен.
func (s *Service) Stop() {
	s.lifecycleMu.Lock()
	if s.stopped {
		s.lifecycleMu.Unlock()
		// Второй вызов (например, StopAll и defer svc.Stop) должен дождаться
		// завершения первого, иначе процесс может выйти до ControlTraceW(STOP).
		<-s.stopDone
		return
	}
	s.stopped = true
	started := s.started
	if started {
		close(s.stop)
	}
	s.lifecycleMu.Unlock()

	if started {
		<-s.done
	}
	close(s.updates)

	registryMu.Lock()
	delete(registry, s)
	registryMu.Unlock()
	close(s.stopDone)
}

func (s *Service) loop() {
	defer close(s.done)
	defer func() {
		if s.fps != nil {
			s.fps.stop()
		}
	}()

	ticker := time.NewTicker(updateInterval)
	defer ticker.Stop()

	for {
		select {
		case <-s.stop:
			return
		case <-s.refresh:
			s.tick()
		case <-ticker.C:
			s.tick()
		}
	}
}

func (s *Service) tick() {
	if !s.active.Load() {
		if s.fps != nil {
			s.fps.reset()
		}
		return
	}

	snap := Snapshot{At: time.Now()}
	if s.fps != nil {
		if n := s.fps.take(); n > 0 {
			snap.FPS = n
			snap.FPSValid = true
		}
	}
	if s.ping != nil {
		if ms, net, ok := s.ping.sample(); ok {
			snap.PingMS = ms
			snap.PingNet = net
			snap.PingValid = true
		}
	}
	if debug {
		fmt.Printf("  [metrics] %s / %s\n", FormatFPS(snap), FormatPing(snap))
	}
	s.emit(snap)
}

func (s *Service) emit(snap Snapshot) {
	select {
	case s.updates <- snap:
	default:
		select {
		case <-s.updates:
		default:
		}
		select {
		case s.updates <- snap:
		default:
		}
	}
}

// FormatPing готовит строку для HUD. Fallback помечается "net".
func FormatPing(s Snapshot) string {
	if !s.PingValid {
		return "N/A ms"
	}
	if s.PingNet {
		return fmt.Sprintf("net %d ms", s.PingMS)
	}
	return fmt.Sprintf("%d ms", s.PingMS)
}

// FormatFPS готовит строку для HUD.
func FormatFPS(s Snapshot) string {
	if !s.FPSValid {
		return "N/A FPS"
	}
	return fmt.Sprintf("%d FPS", s.FPS)
}

var (
	shutdownMu   sync.Mutex
	registryMu   sync.Mutex
	registry     = map[*Service]struct{}{}
	shuttingDown atomic.Bool
)

// StopAll останавливает все живые сервисы. Нужен при авто-выходе, чтобы не
// оставить ETW-сессию после завершения процесса.
func StopAll() {
	shutdownMu.Lock()
	shuttingDown.Store(true)

	registryMu.Lock()
	list := make([]*Service, 0, len(registry))
	for s := range registry {
		list = append(list, s)
	}
	registryMu.Unlock()
	shutdownMu.Unlock()

	for _, s := range list {
		s.Stop()
	}
}
