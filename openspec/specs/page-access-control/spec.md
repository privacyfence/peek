# page-access-control Specification

## Purpose
Each page has a visibility mode and optional grants to people and groups, and the server enforces them consistently for the viewer, API and token callers.

## Requirements

### Requirement: Visibility modes
A page SHALL be public, signed-in or restricted, with restricted as the default. Public pages MUST be viewable by anyone with the link, signed-in pages by any active signed-in account, and restricted pages only by the owner, administrators, and people or groups granted access.

#### Scenario: Signed-in page, anonymous viewer
- **WHEN** an anonymous viewer opens a signed-in page
- **THEN** access is refused until the viewer signs in

#### Scenario: Restricted page, granted user
- **WHEN** a signed-in user whose email has a grant opens a restricted page
- **THEN** the page is shown

### Requirement: Changing visibility
The server SHALL let only the owner or an administrator change visibility, MUST reject a password field, and SHALL report whether notifications were sent.

#### Scenario: Non-owner change
- **WHEN** a user who does not own the page changes its visibility
- **THEN** the server answers 403

### Requirement: Grants
The server SHALL let the owner or an administrator list, add and remove grants for users and groups by email. Grants MUST be stored regardless of visibility but enforced only while the page is restricted.

#### Scenario: Grant on a public page
- **WHEN** a grant is added to a public page and the page is later made restricted
- **THEN** the grantee can view the page

#### Scenario: Group grant without directory
- **WHEN** a group grant is added and the group lookup is not configured
- **THEN** the server refuses the grant

### Requirement: Matching rules
A user grant SHALL match an account by case-insensitive email, accounts without an email MUST NOT match grants, and a group grant SHALL match members of the group, directly or nested. A failed group lookup MUST deny access through that group.

#### Scenario: Failed lookup
- **WHEN** the group lookup fails during an access check
- **THEN** access through that group is denied

### Requirement: Shared pages and suggestions
The dashboard SHALL list restricted pages from other owners that the account can reach through a user or group grant, and the people suggestion route SHALL return at most eight active accounts of the allowed domain, excluding the caller, only for queries of at least two characters.

#### Scenario: Short query
- **WHEN** a signed-in user asks for suggestions with fewer than two characters
- **THEN** no accounts are suggested

### Requirement: Token callers follow the same rules
An API token's account SHALL be subject to the same visibility rules, and a denied request MUST answer 403 and be audited.

#### Scenario: Token denied
- **WHEN** a token whose account has no access requests a restricted page
- **THEN** the server answers 403 and records an audit event
