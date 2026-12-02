# page-feedback-analytics Specification

## Purpose
Viewers and owners can leave comments on a page version and owners can read view statistics and export a page's feedback.

## Requirements

### Requirement: Comments on a version
The server SHALL list and add comments for a page version, defaulting to the latest, for callers who can access the page, and MUST answer 404 for an unknown version. A comment body is required and limited to 4000 characters, and over-long anchor fields MUST answer 413.

#### Scenario: Empty body
- **WHEN** a comment is posted with an empty body
- **THEN** the server answers 400

#### Scenario: Body too long
- **WHEN** a field exceeds its length limit
- **THEN** the server answers 413

### Requirement: Comment anchors and authorship
Comments SHALL anchor to text, an element or the page, and an invalid combination MUST answer 400. A signed-in viewer's comment SHALL use their account name and be marked verified, while anonymous comments use the typed name and are unverified.

#### Scenario: Signed-in author
- **WHEN** a signed-in viewer comments with a different typed name
- **THEN** the comment shows the account name and is verified

### Requirement: Comment rate limit
The server SHALL limit comments to 30 per minute per client and answer 429 when exceeded.

#### Scenario: Flood
- **WHEN** a client posts more than the allowed comments in a minute
- **THEN** further comments are answered 429

### Requirement: Account comments by token
A token holder who owns the page or is an administrator SHALL be able to post a comment through the API as the token's account, always verified, ignoring any supplied name; others MUST get 403.

#### Scenario: Not the owner
- **WHEN** a token for a non-owner posts an account comment
- **THEN** the server answers 403

### Requirement: View counts
The server SHALL return total and unique views with a seven day histogram to callers who can access the page.

#### Scenario: Views requested
- **WHEN** an authorised caller requests views
- **THEN** the response contains total, unique and daily buckets

### Requirement: Owner statistics
The server SHALL give the owner or an administrator total and unique visits, recent visits and backend token call summaries, answering 403 to others. Caller emails in token call rows SHALL appear only for calls made while the page required sign-in, and always for administrators.

#### Scenario: Stats for non-owner
- **WHEN** a non-owner requests statistics
- **THEN** the server answers 403

### Requirement: Page export
The server SHALL let the owner or an administrator export page metadata, recent visits and all comments as JSON.

#### Scenario: Export
- **WHEN** the owner requests an export
- **THEN** a JSON document with metadata, visits and comments is returned
