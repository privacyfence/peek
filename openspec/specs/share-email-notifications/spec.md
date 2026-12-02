# share-email-notifications Specification

## Purpose
When mail is configured, Peek emails people when a restricted page is shared with them, and sharing never fails because a message could not be sent.

## Requirements

### Requirement: Mail is optional
Email SHALL be active only when both a mail host and sender address are set, and sharing MUST work without sending mail otherwise.

#### Scenario: Not configured
- **WHEN** a grant is added and no mail host is set
- **THEN** the grant is saved and no message is sent

### Requirement: Connection security
The mail settings SHALL support STARTTLS as the default, implicit TLS and no encryption for a local relay, SHALL default the port by mode, SHALL trim values, and SHALL require encryption for password authentication unless the host is local. A blank username SHALL mean no authentication.

#### Scenario: Password over plain connection
- **WHEN** a username is set with no encryption and a non-local host
- **THEN** password authentication is not used over the plain connection

### Requirement: When notifications are sent
A plain text message with the page link SHALL be sent to a person when a grant is added to a restricted page and to every existing grantee when a page becomes restricted. No message SHALL be sent when a grant is removed, when an existing grant is added again, or when the page is not restricted.

#### Scenario: Grant added
- **WHEN** an owner grants a person access to a restricted page
- **THEN** that person receives a message with the page link

#### Scenario: Switch to restricted
- **WHEN** a page with existing grants becomes restricted
- **THEN** each grantee receives a message

#### Scenario: Grant removed
- **WHEN** a grant is removed
- **THEN** no message is sent

### Requirement: Recipient rules
The sharer's own address SHALL be skipped, group grants SHALL mail the group address, and when an allowed domain is set only recipients in it SHALL be mailed. Each send SHALL be limited to 15 seconds.

#### Scenario: Self share
- **WHEN** the sharer grants access to their own address
- **THEN** no message is sent to them

### Requirement: Failure handling
A failed send MUST NOT fail the share. It SHALL be logged and audited as failed, the dashboard SHALL tell the sharer that the notification was not sent, and the API visibility response SHALL report whether notifications were sent.

#### Scenario: Mail server down
- **WHEN** the mail server rejects a message during a share
- **THEN** the grant is still saved and the failure is audited

### Requirement: Test message
Administrators SHALL be able to send a test message to their own address from the email settings.

#### Scenario: Test message
- **WHEN** an administrator triggers the test
- **THEN** a message is sent to the administrator's address and the action is audited
