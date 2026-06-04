# RabbitMQ Backlog

## Signals

- Queue depth grows faster than consumers drain it.
- Event-driven workflows lag behind HTTP requests.

## Response

1. Identify the queue with the highest ready message count.
2. Check consumer service health and logs.
3. Scale the affected consumer service.
4. If publishing is excessive, reduce simulator load.

