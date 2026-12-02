# api-tokens-provisioning Specification

## Purpose
Scripts and external systems authenticate to the Peek API with bearer tokens, browser approved command line logins, personal API keys and provisioning keys that create accounts and tokens.

## Requirements

### Requirement: Bearer authentication
The server SHALL authenticate API calls with a bearer token and MUST answer 401 for a missing or unknown token and 403 for administrator routes called by non-administrators. Tokens SHALL be stored hashed and shown only when created.

#### Scenario: Missing token
- **WHEN** a protected API route is called without a token
- **THEN** the server answers 401

#### Scenario: Non-administrator on admin route
- **WHEN** a valid non-administrator token calls an administrator route
- **THEN** the server answers 403

### Requirement: Administrator tokens
Administrators SHALL create tokens with a name and optional expiry, list them and revoke them, and the last administrator token MUST NOT be revocable. Creating without a name MUST answer 400.

#### Scenario: Last admin token
- **WHEN** an administrator revokes the last administrator token
- **THEN** the server answers 400

### Requirement: Browser approved login
The command line SHALL start a login request that is valid for 15 minutes with a short code, and a signed-in person SHALL approve it by entering the code on the approval page, which shows the requester's address, client and time. The issued token SHALL expire after 90 days. Start and poll calls MUST be rate limited and code entry limited per client.

#### Scenario: Approved login
- **WHEN** the person approves the code before it expires
- **THEN** the polling client receives a token

#### Scenario: Expired login
- **WHEN** the code is approved after 15 minutes
- **THEN** no token is issued

### Requirement: Personal API keys
Signed-in people SHALL create, regenerate and revoke named API keys in the dashboard, with names of 1 to 100 characters, shown once, at most ten operations per minute, and each key SHALL act as its owning account.

#### Scenario: Key shown once
- **WHEN** a key is created
- **THEN** its secret is displayed once and later only its last characters are shown

### Requirement: Provisioner management
Administrators SHALL create provisioners with a name of 1 to 100 characters, receive their key once, list them and revoke them, and revoking SHALL delete the tokens the provisioner issued. A provisioner defined from a key file MUST NOT be revocable through the interface.

#### Scenario: Revoke a provisioner
- **WHEN** an administrator revokes a provisioner
- **THEN** the tokens it minted stop working

#### Scenario: File-based key
- **WHEN** revoking a provisioner defined by a key file
- **THEN** the server answers 409

### Requirement: Provisioning API
A provisioner SHALL read its own details, create or adopt an account for an external id with an email and name, mint a token with a lifetime of 1 to 365 days defaulting to 90 that replaces the previous one, and release the account. Provisioning keys MUST NOT work on other routes, ordinary tokens MUST NOT work on provisioning routes, and provisioners MUST NOT act as or create administrators.

#### Scenario: Disallowed domain
- **WHEN** a provisioner creates an account with an email outside the allowed domain
- **THEN** the server answers 403

#### Scenario: Admin account
- **WHEN** a provisioner targets an administrator account
- **THEN** the server answers 409

#### Scenario: Replace a token
- **WHEN** a provisioner mints a second token for an account
- **THEN** the earlier token no longer works

### Requirement: Provisioning audit
Provisioning calls SHALL be audited with the provisioner as the actor, and keys, tokens and emails MUST NOT be written to logs.

#### Scenario: Account upsert
- **WHEN** a provisioner creates an account
- **THEN** an audit event names the provisioner
