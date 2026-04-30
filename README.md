# DeFi Portfolio Tracker

[![CI/CD](https://github.com/phuochungdn1999/defi-portfolio-tracker/actions/workflows/ci.yml/badge.svg)](https://github.com/phuochungdn1999/defi-portfolio-tracker/actions/workflows/ci.yml)


Full-stack dashboard that tracks ERC-20 token holdings across multiple Ethereum wallets in real time.

**Stack:** Next.js 14 (App Router) + TypeScript frontend, Go backend, Ethereum JSON-RPC, Redis cache.

## Features
- Add multiple wallets, see aggregated USD value
- Per-token breakdown with 24h price change
- Server-side cache with 30s TTL to stay under free RPC quotas
- WebSocket push when a tracked wallet's balance changes

## Architecture
```
Next.js (TS)  ──HTTPS──▶  Go API  ──RPC──▶  Ethereum node
                            │
                            └──▶ Redis (price + balance cache)
```

## Run locally
```bash
# backend
cd backend && go run ./cmd/api    # :8080

# frontend
cd frontend && npm install && npm run dev    # :3000
```

Set `ETH_RPC_URL` and `COINGECKO_API_KEY` in `backend/.env`.

## Endpoints
- `GET  /api/portfolio/:address` — token list + USD totals
- `POST /api/wallets` — add wallet to watch
- `WS   /api/stream`  — push updates
