# 05. Разработка и проверка

## Карта репозитория (только проект)

```text
cmd/bssvisuals/main.go                 вход, флаги, запуск
internal/console/console_windows.go    UTF-8, VT, title, IsTTY
internal/splash/splash.go              баннер/шаги/Ready
internal/splash/banner.txt             ASCII BSS
internal/roblox/roblox.go              Find/Focus/ClientRect/PID
internal/hud/hud.go                    WebView2 lifecycle, track, click-through, metrics bridge
internal/hud/hud.html                  разметка/стили HUD, setMetrics
internal/hud/stickers/*.webp           3 стикера (embed)
internal/metrics/metrics.go            Service, Snapshot, форматирование, StopAll
internal/metrics/fps_etw_windows.go    ETW DXGI present-счётчик
internal/metrics/ping_windows.go       лог Roblox, UDP-проверка + ICMP/TCP
internal/indicator/indicator.go        точка, layered-окно, drawDot
internal/overlay/overlay.go            legacy ready-тост (не используется)
internal/winapi/winapi.go              WinAPI bindings/constants/structs
AGENTS.md                              правила агента
docs/*.md                              документация
fps_ping_plan.md                       реализация и ограничения FPS/пинга
```

`.opencode/` и `SKILLS.md` — локальные скиллы/инструменты, не часть приложения.
`.opencode/` в `.gitignore`; не трогай без просьбы.

## Базовый цикл

```powershell
git status --short
git log -1 --oneline

# правки...
gofmt -w .\cmd\bssvisuals\main.go .\internal\indicator\indicator.go
go vet ./...

$env:CGO_ENABLED="0"
go build -trimpath -ldflags "-s -w" -o BssVisuals.exe ./cmd/bssvisuals

.\BssVisuals.exe --version
```

Правила коммитов и Definition of Done — в [`../AGENTS.md`](../AGENTS.md).

## Рецепты изменений

### HUD: размер, отступы, шрифты, цвета

Файл: `internal/hud/hud.html`.

- Размер окна **не** задаётся в Go: JS измеряет `.wm` и вызывает `hudSize`.
  Меняй CSS — окно и регион подстроятся.
- Если меняешь `border-radius`, синхронизируй `applyRegion` в `hud.go`
  (`CreateRoundRectRgn(..., 12, 12)` = радиус 6). Иначе угол будет обрезан
  иначе, чем в CSS.
- Проверь, что текст не обрезается при `286×38` и при новых размерах.
- Проверка: `.\BssVisuals.exe --hud-demo` (10 секунд).
- После изменения размеров/отступов обнови `docs/04-behavior-spec.md` и
  быстрые факты в `docs/README.md`.

### HUD: верхний отступ

Файл: `cmd/bssvisuals/main.go`, флаг:

```go
hudTop := flag.Int("hud-top", appearance.DefaultWatermarkTop, "watermark top offset in px from the Roblox client top")
```

- `Top` — фиксированный отступ от верха клиента, не auto-anchor.
- Проверка в реальной игре: измерить низ плашек Honey/Pollen и верх HUD.
  На тестовом окне 1494×599 низ плашек ≈56, HUD 58, зазор 2 px.
- Обнови `docs/02-build-and-run.md`, `docs/04-behavior-spec.md`, `docs/README.md`.

### HUD: стикеры

Папка: `internal/hud/stickers/*.webp`.

- `//go:embed hud.html stickers/*.webp` подхватывает все WebP.
- `buildHTML` читает каталог, выбирает случайный файл, кодирует в base64.
- Должен быть хотя бы один файл; иначе `[hud] assets unavailable`.
- Держи картинки маленькими; они попадают в бинарник.
- Проверка: несколько запусков `--hud-demo` — стикер должен меняться.
- Обнови количество/описание в `docs/04` и `docs/03`, если оно изменилось.

### Точка: размер, цвет, отступ

Файл: `internal/indicator/indicator.go`.

- `dotSize = 10`, `margin = 10` — окно и отступ.
- Цвет в `drawDot`: `yellowR/G/B` (`#FFD23F`).
- Толщина обводки: `innerR := outerR - 1.6`.
- Проверка: `.\BssVisuals.exe --demo`; снять правый верхний угол экрана.
- Обнови `docs/04` и `docs/03`.

### Фокус HUD/точки

Функции `alive` и `isForeground` есть **в двух местах**:
`internal/hud/hud.go` и `internal/indicator/indicator.go`. Они должны совпадать
по смыслу.

- Сейчас видимость: окно живо, видимо, не свёрнуто и Roblox/его дочернее окно
  в foreground.
- При изменении правь обе копии; при желании вынеси в общий пакет, но это
  отдельный рефакторинг.
- Проверка: запустить игру, Alt+Tab, Win+D, свернуть, закрыть, вернуться.
- Обнови `docs/04`, `AGENTS.md` (если меняется правило).

### Новый оверлей

- Простые пиксели/точки/текст без HTML → нативное layered-окно
  (`UpdateLayeredWindow`, премультиплицированный BGRA).
- Богатый текст/вёрстка → WebView2, как HUD.
- Не скрывай родителя WebView2 до навигации: уводи за экран.
- Обязательно: topmost, toolwindow, no-activate, click-through, без фокуса.
- Проверь Alt+Tab/мин/закрытие и клики.

### WinAPI

- Новые proc/константы/структуры — в `internal/winapi/winapi.go`.
- Файлы с WinAPI — `//go:build windows`.
- Не разбрасывай `NewLazyDLL` по пакетам без нужды.
- `GetWindowLongPtrW`/`SetWindowLongPtrW` собираются конкатенацией
  `"GetWindowLong"+"PtrW"` намеренно. Не «исправляй» на цельный литерал.
- После добавления — `go vet ./...`, сборка, проверка на реальном окне.

### Метрики (FPS/пинг)

Реализация: `internal/metrics`, мост в `internal/hud`.

- `metrics.New(target)` получает PID; `Start` запускает ETW и пинг.
- `hud.Run` запускает сервис только для `Target != 0`; демо не запускают метрики.
- HUD обновляется через `w.Dispatch(func(){ w.Eval("window.setMetrics(...)") })`;
  `Eval` только на UI-потоке WebView2, не из произвольной горутины.
- `window.setMetrics({ping,fps})` меняет `#ping`/`#fps` и вызывает
  `reportHudSize()`, иначе окно не расширится под `net 45 ms`.
- `svc.SetActive(false)` обязателен при скрытии HUD; иначе пинг продолжает
  ходить в фоне, а FPS считается впустую.
- `metrics.StopAll()` вызывается в `main` после `waitExit`; не заменяй на
  `os.Exit` без остановки ETW.
- Отладка: `BSS_METRICS_DEBUG=1` печатает снимки и первые ETW-события.

FPS: ETW `Microsoft-Windows-DXGI`, события `0x2a`/`0x37`, фильтр по PID.
Без admin `StartTraceW` вернёт `ERROR_ACCESS_DENIED`; это нормальный fallback
`N/A`, не пытайся обойти UAC.

Пинг: IP — из последнего `%LOCALAPPDATA%\Roblox\logs\*Player_*.log`
(`serverId`/`UDMUX`). `GetExtendedUdpTable` remote не содержит, поэтому она
только подтверждает наличие IPv4 UDP-сокета; затем `IcmpSendEcho`. TCP
`www.roblox.com:443` — только fallback с меткой `net`. Не отправляй UDP на
игровой порт.

Проверка: `go vet ./...`, сборка, запуск с Roblox, `0 ms`/`N` (в зависимости
от admin), Alt+Tab → пауза, закрытие Roblox → авто-выход. Для FPS нужен
отдельный запуск консоли от администратора.

## Ручная проверка координат

Компактный пример получения клиентской области Roblox (PowerShell + P/Invoke):

```powershell
Add-Type @"
using System;
using System.Runtime.InteropServices;
public static class W {
  [DllImport("user32.dll")] public static extern bool GetClientRect(IntPtr h, out RECT r);
  [DllImport("user32.dll")] public static extern bool ClientToScreen(IntPtr h, ref POINT p);
  [StructLayout(LayoutKind.Sequential)] public struct RECT { public int Left, Top, Right, Bottom; }
  [StructLayout(LayoutKind.Sequential)] public struct POINT { public int X, Y; }
}
"@
$h = (Get-Process RobloxPlayerBeta).MainWindowHandle
$r = New-Object W+RECT; [W]::GetClientRect($h, [ref]$r) | Out-Null
$p = New-Object W+POINT; [W]::ClientToScreen($h, [ref]$p) | Out-Null
"client=({0},{1}) {2}x{3}" -f $p.X, $p.Y, ($r.Right-$r.Left), ($r.Bottom-$r.Top)
```

Для скриншота области используй `System.Drawing.Bitmap` + `Graphics.CopyFromScreen`.
После теста закрой приложение (Enter) и проверь `Get-Process BssVisuals`.

## Подводные камни

1. **WebView2 и скрытие родителя.** `SW_HIDE` до/во время навигации ломает
   рендер. В проекте окно уводится в `(-32000,-32000)`; не меняй это на hide.
2. **Click-through детей Chromium.** Дочерние окна появляются после навигации;
   поэтому `makeClickThrough` вызывается периодически (500 мс), а не один раз.
3. **Регион vs CSS radius.** `border-radius: 6px` и `CreateRoundRectRgn(...,12,12)`
   должны совпадать.
4. **DPI.** `SetDPIAware` вызывается до окон; координаты физические. Не путай
   с логическими px.
5. **Foreground.** `GetForegroundWindow` может вернуть дочернее окно; проверяй
   `GetAncestor(..., GA_ROOT)`.
6. **SetForegroundWindow.** Windows может отказать; после WebView2 HUD
   возвращает фокус Roblox, но при неудаче нужен клик пользователя.
7. **HUD center.** Центр по клиенту, не по промежутку Honey/Pollen. Не меняй
   без задачи.
8. **Top фиксирован.** При другом окне/UI scale зазор плывёт; `--hud-top`
   подстраивается вручную.
9. **Layered alpha.** BGRA premultiplied; иначе будут чёрные/светлые ореолы.
10. **`--demo`/`--hud-demo`.** Живут 10 секунд; если убить процесс, окна
    уничтожаются ОС, но graceful cleanup не выполняется.
11. **ETW-структуры.** `WNODE_HEADER` — 48 байт (`Version/Linkage` — два
    `ULONG`, не `ULONG64`), `EVENT_TRACE_PROPERTIES.LoggerNameOffset` — 120,
    `EVENT_TRACE_HEADER` — 48, `EVENT_TRACE` — 88. Ошибка раскладки даёт
    `StartTraceW: 161`; проверяй `unsafe.Sizeof/Offsetof` при правках.
12. **ETW и admin.** Системная real-time сессия требует admin/Performance Log
    Users. Не добавляй автоматический UAC; при отказе — `N/A FPS`.
13. **UDP-таблица.** `MIB_UDPROW_OWNER_PID` не содержит remote-адреса; не
    пытайся найти сервер в UDP-таблице. Она проверяет наличие сокета, IP
    берётся из лога; не отправляй кастомные пакеты на игровой порт.
14. **Лог Roblox.** Выбирается последний `*Player_*.log`; `serverId`/`UDMUX`
    сбрасывается при `Client:Disconnect`/`Closing connection`. При нескольких
    клиентах лог не привязан к PID — известное ограничение.
15. **ICMP/TCP.** `IcmpSendEcho` без admin; TCP `net` — не пинг матча. `0 ms`
    возможен. Все таймауты — в `ping_windows.go`.
16. **Auto-exit.** `watchRoblox` проверяет `IsWindow`, а не foreground;
    закрытие игры завершает процесс. Не добавляй авто-реконнект без задачи.
17. **Консоль.** UTF-8 и VT включаются вручную; `--plain` отключает цвета.
18. **Артефакты.** `BssVisuals.exe`, `dist/`, логи, `.opencode/` не коммитить.

## Обновление документации

Матрица «что изменилось → какой документ» — в
[`../AGENTS.md`](../AGENTS.md), раздел 5. Кратко:

- поведение/координаты/фокус → `04-behavior-spec.md`;
- флаги/сборка/запуск → `02-build-and-run.md`;
- пакеты/потоки/окна → `03-architecture.md`;
- границы/статус → `01-overview.md`;
- правила/рецепты/проверка → этот файл;
- планы/вопросы → `06-roadmap-and-open-questions.md`;
- индекс/снимок → `README.md`.

## Definition of Done

См. [`../AGENTS.md`](../AGENTS.md), раздел 10. Минимум: `gofmt`, `go vet`,
сборка с `CGO_ENABLED=0`, ручная проверка, документация, коммит, без push.
