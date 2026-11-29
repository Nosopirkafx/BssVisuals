# 03. Архитектура

## Общая схема

```text
cmd/bssvisuals/main.go
  ├─ console.SetUTF8 / SetTitle / DPI aware
  ├─ splash.Printer                     (баннер, шаги, Ready)
  ├─ roblox.Find / Focus / ClientRect   (WinAPI)
  ├─ go indicator.Run(...)              (нативное layered-окно: точка)
  └─ go hud.Run(...)                    (WebView2: watermark-HUD)
        ├─ buildHTML + embedded stickers
        ├─ WebView2 host window
        ├─ hudSize binding             (JS → Go: размер плашки)
        └─ track loop                  (позиция, фокус, click-through)

main → waitExit()                       (Enter → выход процесса)
```

Точка и HUD работают параллельно, каждый в своей горутине. Главный поток после
запуска ждёт Enter. Процесс завершает всё; отдельного graceful shutdown нет.

## Пакеты

| Пакет | Ответственность |
|---|---|
| `cmd/bssvisuals` | Точка входа, флаги, порядок запуска, ожидание Enter |
| `internal/splash` | ASCII-баннер, строки шагов, цвета, задержки, строка Ready |
| `internal/console` | UTF-8 (CP 65001), ANSI VT, заголовок консоли, IsTTY |
| `internal/roblox` | Поиск окна Roblox, фокус/restore, клиентский прямоугольник |
| `internal/hud` | WebView2 HUD: ассеты, HTML, размер, регион, позиция, фокус, click-through |
| `internal/indicator` | Нативная жёлтая точка: layered-окно, DIB, позиция, фокус |
| `internal/overlay` | Legacy ready-тост (центрированный текст). Сейчас **не используется** `main` |
| `internal/winapi` | Все WinAPI-биндинги, константы, структуры, DPI awareness |

## Последовательность запуска

Нормальный сценарий (`main.go`):

1. `flag.Parse()`.
2. `--version` — печать и выход (до DPI/консоли).
3. `winapi.SetDPIAware()` — per-monitor v2, fallback `SetProcessDPIAware`.
4. `console.SetUTF8()`, `console.SetTitle("BSS Visuals")`.
5. Демо-ветки (`--demo`, `--hud-demo`) — если выбраны, выполняются и выходят.
6. `interactive := console.IsTTY()`; `color := interactive && !plain && EnableVT()`.
7. `splash.New(color, interactive, delay)`; `Banner(version)`.
8. Шаги `core`, `env`, `roblox`.
9. `roblox.Find()`:
   - нет окна → `not running` + note + `waitExit()`;
   - есть → `window found`, `roblox.Focus(hwnd)`.
10. `[hud] preparing overlay`; `pr.Ready("BSS Visuals • Running")`.
11. `go indicator.Run(indicator.Options{Target: hwnd})`.
12. `[hud] watermark online`; `go hud.Run(hud.Options{Target: hwnd, Top: hudTop})`.
13. `waitExit()` — `fmt.Scanln()`.

Порядок важен: точка запускается до HUD, поэтому появляется раньше, пока WebView2
инициализируется.

## HUD: WebView2

### Создание

`hud.Run`:

1. `runtime.LockOSThread()` — поток закрепляется под COM STA.
2. `CoInitializeEx(0, COINIT_APARTMENTTHREADED)`; `defer CoUninitialize`.
3. `buildHTML()`:
   - читает `stickers/*.webp` из `embed.FS`;
   - выбирает случайный файл;
   - кодирует в base64 `data:image/webp;base64,...`;
   - подставляет в `hud.html` вместо `{{STICKER}}`.
4. Запускает `hideWhileLoading` — горутину, которая каждые 10 мс ищет окно с
   заголовком `BSS Visuals HUD` и уводит его в `(-32000, -32000)`. Скрывать
   родителя нельзя: WebView2 перестаёт рендерить.
5. `webview2.NewWithOptions(...)` с окном 1×1 и заголовком `BSS Visuals HUD`.
6. `styleWindow(hwnd)`:
   - убирает caption/thickframe/min/max/sysmenu;
   - ставит `WS_POPUP`;
   - ex-styles: `WS_EX_TOPMOST | WS_EX_TOOLWINDOW | WS_EX_NOACTIVATE | WS_EX_TRANSPARENT`;
   - `SetWindowPos(SWP_FRAMECHANGED|...)`.
7. `w.Bind("hudSize", func(width,height int))`:
   - сохраняет размер в `sizeState`;
   - `applyRegion(hwnd, w, h)` — `CreateRoundRectRgn(0,0,w+1,h+1,12,12)`,
     визуальный radius 6 px;
   - один раз сигналит `ready`.
8. `w.SetHtml(html)`.
9. `go track(...)`.
10. Если `Target != 0` — `roblox.Focus(Target)`, чтобы вернуть фокус игре после
    создания WebView2.
11. Если `Duration > 0` — `time.AfterFunc(Duration, w.Destroy)`.
12. `w.Run()` — блокирующий message loop WebView2.
13. После выхода — `close(stop)`, track завершается.

### Размер и позиция

Размер HUD не задан константой в Go. Его измеряет JS:

```js
window.hudSize(Math.ceil(r.width), Math.ceil(r.height))
```

`r` — `getBoundingClientRect()` элемента `.wm`. JS вызывает это при загрузке,
в `load`, в `requestAnimationFrame` и после `document.fonts.ready`.

`track` ждёт `ready`, затем каждые 50 мс:

- если `Target != 0`:
  - `alive(Target) && isForeground(Target)` иначе скрыть и продолжить;
  - `r, ok := roblox.ClientRect(Target)`;
  - `x = r.X + (r.W - w)/2`;
  - `y = r.Y + opts.Top` (по умолчанию 58).
- если `Target == 0` (демо):
  - `x = (screenWidth - w)/2`;
  - `y = opts.Top`.
- `SetWindowPos(HWND_TOPMOST, x, y, w, h, SWP_NOACTIVATE|SWP_SHOWWINDOW)`.
- при первом показе — `ShowWindow(SW_SHOWNOACTIVATE)`.
- каждые 500 мс — `makeClickThrough(hwnd)`: `WS_EX_TRANSPARENT|WS_EX_NOACTIVATE`
  на host и `EnumChildWindows` по детям Chromium.

HUD центрируется по **клиентской области**, а не по промежутку между Honey и
Pollen. `Top` — фиксированный отступ; низ плашек не измеряется.

### Почему HUD непрозрачный

WebView2 host — обычное окно с непрозрачным фоном `#0F1014` и скруглённым
регионом. Это даёт чёткую плашку без борьбы с per-pixel alpha. Настоящая
прозрачность `rgba(...)` + `backdrop-filter: blur(...)` требует композиции
DirectComposition/WebView2 composition; это отложено. См.
[06-roadmap-and-open-questions.md](06-roadmap-and-open-questions.md).

## Точка: нативное layered-окно

`indicator.Run`:

1. `runtime.LockOSThread()`.
2. `ensureClass()` — регистрирует класс `BSSVisualsIndicator` с `DefWindowProcW`.
3. Создаёт screen DC, memory DC и 32-битную top-down DIB `10×10`.
4. `drawDot` пишет премультиплицированный BGRA:
   - внешний радиус 5 px, внутренний 3.4 px;
   - жёлтый `#FFD23F` (`R=255,G=210,B=63`) внутри;
   - чёрная обводка ~1.6 px;
   - антиалиасинг по расстоянию до центра.
5. Создаёт окно `10×10` с `WS_POPUP` и ex-styles
   `LAYERED|TRANSPARENT|TOPMOST|TOOLWINDOW|NOACTIVATE`.
6. `UpdateLayeredWindow(..., ULW_ALPHA)` — задаёт содержимое и размер.
7. Каждые 50 мс:
   - `position(Target)`:
     - `Target == 0` (демо): `x = screenWidth - 20`, `y = 10`, видима;
     - иначе: `alive && isForeground`, затем
       `x = client.X + client.W - 10 - 10`, `y = client.Y + 10`;
   - если видима — `SetWindowPos(HWND_TOPMOST, ..., SWP_NOACTIVATE|SWP_SHOWWINDOW)`
     и при необходимости `ShowWindow(SW_SHOWNOACTIVATE)`;
   - если не видима — `ShowWindow(SW_HIDE)`;
   - `pump()` — `PeekMessage/Translate/Dispatch`.
8. `Duration > 0` — выход по дедлайну (демо 10 с); иначе цикл до выхода процесса.

Точка не имеет дочерних окон, поэтому click-through достаточно на host.
`WS_EX_NOACTIVATE` и `SW_SHOWNOACTIVATE` не дают ей забрать фокус.

## Legacy ready-тост (`internal/overlay`)

`overlay.Show` — старый центрированный текст `BSS Visuals • Ready`:

- создаёт layered-окно с per-pixel alpha;
- рисует текст в маску через GDI, композитит жёлтый цвет + тень;
- следует за окном, пока оно живо;
- держит `duration`, затем плавно гасит за 500 мс;
- скрывается/останавливается, если окно свернуто/закрыто;
- **не** проверяет foreground: если бы тост использовался, он мог бы остаться
  поверх другого приложения на время показа.

Сейчас `main` его не импортирует. `--demo` показывает точку, а не тост. Пакет
остаётся как задел; не удаляй без отдельного решения.

## Фокус и видимость

HUD и точка используют одинаковую логику:

```text
visible = IsWindow(target)
       && IsWindowVisible(target)
       && !IsIconic(target)
       && (GetForegroundWindow() == target
           || GetAncestor(GetForegroundWindow(), GA_ROOT) == target)
```

- Alt+Tab / Win+D / другое приложение → `visible=false` → `ShowWindow(SW_HIDE)`.
- Возврат в игру → `visible=true` → `SetWindowPos(..., SWP_SHOWWINDOW)`.
- Сворачивание → `IsIconic` → скрыто.
- Закрытие → `IsWindow`/`ClientRect` → скрыто; приложение продолжает ждать Enter.

Функции `alive`/`isForeground` продублированы в `hud` и `indicator`. Если меняешь
семантику фокуса, меняй обе копии и документируй.

## Геометрия и DPI

`winapi.SetDPIAware()` включает per-monitor v2, поэтому координаты — физические
пиксели. Формулы:

```text
HUD:    x = client.X + (client.W - hud.W) / 2
        y = client.Y + top
Точка:  x = client.X + client.W - 10 (margin) - 10 (size)
        y = client.Y + 10 (margin)
Демо HUD:   x = (screen.W - hud.W) / 2; y = top
Демо точка: x = screen.W - 20;          y = 10
```

Замеренный пример (не универсальная константа):

| Параметр | Значение |
|---|---|
| Клиент Roblox | `(219,217) 1494×599` |
| Низ плашек Honey/Pollen | `56 px` от верха клиента |
| HUD top | `58 px` |
| Зазор | `2 px` |
| HUD размер | `286×38` (измеряется JS) |
| HUD позиция | `(823,275)` |
| Точка окно | `10×10` на `(1693,227)` |
| Жёлтая заливка | `(1695,229)–(1700,234)` (6×6) |

При другом размере окна/UI scale низ плашек смещается, а `Top` остаётся
фиксированным. Авто-привязки нет; подстройка — `--hud-top`.

## Потоки

| Поток/горутина | Что делает |
|---|---|
| Main | splash, поиск/фокус Roblox, запуск горутин, ожидание Enter |
| HUD goroutine | COM STA, WebView2, `w.Run()`, message loop |
| HUD track goroutine | позиция, фокус, click-through, 50 мс |
| Indicator goroutine | Win32 layered-окно, DIB, позиция, 50 мс, message pump |
| `hideWhileLoading` | поиск окна HUD и увод за экран, 10 мс (короткоживущая) |

`runtime.LockOSThread` обязателен для HUD (COM STA) и точки (Win32-окно).
Главный поток не блокируется оверлеями.

## Ошибки и деградация

| Сбой | Поведение |
|---|---|
| WebView2 Runtime отсутствует | `[hud] webview2 unavailable`; HUD не создаётся; точка работает |
| Ассеты HUD не читаются | `[hud] assets unavailable`; HUD не создаётся |
| Окно Roblox не найдено | `[roblox] not running`; ожидание Enter |
| Не удалось сфокусировать Roblox | Оверлеи не появятся, пока игра не станет foreground; фокус вручную |
| Roblox закрыт | Оверлеи скрываются; приложение ждёт Enter |
| Сбой создания окна точки | `Run` молча возвращается; HUD может работать |
| Процесс убит | ОС уничтожает окна; graceful cleanup не выполняется |

## Файловая карта

```text
cmd/bssvisuals/main.go                 вход, флаги, запуск
internal/console/console_windows.go    UTF-8, VT, title, IsTTY
internal/splash/splash.go              баннер/шаги/Ready
internal/splash/banner.txt             ASCII BSS
internal/roblox/roblox.go              Find/Focus/ClientRect
internal/hud/hud.go                    WebView2 lifecycle, track, click-through
internal/hud/hud.html                  разметка/стили HUD, N/A
internal/hud/stickers/*.webp           3 стикера (embed)
internal/indicator/indicator.go        точка, layered-окно, drawDot
internal/overlay/overlay.go            legacy ready-тост (не используется)
internal/winapi/winapi.go              WinAPI bindings/constants/structs
AGENTS.md                              правила агента
docs/*.md                              документация
fps_ping_plan.md                       план FPS/пинга (не реализация)
```

## Зависимости

- `github.com/jchv/go-webview2` — WebView2 host, bind/eval, message loop.
- `github.com/jchv/go-winloader` — транзитивная зависимость WebView2.
- `golang.org/x/sys` — транзитивная/косвенная; прямой WinAPI в проекте — `syscall`.
- `CGO_ENABLED=0`; нативных `.dll` в поставке нет.

Новые зависимости — только после согласования (см. `AGENTS.md`).

## Ключевые проектные решения

1. **WebView2 для HUD, нативное layered-окно для точки.** HTML/CSS удобен для
   текста/стикера/анимаций; точка — это 10 px, её проще нарисовать в DIB.
2. **HUD непрозрачный.** Настоящая прозрачность/блюр требуют DirectComposition;
   отложено, чтобы не усложнять MVP.
3. **Фиксированный `Top`.** Стабильно и просто; авто-привязка к низу плашек —
   отдельная задача.
4. **Скрытие по foreground.** Решает проблему Alt+Tab/Win+D; и HUD, и точка
   используют одно правило.
5. **Никаких инъекций/чтения памяти.** Внешний WinAPI-подход; FPS/пинг — тоже
   должны оставаться внешними (см. `fps_ping_plan.md`).
