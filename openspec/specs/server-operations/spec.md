# server-operations Specification

## Purpose
The Peek server is configured through flags and environment variables and offers health checks, metrics, backups, rate limits and request protections for single organisation operation.

## Requirements

### Requirement: Configuration and secrets
The server SHALL accept its settings as flags or environment variables, MUST reject a variable given together with its file form, and SHALL warn when a secret is passed as a flag. It SHALL generate a secret in the data directory when none is given and MUST refuse to start when an existing secret file is shorter than 32 bytes. The base address MUST be an absolute http or https address and negative retention values MUST be rejected.

#### Scenario: Both forms set
- **WHEN** a variable and its file form are both set
- **THEN** the server refuses to start

#### Scenario: Short secret file
- **WHEN** the secret file is shorter than 32 bytes
- **THEN** the server refuses to start

### Requirement: Health endpoints
The server SHALL answer a liveness check with 200 and a readiness check that tests the database and answers without detail on failure, and the `healthcheck` subcommand SHALL exit 0 when liveness answers 200.

#### Scenario: Database down
- **WHEN** the database check fails
- **THEN** readiness reports not ready without exposing the cause

### Requirement: Metrics
The metrics route SHALL require a bearer token, the metrics token of at least 16 characters when set and otherwise an active administrator token, and MUST answer 401 with an authenticate header otherwise. It SHALL expose runtime, request, upload, comment, storage and token metrics that reset on restart.

#### Scenario: Anonymous scrape
- **WHEN** metrics are requested without a token
- **THEN** the server answers 401

### Requirement: Backup
The `backup` subcommand SHALL write a consistent database snapshot with owner-only permissions to the given path or a default in the data directory and MUST refuse to overwrite an existing file.

#### Scenario: Existing target
- **WHEN** the target file exists
- **THEN** the command fails and leaves the file unchanged

### Requirement: Rate limits
The server SHALL apply per-client limits to sign-in, comments, uploads, all requests, command line login, API keys, backend relays and people suggestions, SHALL deny new clients when its tracking table is full, and SHALL answer 429 as JSON for API paths or JSON accepting clients and as plain text otherwise.

#### Scenario: Limit exceeded
- **WHEN** a client exceeds a limit
- **THEN** the server answers 429

### Requirement: Client address
The server SHALL use the forwarded address header only when a trusted proxy is configured and the request arrives from a trusted network, taking the rightmost address that is not a trusted proxy, and SHALL log a warning when it ignores the header.

#### Scenario: Untrusted source
- **WHEN** a request with a forwarded header comes from an untrusted address
- **THEN** the connection address is used

### Requirement: Request limits and headers
Request bodies SHALL be limited to 64 KiB except page uploads, backend relays and backend data import, and over-long bodies MUST answer 413. Responses SHALL carry no-sniff, no referrer and frame denial headers, and strict transport security when the base address is https.

#### Scenario: Large body
- **WHEN** a request body exceeds the general limit on an ordinary route
- **THEN** the server answers 413

### Requirement: Logging and shutdown
The server SHALL write structured logs to standard error at a configurable level, SHALL shut down gracefully by closing event streams, and SHALL remove backend containers on shutdown.

#### Scenario: Shutdown
- **WHEN** the server receives a termination signal
- **THEN** open event streams close and the process exits cleanly
