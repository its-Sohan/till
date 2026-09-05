# Till POS Development Journal

Architecture notes, TUI improvements, SQLite optimization, and receipt printing specs.


<!-- Entry 2026-07-06T17:14:37+06:00 -->
### Cash Rounding & Currency
- Rounding to nearest 5 BDT logic verified against edge cases (e.g. 2.4 vs 2.6).
- Receipt printing reflects true tendered cash and calculated change accurately.


<!-- Entry 2026-07-06T20:44:24+06:00 -->
### SQLite Transactions
- Implemented WAL mode for SQLite to eliminate locking during high-frequency checkouts.
- Barcode lookups benchmarked at < 1.2ms with index on `sku_code`.


<!-- Entry 2026-07-08T12:51:52+06:00 -->
### Hardware Integration Notes
- Thermal printer ESC/POS command sequences tested with standard 80mm roll.
- Added automatic cutter command trigger after print buffer flush.


<!-- Entry 2026-07-08T17:13:32+06:00 -->
### SQLite Transactions
- Implemented WAL mode for SQLite to eliminate locking during high-frequency checkouts.
- Barcode lookups benchmarked at < 1.2ms with index on `sku_code`.


<!-- Entry 2026-07-08T18:15:25+06:00 -->
### SQLite Transactions
- Implemented WAL mode for SQLite to eliminate locking during high-frequency checkouts.
- Barcode lookups benchmarked at < 1.2ms with index on `sku_code`.


<!-- Entry 2026-07-25T13:55:43+06:00 -->
### Hardware Integration Notes
- Thermal printer ESC/POS command sequences tested with standard 80mm roll.
- Added automatic cutter command trigger after print buffer flush.


<!-- Entry 2026-07-25T16:21:16+06:00 -->
### Cash Rounding & Currency
- Rounding to nearest 5 BDT logic verified against edge cases (e.g. 2.4 vs 2.6).
- Receipt printing reflects true tendered cash and calculated change accurately.


<!-- Entry 2026-08-02T11:44:57+06:00 -->
### TUI Performance & Bubbletea
- Reduced render cycles by caching lipgloss table styles.
- Debounced search query input by 80ms to prevent stuttering on rapid keypresses.


<!-- Entry 2026-08-02T12:13:01+06:00 -->
### Cash Rounding & Currency
- Rounding to nearest 5 BDT logic verified against edge cases (e.g. 2.4 vs 2.6).
- Receipt printing reflects true tendered cash and calculated change accurately.


<!-- Entry 2026-08-02T17:57:06+06:00 -->
### SQLite Transactions
- Implemented WAL mode for SQLite to eliminate locking during high-frequency checkouts.
- Barcode lookups benchmarked at < 1.2ms with index on `sku_code`.


<!-- Entry 2026-08-02T22:08:28+06:00 -->
### SQLite Transactions
- Implemented WAL mode for SQLite to eliminate locking during high-frequency checkouts.
- Barcode lookups benchmarked at < 1.2ms with index on `sku_code`.


<!-- Entry 2026-08-03T18:22:50+06:00 -->
### Cash Rounding & Currency
- Rounding to nearest 5 BDT logic verified against edge cases (e.g. 2.4 vs 2.6).
- Receipt printing reflects true tendered cash and calculated change accurately.


<!-- Entry 2026-08-03T20:45:02+06:00 -->
### SQLite Transactions
- Implemented WAL mode for SQLite to eliminate locking during high-frequency checkouts.
- Barcode lookups benchmarked at < 1.2ms with index on `sku_code`.


<!-- Entry 2026-08-04T19:59:33+06:00 -->
### Cash Rounding & Currency
- Rounding to nearest 5 BDT logic verified against edge cases (e.g. 2.4 vs 2.6).
- Receipt printing reflects true tendered cash and calculated change accurately.


<!-- Entry 2026-08-11T11:25:31+06:00 -->
### SQLite Transactions
- Implemented WAL mode for SQLite to eliminate locking during high-frequency checkouts.
- Barcode lookups benchmarked at < 1.2ms with index on `sku_code`.


<!-- Entry 2026-08-11T19:54:35+06:00 -->
### SQLite Transactions
- Implemented WAL mode for SQLite to eliminate locking during high-frequency checkouts.
- Barcode lookups benchmarked at < 1.2ms with index on `sku_code`.


<!-- Entry 2026-08-16T12:20:34+06:00 -->
### SQLite Transactions
- Implemented WAL mode for SQLite to eliminate locking during high-frequency checkouts.
- Barcode lookups benchmarked at < 1.2ms with index on `sku_code`.


<!-- Entry 2026-08-16T14:16:35+06:00 -->
### Cash Rounding & Currency
- Rounding to nearest 5 BDT logic verified against edge cases (e.g. 2.4 vs 2.6).
- Receipt printing reflects true tendered cash and calculated change accurately.


<!-- Entry 2026-08-16T16:23:22+06:00 -->
### TUI Performance & Bubbletea
- Reduced render cycles by caching lipgloss table styles.
- Debounced search query input by 80ms to prevent stuttering on rapid keypresses.


<!-- Entry 2026-08-16T18:30:18+06:00 -->
### Cash Rounding & Currency
- Rounding to nearest 5 BDT logic verified against edge cases (e.g. 2.4 vs 2.6).
- Receipt printing reflects true tendered cash and calculated change accurately.


<!-- Entry 2026-08-17T12:10:13+06:00 -->
### SQLite Transactions
- Implemented WAL mode for SQLite to eliminate locking during high-frequency checkouts.
- Barcode lookups benchmarked at < 1.2ms with index on `sku_code`.


<!-- Entry 2026-08-18T14:16:08+06:00 -->
### Hardware Integration Notes
- Thermal printer ESC/POS command sequences tested with standard 80mm roll.
- Added automatic cutter command trigger after print buffer flush.


<!-- Entry 2026-08-18T14:38:39+06:00 -->
### Hardware Integration Notes
- Thermal printer ESC/POS command sequences tested with standard 80mm roll.
- Added automatic cutter command trigger after print buffer flush.


<!-- Entry 2026-08-20T14:19:51+06:00 -->
### Hardware Integration Notes
- Thermal printer ESC/POS command sequences tested with standard 80mm roll.
- Added automatic cutter command trigger after print buffer flush.


<!-- Entry 2026-08-20T17:42:45+06:00 -->
### Hardware Integration Notes
- Thermal printer ESC/POS command sequences tested with standard 80mm roll.
- Added automatic cutter command trigger after print buffer flush.


<!-- Entry 2026-08-20T21:39:44+06:00 -->
### SQLite Transactions
- Implemented WAL mode for SQLite to eliminate locking during high-frequency checkouts.
- Barcode lookups benchmarked at < 1.2ms with index on `sku_code`.


<!-- Entry 2026-09-05T14:50:37+06:00 -->
### Hardware Integration Notes
- Thermal printer ESC/POS command sequences tested with standard 80mm roll.
- Added automatic cutter command trigger after print buffer flush.


<!-- Entry 2026-09-05T16:12:24+06:00 -->
### Cash Rounding & Currency
- Rounding to nearest 5 BDT logic verified against edge cases (e.g. 2.4 vs 2.6).
- Receipt printing reflects true tendered cash and calculated change accurately.


<!-- Entry 2026-09-05T18:30:52+06:00 -->
### SQLite Transactions
- Implemented WAL mode for SQLite to eliminate locking during high-frequency checkouts.
- Barcode lookups benchmarked at < 1.2ms with index on `sku_code`.

