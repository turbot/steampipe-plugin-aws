# Threat model

This file names what the Steampipe AWS plugin protects, who can reach it, and the
controls that hold each boundary. Audits check the code against it, and a change that
moves a boundary (a new credential source, a new endpoint setting, a table that returns
decrypted secrets or object contents, a change to a release workflow's secrets) should
update it in the same pull request.

The plugin runs as a local process of Steampipe (or Steampipe Anywhere). It is not a
network service of its own: it reads a connection config, calls AWS APIs, and returns
rows to the SQL query that asked for them.

## Assets

- **AWS credentials from the connection config.** `access_key`, `secret_key`,
  `session_token` and `profile` (`aws/connection_config.go`).
- **Ambient credentials from the AWS credential chain.** Environment variables
  (`AWS_*`), the shared config and credentials files, SSO sessions,
  and the instance or container metadata service, as the AWS SDK resolves them when the
  connection config sets no static keys.
- **Customer data the tables return.** Resource metadata, IAM policies and the like, and
  content that is secret in its own right. The plainest two:
  - `aws_ssm_parameter.value`, which is read with decryption on, so a `SecureString`
    comes back as plain text (`aws/table_aws_ssm_parameter.go`).
  - `aws_s3_object.body`, the contents of an object in a customer bucket, and the
    optional `sse_customer_key` qualifier a query passes to read an object encrypted with
    a customer-provided key (`aws/table_aws_s3_object.go`).
  - Other tables return fields that can hold secrets too, such as EC2 and launch
    template `user_data` and Lambda environment variables.
- **The plugin's release pipeline.** The workflows under `.github/workflows/`, the
  secrets they pass, and the permission to publish a tagged release.

## Who reaches the code

| Actor | What they reach | Trusted? |
|---|---|---|
| The local user who writes the connection config and runs queries | Every credential and every table the credentials allow | Yes. The plugin does not separate this user from the credentials. |
| AWS API responses | Parsed by the AWS SDK and the table code | No. Response fields are treated as data. |
| `AWS_*` environment variables | Credential chain, region, retry count, endpoint | Yes, as the local user's own environment. Anyone who can set them for the process can redirect or replace its credentials. |
| `STEAMPIPE_AWS_*` environment variables | DNS lookup and HTTP transport limits only (`aws/service.go`); no credential or endpoint | Yes, as the local user's own environment. |
| Query authors who can reach a Steampipe database someone else runs | Any table the connection can read, including the two content columns above | Only as far as the person running Steampipe trusts them with the connection's credentials. |
| Maintainers and the release automation | Source, tags, the registry and Anywhere releases | Yes, through the controls below. |
| Contributors opening pull requests | Source under review; the PR workflows below run on their pull requests | No. Their code reaches `main` only after review. Which workflows see their code, and with what permissions, is the release pipeline boundary below. |

## Boundaries and controls

### Credentials stay out of logs and errors

The code names the connection and the profile in log lines and errors, never a key, a
secret key or a session token (`aws/service.go`, `aws/credentials_provider.go`). A
credentials error says which field is missing, not what it held. When the plugin log
level is debug, the plugin also routes the AWS SDK's retry events to the plugin log
(`config.WithClientLogMode(aws.LogRetries)`); that log carries retry timing and errors,
not request headers or bodies.

### A custom endpoint receives every signed request of the connection

`endpoint_url` replaces the AWS endpoint for all services of the connection, and for the
SDK's own credential calls such as `sts:AssumeRole`
(`getBaseClientForAccountUncached` in `aws/service.go`). Every request sent there is
signed with the connection's credentials and carries its session token. The plugin does
not check the host, so the value is as trusted as the credentials themselves: point it
only at a service you run and trust (a local emulator, a VPC endpoint). The control is
that the setting lives in the connection config, which only the local user writes.

### The base AWS config is cached per connection

The plugin builds one AWS config per connection and reuses it for every region, so the
SDK refreshes assumed-role and SSO credentials itself instead of the plugin creating a
session per region. The cache has a 30 day expiry and the SDK handles credential
expiry inside it. When Steampipe delivers a changed connection config, the plugin SDK
clears the connection cache and the query cache for that connection
(`plugin_connection_config.go` in the plugin SDK), so a new endpoint, profile or key
takes effect on the next query.

### Rotated static keys are re-read

When the connection config sets `access_key` and `secret_key`, credentials come from
`connectionConfigCredentialsProvider` (`aws/credentials_provider.go`). It reads the
connection config again on each `Retrieve`, and tells the SDK's credentials cache the
value is good for 60 seconds, so a key rotated in the config is picked up within about a
minute instead of at the next restart. It returns an error, never a partial credential,
when the config has no access key or no secret key.

### Content columns return secrets to whoever can query the connection

`aws_ssm_parameter.value` returns decrypted values and `aws_s3_object.body` returns
object contents. The plugin adds no second check: AWS IAM on the connection's credentials
decides what can be read (`ssm:GetParameter` and `kms:Decrypt`, `s3:GetObject`).
Run a connection used for sharing a database with these columns on a role that cannot
read secrets it should not expose, and keep Steampipe's query logs and exports in mind:
values that appear in a result can appear wherever results go, including Steampipe's
query cache.

### The release pipeline holds the publish permissions

Publishing and pull request handling are done by workflows in `.github/workflows/`. Most
call a shared workflow in `turbot/steampipe-workflows` or `turbot/shipyard-workflows`,
so what the job does inside is that repository's code, trusted as the repository's own.

- `shipyard-release.yml` runs on pushes to `main` and `main-*`, on tags, on pull
  requests against `main` and `main-*`, on pull request reviews and on manual dispatch.
  It passes four secrets (`RELEASE_APP_PRIVATE_KEY`, `SHIPYARD_SLACK_BOT_TOKEN`,
  `SHIPYARD_ORG_TOKEN`, `WEB_BUILDS_APP_PRIVATE_KEY`) and holds write access to contents,
  packages, issues, pull requests, statuses, actions and attestations, plus `id-token:
  write`. It calls `shipyard-workflows` `router.yml@v0`, a moving tag.
- `shipyard-pr.yml` runs on `pull_request_target` (it runs with the base branch's
  workflow and permissions, not the pull request's), on issue comments and on manual
  dispatch. It holds `contents: read` and write access to pull requests, issues,
  statuses and actions, plus `id-token: write`, and passes no secret. It calls
  `shipyard-workflows` `pr.yml@v0`, a moving tag.
- `registry-publish.yml` publishes the plugin image when a `v*` tag is pushed. It holds
  `contents: read` and `packages: write` and passes no secret. Its shared workflow is
  pinned to a commit, the only one that is.
- `steampipe-anywhere.yml` builds the Anywhere release with `contents: write` and one
  secret, a Slack webhook. It calls `steampipe-workflows` at `@main`.
- `stale.yml` and `sync-labels.yml` run on a schedule and on dispatch. `stale.yml` holds
  `contents: read` and write access to issues and pull requests; `sync-labels.yml` holds
  `contents: read` and `issues: write`. Both call `steampipe-workflows` at `@main`.
- `test-pr.yml` and `test-candidate.yml` build and test with `contents: read` only and
  no secret. Their third-party actions are pinned to commits.

The controls are review before `main`, the explicit `permissions:` block on every
workflow (an empty top-level block in the two Shipyard files, narrowed per job), named
secrets instead of `secrets: inherit`, and a pinned commit on `registry-publish.yml` and
on the actions the test workflows use. Known gaps an audit should keep in view: the
shared workflows called at `@main` or `@v0` change when their own repository changes,
without a change here, and `shipyard-release.yml` and `shipyard-pr.yml` run on
pull-request events with write scopes. A change that adds a secret, widens a
`permissions:` block, runs a pull request's code in a job that has a secret or a write
token, or moves a pinned workflow to a moving ref is a change to this boundary.

### The generator scripts fetch pages and are not shipped

`scripts/generate_aws_supported_endpoints/` and
`scripts/generate_parliament_iam_permissions/` download AWS pages over the network
(`endpoints.json` from the AWS SDK repository, and the IAM actions pages from
`docs.aws.amazon.com`) and write files that are committed and compiled into the plugin:
`aws/endpoint_service_ids_gen.go`, `aws/parliament_iam_permissions.go`, and
`internal/aws_endpoint_generator/endpoints.json`, which is embedded into the binary with
`go:embed`. The scripts themselves are not part of the plugin binary and no query runs
them. The control is that their output is a committed diff a person reviews. A
generated file that gained code, or a changed script, deserves the same read as any other
source.

## Out of scope

- A user who can already read the connection config, the process environment or the
  Steampipe database as the same operating system user.
- What AWS itself exposes to the connection's IAM role. Use least privilege there.
- Steampipe and its plugin SDK. Their own boundaries are covered by their own
  repositories.
