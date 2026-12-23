# 03. Архитектура

## Общая схема

```text
cmd/bssvisuals/main.go
  ├─ console.SetUTF8 / SetTitle / DPI aware
  ├─ splash.Printer                     (баннер, шаги, Ready)
  ├─ roblox.Find / Focus / ClientRect   (WinAPI)
  ├─ webui.Start                        (локальный WebUI + профили)
  │     └─ nativeui.Window.Open         (интерфейс Gio при запуске и по запросу)
  ├─ winapi.StartTray                   (значок Photon Bee)
  ├─ go indicator.Run(...)              (нативное layered-окно: точка)
  ├─ go hud.Run(...)                    (WebView2: Watermark HUD)
  │     ├─ WebView2 host + embedded assets
  │     ├─ hudSize binding               (JS → Go: размер ватермарки)
  │     └─ track loop                    (позиция, фокус, click-through)
  ├─ go overlay.RunPrecision(...)       (захват экрана + Buff Panel)
  └─ watchRoblox + exit channels        (закрытие игры/WebUI/трей → выход)

WebUI API → appearance.Watermark        (настройки для обоих оверлеев)
WebUI API → crafting.Calculate          (BETA-расчёт по выбранному рецепту и общей библиотеке)
```

Точка, WebView2 HUD и панель баффов работают независимо от главного потока.
WebUI хранит текущее состояние и сообщает об изменениях обоим оверлеям. После
открытия страницы настроек консоль отсоединяется; приложение завершается по
команде из WebUI/трея или при закрытии окна Roblox.

## Пакеты

| Пакет | Ответственность |
|---|---|
| `cmd/bssvisuals` | Точка входа, флаги, запуск UI/оверлеев, watchdog и выход |
| `internal/splash` | ASCII-баннер, строки шагов, цвета, задержки, строка Ready |
| `internal/console` | UTF-8 (CP 65001), ANSI VT, заголовок консоли, IsTTY |
| `internal/roblox` | Поиск окна Roblox, фокус/restore, клиентский прямоугольник, PID |
| `internal/webui` | Локальный HTTP UI/API, состояние, конфиги, профили и библиотека изображений |
| `internal/nativeui` | Основное окно Gio и Debug Panel в том же процессе, отдельные циклы событий, верхняя навигация и предварительные экраны |

Overview получает начало сеанса из настроек WebUI и время последнего сохранения
инвентаря через `Session.InventorySavedAt`. Пока Overview видим, данные
обновляются раз в секунду. Демонстрационный переключатель HUD и текущая карточка
Update Log хранятся в состоянии окна Gio.
Счётчики Frequently Used хранятся в одном файле `%APPDATA%\BssVisuals\Usage.json`.
WebUI передаёт открытие известного раздела через локальный `POST /api/usage`;
Gio вызывает тот же метод `Session.RecordFeatureUse`. Снимок счётчиков
используется для выбора четырёх популярных функций, запись сериализуется
отдельным mutex. Внешних сетевых запросов нет.
В `internal/nativeui/sections.go` боковые меню Visuals и Tools имеют независимый
выбор раздела, который сохраняется в состоянии окна. Прокручивается только
основная область справа. При смене подраздела отрисовывается одна боковая
панель с вертикальной анимацией выбора, затухание применяется только к
правой области. Смена верхней вкладки использует анимацию всей страницы.

`internal/nativeui/watermark.go` и `watermark_layout.go` отвечают за Builder,
Properties, переключатели и нативный предпросмотр. `WatermarkConnection`
получает снимки текущих настроек и библиотеки через `Session.Watermark` и
`Session.LibrarySnapshot`, а изменения отправляет по существующим loopback
маршрутам `/api/watermark` и `/api/library`, с теми же правилами проверки,
сохранения и уведомления HUD. `winapi.ChooseImageFile` открывает системный
диалог для импорта изображения. Диалог и чтение файла выполняются в отдельной
горутине, результат обрабатывается в цикле Gio, который остаётся доступен для
сообщений Windows. Предпросмотр Gio рисует статический кадр
изображения и использует миниатюры, реальные ассеты остаются в библиотеке.
| `internal/crafting` | Встроенные рецепты, иконки и рекурсивный расчёт материалов |
| `internal/inventoryscan` | Захват видимого окна Roblox и распознавание материалов каталога |
| `internal/appearance` | Настройки ватермарки/Buff Panel, размеры, темы, шрифты, координаты и защищённые зоны |
| `internal/hud` | WebView2 Watermark и Buff Panel: ассеты, HTML, снимки кадров, позиция, фокус, click-through |
| `internal/indicator` | Нативная жёлтая точка: layered-окно, DIB, позиция, фокус |
| `internal/overlay` | Pixel detection для баффов, передача строк HUD и резервное GDI-окно Buff Panel; также содержит старый ready-тост |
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
  - нет окна → `not running` + note, приложение завершает запуск;
   - есть → `window found`, `roblox.Focus(hwnd)`.
10. `[hud] preparing overlay`; `pr.Ready("BSS Visuals • Running")`.
11. Запускаются WebUI и значок Photon Bee в трее.
12. `go overlay.RunPrecision(...)` начинает распознавание выбранных баффов,
    если WebUI создал сессию настроек.
13. `go indicator.Run(...)` и `go hud.Run(...)` создают точку и ватермарку.
14. `watchRoblox(hwnd)` — горутина, которая каждые 500 мс проверяет `IsWindow`.
15. Открывается локальная страница настроек, затем вызывается `nativeui.Window.Open`
    для того же экземпляра окна, который зарегистрирован в WebUI.
    Консоль отсоединяется. Выход доступен из WebUI, трея или при закрытии Roblox.

Порядок важен: точка запускается до HUD, поэтому появляется раньше, пока WebView2
инициализируется.

## HUD: WebView2

Страница HUD со встроенными шрифтами записывается во временный
`bssvisuals-hud-*.html` и открывается через локальный `file:` URL.
Это позволяет загрузить страницу размером больше ограничения 2 МБ у
`NavigateToString`. После штатного закрытия HUD временный файл удаляется.

### Создание

`hud.Run`:

1. `runtime.LockOSThread()` — поток закрепляется под COM STA.
2. `CoInitializeEx(0, COINIT_APARTMENTTHREADED)`; `defer CoUninitialize`.
3. `buildHTML()`:
   - читает HTML ватермарки и встроенные стикеры из `embed.FS`;
   - готовит WebView2-страницу; выбранный стикер и состав блоков поступают из
     актуального состояния WebUI.
4. Запускает `hideWhileLoading` — горутину, которая каждые 10 мс ищет окно с
   заголовком `BSS Visuals HUD (<PID>)` этого процесса и уводит его в `(-32000, -32000)`. Скрывать
   родителя нельзя: WebView2 перестаёт рендерить.
5. `webview2.NewWithOptions` создаёт окно 1×1. Оно остаётся за экраном
   и рассчитывает макет и шрифты. На экран выводится отдельное layered-окно.
6. JavaScript рисует фон, текст и стикер на canvas. Биндинг `hudFrame`
   передаёт изменившийся кадр в PNG. Go проверяет размеры и декодирует кадр.
7. `track` передаёт кадр как премультиплицированные BGRA-пиксели через
   `UpdateLayeredWindow`. Прямоугольник измеряется через `getBoundingClientRect()`.
8. При завершении цикла WebView2 останавливается трекинг и освобождаются окна.

### Размер и позиция

`track` обновляется по уведомлениям Windows, при поступлении кадра и по
резервному таймеру раз в 250 мс. Пользовательская позиция ватермарки берётся
из `WatermarkPosition`; для нового профиля используется центр по горизонтали
и верхний отступ `100 px`. В демо используется центр первичного экрана и
`--hud-top`. При потере фокуса видимый слой скрывается.

Для пользовательских позиций `appearance.HUDPlacement` масштабирует координаты
из схемы 1919×1079 под текущий клиент. Ватермарка и панель баффов используют
тот же набор защищённых прямоугольников, который WebUI получает из `/api/hud-layout`.
Горизонтальная привязка `centerX` пересчитывает X по фактической ширине кадра;
в защищённых зонах приоритет отдаётся ближайшему свободному положению по той же оси.

### Прозрачность и свечение HUD

Нативное окно получает фон и скругления из кадра canvas. `Opacity` влияет
на общий альфа-коэффициент слоя и отдельного слоя `Glow`. По умолчанию 100%.
Buff Panel рисуется отдельным canvas в той же странице WebView2, используя
`buffs.css` и `buffs.js`. Цвета и шрифт задаются CSS, масштаб и геометрия
передаются из Go. Биндинг `buffFrame` передаёт PNG с номером версии, старые
кадры отбрасываются. `buffLayer` размещает независимое layered-окно; пока
WebView2 не готов, работает прежний GDI-рендерер. При готовности он скрывается.
`BuffOpacity` применяется к отдельному премультиплицированному BGRA-слою.
Исходная геометрия `172×30 px` на строку умножается на базовый коэффициент
`BuffPanelBaseScale = 110%` и пользовательский `BuffScale`. При `1.00×`
получается `189×33 px` после округления. WebUI получает тот же коэффициент
как `buffBaseScale` из `/api/hud-layout`.

## Распознавание баффов и Buff Panel

`main` запускает `overlay.RunPrecision` с функцией чтения актуальных настроек
из WebUI. Цикл работает каждые `200 мс` и останавливается вместе с приложением.
При потере фокуса Roblox оверлей скрывается и сканирование приостанавливается.

### Поток данных

```text
WebUI controls → PUT /api/watermark → appearance.Watermark.BuffPanel
                                         ↓
overlay.RunPrecision ← current settings callback
  → BitBlt верхней полосы клиентского окна Roblox
  → анализ цвета/формы значков и уровня заливки
  → таймеры Red Boost / Focus / Precision / Stinger / Bear Morph
  → BuffSource.Publish → WebView2 canvas → layered Buff Panel (189 px wide, 33 px per row at 1.00×)
```

Захват делается через GDI (`BitBlt`) из клиентской области. Панель не читает
память Roblox и не использует игровые сетевые пакеты. Для таймеров из высоты
оставшейся заливки оценивается доля полной длительности: Red Boost — `15 с`,
Focus — `20 с`, Precision — `60 с`, Stinger и варианты Bear Morph — `30 с`. Red Boost определяет размер плитки по двум
нижним полосам заливки и уточняет её границу по цвету красного цветка.
Precision проверяет форму черенка с порогом контраста, зависящим от яркости фона.
Stinger проверяет красную заливку `#EA2223` и цвет серебристой диагонали лезвия.
Bear Morph проверяет цвет заливки и геометрию шести независимых вариантов.
Шаблон Black Bear откалиброван по игровому кадру: цвет нижней заполненной
части плитки `#656C73`, затемнённой — около `#555F68`. На двух кадрах плитки
размером `38×38` детектор возвращает `1 с` и `24 с` при высоте заливки
1 и 30 px соответственно.
Для Polar Bear цвет заполненной нижней части уточнён до `#DCDCDB`.
Тест на игровом кадре проверяет `19 с`; на его искусственно затемнённой
копии с одной оставшейся строкой заливки — `1 с`.
Mother Bear и Science Bear используют отдельные цветовые шаблоны в исходном
размере `38×38 px` с нижней заливкой `#BDAF6D` и `#B38D4C` соответственно.
Верхняя часть шаблонов восстановлена по цветам на игровых кадрах с частичной
заливкой. Четыре кадра проверяют Mother Bear (`8` и `15 с`) и Science Bear
(`6` и `17 с`) при разном фоне, без ложного распознавания других морфов.
Краткие пропуски баффов до `2 с` сглаживаются с продолжением отсчёта.
Новый Bear Morph появляется после двух последовательных положительных
замеров с интервалом `200 мс`, чтобы единичное ложное распознавание не создавало строку.
При включённом `Show stacks` детекторы Red Boost, Focus и Precision передают границы найденных плиток в
`inventoryscan.ReadBuffStack`. Белые символы счётчика `x1`–`x10` сравниваются
с шаблонами двух порогов яркости. Нераспознанное число не влияет на таймер,
а его последнее значение удерживается до `2 с`.
`HideMaxStacks` скрывает `x10` на уровне отображения. Настройки `showStacks`
и `hideMaxStacks` сохраняются внутри `buffPanel` в конфигурациях. Значение
стака и таймер используют акцентный цвет текущей темы HUD. Stinger и Bear Morph
не передаются детектору стаков.

`BuffPanelSettings` хранит `Enabled`, настройки стаков и пять отслеживаемых категорий.
Рендерятся только выбранные активные баффы; пустой список скрывает
окно. Для Bear Morph выводятся все активные варианты. Пресет `Red`
выбирает все пять категорий, `White` — все кроме Red Boost.
При загрузке старого профиля сохраняется выбор баффов, а `mode` приводится к
`dynamic`. Поле сохраняется в JSON только для совместимости с предыдущей сборкой;
из модели работающей панели и локального API оно удалено.

`appearance.HUDPlacement` размещает панель по `BuffPosition`, масштабируя
координаты схемы `1919×1079` под текущую клиентскую область и избегая
защищённых зон.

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
7. По уведомлению Windows или раз в 250 мс по запасному таймеру:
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

## Старый ready-тост (`internal/overlay/overlay.go`)

`overlay.Show` — старый центрированный текст `BSS Visuals • Ready`:

- создаёт layered-окно с per-pixel alpha;
- рисует текст в маску через GDI, композитит жёлтый цвет + тень;
- следует за окном, пока оно живо;
- держит `duration`, затем плавно гасит за 500 мс;
- скрывается/останавливается, если окно свернуто/закрыто;
- **не** проверяет foreground: если бы тост использовался, он мог бы остаться
  поверх другого приложения на время показа.

Сейчас `main` его не вызывает. `--demo` показывает точку, а не тост. Пакет
`internal/overlay` также содержит действующий детектор баффов и окно Buff Panel;
не путай эти части и не удаляй пакет как legacy.

## Фокус и видимость

HUD, точка и Buff Panel отображаются только при активном окне Roblox:

```text
visible = IsWindow(target)
       && IsWindowVisible(target)
       && !IsIconic(target)
       && (GetForegroundWindow() == target
           || GetAncestor(GetForegroundWindow(), GA_ROOT) == target)
```

- Alt+Tab / Win+D / другое приложение → оверлеи скрываются; захват и
  распознавание баффов приостанавливаются.
- Возврат в игру → оверлеи снова показываются; распознавание продолжается.
- Сворачивание → оверлеи скрыты, захват пикселей остановлен.
- Закрытие → `watchRoblox` закрывает `quit`, главный цикл завершает процесс.

Проверки `alive`/`isForeground` находятся в `hud`, `indicator` и `overlay`.
Если меняешь семантику фокуса, синхронизируй поведение всех трёх оверлеев.

## Уведомления об окне Roblox

`roblox.WatchWindow` получает внешние WinEvent-уведомления о геометрии окна,
фокусе и сворачивании на отдельном потоке с очередью сообщений. HUD и точка
получают сигналы по своим каналам с буфером на одно обновление. При переносе
HUD без изменения размеров используется `SWP_NOSIZE`. При выходе подписки снимаются.

## Геометрия и DPI

`winapi.SetDPIAware()` включает per-monitor v2, поэтому координаты — физические
пиксели. Формулы:

```text
HUD:    x = client.X + watermarkPosition.X * client.W / 1919
        y = client.Y + watermarkPosition.Y * client.H / 1079
Buff:   x = client.X + buffPosition.X * client.W / 1919
        y = client.Y + buffPosition.Y * client.H / 1079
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

Пользовательские координаты сохраняются относительно схемы `1919×1079` и
масштабируются под текущий размер клиентской области. Начальная позиция
ватермарки использует верхний отступ `100 px`; пользователь может изменить её
перетаскиванием или полями X/Y в HUD editor. Авто-привязки к плашкам Honey/Pollen
нет.

## Потоки

| Поток/горутина | Что делает |
|---|---|
| Main | `app.Main()`, платформенный цикл Gio |
| `run` goroutine | splash, поиск/фокус Roblox, запуск горутин и ожидание выхода |
| Native UI goroutine | цикл событий основного окна Gio, запускается вместе с WebUI или по `POST /api/native/open` |
| Debug Panel goroutine | выбор шрифта и параметров анимаций для основного окна Gio; передача состояния под mutex и запрос перерисовки через `Invalidate()` |
| HUD goroutine | COM STA, WebView2, `w.Run()`, message loop |
| HUD track goroutine | позиция, фокус, click-through, уведомления Windows |
| Buff detection loop | снимок верхней части окна раз в 200 мс, анализ и таймеры |
| Indicator goroutine | Win32 layered-окно, DIB, позиция, уведомления Windows, message pump |
| `watchRoblox` | `IsWindow` каждые 500 мс, закрывает `quit` |
| `hideWhileLoading` | поиск окна HUD и увод за экран, 10 мс (короткоживущая) |

`runtime.LockOSThread` обязателен для HUD (COM STA), точки и окна Buff Panel
(Win32-окна). Главный поток не блокируется оверлеями.

## Ошибки и деградация

| Сбой | Поведение |
|---|---|
| WebView2 Runtime отсутствует | `[hud] webview2 unavailable`; HUD не создаётся; точка работает |
| Ассеты HUD не читаются | `[hud] assets unavailable`; HUD не создаётся |
| Окно Roblox не найдено | `[roblox] not running`; ожидание Enter |
| Не удалось сфокусировать Roblox | Оверлеи не появятся, пока игра не станет foreground; фокус вручную |
| Roblox закрыт | Оверлеи скрываются, `watchRoblox` завершает приложение |
| Бафф не распознан | После допустимого короткого пропуска его строка скрывается |
| Buff Panel выключена или список пуст | Окно Buff Panel скрыто |
| Захват пикселей недоступен | Таймеры не обновляются; ложные игровые данные не подставляются |
| Сбой создания окна точки | `Run` молча возвращается; HUD может работать |
| Процесс убит | ОС уничтожает окна процесса; штатная очистка ресурсов не выполняется |

## Файловая карта

```text
cmd/bssvisuals/main.go                 вход, флаги, запуск
internal/console/console_windows.go    UTF-8, VT, title, IsTTY
internal/splash/splash.go              баннер/шаги/Ready
internal/splash/banner.txt             ASCII BSS
internal/roblox/roblox.go              Find/Focus/ClientRect/PID
internal/webui/server.go               локальная страница, API и состояние
internal/webui/crafting.go             каталог, иконки и API расчёта крафта
internal/webui/config.go               Current.bssv, профили и каталог изображений
internal/webui/settings.js             WebUI-настройки и HUD editor
internal/webui/crafting.js             интерфейс калькулятора и пример инвентаря
internal/webui/crafting.css             оформление вкладки Crafting Calculator
internal/crafting/catalog.go            каталог, пример инвентаря и расчёт
internal/crafting/recipes.json          встроенные рецепты
internal/crafting/icons/*.webp          встроенные иконки ингредиентов
internal/appearance/*.go               модель HUD, размеры, темы и защищённые зоны
internal/hud/hud.go                    WebView2 lifecycle, Watermark renderer, track
internal/hud/hud.html                  разметка HUD и передача кадров
internal/hud/stickers/*.webp           3 стикера (embed)
internal/indicator/indicator.go        точка, layered-окно, drawDot
internal/overlay/precision_windows.go  захват экрана, детектор и окно Buff Panel
internal/overlay/boost_detection.go   распознавание Red Boost и Focus
internal/overlay/overlay.go            старый ready-тост, не вызывается
internal/winapi/winapi.go              WinAPI bindings/constants/structs
AGENTS.md                              правила агента
docs/*.md                              документация
```

## Зависимости

- `github.com/jchv/go-webview2` — WebView2 host, bind/eval, message loop.
- `gioui.org` — нативный интерфейс настроек, первый этап; `app.Main()` занимает главный поток, прежний сценарий запуска выполняется в goroutine и завершает процесс после выполнения своих `defer`.
- `github.com/jchv/go-winloader` — транзитивная зависимость WebView2.
- `golang.org/x/sys` — транзитивная/косвенная; прямой WinAPI в проекте — `syscall`.
- `CGO_ENABLED=0`; нативных `.dll` в поставке нет.

Новые зависимости — только после согласования (см. `AGENTS.md`).

## Ключевые проектные решения

1. **WebView2 для HUD, нативное layered-окно для точки.** HTML/CSS удобен для
   текста/стикера/анимаций; точка — это 10 px, её проще нарисовать в DIB.
2. **Внешнее распознавание.** Баффы определяются по снимку верхней полосы через
   GDI; внутренние данные Roblox не читаются.
3. **Пользовательская позиция HUD.** Ватермарка и Buff Panel имеют отдельные
   координаты; HUD editor блокирует области игрового интерфейса.
4. **Скрытие по foreground.** Решает проблему Alt+Tab/Win+D; и HUD, и точка
   используют одно правило.
5. **Никаких инъекций/чтения памяти.** Внешний WinAPI и анализ пикселей;
   кастомные UDP-пакеты не отправляются.
6. **Авто-выход.** `watchRoblox` завершает приложение при закрытии игры.
