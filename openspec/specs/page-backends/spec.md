# page-backends Specification

## Purpose
When enabled by an administrator, a page version can run a container backend that the page and token callers reach through relays, with limits, environment variables and data import and export.

## Requirements

### Requirement: Backends are opt in
Backends SHALL be disabled by default, and when enabled the server MUST check the container engine at start and refuse to start if it is unreachable.

#### Scenario: Engine unreachable
- **WHEN** backends are enabled and the container engine cannot be reached at start
- **THEN** the server does not start

### Requirement: Allowed images and limits
A backend image MUST match the allowed image list when it is attached, with an empty list allowing none. Each backend SHALL run with the configured memory and processor limits, SHALL stop after the idle time, and the number of running backends SHALL be capped by stopping the least recently used.

#### Scenario: Image not allowed
- **WHEN** an owner attaches an image that is not on the allowed list
- **THEN** the request is rejected

### Requirement: Container isolation
Backends SHALL run with a read-only root filesystem, a small temporary area, a writable data volume, dropped capabilities, no privilege escalation and a process limit. They SHALL start on first use and be removed at server start and shutdown.

#### Scenario: First request
- **WHEN** a relayed request arrives for a stopped backend
- **THEN** the backend is started before the request is served

### Requirement: Environment passed to the backend
The backend SHALL receive its port, a backend token, the upload id and the version. Owner variables SHALL be stored encrypted and apply at the next start, and names that are reserved or not made of upper case letters, digits and underscores MUST be refused.

#### Scenario: Reserved name
- **WHEN** an owner sets a variable with a reserved name
- **THEN** the server rejects it

### Requirement: Owner and administrator management
The owner or an administrator SHALL set or remove a version's backend, read recent logs between 1 and 2000 lines, set or unset variables, restart, toggle token calls, and see variable names without values. Each change SHALL be audited.

#### Scenario: Logs limit
- **WHEN** logs are requested without a line count
- **THEN** the most recent 200 lines are returned as plain text

### Requirement: Data export and import
The owner or an administrator SHALL export and import the backend's data volume as an archive, which stops the backends first, answers relays with 503 meanwhile, and answers 413 for an import over the limit.

#### Scenario: Request during import
- **WHEN** a relayed request arrives while data is being imported
- **THEN** the server answers 503

### Requirement: Browser relay
The server SHALL relay GET, POST, PUT, PATCH and DELETE requests from a page to its backend for viewers with page access who send the relay marker header, with a 1 MiB request limit, an 8 MiB response limit, a 30 second timeout (504) and a start failure answer of 502. Only content type and accept headers SHALL be forwarded and no cookies. The backend MUST receive the backend token and caller details, with the viewer's identity only for signed-in and restricted pages.

#### Scenario: Missing marker
- **WHEN** a relay request lacks the marker header
- **THEN** it is refused

#### Scenario: Timeout
- **WHEN** the backend takes longer than the timeout
- **THEN** the server answers 504

### Requirement: Token relay
When token calls are enabled for a backend, callers with a bearer token and page access SHALL reach it through the token relay under the same limits. Otherwise the server MUST answer 403, and refused calls MUST NOT be counted in statistics.

#### Scenario: Token calls disabled
- **WHEN** a token calls a backend with token calls off
- **THEN** the server answers 403

### Requirement: Backend lifecycle on removal
Deleting a page SHALL remove its data volume, and pruning an old version SHALL stop its container while keeping the volume.

#### Scenario: Page deleted
- **WHEN** a page with a backend is deleted
- **THEN** its data volume is removed
