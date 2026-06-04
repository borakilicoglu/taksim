# Database Latency

## Signals

- Request duration increases on stateful services.
- PostgreSQL CPU, memory, or connection count is high.

## Response

1. Check PostgreSQL health and slow queries.
2. Confirm each service uses only its own schema or database.
3. Reduce simulator load if the database is saturated.
4. Scale service replicas only after confirming database capacity.

