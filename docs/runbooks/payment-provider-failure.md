# Payment Provider Failure

## Signals

- `payment-service` error count rises.
- Ride completion succeeds but payment events are missing.

## Response

1. Confirm whether the mock provider path is failing.
2. Inspect payment-service logs for transaction creation errors.
3. Reprocess failed payment requests after the provider path is healthy.

