# Datadog Experiments Metric Sync CLI

Datadog Experiments Metric Sync CLI prepares metric sync definitions, submits them to Datadog's public Experiments v2 Metric Sync API, polls the async operation, and prints the results.

Use one YAML document per file. To split definitions, use multiple files in the
same directory with the same sync tag and options. Additional documents after a
`---` separator are rejected before validation or submission.


## Installation

Install the latest release:

```sh
curl -fsSL https://raw.githubusercontent.com/DataDog/experiments-metric-sync-cli/main/install.sh | sh
```

The install script detects macOS or Linux, downloads the matching GitHub Release
archive, verifies it against the published SHA-256 checksum, and installs
`metric-sync` to `/usr/local/bin`.

To install a specific version or install into a different directory:

```sh
curl -fsSL https://raw.githubusercontent.com/DataDog/experiments-metric-sync-cli/main/install.sh | env VERSION=v0.1.0 INSTALL_DIR="$HOME/.local/bin" sh
```

## Authentication

Set Datadog API credentials through environment variables:

```sh
export DD_API_KEY=...
export DD_APP_KEY=...
export DD_SITE=datadoghq.com (optional)
```

## Usage

By default, the CLI sends requests to `datadoghq.com`.

In CI, run `plan` first to validate the metric definitions and preview the diff:

```sh
metric-sync plan ./metrics
```

Then run `execute` when you are ready to apply the changes:

```sh
metric-sync execute ./metrics
```

`execute` discovers metric sync YAML files, validates them locally, submits a
write operation to the Metric Sync API, polls until the operation reaches a
terminal state, and prints the created, updated, deleted, upgraded, blocked, and
error counts. It also shows object IDs, setting changes, blocked reasons, server
warnings, and available errors. Plans show proposed changes. A failed result does
not confirm that its proposed changes were applied.

A blocked plan or execute result exits nonzero, as does a failed operation. The
`result` command uses the same exit behavior. With `--no-poll`, exit zero confirms
only submission; use `status` and `result` to check completion.

Other commands:

```sh
metric-sync validate ./metrics
metric-sync status <metric_sync_id>
metric-sync result <metric_sync_id>
metric-sync version
```

`validate` only performs local validation and does not call Datadog. `status`
checks an operation by ID. `result` fetches the terminal plan or execute result.
`version` prints build metadata.

For YAML fields and measure references, see
[Sync Experiment Metrics from YAML](https://docs.datadoghq.com/experiments/defining_metrics/metric_sync/#yaml-reference).
See [examples](examples/) for complete YAML files.

### Adopting manually created metrics and sources

To adopt existing manual objects by name, set `options.upgrade_mode: by_name`
and add `upgrade_by_name: true` to each metric or warehouse metric source you
want to adopt. The global option alone does not opt objects into adoption.
Add these fields to your complete definitions:

```yaml
options:
  upgrade_mode: by_name
warehouse_metric_sources:
  - sync_id: orders
    name: Orders
    upgrade_by_name: true
    # Include the remaining source fields.
metrics:
  - sync_id: revenue
    name: Revenue
    upgrade_by_name: true
    # Include the remaining metric fields.
```

Names must match exactly. A single matching manual object is adopted; no match
creates a new object. Multiple matching manual objects are blocked: use
`options.upgrade_mode: by_id` and the intended object's `existing_id` instead.
Omitting `upgrade_by_name` or setting it to `false` leaves that object opted out
of name-based adoption. Run `plan` and review upgrades and definition changes
before `execute`, since adoption can update the existing object to match the YAML.

### Metric owners

Set `owner_email` on a metric to name the person who owns it:

```yaml
metrics:
  - sync_id: checkout_revenue
    name: Checkout revenue
    owner_email: jane.doe@example.com
    # Include the remaining metric fields.
```

The owner shows in the metric's Creator column in Datadog in place of the Metric
Sync label. The email must belong to an active member of the Datadog org being
synced. Omitting `owner_email` clears the owner.

`validate`, `plan`, and `execute` check locally that the value is a plain
address such as `jane.doe@example.com`, ignoring case and surrounding spaces.
Display names (`Jane <jane@example.com>`), comments, spaces inside the address,
the characters `%`, `*` and `?`, and addresses over 254 characters are rejected. Datadog checks org membership when it processes the sync.

### Properties and filters

Source properties use `property_name`, `property_column`, and `property_type`
in both YAML and API requests. Rename the previous YAML fields `name`,
`column_name`, and `column_type` on properties to these API names. The old
property field names are rejected. Measure fields remain `name`, `column_name`,
and `column_type`. Use `property_sync_id` and `warehouse_metric_source_sync_id`
to reference a property in a filter.

`property_filters` accepts a single filter, a flat list of filters (AND), or
nested groups (OR between groups, AND within each group). The CLI converts the
single filter and flat list forms to one group in the API request.

For one condition, no list markers are needed:

```yaml
property_filters:
  property:
    warehouse_metric_source_sync_id: source
    property_sync_id: country
  operation: IS
  values: [US, CA]
```

For multiple AND conditions, use a flat list:

```yaml
property_filters:
  - property:
      warehouse_metric_source_sync_id: source
      property_sync_id: country
    operation: IS
    values: [US, CA]
  - property:
      warehouse_metric_source_sync_id: source
      property_sync_id: country
    operation: IS_NOT
    values: [CA]
```

Use explicit nested groups for OR. Do not mix filters and groups in one list.
Use `operation: IS` or `operation: IS_NOT` with a nonempty list of values.
Simple and ratio metrics also support numeric measure filters and null checks
when enabled by the API. Percentile metrics support property filters with `IS`
and `IS_NOT` only. Filters must use the same source as the aggregation.
See [the filter example](examples/filters.yaml).

The `operator` field remains an alias for `operation`. These changes require a release newer than
v0.1.1; they are available when building this branch from source.

### Metric-property breakouts

Use metric-level `property_breakouts` to select properties and values for analysis
breakdowns without restricting the parent metric. This is separate from source
`properties` (which declare available columns) and aggregation `property_filters`
(which restrict the parent metric). See [the breakout example](examples/breakouts.yaml).

```yaml
property_breakouts:
  - property:
      warehouse_metric_source_sync_id: purchases
      property_sync_id: country
    values: ["US", "CA"]
```

Omit the field to preserve existing selections, use `[]` to clear them, or provide
a list to replace them. Each property must belong to every aggregation source;
cross-source ratios are unsupported. Values are distinct nonempty strings.
Explicit values need not have been discovered yet. For an external source, set
`warehouse_metric_source_sync_tag` on both the property and measure references.

This option requires corresponding Metric Sync API support and metric-property
breakouts to be enabled for the organization. Do not release this CLI change
before that API support is deployed.

### Metric teams

`teams` sets the owning teams of a metric, as bare team handles without the
`team:` prefix:

```yaml
metrics:
  - sync_id: checkout_revenue
    name: Checkout revenue
    teams: [checkout, growth-experiments]
```

Omit the field to leave existing teams untouched, for example when adopting a
metric that already has an owner. Use `teams: []` to clear them. A bare
`teams:` with no value is read as omitted, so it preserves existing teams rather
than clearing them. Handles are not checked against the team directory:
ownership is display metadata and does not grant access, so a typo produces a
handle that no team answers to. A renamed team does not rewrite handles already
recorded on a metric.

This option requires corresponding Metric Sync API support. Do not release this
CLI change before that API support is deployed. An older API does not reject the
field: its JSON decoder drops keys it does not know, so the sync would report
success while the metric stayed unowned. Deploy the API support first.

## Idempotency

The CLI sends an `Idempotency-Key` for `plan` and `execute` requests. In CI, the
generated key includes the CI run identity so retries in the same run dedupe
naturally. In local/manual runs, the generated key includes a fresh nonce so
re-running the same file starts a new operation instead of replaying an old one.

Use `--idempotency-key` only when you intentionally want to replay or debug a
specific request.

## API behavior

The CLI uses these public Experiments v2 routes:

```text
POST /api/v2/experiments/metric-syncs
GET  /api/v2/experiments/metric-syncs/{metric_sync_id}
GET  /api/v2/experiments/metric-syncs/{metric_sync_id}/result
```

These routes must be available on your Datadog site before using this CLI.
`plan` and `execute` poll by default and exit with code 1 on terminal failure.

To submit without waiting, then inspect the returned operation ID:

```sh
metric-sync plan ./metrics --no-poll --idempotency-key ci-preview-123
metric-sync status <metric_sync_id>
metric-sync result <metric_sync_id>
metric-sync execute ./metrics --no-poll
```

A result that is still pending exits with code 2; retry `result` once the
operation completes.

HTTP 429 responses are retried for all API requests, including submission and
warehouse lookup, up to eight attempts total and three minutes of retry waiting
per request. The command's `--timeout` can stop retries sooner. Retries honor
`Retry-After` (seconds or HTTP date) and Datadog's `X-RateLimit-Reset` (seconds
until reset), using the longer valid delay plus up to one second of jitter.
Missing or invalid guidance uses exponential backoff with jitter, starting at
1–2 seconds and capped at 30 seconds. A server delay beyond the remaining retry
budget returns an error instead of retrying early. Submission retries preserve
the payload and `Idempotency-Key`. Other HTTP errors and transport failures are
not retried.

Warehouse auto-selection still uses
`GET /api/unstable/ffe/warehouse-connections` when a source omits its connection
ID and no top-level `warehouse_connection_id` is set. It selects the sole
connection and errors when zero or multiple connections exist. To skip this
unstable lookup, set `warehouse_connection_id` at the top level of the YAML or
on every warehouse metric source.
