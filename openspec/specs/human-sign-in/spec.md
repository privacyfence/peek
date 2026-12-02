# human-sign-in Specification

## Purpose
People sign in to the web interface through first run setup, local passwords or single sign-on providers, subject to domain, invite and account activity rules.

## Requirements

### Requirement: First run setup
On first start the server SHALL log a one-time setup address and keep a setup code, SHALL let the first administrator be created through the setup page, and MUST close the page once an account exists. Setup SHALL be skipped when administrators are configured through the environment.

#### Scenario: Setup after the first account
- **WHEN** the setup page is opened after an account exists
- **THEN** it is no longer available

### Requirement: Password sign-in and lockout
The sign-in page SHALL accept local passwords, limited to 10 attempts per minute per client, and SHALL lock an email after 10 failed attempts for 15 minutes. While single sign-on is enabled, non-administrators MUST NOT use password or token sign-in, and administrators SHALL keep password sign-in.

#### Scenario: Repeated failures
- **WHEN** an email fails password sign-in 10 times
- **THEN** further attempts for that email are refused for 15 minutes

#### Scenario: Administrator recovery
- **WHEN** single sign-on is enabled and an administrator signs in with a password
- **THEN** the sign-in succeeds

### Requirement: Single sign-on providers
The server SHALL support Google, GitHub and one generic OpenID Connect provider, each active only when enabled and fully configured, SHALL list the active providers in an API, and MUST store only the provider identity, verified email and display name. The OpenID issuer MUST use https and a publicly routable address unless private issuers are explicitly allowed.

#### Scenario: Unconfigured provider
- **WHEN** a provider is enabled without complete credentials
- **THEN** it is not offered for sign-in

### Requirement: Invites and sign-up
New single sign-on users SHALL need a pending invite with a matching verified email, while an existing account with the same verified email SHALL be linked without one. When Google organisation sign-up or single sign-on sign-up is on, the first sign-in from the allowed domain SHALL create a non-administrator account, and the two modes MUST NOT be enabled together.

#### Scenario: Uninvited new user
- **WHEN** a new person signs in with a provider and has no invite
- **THEN** no account is created

#### Scenario: Org sign-up
- **WHEN** Google organisation sign-up is on and a member of the allowed domain signs in for the first time
- **THEN** a non-administrator account is created

### Requirement: Allowed email domain
When an allowed domain is set, every sign-in path, invite and token use SHALL require an email in that domain, without matching subdomains, and the setting MUST NOT be saved unless an active administrator already has a matching email.

#### Scenario: Wrong domain
- **WHEN** a user whose email is outside the allowed domain signs in
- **THEN** access is refused

### Requirement: Administrators by email
Emails listed as administrators SHALL be promoted at Google or single sign-on sign-in with a verified email, never at GitHub sign-in, and invalid entries or entries outside a locked domain MUST stop the server at start.

#### Scenario: Listed administrator signs in
- **WHEN** a listed email signs in with a verified Google identity
- **THEN** the account becomes an administrator

### Requirement: Sessions
Sessions SHALL last seven days, logout SHALL end only the current session, ending other sessions SHALL invalidate them all, and disabling an account SHALL end its sessions without restoring them on re-enable.

#### Scenario: Disabled account
- **WHEN** an administrator disables an account
- **THEN** its existing sessions stop working

### Requirement: Account activity policy
Sessions and API tokens SHALL be refused for disabled accounts, for emails outside the allowed domain, and, while single sign-on is required, for non-administrators without a linked identity. Token callers MUST receive 403 for these cases.

#### Scenario: Disabled token account
- **WHEN** a token belonging to a disabled account is used
- **THEN** the server answers 403

### Requirement: Settings locked by the environment
A Google, OpenID or domain setting provided through the server environment SHALL be locked, written at each start, and attempts to change it through the settings API MUST answer 400.

#### Scenario: Change a locked setting
- **WHEN** an administrator updates a setting that the environment provides
- **THEN** the server answers 400 and names the source
