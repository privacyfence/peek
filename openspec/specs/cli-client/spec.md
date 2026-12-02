# cli-client Specification

## Purpose
The `peek` command line client lets people and scripts log in to a Peek server, upload and manage pages, and read feedback, using a saved host and token or per-command overrides.

## Requirements

### Requirement: Command dispatch and exit behaviour
The client SHALL run the commands login, config, upload, list, get, delete, visibility, rename, grant, revoke, grants, versions, stats, comments, export, delete-all, token, provisioner, backend, version and help. It MUST print errors as `error: <message>` on standard error and exit with status 1, and it MUST print usage and exit with status 1 for no arguments or an unknown command.

#### Scenario: Unknown command
- **WHEN** the user runs `peek` with a command name it does not know
- **THEN** it prints an unknown command message with usage and exits with status 1

#### Scenario: Help for one command
- **WHEN** the user runs a command with `-h` or `--help`
- **THEN** it prints that command's usage on standard error and exits with status 0

#### Scenario: Version
- **WHEN** the user runs `peek version`, `peek -v` or `peek --version`
- **THEN** it prints the client version and exits with status 0

### Requirement: Host and token configuration
The client SHALL store its host and token in a per-user configuration file, and the host and token environment variables MUST override the saved values for a single command. Changing the saved host MUST clear the saved token.

#### Scenario: Environment override
- **WHEN** the host or token environment variable is set while a different value is saved
- **THEN** the command uses the environment value and the saved file is not changed

#### Scenario: Host change clears token
- **WHEN** the user runs `peek config set` with a host different from the saved one
- **THEN** the previously saved token is removed

#### Scenario: Show configuration
- **WHEN** the user runs `peek config show`
- **THEN** the current configuration is printed

### Requirement: Login
The client SHALL offer `peek login`, using a browser based approval when the server supports it and failing when `--oauth` is given and the server offers none. It MUST warn when the host is plain http and not a loopback address, and it MUST open a browser only for a verification address on the configured host.

#### Scenario: Forced browser login against a server without it
- **WHEN** the user runs `peek login --oauth` and the server has no browser login
- **THEN** the command fails with an error and saves no token

#### Scenario: Plain http warning
- **WHEN** the configured host uses plain http and is not a loopback address
- **THEN** the login command prints a warning before continuing

### Requirement: Upload command
The client SHALL provide `peek upload <file.html>` with the options `--name`, `--visibility` (public, signed-in or restricted), `--slug` for a new version, `--backend` and `--backend-port`. It MUST reject `--slug` combined with `--visibility` or `--name`, and it MUST reject names longer than 200 characters. A new upload without a visibility option SHALL be restricted.

#### Scenario: Slug with visibility
- **WHEN** the user passes both `--slug` and `--visibility`
- **THEN** the command fails with an error and uploads nothing

#### Scenario: Default visibility
- **WHEN** the user uploads a new page without `--visibility`
- **THEN** the page is created as restricted

### Requirement: Page management commands
The client SHALL provide `list`, `get <slug>` with `--json`, `get --html` with `--version` and `-o`, `delete`, `visibility`, `rename`, `versions`, `stats`, `comments` with `--version`, `export` printing JSON, and `delete-all`. Slugs MUST be validated and escaped before they are placed in a request path.

#### Scenario: Download the HTML
- **WHEN** the user runs `peek get <slug> --html -o file.html`
- **THEN** the original HTML of the latest version is written to the file

#### Scenario: Delete all
- **WHEN** the user runs `peek delete-all`
- **THEN** it prints how many uploads were deleted

### Requirement: Sharing and administration commands
The client SHALL provide `grant`, `revoke` and `grants` with a `--group` option for group grants, administrator commands `token create --name`, `token list` and `token revoke <id>`, `provisioner create --name`, `provisioner list` and `provisioner revoke <id>`, and `backend` subcommands to show, set, remove, manage environment variables, restart, read logs, toggle token calls, call the backend, and export or import its data.

#### Scenario: Create a token
- **WHEN** an administrator runs `peek token create --name ci`
- **THEN** the new token value is printed once

#### Scenario: Revoke a provisioner
- **WHEN** an administrator runs `peek provisioner revoke <id>`
- **THEN** the provisioner is revoked on the server
