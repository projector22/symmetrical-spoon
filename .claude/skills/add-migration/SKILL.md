---
name: add-migration
description: Add a SQLite schema migration with goose and update the store and tests. Use when a change needs new tables, columns or indexes.
---

# Add a database migration

Migrations are embedded SQL files run by [goose](https://github.com/pressly/goose) at startup (`store.Open`).

## Steps

1. Create `backend/internal/store/migrations/NNNNN_short_description.sql`, using the next sequential number (for example `00002_add_daily_challenge.sql`).
2. Use this structure:

   ```sql
   -- SPDX-License-Identifier: GPL-3.0-or-later

   -- +goose Up
   ALTER TABLE games ADD COLUMN hint_count INTEGER NOT NULL DEFAULT 0;

   -- +goose Down
   ALTER TABLE games DROP COLUMN hint_count;
   ```

3. Conventions:
   - `STRICT` tables.
   - Timestamps are `INTEGER` Unix milliseconds (use `toMS` and `fromMS` in `store.go`).
   - Foreign keys use `ON DELETE CASCADE` where child rows are meaningless without their parent.
   - Add indexes for every new query pattern.
4. **Never edit a released migration.** Add a new one instead.
5. Update the store code and its column lists (`gameColumns`, `summaryColumns`, `userColumns`) and scanners.
6. Add store tests. `TestOpenReopenIsIdempotent` already checks that migrations apply cleanly twice.
7. Run the `run-checks` skill.
