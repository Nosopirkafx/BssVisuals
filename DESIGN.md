# DESIGN.md — Visual Design System

## 1. Design direction

A compact, restrained desktop interface with neutral surfaces, subtle outlines, crisp typography and modest corner rounding. The visual language is independent of product functionality. Prioritize information density, alignment and readability over decoration. Avoid oversized headings, excessive whitespace, glassmorphism, glowing borders and unnecessary gradients.

All measurements and colors below are reconstructed from visual references, not original source code. Non-default theme colors are approximate interpretations of their previews.

## 2. Theme system

Use semantic tokens throughout. Never hardcode a theme color inside an individual component. All themes share identical geometry, typography and layout.

| Token | White | Black (default) | Pine Tree | Amethyst | Porcelain |
|---|---|---|---|---|---|
| `background` | #F7F7F7 | #101010 | #101913 | #17131F | #F3F0E8 |
| `chrome` | #F1F1F1 | #121212 | #111C16 | #1B1626 | #ECE8DF |
| `surface` | #FFFFFF | #181818 | #151F19 | #201A2B | #FCFAF5 |
| `surface-raised` | #F2F2F2 | #202020 | #1C2A21 | #2A2138 | #F0EBE2 |
| `surface-hover` | #EAEAEA | #282828 | #233429 | #352947 | #E9E1D5 |
| `border` | #DADADA | #333333 | #35473C | #463A57 | #D9D0C2 |
| `border-subtle` | #E7E7E7 | #2B2B2B | #29392F | #382E48 | #E5DED3 |
| `text` | #171717 | #F3F3F3 | #E6EFE8 | #F1EAF8 | #302820 |
| `text-muted` | #666666 | #A6A6A6 | #A0B4A6 | #B5A7C6 | #82766A |
| `text-disabled` | #999999 | #666666 | #65776B | #786B89 | #A89C90 |
| `accent` | #171717 | #F0F0F0 | #315844 | #C59AE8 | #963E32 |
| `on-accent` | #FFFFFF | #171717 | #FFFFFF | #20152B | #FFFFFF |
| `input` | #FFFFFF | #202020 | #18251D | #251D32 | #FFFCF7 |

### Theme character

- **White:** clean neutral whites, pale gray separators, black primary controls.
- **Black:** near-black canvas, slightly lighter panels, white primary controls. Avoid pure black and harsh white borders.
- **Pine Tree:** deep forest-green tinted neutrals, subdued green accent; not a bright green interface.
- **Amethyst:** dark purple-tinted neutrals with soft lavender accents; no neon glow.
- **Porcelain:** warm ivory surfaces, beige-gray outlines and muted brick-red accents.

Use semantic status colors sparingly. Preserve readable contrast in every theme; adjust reconstructed tokens when necessary to meet WCAG AA for normal text. Accent colors are primarily for selected controls and emphasis, not large decorative surfaces.

## 3. Geometry and spacing

All dimensions are CSS pixels at a nominal desktop scale.

| Element | Recommended value |
|---|---|
| Spacing scale | 4, 6, 8, 10, 12, 16, 20, 24, 32 px |
| Main content padding | 20–24 px |
| Gap between major panels | 10–14 px |
| Card internal padding | 12–16 px |
| Card corner radius | 12–14 px |
| Nested panel radius | 8–10 px |
| Button / input radius | 4–6 px |
| Main navigation item radius | 8–10 px |
| Toggle radius | Full pill |
| Border thickness | 1 px |
| Compact control height | 26–30 px |
| Standard control height | 32–36 px |
| Header height | 64–72 px |
| Sidebar width | 176–184 px |
| Table row height | 44–52 px |

Keep corners consistent by component type. Do not apply pill rounding to every button or panel. Borders should define structure without dominating it. Use little or no shadow; surface contrast and outlines provide separation.

## 4. Typography

Use a neutral sans-serif such as Inter, Segoe UI or a system sans-serif stack. The exact reference font is unknown.

| Role | Size | Weight | Line height |
|---|---:|---:|---:|
| Page heading | 24 px | 650–700 | 1.2 |
| Section heading | 16 px | 600–650 | 1.3 |
| Card heading | 14–15 px | 600–650 | 1.35 |
| Body / navigation | 13–14 px | 400–500 | 1.4 |
| Control label | 12–13 px | 500–600 | 1.35 |
| Metadata / helper text | 11–12 px | 400 | 1.4 |

Use sentence case, compact labels and restrained hierarchy. Align numerical values consistently; use tabular numerals where appropriate. Avoid decorative typefaces, wide tracking and excessive uppercase.

## 5. Composition and space distribution

- Use a full-width application shell with a single horizontal navigation bar. Align identity and navigation on the left, auxiliary controls on the right.
- Separate the header from the workspace with a thin horizontal border.
- Use either a full-width content area or a fixed-width left sidebar with a flexible main workspace. The sidebar is separated by a vertical border rather than a floating card.
- Place the page heading above the content, aligned to the same left edge as the panels.
- Use a grid with consistent 12 px gutters. Typical two-column proportions are 60:40 or 42:58 depending on content needs. Equal columns are appropriate for equally important groups.
- Align adjacent panel edges and row baselines. Let wide panels span the full grid when necessary.
- Inside cards, place the title at the top left and optional secondary controls at the top right. Use a subtle divider between header and body when useful.
- Arrange related fields in compact rows or two-column groups. Keep labels above values where space permits. Align switches and actions to the right.
- Let content determine card height. Stretch adjacent cards only when it improves alignment. Do not force content to fill the entire viewport vertically; unused workspace may remain empty.
- For a persistent bottom action area, use a thin top separator and an inset horizontal panel, with contextual information on the left and actions on the right.
- Avoid nested cards without a clear hierarchy. Use dividers for related rows instead of enclosing every row in a separate box.

## 6. Component styling

### Panels and cards

Solid `surface` fill, 1 px `border`, 12–14 px radius. Keep headings compact. Secondary information uses `text-muted`. Use internal horizontal rules for repeated rows.

### Navigation

Inactive items are transparent, with small monochrome outline icons and medium-weight labels. Active top-level items use a contrasting filled background and `on-accent` text. Active sidebar items use a subdued raised fill, subtle outline and optionally a narrow leading indicator. Do not use large colored navigation blocks.

### Buttons

Primary: solid `accent` fill and `on-accent` text. Secondary: neutral raised or transparent fill with a thin border. Ghost: transparent with hover fill. Keep icons 14–16 px and text centered vertically. Disabled controls remain legible but visually subdued.

### Inputs and dropdowns

Compact rectangular controls with `input` fill, 1 px border and 4–6 px radius. Use muted labels and small chevrons. Align controls in rows with consistent heights. Focus uses a clearly visible outline.

### Switches and selection controls

Compact switches approximately 28 × 15 px, fully rounded track and circular thumb. Off: muted track and subdued thumb. On: contrasting track and thumb. Radio controls approximately 13–14 px. Segmented controls use a shared outlined container with a distinct selected segment.

### Tables and lists

Place rows inside one rounded panel. Use a muted header row, thin horizontal separators, compact vertical padding and consistent column alignment. Avoid heavy vertical gridlines and alternating high-contrast backgrounds. Align row icons and text to a common baseline.

### Progress indicators

Use thin horizontal tracks around 4 px high, with subtle neutral backgrounds and theme-aware fill. Place labels and numerical values above or beside the track. Avoid oversized gauges unless explicitly needed.

### Icons

Use consistent 14–18 px outline icons with approximately 1.5 px strokes for interface controls. Reserve colored imagery for meaningful content, not decorative chrome. Keep icon containers small and subtly rounded.

### Theme selector

Display theme options as equal-sized compact preview cards. Each preview should show a miniature shell, sidebar, panel and accent control using its own palette. Place a radio indicator and theme label beneath the preview. Selected cards receive a slightly stronger outline and raised surface. Suggested card width: 130–140 px; radius: 12 px.

## 7. Interaction and responsive behavior

These are implementation recommendations, not observed animation specifications.

- Hover: subtle surface change, no layout movement.
- Pressed: slightly stronger surface contrast.
- Focus-visible: 1–2 px contrasting outline with a small offset.
- Disabled: subdued foreground and border; no hover effect.
- Transitions: 100–160 ms for color and border changes; respect reduced-motion preferences.
- Preserve the compact desktop layout around 1000 px viewport width. At narrower widths, wrap or stack panels before controls become unreadable. Allow the main content area to scroll independently of persistent navigation where appropriate.
- Theme changes must not alter dimensions, spacing or component positions.

## 8. Implementation constraints

Use this document only as a visual specification. It does not prescribe product features, page names, data, copy, domain-specific imagery or business logic. Build new content using the same semantic tokens, compact geometry and composition rules. Do not copy reference branding or functionality. Maintain consistent alignment, readable contrast and a restrained desktop aesthetic across every screen.
