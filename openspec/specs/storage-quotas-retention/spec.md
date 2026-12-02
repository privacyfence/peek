# storage-quotas-retention Specification

## Purpose
Page bytes are stored in a file or S3 compatible object store with configurable size limits and automatic removal of old pages and versions.

## Requirements

### Requirement: Storage choice
The server SHALL keep metadata in its database and page bytes in either a local directory with owner-only permissions or an S3 compatible bucket, selected at start.

#### Scenario: File storage
- **WHEN** file storage is selected
- **THEN** uploaded pages are written under the data directory with owner-only permissions

### Requirement: S3 endpoint safety
The S3 endpoint MUST use https and MUST NOT resolve to private, loopback, link-local, metadata or other reserved addresses unless private endpoints are explicitly allowed. The bucket name MUST be DNS compatible and an invalid stored bucket MUST stop the server at start. The region SHALL default to a standard region.

#### Scenario: Private endpoint
- **WHEN** the endpoint resolves to a private address and private endpoints are not allowed
- **THEN** the endpoint is refused

#### Scenario: Invalid bucket
- **WHEN** the stored bucket name is not valid
- **THEN** the server does not start

### Requirement: Size limits
The server SHALL enforce a maximum upload size defaulting to 2 MiB, a server-wide total size where zero means unlimited, a per-owner page count and a per-owner byte limit. Every version SHALL count toward total and owner bytes, charged to the page owner, and only pages count toward the page limit. A breach MUST answer 413.

#### Scenario: Owner byte limit
- **WHEN** a new version would exceed the owner's byte limit
- **THEN** the server answers 413 and stores nothing

#### Scenario: Version and page count
- **WHEN** an owner uploads a new version
- **THEN** the page count is unchanged

### Requirement: Retention
The server SHALL run cleanup hourly that deletes pages whose newest version is older than the retention days setting, where zero disables it, and prunes older versions of kept pages with their comments while never removing the newest version. Visit records SHALL be kept.

#### Scenario: Expired page
- **WHEN** a page's newest version is older than the retention period
- **THEN** the page is deleted at the next cleanup

#### Scenario: Old version pruned
- **WHEN** a kept page has an older version past the retention period
- **THEN** that version and its comments are removed and the newest version stays

### Requirement: Cleanup after failure
When saving page metadata fails, the server SHALL remove the stored object and log a warning if the removal also fails.

#### Scenario: Persistence failure
- **WHEN** the database write fails after the object is stored
- **THEN** the stored object is deleted
