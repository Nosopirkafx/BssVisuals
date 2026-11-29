# Skills — локальная коллекция

Все скиллы скачаны напрямую из исходных репозиториев (актуальный `main` на 2026-11-29),
папка = имя скилла, внутри — полный набор файлов (`SKILL.md` + `references/`, `scripts/`, `assets/`).

## Что внутри

| Скилл | Источник | Коммит |
|---|---|---|
| `brainstorming` | [obra/superpowers](https://github.com/obra/superpowers) | `22f0b463` |
| `executing-plans` | obra/superpowers | `22f0b463` |
| `writing-plans` | obra/superpowers | `22f0b463` |
| `using-superpowers` | obra/superpowers | `22f0b463` |
| `verification-before-completion` | obra/superpowers | `22f0b463` |
| `requesting-code-review` | obra/superpowers | `22f0b463` |
| `receiving-code-review` | obra/superpowers | `22f0b463` |
| `subagent-driven-development` | obra/superpowers | `22f0b463` |
| `using-git-worktrees` *(= «git-worktrees»)* | obra/superpowers | `22f0b463` |
| `systematic-debugging` | obra/superpowers | `22f0b463` |
| `test-driven-development` | obra/superpowers | `22f0b463` |
| `writing-skills` | obra/superpowers | `22f0b463` |
| `dispatching-parallel-agents` | obra/superpowers | `22f0b463` |
| `finishing-a-development-branch` | obra/superpowers | `22f0b463` |
| `diagnosing-superpowers` | obra/superpowers | `22f0b463` |
| `diagnosing-bugs` | [mattpocock/skills](https://github.com/mattpocock/skills) | `e4bb5d96` |
| `grilling` | mattpocock/skills | `e4bb5d96` |
| `grill-me` | mattpocock/skills | `e4bb5d96` |
| `design` | [nextlevelbuilder/ui-ux-pro-max-skill](https://github.com/nextlevelbuilder/ui-ux-pro-max-skill) | `968fb315` |
| `ui-styling` | nextlevelbuilder/ui-ux-pro-max-skill | `968fb315` |
| `ui-ux-pro-max` | nextlevelbuilder/ui-ux-pro-max-skill | `968fb315` |
| `design-system` | nextlevelbuilder/ui-ux-pro-max-skill | `968fb315` |
| `brand` | nextlevelbuilder/ui-ux-pro-max-skill | `968fb315` |
| `skill-creator` | [anthropics/skills](https://github.com/anthropics/skills) | `e4bb5d96` |
| `impeccable` | [pbakaus/impeccable](https://github.com/pbakaus/impeccable) | `89dd7ea1` |
| `agent-desktop` | [vercel-labs/agent-desktop](https://github.com/vercel-labs/agent-desktop) | `e3d65c25` |
| `agent-desktop-windows` | vercel-labs/agent-desktop | `e3d65c25` |
| `ui-check` | [hitsuaoko-creator/ui-check](https://github.com/hitsuaoko-creator/ui-check) | `b7399fea` |

## Примечания

- **`git-worktrees`** — в superpowers скилл называется `using-git-worktrees`, папка оставлена
  канонической, чтобы совпадало с `name:` во frontmatter.
- **`design-system` и `brand`** добавлены как зависимости: `design` ссылается на
  `../brand/scripts/*` и `../design-system/scripts/*`.
- **`ui-check`** — единственный публичный скилл с таким именем (аудит соответствия вёрстки
  макету MasterGo). Если имелся в виду другой `ui-check` — папку можно заменить.
- **`agent-desktop`** — это скилл-обёртка над CLI `agent-desktop` (vercel-labs), сам CLI
  ставится отдельно (`npm i -g @vercel/agent-desktop`). В системе уже установлен.
- Часть скиллов содержит дополнительные поля frontmatter (`license`, `argument-hint`,
  `allowed-tools`, `metadata`) — это оригинальный вид из репозиториев.

## Где лежат и как подключены

Скиллы лежат в `.opencode/skills/` этого проекта — это штатная проектная папка,
OpenCode подхватывает её автоматически при запуске в этой директории
(и в любом подкаталоге). Ничего дополнительно настраивать не нужно.

Проверка после запуска: в списке доступных скиллов должно быть 27 из 28;
`grill-me` не показывается намеренно (у него в оригинале `disable-model-invocation: true`)
— он вызывается явно: `@grill-me`.

Чтобы скиллы были доступны во всех проектах, скопируй их глобально:

```powershell
Copy-Item -Recurse .\.opencode\skills\* "$env:USERPROFILE\.config\opencode\skills\"
```

Чтобы убрать — просто удали `.opencode\skills` (или отдельные папки внутри).
