# Vendored Schemas

`metric_sync_v1.schema.json` is copied from:

```text
DataDog/dd-source/domains/ffe/libs/experimentation/core/metric_sync/schema/schema_v1/metric_sync_v1.schema.json
```

Source commit when initially vendored:

```text
85503a4995d2c5cb154c54cdcf6bef1af6661230
```

Until Datadog publishes a public schema artifact, `dd-source` remains the source of truth. Update this file when refreshing the vendored schema so schema drift is detectable.

`teams` and `$defs/team_handle` were added by the metric teams change (EX-4426).

Known discrepancies against `dd-source` `main` as of that change, left untouched
because they are outside its scope:

* `simple_operation` and `ratio_component_operation` still list `timeTo`, which
  `dd-source` has since dropped; the API rejects `timeTo` even though this copy
  permits it.
* `$defs/diff_entry.properties.affected_bandit_ids` is absent. It only appears in
  responses, so it does not affect what this client can submit.

## Local additions

The `owner_email` metric property is copied from `dd-source` as merged in ddoghq/dd-source#190191 (merge commit `e72c59f3e6d0ba65e3af88d5d34d3354c74b33ed`). The rest of the file is not re-vendored, so it still differs from `dd-source` elsewhere; drop this note when the whole file is refreshed.
