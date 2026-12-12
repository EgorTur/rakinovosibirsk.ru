# OpenDesign: установка и настройка

OpenDesign — локальный AI-workspace для дизайна. Он запускает ваш coding agent (OpenCode, Claude Code, Codex, Cursor и др.) и генерирует HTML-прототипы, страницы, презентации и изображения.

Важно:
- OpenDesign **не экспортирует в Figma**. Его результат — HTML/CSS, PDF, PNG, PPTX.
- Figma можно читать через Figma MCP для сценария Figma → код, но не наоборот.
- Если нужен именно редактируемый Figma-файл, используйте Google Stitch, Relume или UX Pilot.

## Что уже есть в проекте

- `design-systems/raki-nsk/DESIGN.md` — фирменная система «Атмосферный» (палитра, шрифты, компоненты).
- `assets/references/concept-final.png` — выбранный концепт.
- `docs/FIGMA_IMPORT.md` — заметки по переносу в Figma.
- `opencode.json` — ручная настройка Figma MCP.

## Требования

- Node.js `~24`.
- pnpm `10.33.2`.
- Git.
- OpenCode CLI в `PATH`.
- Linux: собирать из исходников; готового Linux-десктопа нет.
- Docker — альтернатива, но локальные CLI-агенты внутри контейнера не видны.

## Фактическая установка (2026-12-08)

- Node `v24.23.0` установлен из tarball в `~/.local/node-v24.23.0`; симлинки `node`, `npm`, `npx`, `corepack` лежат в `~/.local/bin`.
- pnpm `10.33.2` активирован через Corepack.
- OpenCode CLI `v2.2.7`: `~/.local/bin/opencode` → `/opt/OpenCode/resources/opencode-cli`.
- Исходники OpenDesign: `~/open-design`, sparse checkout `apps`, `packages`, `scripts`, `design-systems`, `design-templates`, `skills`, `tools` (папка `tools/` нужна для `pnpm tools-dev`).
- GitHub напрямую в этой среде нестабилен; исходники получены через `gh-proxy.com`.
- Фирменная система скопирована в `~/open-design/design-systems/raki-nsk`.
- Установка зависимостей: `pnpm install --frozen-lockfile`.

## 1. Node 24 и pnpm

Сейчас в системе Node 12, OpenDesign с ним не запустится.

```bash
# nvm
curl -o- https://raw.githubusercontent.com/nvm-sh/nvm/v0.40.3/install.sh | bash
source ~/.nvm/nvm.sh
nvm install 24
nvm use 24
node -v
```

Затем:

```bash
corepack enable
corepack prepare pnpm@10.33.2 --activate
pnpm -v
```

Должно быть `10.33.2`.

## 2. OpenCode CLI в PATH

CLI уже лежит здесь:

```text
/opt/OpenCode/resources/opencode-cli
```

Симлинк:

```bash
mkdir -p ~/.local/bin
ln -sf /opt/OpenCode/resources/opencode-cli ~/.local/bin/opencode
opencode --version
```

Если `~/.local/bin` не в `PATH`, добавьте в `~/.bashrc`:

```bash
export PATH="$HOME/.local/bin:$PATH"
```

## 3. Установка из исходников

```bash
git clone https://github.com/nexu-io/open-design.git ~/open-design
cd ~/open-design
pnpm install
pnpm tools-dev run web
```

Откройте URL, который напечатает `tools-dev`. Порты динамические, не подставляйте их вручную.

Первый запуск может быть долгим: ставятся зависимости, включая `better-sqlite3` и `sharp`.

## 4. Подключение OpenCode

В UI OpenDesign:

1. Settings → Models & providers.
2. Local CLI → Rescan.
3. Выберите OpenCode.
4. Создайте проект и попробуйте промпт.

Если OpenCode не появился:

```bash
opencode --version
```

Команда должна работать в том же окружении, из которого запущен OpenDesign.

Опционально — открыть проекты OpenDesign внутри OpenCode:

```bash
cd ~/open-design
pnpm --filter @open-design/daemon build
./node_modules/.bin/od mcp install opencode --print
./node_modules/.bin/od mcp install opencode
```

Не используйте системный `od`: на Linux это `/usr/bin/od` (octal dump). Только `./node_modules/.bin/od` или полный путь.

## 5. Docker-альтернатива

Если локальный OpenCode не нужен и вы готовы работать через BYOK/OpenDesign Cloud:

```bash
git clone https://github.com/nexu-io/open-design.git ~/open-design
cd ~/open-design/deploy
cp .env.example .env
openssl rand -hex 32
```

Вставьте токен в `.env`:

```env
OD_API_TOKEN=ваш_токен
```

Запуск:

```bash
docker compose up -d
```

Откройте:

```text
http://127.0.0.1:7456
```

Остановка:

```bash
docker compose down
```

Ограничение: контейнер не видит host-CLI `opencode`, поэтому локальный OpenCode-адаптер в Docker не заработает без отдельной настройки. Для OpenCode используйте установку из исходников.

## 6. Figma MCP (опционально)

OpenDesign не экспортирует в Figma. Figma MCP нужен для чтения макета и генерации кода.

В OpenCode V2 официальный путь — плагин:

```bash
opencode plugin add 'git+github.com/anomalyco/opencode.git#path:packages/plugins/figma'
```

Затем:

1. Удалите старую ручную запись `mcp.servers.figma` из `opencode.json`, чтобы не было конфликта.
2. Откройте `/mcps`.
3. Выберите `figma` и войдите в Figma.
4. Попросите агента вызвать `whoami`.

Лимиты Figma MCP:
- Starter: до 20 read-вызовов в месяц.
- Full/Dev seat: до 200 вызовов в день.
- Запись в canvas — remote MCP + Full seat, сейчас бесплатно в бете.

## 7. Проект «Раки»

1. Скопируйте систему в OpenDesign:

```bash
cp -r design-systems/raki-nsk ~/open-design/design-systems/
```

2. В OpenDesign выберите дизайн-систему `Raki Nsk — Atmospheric`.
3. Добавьте `assets/references/concept-final.png` как reference.
4. Промпт:

```text
Build the atmospheric landing page for a boiled-crayfish shop in Novosibirsk.
Use the Raki Nsk — Atmospheric design system: dark wood, cream, gold, crayfish red.
Slogan: «Свежесть. Качество. Доставка.»
Keep the phrase «честный вес».
Sections: header, hero, categories, popular products, advantages,
cooking, size chart, delivery/payment, contacts, footer.
Mobile-first. No crabs, shrimp, wholesale, discounts, reviews,
calculator, or online payment. Use [ЦЕНА], [ТЕЛЕФОН], [АДРЕС] placeholders.
```

5. Экспортируйте HTML/PDF/PNG.
6. Дальше верстайте на Go + templ + HTMX по `docs/DESIGN_TZ.md`.

## 8. Частые проблемы

- `node: bad option` или ошибка engines — остался Node 12. Переключитесь на 24.
- `pnpm: command not found` — не включён Corepack.
- `od` открывает octal dump — используйте `./node_modules/.bin/od`.
- OpenCode не найден — проверьте `opencode --version` и нажмите Rescan.
- Figma OAuth падает — используйте официальный плагин и OpenCode V2; удалите ручной `mcp.servers.figma`.
- Docker не видит локальный CLI — используйте source-установку.
- OpenDesign 0.x — ожидайте шероховатости, делайте бэкапы проектов.

## Ссылки

- https://open-design.ai
- https://github.com/nexu-io/open-design
- https://github.com/nexu-io/open-design/blob/main/QUICKSTART.md
- https://developers.figma.com/docs/figma-mcp-server/
