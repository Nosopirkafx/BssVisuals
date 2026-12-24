# 05. Разработка и проверка

## Карта репозитория (только проект)

```text
cmd/bssvisuals/main.go                 вход, флаги, запуск
internal/console/console_windows.go    UTF-8, VT, title, IsTTY
internal/splash/splash.go              баннер/шаги/Ready
internal/splash/banner.txt             ASCII BSS
internal/roblox/roblox.go              Find/Focus/ClientRect/PID
internal/webui/server.go               локальная страница, API и состояние
internal/webui/config.go               Current.bssv, профили и библиотека
internal/webui/settings.js             WebUI и HUD editor
internal/nativeui/window_windows.go    обнаружение окна Gio и цикл событий
internal/nativeui/shell.go              тема Black, шапка и навигация Gio
internal/nativeui/pages.go              Overview и предварительные экраны
internal/nativeui/debug_panel.go        панель отладки, выбор шрифта и веса вкладок
internal/nativeui/fonts.go              загрузка встроенных статических WOFF
internal/nativeui/fonts/                шрифты Google Fonts и тексты лицензий SIL OFL
internal/appearance/*.go               модель оверлеев, темы и геометрия
internal/hud/hud.go                    Watermark renderer, WebView2, track
internal/hud/hud.html                  разметка/стили Watermark HUD
internal/hud/stickers/*.webp           3 стикера (embed)
internal/indicator/indicator.go        точка, layered-окно, drawDot
internal/overlay/precision_windows.go  захват экрана, детектор и окно Buff Panel
internal/overlay/boost_detection.go   распознавание Red Boost и Focus
internal/overlay/overlay.go            старый ready-тост
internal/winapi/winapi.go              WinAPI bindings/constants/structs
AGENTS.md                              правила агента
docs/*.md                              документация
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
go build -trimpath -ldflags "-s -w -H windowsgui" -o BssVisuals.exe ./cmd/bssvisuals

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

### HUD: позиция и размер

Файл: `cmd/bssvisuals/main.go`, флаг:

```go
hudTop := flag.Int("hud-top", appearance.DefaultWatermarkTop, "watermark top offset in px from the Roblox client top")
```

- `--hud-top` задаёт начальную позицию по Y; пользовательские X/Y из профиля
  имеют приоритет.
- Редактор позиции — `Visuals → HUD Editor` в WebUI и `Visuals → HUD Editor` в
  Gio (`internal/nativeui/hud_editor*.go`): перетаскивание и целочисленные
  X/Y на эталоне `1920×1080`. Обе панели имеют независимые координаты. В Gio
  клавиатурное перемещение стрелками и `Shift` не поддерживается.
- При перетаскивании центр прилипает к оси схемы в пределах `14 px`; красные
  защищённые зоны нельзя перекрывать.
- Размер обеих панелей независимо регулируется слайдером `Size` от `75%`
  до `150%`, шаг `1%`. `Opacity` меняет общую непрозрачность каждой панели
  от `0%` до `100%`. Сохраняются в `scale`, `opacity`, `buffScale`, `buffOpacity`.
- Обновляй `docs/04-behavior-spec.md`, `docs/03-architecture.md` и быстрый
  снимок в `docs/README.md` при смене геометрии.

### HUD: стикеры

Папка: `internal/hud/stickers/*.webp`.

- `//go:embed hud.html stickers/*.webp` подхватывает все WebP.
- Пользователь выбирает одну картинку из встроенной или пользовательской
  библиотеки; загрузки копируются в `%APPDATA%\BssVisuals\library`.
- Если картинка не выбрана или недоступна, HUD может показывать текстовую
  ватермарку без изображения.
- Держи картинки маленькими; они попадают в бинарник.
- Проверка: выбери изображение в библиотеке и проверь его в превью и HUD.
- Обнови количество/описание в `docs/04` и `docs/03`, если оно изменилось.

### Точка: размер, цвет, отступ

Файл: `internal/indicator/indicator.go`.

- `dotSize = 10`, `margin = 10` — окно и отступ.
- Цвет в `drawDot`: `yellowR/G/B` (`#FFD23F`).
- Толщина обводки: `innerR := outerR - 1.6`.
- Проверка: `.\BssVisuals.exe --demo`; снять правый верхний угол экрана.
- Обнови `docs/04` и `docs/03`.

### Фокус HUD/точки

Функции проверки живого окна и foreground реализованы в `internal/hud`,
`internal/indicator` и `internal/overlay`. Все три оверлея должны совпадать
по правилу видимости.

- Сейчас видимость: окно живо, видимо, не свёрнуто и Roblox/его дочернее окно
  в foreground.
- При изменении синхронизируй все три проверки; при желании вынеси их в общий пакет, но это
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

### Buff Panel и распознавание баффов

Реализация: `internal/overlay/precision_windows.go` и
`internal/overlay/boost_detection.go`.

- Цикл запускается только при наличии WebUI-настроек, работает каждые `200 мс`
  и использует `BitBlt` для снимка верхней части клиентского окна Roblox.
- Настройки читаются через callback; выбранный набор `BuffPanelSettings`
  определяет, какие детекторы запускать.
- `ShowStacks` включает чтение счётчика внутри границ уже распознанного
  значка. `inventoryscan.ReadBuffStack` возвращает 0 при сомнительном чтении;
  панель сохраняет таймер. Формат строки `Red Boost | x5`, значение стака
  и таймер используют акцентный цвет темы. `HideMaxStacks` скрывает только `x10`, оставляя
  распознавание и отсчёт активными.
- Не добавляй чтение памяти игры, хуки или игровые UDP-пакеты.
- Таймеры: Red Boost `15 с`, Focus `20 с`, Precision `60 с`, Stinger и Bear Morph `30 с`. Время вычисляется
  по доле оставшейся заливки значка.
- Панель рендерит только выбранные активные строки и скрывается при пустом списке.
  Пресеты задают выбранный список баффов.
- При `1.00×` панель `189 px` шириной; строка — `33 px`. X/Y читаются из отдельного
  `BuffPosition` и проходят проверку защищённых зон через `HUDPlacement`.
- При потере foreground Roblox захват приостанавливается. Не держи GDI capture
  в фоне и очищай ресурсы при выходе.
Проверяй выключенную панель, пустой выбор и скрытие неактивных строк,
Red/White preset, таймеры, Alt+Tab, скрытие Roblox и выход из игры.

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
После теста закрой приложение из WebUI или через Photon Bee в трее и проверь
`Get-Process BssVisuals`.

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
7. **HUD position.** Пользователь задаёт расположение в `Visuals → HUD`.
   Начальная позиция ватермарки по Y — `100 px`; пользовательские координаты
   хранятся относительно эталона `1920×1080`.
8. **Protected zones.** Новые оверлеи и масштаб ватермарки должны проходить
   проверку столкновения целиком; недостаточно проверять только точку X/Y.
9. **Layered alpha.** BGRA premultiplied; иначе будут чёрные/светлые ореолы.
10. **`--demo`/`--hud-demo`.** Живут 10 секунд; если убить процесс, окна
    уничтожаются ОС, но graceful cleanup не выполняется.
11. **Pixel detection.** Палитра и фон могут меняться. Проверяй распознавание
    на разных фонах и состояниях баффа; избегай детектора по одному цвету.
12. **Сглаживание пропусков.** Для всех поддерживаемых баффов пропуски до `2 с`
    сглаживаются с продолжением отсчёта. При отключении выбора или смене
    foreground сбрасывай старые образцы. Регрессии проверяются на фрагментах
    реальных кадров в `internal/overlay/testdata`.
13. **Захват верхней полосы.** Размер захватываемого прямоугольника следует
    клиентской области. Не делай снимок, когда Roblox не foreground.
14. **Roblox Sync.** Контроллер проверяет `IsWindow`, закрытие игры останавливает сессию. Не добавляй авто-реконнект без задачи.
15. **Запуск без консоли.** GUI-сборка использует `-H windowsgui`; `--version` проверяй через конвейер PowerShell.
16. **Артефакты.** `BssVisuals.exe`, `dist/`, логи, `.opencode/` не коммитить.

## Обновление документации

Матрица «что изменилось → какой документ» — в [индексе](README.md). Кратко:

- поведение/координаты/фокус → `04-behavior-spec.md`;
- флаги/сборка/запуск → `02-build-and-run.md`;
- пакеты/потоки/окна → `03-architecture.md`;
- границы/статус → `01-overview.md`;
- правила/рецепты/проверка → этот файл;
- планы/вопросы → `06-feature-plan.md`;
- индекс/снимок → `README.md`.

## Definition of Done

См. [`../AGENTS.md`](../AGENTS.md). Минимум: `gofmt`, `go test`, `go vet`,
сборка с `CGO_ENABLED=0`, ручная проверка, документация, коммит, без push.
