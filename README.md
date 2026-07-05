# till

Lightweight TUI point-of-sale for low-power hardware.

A POS system that runs on anything — Raspberry Pi Zero, old Android phone (Termux), or a $10 SBC. No bloated web UI, no subscriptions, no internet required.

## Philosophy

- **Single binary** — Go cross-compiles to any target from one machine
- **Zero deps** — no runtime, no browser, no Electron
- **TUI native** — works over SSH, on a tiny screen, or on a phone in terminal mode
- **Offline-first** — sales data stays local, syncs when it can

## Status

Early prototype. The [`prototype/`](prototype/) directory contains the original bash + Python proof-of-concept for reference. The Go rewrite is in progress.

## Roadmap

- [ ] Cart management (add, remove, adjust quantity)
- [ ] Inventory lookup (SQLite)
- [ ] Barcode scanning (USB scanner / camera)
- [ ] Receipt printing (ESC/POS over USB or Bluetooth)
- [ ] Sales history and reporting
- [ ] Cash drawer support
- [ ] Simple payment recording (cash / mobile)

## Cross-compile

```bash
# Pi Zero / ARMv6
GOOS=linux GOARCH=arm GOARM=6 go build -o till ./cmd/till

# Pi 3/4/5 (64-bit)
GOOS=linux GOARCH=arm64 go build -o till ./cmd/till

# Android Termux
GOOS=android GOARCH=arm64 go build -o till ./cmd/till

# Your laptop (test)
go build -o till ./cmd/till
```

## License

MIT
