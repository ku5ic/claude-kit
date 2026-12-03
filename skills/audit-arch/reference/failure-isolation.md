# Failure isolation

- A timeout that's too long ties up resources across concurrent requests, nearly as badly as none. Short enough to fail fast, long enough to usually succeed.
- Retries at two stacked layers multiply the delay. The lower layer fails fast and reports.
