# Apply migrations manually against an existing PostgreSQL instance.
# Usage: psql "$DATABASE_URL" -f migrations/0001_init.sql
# Then:  psql "$DATABASE_URL" -f migrations/0002_seed.sql
# Idempotent: re-running is safe (uses ON CONFLICT DO NOTHING).
