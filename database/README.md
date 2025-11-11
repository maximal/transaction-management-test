# Casino Transaction Management System: Database

Choose either of two variants:

* Pure PostgreSQL variant (without any extensions): [database.pgsql.sql](database.pgsql.sql)
* If using TimescaleDB extension (improves storing time-series data): [database-timescale.pgsql.sql](database-timescale.pgsql.sql)

For unique transaction IDs we’re going to use [ULIDs](https://github.com/oklog/ulid) — Universally Unique Lexicographically Sortable Identifiers.
