# 05. Разработка и проверка

## Карта репозитория (только проект)

```text
cmd/bssvisuals/main.go                 вход, флаги, запуск
internal/console/console_windows.go    UTF-8, VT, title, IsTTY
internal/splash/splash.go              баннер/шаги/Ready
internal/splash/banner.txt             ASCII BSS
internal/roblox/roblox.go              Find/Focus/ClientRect
internal/hud/hud.go                    WebView2 lifecycle, track, click-through
internal/hud/hud.html                  разметка/стили HUD
internal/hud/stickers/*.webp           3 стикера (embed)
internal/indicator/indicator.go        точка, layered-окно, drawDot
internal/overlay/overlay.go            legacy ready-тост (не используется)
internal/winapi/winapi.go              WinAPI bindings/constants/structs
AGENTS.md                              правила агента
docs/*.md                              документация
fps_ping_plan.md                       план FPS/пинга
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
hudTop := flag.Int("hud-top", 58, "watermark top offset in px from the Roblox client top")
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

### Будущие метрики (FPS/пинг)

Только после утверждения плана `fps_ping_plan.md`.

- HUD уже принимает размер через `w.Bind("hudSize", ...)`.
- Для обновления текста из Go используй `w.Dispatch(func(){ w.Eval(...) })`:
  `Eval` должен выполняться на UI-потоке WebView2, не из произвольной горутины.
- В HTML добавь функцию вида `window.setMetrics({ping, fps})`, которая меняет
  `#ping`/`#fps`; до реальных данных оставь `N/A`.
- Не добавляй сеть/ETW/новые зависимости без согласования.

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
11. **Консоль.** UTF-8 и VT включаются вручную; `--plain` отключает цвета.
12. **Артефакты.** `BssVisuals.exe`, `dist/`, логи, `.opencode/` не коммитить.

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
