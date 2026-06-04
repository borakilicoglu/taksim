# Degraded Matching

## Signals

- `matching_duration_seconds` increases.
- Ride requests remain in `requested` status.
- Matching service error rate rises.

## Response

1. Check matching-service logs for candidate ranking errors.
2. Check location-service `/metrics` and active driver count.
3. Check RabbitMQ queue depth for ride events.
4. Scale matching-service if CPU is saturated.

