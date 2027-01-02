---
name: dataset-audit
title: Audit a data.gouv.fr dataset
description: Inspect a French open-data dataset's freshness, schema quality, and tabular accessibility before ingestion.
operations:
  - datasets.get
  - tabular.profile
  - tabular.query
arguments:
  - name: dataset_id
    description: Dataset ID or slug on data.gouv.fr
    required: true
    pattern: "^[A-Za-z0-9][A-Za-z0-9._-]{3,127}$"
    example: "demandes-de-valeurs-foncieres"
  - name: focus
    description: Optional audit focus area (freshness, license, tabular)
    required: false
    default: "freshness"
    enum:
      - freshness
      - license
      - tabular
---

Audit the data.gouv.fr dataset `{{.dataset_id}}` with primary focus on `{{.focus}}`.

1. Call `datasets.get` with `id={{.dataset_id}}` and verify `organization`, `last_modified`, and `resource_count`.
2. Identify the latest CSV or Parquet resource, inspect its schema with `tabular.profile`, and sample 5 rows via `tabular.query`.
3. Report freshness gaps, missing columns, and whether the dataset is safe for automated data pipelines.
