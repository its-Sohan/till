# till — Build Plan

## Overview

Lightweight TUI point-of-sale for low-power hardware. Single Go binary,
zero runtime dependencies, runs on anything from a Pi Zero to an old
Android phone.

## Tech Stack

| Component | Choice | Why |
|-----------|--------|-----|
| Language | Go | Single binary, trivial cross-compile |
| TUI | Bubbletea | Mature, idiomatic Go, active |
| Database | modernc.org/sqlite | Pure Go SQLite, no CGO needed |
| Hardware | Old Android phone + Termux | Zero hardware cost, has screen+battery+WiFi built in |

## Keybindings

Emacs-style throughout:

| Key | Action |
|-----|--------|
| `Ctrl-N` / `Down` | Move down / next field |
| `Ctrl-P` / `Up` | Move up / previous field |
| `Enter` | Confirm / select |
| `Ctrl-D` | Delete / remove item |
| `Ctrl-F` | Focus scan input |
| `Ctrl-S` | Complete sale / pay |
| `Ctrl-Q` | Quit |
| `Esc` | Back / cancel |

## Directory Structure

```
till/
├── cmd/till/main.go         # Entry point
├── internal/
│   ├── ui/                  # Bubbletea screens (cart, payment, done)
│   ├── db/                  # SQLite layer (migration, queries)
│   └── models/              # Core types (Product, LineItem)
├── prototype/               # Original bash/Python (reference)
├── plan.md
├── go.mod / go.sum
├── .gitignore / LICENSE
└── README.md
```

## What's Done

- Product table auto-seeded with 500 items (barcodes 1000–1499, BDT prices)
- Cart screen: add by code, increment qty, remove, navigate
- Total calculation: subtotal, tax (per-product rate), grand total
- Full-screen alt buffer with centered layout and rounded borders
- **Payment flow:** Ctrl+S → select method → enter cash → change due → done
- Rounding to nearest 5 taka (0–3 down, 4 up), shows who gains
- Multi-method: Cash, bKash, Nagad, Card, Bank Transfer
- Cash entry with real-time change preview
- Done screen with receipt summary (auto-clears after 3s)
- Sales saved to SQLite with payment method, tendered, change, rounding
- Auto-focused input after each scan — keep scanning without extra keys
- Cross-compiles to `linux/arm` (Pi Zero) and `android/arm64`

## Up Next

- Inventory management (CRUD for products, stock tracking)
- Sales history (list sales by date, search, summary reports)
- Receipt printer (Bluetooth ESC/POS for Android)
- Config file (store name, tax defaults, DB path)
- Termux deploy script (one-command setup on old phone)
