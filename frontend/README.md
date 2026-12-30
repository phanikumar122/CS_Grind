# CS Grind 2027 — Frontend

Next.js 16 (App Router), React 19, TypeScript, Tailwind CSS 4, shadcn/ui (Radix), Lucide, and Excalidraw 0.18.1 (MIT).

## Routes

| Route | Purpose |
|---|---|
| `/` | Redesigned blueprint landing page: live quote/date, interactive 52-week year map, daily shape, route chapters, toolkit, CTAs |
| `/login`, `/register` | Auth forms (register includes explicit reminder opt-in) |
| `/dashboard` | Today's Grind: real daily DSA + Core topics, objectives, completion toggles, streak, progress |
| `/roadmap` | All 365 days in expandable weekly sections; search, month filter, AI & agents filter |
| `/progress` | Streaks, progress breakdown, 12-month activity calendar |
| `/whiteboards`, `/whiteboards/[id]` | Excalidraw list + editor with autosave, associations, conflict handling |
| `/todo` | Empty-by-default personal tasks; create, edit, complete, filter, and delete. Saved per account in this browser using local storage; no cross-device sync or study-task imports. |
| `/settings` | Profile, daily reminder toggle, password change |

## Development

```bash
pnpm install --frozen-lockfile
pnpm dev          # http://localhost:3000; proxies /api/* to http://localhost:8080
pnpm lint
pnpm typecheck
pnpm test         # Vitest utility tests
pnpm build
```

- `API_INTERNAL_URL` controls the `/api/*` rewrite destination (default `http://localhost:8080`; Docker build uses `http://api:8080`).
- In production, Caddy routes `/api/*` directly to the Go API so cookies stay first-party.
- `output: "standalone"` is enabled; the Dockerfile runs `.next/standalone/server.js`.
- Excalidraw fonts are self-hosted under `public/excalidraw-assets/fonts`; `EXCALIDRAW_ASSET_PATH` is set to `/excalidraw-assets/` before the client-only editor loads. Its MIT license is in `public/licenses/EXCALIDRAW-LICENSE.txt`.
- Fonts: Bricolage Grotesque (display), Geist (body), Geist Mono (data/labels).
- Light and dark themes follow your system preference on the first visit. Use the sun/moon button on the landing page, auth screens, or app header to switch; the choice persists across reloads. Notifications and the whiteboard editor follow the selected theme.

See the repository root [README](../README.md) and [`docs/architecture.md`](../docs/architecture.md).
