# Till POS Development Journal

Architecture notes, TUI improvements, SQLite optimization, and receipt printing specs.


<!-- Entry 2026-07-06T17:14:37+06:00 -->
### Cash Rounding & Currency
- Rounding to nearest 5 BDT logic verified against edge cases (e.g. 2.4 vs 2.6).
- Receipt printing reflects true tendered cash and calculated change accurately.

