# admin-console-audit Specification

## Purpose
Administrators manage settings, accounts, invitations and provisioners through an admin console and API, and review a record of security relevant events.

## Requirements

### Requirement: Admin console access
The admin console SHALL be available only to administrators, grouped into authentication, storage, limits and retention, email, backends, people and provisioners, and SHALL send form changes with a CSRF token.

#### Scenario: Non-administrator
- **WHEN** a non-administrator opens the admin console
- **THEN** access is refused

### Requirement: Settings API
Administrators SHALL read and update runtime settings through the API, which MUST NOT return secrets and SHALL report which settings are locked by the server. Blank secret fields in the form SHALL keep the current secret, and locked settings MUST be shown disabled and ignored on save.

#### Scenario: Secrets hidden
- **WHEN** an administrator reads the settings
- **THEN** secret values are not included

#### Scenario: Blank secret
- **WHEN** the form is saved with an empty secret field
- **THEN** the existing secret is kept

### Requirement: Validation of settings
The server SHALL validate settings before saving, including the storage endpoint and bucket, a mail port between 1 and 65535, the backend limit ranges, and the prerequisites and exclusivity of the two sign-up modes. The storage choice SHALL take effect after a restart.

#### Scenario: Bad mail port
- **WHEN** a mail port of 0 is saved
- **THEN** the update is rejected

### Requirement: User management
Administrators SHALL grant or remove administrator rights and disable or enable accounts, SHALL create and revoke invitations, and SHALL revoke provisioners. The last administrator MUST NOT be removable.

#### Scenario: Last administrator
- **WHEN** an administrator removes the rights of the only administrator
- **THEN** the change is refused

### Requirement: Test email
Administrators SHALL send a test email to their own address from the email settings and the action SHALL be audited.

#### Scenario: Test send
- **WHEN** an administrator uses the test button
- **THEN** a test message is sent to the administrator's address

### Requirement: Audit log
The server SHALL record sign-ins, token and provisioner changes, grants, visibility changes, denied page access, backend actions, settings changes, uploads, version uploads and deletions, share notifications and test emails, and administrators SHALL read the log through the API. Details SHALL be key and value pairs with values quoted when they contain special characters.

#### Scenario: Access denied
- **WHEN** a viewer is denied access to a restricted page
- **THEN** an audit event for the denial is recorded

#### Scenario: Read the log
- **WHEN** an administrator requests the audit log
- **THEN** recorded events are returned
