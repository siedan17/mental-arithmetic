# mental-arithmetic

## goal
- webapp to train mental arithmetic (and/or math in general).
- AI powered.
- Gamification.

## plan
- ~~first without AI and rudimentary challenges.~~ ✔ version 0.1: rounds of 10 random calculations
  (`+ - * :` with numbers 1–100, answers within 5 % count), duration and score at the end.
- Go backend and react ui.
- next: difficulty levels, statistics over several rounds, then AI.

## structure
- `backend/`: Go HTTP server. `GET /api/challenge` returns a calculation, `POST /api/check` checks an answer.
  Serves the built UI from `ui/dist` if it exists.
- `ui/`: React + TypeScript (Vite).

## run

Needs Go ≥ 1.22 and Node.js ≥ 20.

Development (two terminals):

```bash
cd backend && go run .     # API on :8080
cd ui && npm install && npm start   # UI on http://localhost:3000, proxies /api to :8080
```

Production (one server):

```bash
cd ui && npm run build
cd ../backend && go run .  # UI and API on http://localhost:8080
```

## tests

```bash
cd backend && go test ./...
cd ui && npm test && npm run lint
```
