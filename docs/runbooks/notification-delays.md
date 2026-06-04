# Notification Delays

## Signals

- Notification records lag behind ride or payment events.
- Users do not receive simulated SMS, push, or email records.

## Response

1. Check notification-service health and logs.
2. Check event queue depth for notification-related consumers.
3. Scale notification-service if CPU is saturated.

