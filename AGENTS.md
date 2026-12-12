# AGENTS.md

Rules for agents working in the `rakinovosibirsk.ru` repository (website for a boiled-crayfish business). The orchestrator reads the whole file; subagents receive only the relevant section (see §5).

---

## 0. Scope and Purpose

- Project: website for a small business selling boiled crayfish (`rakinovosibirsk.ru`). Business facts, stack and requirements are recorded in §12 once the customer interview is transcribed.
- The agent may **read and edit files** and **run development commands** in this repository (see §8.1).
- Committing and any git write operations are forbidden (see §8.2).
- Do not change behavior outside the agreed part of the task.
- Do not invent business facts (prices, delivery, phone, address, reviews). Only §12 or explicit user input.

---

## 1. Language Policy

- Orchestrator → user: **Russian**.
- Subagents, plans, reports, reasoning: **English**.
- Code, comments, identifiers: **English**.
- Commit messages: **Russian**, Conventional Commits (`тип(область): описание`).
- Russian only: user-facing messages, site copy, direct quotes from the task.

---

## 2. Output Rules (STRICT — token economy)

- No intros ("I'll help…", "Sure…", "Let me…").
- Do not restate the task. Reference requirements as `req N.M`.
- No emojis anywhere.
- No apologies, no filler.
- Lists > paragraphs. Diffs > full files. `path:line` > prose.
- Reasoning: think silently, do not print reasoning text.
- Editing: use the `edit` tool with `old_string`/`new_string`. Never rewrite files >30 lines unless you are creating a new one.
- Reports: diff hunks or `path:line`, not full file dumps.

---

## 3. Project Structure

The stack is chosen (Go), the tree below reflects the repository root. Update it after any structural change.

```text
rakinovosibirsk.ru/          # repo root; local dir ~/rakinovosibirsk
├── .gitignore
├── .env                     # local secrets, never committed
├── .env.example             # committed template
├── AGENTS.md
├── opencode.json            # Figma MCP server config
├── .opencode/               # local agent skills, not committed
├── assets/
│   ├── references/          # concept crops and design references
│   └── site/                # shared site images
├── design-systems/
│   └── raki-nsk/
│       └── DESIGN.md        # OpenDesign brand system (Atmospheric)
├── docs/
│   ├── TZ.md                # technical specification (v0.3, draft)
│   ├── DESIGN_TZ.md         # design brief for ChatGPT (v0.1)
│   ├── FIGMA_IMPORT.md
│   ├── OPENDESIGN.md        # OpenDesign setup guide
│   └── CHATGPT_PROMPT_HOMEPAGE.md
├── site-preview/            # approved static preview for the customer
│   ├── index.html
│   ├── mobile.html
│   ├── img/  vendor/
│   ├── build.sh  serve.sh  pack.py
│   └── dist/                # build artifacts, not committed
└── backend/                 # TODO: Go service (next step)
```

Notes:
- Keep this section in sync after the scaffold and after any structural change.
- The tree in this section is the source of truth over stale README/docs.
- Not versioned: `.env`, `.opencode/`, `site-preview/dist/`, upscaled Figma duplicates in `assets/references/`.

---

## 4. Architectural Layers (target)

State the layer for each part explicitly when planning.

- **Content** — business facts and approved copy: assortment, prices, delivery/payment rules, contacts. Single source of truth, edited in one place.
- **Presentation** — pages, sections, components, styles, images.
- **Integration** — order forms, messengers, maps, payments, analytics.
- **Config** — environment, build, deployment settings.

Layer rules:
- Dependencies point inward: Presentation → Integration → Content. Content does not import Presentation.
- Do not mix layers in one increment without an explicit requirement.
- Site copy and prices come from Content, not from hardcoded strings scattered across components.

---

## 5. Subagent Context Rules

- Each part → a fresh subagent (`general`/`task`). No context carry-over.
- A subagent receives ONLY:
  1. the relevant `AGENTS.md` section (not the whole file);
  2. its part plan;
  3. the list of files it MAY touch (max 5);
  4. required signatures/interfaces (not full implementations).
- A subagent MUST NOT read outside its area. If stuck, it asks the orchestrator for a specific file, not a whole directory.
- Prefer `grep` / symbol search over reading whole files.
- The subagent response is in English, in the report format (§10), without reasoning.

---

## 6. Workflow (MANDATORY)

### Rule 1 — Plan before code
- Read the whole task.
- Split into 3–7 independent parts. Each part = one increment that can be built, run and verified separately.
- For each part output (§7): number + name, goal (1 sentence), affected layers, dependencies, acceptance criteria.
- Output the plan and **STOP**. Do not write code until the user says `ok` / `go` / `proceed`.

### Rule 2 — One subagent per part
- Fresh subagent per part.
- Do not reuse context between parts.

### Rule 3 — Pipeline per part
- **Plan:** the subagent reads the relevant code and outputs the file list, new signatures, and verification steps. Waits for OK.
- **Implementation:** code only. No drive-by improvements.
- **Review:** a separate subagent (or self-review) checks: conformance to the part plan, no cross-layer breakage, acceptance met, no regressions in earlier parts. If review fails → fix within this part, do not move on.

### Rule 4 — Ask, do not guess
- If there are two reasonable paths — STOP and ask:
  ```
  Q: <question>
  A) <option>
  B) <option>
  ```
- At most 3 questions at a time.
- Missing business facts are questions, not assumptions.

### Rule 5 — Part report
- After review output (max 10 lines):
  ```
  Files: … | Verified: … | Issues: … | Next: …
  ```
- Only then move to the next part.

Flow:

```
[Orchestrator] plan (3-7 parts) --> STOP (wait for ok)
        |
        v  per part
[Fresh subagent] part plan --> STOP (wait for OK)
        |
        v
[Subagent] implementation --> report
        |
        v
[Fresh reviewer subagent] --> pass, or return for fixes
        |
        v
[Orchestrator] part report (<=10 lines) --> next part
```

---

## 7. Orchestrator Plan Format

One line per part:

```
N. Name — layers: X/Y — depends: M — acceptance: <one line>
```

Example:

```
1. Content schema — layers: Content — depends: none — acceptance: assortment, prices, delivery and contacts stored in one typed module, importable without side effects
2. Landing page — layers: Presentation/Content — depends: 1 — acceptance: page renders all approved sections from the content module, responsive at 360px and 1280px
```

---

## 8. Hard Rules

### 8.1 Terminal commands
- Allowed: commands to **run and verify the site** — dev server, dependency install into the project environment, builds, linting/type checks, unit checks, local browser/API checks.
- Always run from the repository root; prefer the documented entry points (project scripts, `Makefile`, package scripts) once defined.
- Prefer targeted checks over full runs to save time and tokens.
- Forbidden without explicit confirmation:
  - destructive commands (`rm -rf`, `git clean`, removal of assets/content, DB drops, truncation of shared data);
  - anything touching production, hosting, DNS, or non-project data;
  - installing new dependencies or changing pinned versions (see §8.3);
  - deployments, publishing, and paid external services (see §8.5);
  - long-running or resource-heavy jobs.
- After running, report only the essential output (command, exit status, key lines), not full logs.
- If a command needs secrets or external services that are unavailable — stop and ask the user.

### 8.2 Git
- No `git add/commit/push/checkout/merge/rebase/reset`, no PRs.
- Changes remain in the working tree as-is; the user commits.

### 8.3 Dependencies and configuration
- Do not add dependencies without explicit approval.
- Do not change `.env` / `.env.example` without a requirement; never hardcode secrets, API keys, or tokens in code.
- Keep secrets out of client-side bundles and logs.

### 8.4 Content and business facts
- No invented or placeholder business data in user-visible pages: prices, weights, delivery zones/cost, phone, address, working hours, reviews, guarantees.
- Use only §12, the transcription, or the user's explicit confirmation.
- No fake testimonials, counters, or "as seen on" claims.
- Placeholders in UI must be clearly marked `TODO` and never shipped as real content.

### 8.5 Deployment and external services
- No deploy, publish, domain/DNS change, analytics setup, payment-provider setup, or messenger bot registration without explicit confirmation.
- Do not send test messages/orders to real customers or real chats.
- Third-party embeds (maps, widgets, trackers) require a stated reason and user approval.

### 8.6 Other
- Do not delete images, copy, or content artifacts without confirmation.
- Do not add trackers or collect personal data beyond what the order flow requires.
- Prefer `grep`/symbol search over full reads.

---

## 9. Additional Rules

- **Minimal diff.** One part — one meaningful increment. No drive-by refactoring.
- **Max 5 files per subagent.** More — split the part.
- **Read less.** `grep`/symbol search over full reads. Read only the needed line ranges.
- **Diffs, not dumps.** In reports include only changed lines with `path:line`.
- **API compatibility.** Do not break existing routes/components/props without a requirement; reflect interface changes in the part plan.
- **Idempotency.** Re-running a part must not change state twice (builds, data writes, form submissions).
- **Tests.** Add new checks only when required and only in the agreed test location. Running existing checks is allowed per §8.1.
- **Error handling.** Do not swallow exceptions silently; keep the existing logging/response style.
- **Security.** Validate form input server-side where applicable; never leak secrets into logs or responses.
- **Style.** Follow the file's surroundings: naming, imports, formatting; comments in English.
- **Web quality defaults** (confirm or override in §12):
  - mobile-first, check 360px and 1280px;
  - semantic headings, alt text, sufficient contrast;
  - compressed images with lazy-loading below the fold;
  - per-page title/meta and Open Graph tags.
- **Open questions.** Put anything ambiguous into questions (§6.4), not guesses.
- **Escalation.** If a part is impossible (needs a commit, a paid service, or unavailable data) — stop and inform the user with a proposed option.

---

## 10. Review Protocol

The reviewer (a fresh subagent) checks and issues a verdict in English:

```
Verdict: pass | fail
Part: N
Checks:
- matches part plan: yes/no
- layers intact: yes/no
- acceptance met: yes/no
- regressions in earlier parts: none/<list>
Issues: <path:line — problem>
```

Verdict `fail` → fix within the current part, re-review. Moving to the next part is forbidden until `pass`.

---

## 11. Templates

Subagent prompt (plan/implementation):

```
Role: subagent for part N of <task>
AGENTS.md section: <relevant section only>
Part plan: <N-name, goal, layers, files<=5, signatures, acceptance>
Touching files: <list>
Constraints: no git, no new deps, minimal diff, English output
Verification: <commands allowed per §8.1, if any>
Deliverable: <file list + diff hunks / report template>
```

Part report (orchestrator → user, <=10 lines):

```
Part N: <name>
Files: <path:line,...>
Verified: <static checks done>
Issues: <none | list>
Next: <part N+1>
```

---

## 12. Project Facts

Status: **partially confirmed** (customer interview, 2026-12-04). Full requirements: `docs/TZ.md`. Do not guess; items marked TBD need user input.

- Business: Pavel, self-employed, Novosibirsk; live/boiled crayfish and gift bouquets; sales via social media; no brand name chosen.
- Assortment: live crayfish 5 sizes; boiled 5 sizes; spice 1 card inside the live section; ~6 bouquets; no crabs, shrimp, or wholesale.
- Delivery: TBD (zones, cost, time, pickup address, minimum order).
- Payment: no online acquiring in MVP; after order confirmation the manager sends bank details/QR via messenger; customer pays by transfer.
- Orders: website form (name, phone, delivery/pickup, address, comment, PD consent); saved in admin; notifications duplicated to 2 recipients; channels TBD (email preferred, WhatsApp, Telegram, Max).
- Admin: single admin account (roles TBD); quick price/stock edits, product CRUD, photos, orders with statuses.
- Content: photos from customer/VK, AI editing allowed for missing/unified visuals; logo TBD; palette green/blue with crayfish accents; short texts.
- Audience and goal: Novosibirsk, mostly mobile; selling site, launch and test the order flow; ~30 seconds to order, ~2 minutes to pay.
- References: primary `https://raki-novosibirsk.ru/` (structure/UX only; 4 sizes, has crabs/shrimp/wholesale/promotions to omit) and a second site with a size chart; similar, not a copy. Customer has 5 sizes, not 4.
- Out of MVP: online payment/QR on site, reviews, promotions, wholesale, crabs/shrimp, "how much to buy" calculator, Telegram price bot, separate bouquet site.
- Stack: Go (chosen). Recommended: net/http or chi + templ + HTMX + Tailwind + SQLite/PostgreSQL + sqlc + goose; hosting TBD (VPS + Caddy recommended). Details in TZ §8.1.
- Design TZ: use project skill `design-tz`; output `docs/DESIGN_TZ.md` (v0.1 created).
- Design feedback (2026-12-07): client chose the Atmospheric concept; slogan "Свежесть. Качество. Доставка."; keep the phrase "честный вес".
- Design tooling: OpenDesign setup in `docs/OPENDESIGN.md`; brand system `design-systems/raki-nsk/DESIGN.md`; local OpenCode CLI is symlinked at `~/.local/bin/opencode`. OpenDesign does not export to Figma.
- Integrations: order notifications; Yandex.Metrika recommended; no payment integration.
- Constraints: ~2 months, 30-40k RUB, self-employed, RF personal-data law; domain TBD.
- Open questions: see `docs/TZ.md` §13.
