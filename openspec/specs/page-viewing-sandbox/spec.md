# page-viewing-sandbox Specification

## Purpose
Pages are shown to viewers inside a sandboxed frame after an access check, with version links, live reload, and installable app metadata, so uploaded HTML cannot reach the Peek session.

## Requirements

### Requirement: Viewer routes
The server SHALL serve the latest version at `/p/{slug}` and a specific version at `/p/{slug}/v/{n}`, with a notice when an older version is shown. A renamed slug SHALL redirect to the new address keeping the query, and an unknown page or version MUST answer 404.

#### Scenario: Older version
- **WHEN** a viewer opens a version that is not the latest
- **THEN** the page shows a notice that it is not the latest version

#### Scenario: Unknown version
- **WHEN** a viewer opens a version number that does not exist
- **THEN** the server answers 404

### Requirement: Access outcomes in the viewer
A viewer without a required session SHALL be redirected to the sign-in page, and a signed-in viewer without access to a restricted page MUST get 403. An unrecognised stored visibility MUST be treated as denied.

#### Scenario: Restricted page, signed out
- **WHEN** an anonymous viewer opens a restricted page
- **THEN** the server redirects to the sign-in page

#### Scenario: Restricted page, no grant
- **WHEN** a signed-in viewer without a grant opens a restricted page
- **THEN** the server answers 403

### Requirement: Sandboxed raw content
The page body SHALL be served from a separate raw route reached through a signed view token bound to the page, version and visitor, minted only after the access check. The raw route MUST require a valid token and visitor cookie, MUST re-check access on every load, and MUST respond with a content security policy that sandboxes the document and a no-sniff header.

#### Scenario: Missing token
- **WHEN** the raw route is requested without a valid token
- **THEN** the server answers 403

#### Scenario: Grant revoked
- **WHEN** access is revoked and the raw route is requested again
- **THEN** the server denies the request

#### Scenario: Download
- **WHEN** the raw route is requested with the download option
- **THEN** the original HTML is returned as an attachment without the Peek script

### Requirement: Visit recording
Each page view SHALL be recorded with a visitor cookie, and global responses SHALL carry headers preventing framing of Peek pages by other sites, no-sniff and no referrer.

#### Scenario: View counted
- **WHEN** a viewer opens a page
- **THEN** a visit is recorded for that page

### Requirement: Live reload
The server SHALL provide an event stream per page that announces new versions, requiring page access, and the latest-version viewer SHALL reload when a new version arrives while links to a specific version MUST NOT reload.

#### Scenario: New version published
- **WHEN** a new version is uploaded while a viewer has the latest link open
- **THEN** the viewer is notified and reloads

### Requirement: Installable page metadata
The server SHALL serve a web app manifest and an icon for the latest-version link, taking the icon from an embedded data icon in the page, limited in size, and the theme color from the page when it is a valid hex color.

#### Scenario: Page with an embedded icon
- **WHEN** the page declares a data icon within the size limit
- **THEN** the icon route returns that image
