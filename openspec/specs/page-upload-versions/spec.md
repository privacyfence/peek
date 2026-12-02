# page-upload-versions Specification

## Purpose
Authenticated callers can publish HTML pages, add versions, rename and delete pages through the HTTP API, with predictable slugs, validation and error responses.

## Requirements

### Requirement: Upload endpoint
The server SHALL accept `POST /api/upload` with a bearer token and a content type of multipart form data, text/html or application/xhtml+xml, and MUST answer 415 for any other content type. It SHALL return the page slug, address, visibility and version on success.

#### Scenario: Unsupported content type
- **WHEN** a client posts an upload with a content type that is not accepted
- **THEN** the server answers 415

#### Scenario: Missing file
- **WHEN** a multipart upload has no `file` field
- **THEN** the server answers 400

#### Scenario: Successful upload
- **WHEN** a client posts a valid HTML file
- **THEN** the response carries the new slug, page address, visibility and version number

### Requirement: Content validation and size
The server MUST reject empty files, non UTF-8 content, content containing a NUL byte, and content that does not look like HTML. It MUST answer 413 when the body exceeds the maximum upload size, and it MUST reject names longer than 200 characters.

#### Scenario: Not HTML
- **WHEN** a client uploads text that has no HTML markup
- **THEN** the server answers 415 and stores nothing

#### Scenario: Oversized body
- **WHEN** the body is larger than the configured maximum upload size
- **THEN** the server answers 413

### Requirement: New page defaults and slugs
A new page SHALL be restricted unless a visibility is given, SHALL be named from the file name or the provided name with an empty name becoming a default name, and SHALL get a slug made of the name plus a random suffix. A password field MUST be refused because password protected pages were removed.

#### Scenario: Default visibility
- **WHEN** a page is uploaded without visibility
- **THEN** its visibility is restricted

#### Scenario: Password field
- **WHEN** an upload includes a non-empty password
- **THEN** the server answers 400

### Requirement: New versions
Uploading with an existing slug SHALL add a new version, restricted to the page owner or an administrator, and MUST refuse a visibility value in the same request. A new version SHALL inherit the previous version's backend unless another is given, and viewers of the latest link SHALL be notified.

#### Scenario: Non-owner adds a version
- **WHEN** a user who does not own the page uploads with its slug
- **THEN** the server answers 403

#### Scenario: Visibility with a version
- **WHEN** a version upload includes a visibility value
- **THEN** the server answers 400

#### Scenario: Renamed slug
- **WHEN** a version upload uses a slug that was renamed
- **THEN** the server answers 404 and names the current slug

### Requirement: Listing and details
The server SHALL list the caller's pages, and all pages for an administrator, and SHALL return page details with whether the caller can manage it. The owner SHALL be shown only to the owner and administrators, and a token whose account may not view the page MUST get 403.

#### Scenario: Unknown slug
- **WHEN** a client requests details for an unknown slug
- **THEN** the server answers 404

#### Scenario: Denied viewer
- **WHEN** a token's account may not view a restricted page
- **THEN** the details request answers 403

### Requirement: Versions and downloads
The server SHALL list versions for the owner or an administrator and SHALL let a caller who can view the page download a version's original HTML as an attachment, using `latest` or a number, answering 404 for an unknown version.

#### Scenario: Download latest
- **WHEN** an authorised caller requests the HTML of version `latest`
- **THEN** the original HTML is returned as an attachment

### Requirement: Rename
The server SHALL rename a page for its owner or an administrator and MUST keep the old slug as an alias that redirects to the new address. Slugs MUST NOT be reused.

#### Scenario: Old address after rename
- **WHEN** a viewer opens a page by its previous slug
- **THEN** the server redirects to the new address

### Requirement: Deletion
The server SHALL delete a page for its owner or an administrator, including its stored versions and backend data, and SHALL let a caller delete all of their own pages in one request that reports how many were deleted.

#### Scenario: Delete a page
- **WHEN** the owner deletes a page
- **THEN** the response confirms the slug and the page is no longer available

#### Scenario: Delete all own pages
- **WHEN** a caller deletes all their pages
- **THEN** the response reports the number deleted
