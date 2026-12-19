# Omnismith API and Go SDK notes

These notes record facts about the Omnismith API and the official Go SDK. The authors
verified most of them against a real API. The others come from the OpenAPI contract. Check the
contract and the SDK source when in doubt.
The notes cover the SDK `github.com/omnismith-sdk/go` v1.0.20.

> **The platform processes every write asynchronously.** Reads (search, entity, discovery,
> metric series) lag behind acknowledged writes. Take ids from write responses. When you
> must read your own write back, wait for it with package `settle`. Never re-create an
> object because a read did not show it. See *Writes are processed asynchronously* below.

## Go SDK

- Module: `github.com/omnismith-sdk/go`. The library pins **v1.0.20**.
- The SDK is OpenAPI-generated and has one flat package. Import it as
  `omnismithsdk "github.com/omnismith-sdk/go"`.
- Construction:
  ```go
  cfg := omnismithsdk.NewConfiguration()
  cfg.Servers = omnismithsdk.ServerConfigurations{{URL: baseURL}}
  cfg.AddDefaultHeader("Authorization", "Bearer "+token)
  cfg.AddDefaultHeader("X-Omnismith-Project-Id", projectID)
  client := omnismithsdk.NewAPIClient(cfg)
  ```
  Package `omni` does this for you: `omni.New(omni.Settings{...})`.
- Call shape: `client.<Group>API.<Operation>(ctx, pathParams...).<Body>(req).Execute()`.
  It returns `(model, *http.Response, error)`. The groups include `EntityAPI`,
  `TemplatesAPI`, `AttributesAPI`, `SchemaAPI`, `MarketplaceAPI`, `ProjectsAPI`, and
  `AccessTokensAPI`.
- The generated docs are in the `docs/` folder of the SDK. It has one Markdown file for each
  API group and model.
- `NewUpdateEntityRequest()` takes no arguments (since v1.0.18). The `attributes` field is
  optional, because an update may change only `external_key`. Set the attributes with
  `SetAttributes`.
- Each template in `GET /discovery/project-schema` must carry `inbound_endpoints`.
  The fake server in `omnitest` sends `[]`.
- In v1.0.20, the scalar union of an entity attribute value has a `Float64` member.
  In v1.0.18 it has only `Float32`.

## Operations that the library uses

| operationId | Method and path | Notes |
|-------------|-----------------|-------|
| `getProjectSchema` | `GET /discovery/project-schema` | Reads the current schema. An attribute has a semantic `type` string (`string, number, boolean, datetime, date, file, image, markdown, list, reference, metric`) and `options`. A template has the ids of its bound attributes. |
| `createTemplate` | `POST /templates` | Creates a template. `attribute_ids` and `attribute_slugs` are optional. |
| `patchAttribute` | `PATCH /attributes/{id}` | **Binds an existing attribute to templates.** `template_ids` replaces the template list of that attribute, so send the existing ids plus the new id. This call has a smaller race window than `PATCH /templates/{id}`, which replaces the whole attribute list of the template. |
| `createAttribute`, `createAttributeItem` | `POST /attributes`, `POST /attributes/{id}/items` | Create an attribute (`attribute_type` 0 dimension, 1 metric, 2 list, 3 reference. `data_type` 0 string, 1 number, 2 boolean, 3 datetime, 4 date. The slug pattern is `[A-Za-z0-9_]`) and a list option. |
| `getMyPermissions` | `GET /auth/me/permissions` | Shows what the token can do. A caller can check it before it writes. |
| `searchEntities` | `POST /entities/search/{template_id}` | Finds records by an attribute value. |
| `createEntity` | `POST /entities/template/{template}` | Creates a record. |
| `updateEntity` | `PATCH /entities/{id}` | Partial update of a record. |
| `upsertEntityByKey`, `getEntityByKey` | `PUT`, `GET /entities/template/{template}/by-key` | Create or update a record by external key. Find a record by external key. |
| `batchWriteEntities` | `POST /entities/batch` | Bulk create, update, upsert, replace, or delete. `replace` clears the attributes that the request omits. |
| `ingestEntityMetrics` | `POST /entities/{id}/metrics` | Sends a batch of `metric_values`. It returns **202**: the pipeline is asynchronous. |
| `getEntityChart` | `GET /entities/{id}/chart` | Reads a metric back as a series. See *Metrics: creation and read-back*. |
| `getEntity` | `GET /entities/{id}` | Reads the dimension values of a record. See *Reading an entity back*. |

## Auth and tenancy

- The token is a bearer token with the prefix `omni_`. A user creates it. It has the role and
  the scopes of the user. By convention, the environment variable is
  `OMNISMITH_ACCESS_TOKEN`.
- Every call that belongs to a project must carry the header `X-Omnismith-Project-Id`.
  Without it the API answers **409 `no_project_selected`**. A **403 `stale_project_grant`**
  is the only 403 that is worth a retry: refresh the credential once.
- A `422` answer carries `errors`, keyed by `attributes.<slug>`. Fix the named field and
  retry once. A second failure is a bug or a rule violation. Report it. Do not loop on it.
- A `400` answer means that the payload shape is wrong. Read the schema again. Do not retry.

## Value semantics

- Send a plain scalar for a dimension. `null` clears the value. To backfill, send
  `{ "value": ..., "updated_at": "RFC3339 with offset" }`.
- Send a metric observation as a **string** (`"value": "24.5"`) with an optional `updated_at`.
- A metric attribute rejects `replace`. `create` and `update` append one observation. The
  metrics endpoint is for many observations or for explicit timestamps.
- **`updated_at` precision.** Use RFC 3339 with an explicit offset and at most
  **microseconds** of fraction. The platform rejects nanoseconds (the default JSON form of Go
  `time.Time`) with 422. Package `omni` truncates every time to microseconds.
- Write a list value as the **id of the list item**. Write a reference value as the UUID of
  the referenced entity.

## Metrics: creation and read-back

- **Create a metric attribute** with the normal `createAttribute` call and
  `attribute_type: 1`. The attribute reads back from `/discovery/project-schema` as
  `"type": "metric"`. The sequence create attribute, ingest, 202, read back works end to end.
- **Read metrics back** with `GET /entities/{id}/chart`:
  - `attribute_ids` is **required**: metric attribute UUIDs (not slugs), separated by commas.
  - `start` and `end` are **required**: Unix epoch **seconds**. Milliseconds are not an error.
    The call returns `200` with `{"series":[]}`. An empty series without an error is the
    symptom of wrong units.
  - `bucket_width` has the default **`1 hour`**. The values are `1 second`, `5 seconds`,
    `10 seconds`, `1 minute`, `5 minutes`, `10 minutes`, `15 minutes`, `30 minutes`,
    `1 hour`, `6 hours`, `12 hours`, `1 day`, `1 week`, and `1 month`. With the default,
    observations a few minutes apart merge into one point. Pass an explicit width to see them.
  - `aggregate_func` has the default `avg`. The other values are `sum`, `min`, `max`,
    `count`, `first`, and `last`.
  - The response is
    `{"series":[{"attribute_id": "<uuid>", "data":[{"time": "...", "value": 1.5}]}]}`.
    `time` is RFC 3339 (`2026-09-22T16:46:13+00:00`) and decodes as a `time.Time`.
    `value` is a JSON **number**, although ingestion sends strings.
- **Precision of read-back values.** SDK v1.0.18 decodes chart values as `float32` (about
  seven significant digits): `365.73` reads back as `365.7300109863281`. SDK v1.0.20 decodes
  them as `float64`. Dimension read-backs return the exact string that was sent.

## Entity external keys

A record can hold an **`external_key`**: the id that another system uses for it. It is a
standard field next to `id`, `created_at`, and `updated_at`. It is not an attribute.

- **Uniqueness.** There is one live record for each (template, key). A partial unique index
  on the entity table enforces it **synchronously, at write time**. The asynchronous lag
  affects search and the read models, but not this check. The key is case-sensitive, has 1 to
  255 characters after trimming, and has no control characters. A deleted record releases its
  key.
- **`PUT /entities/template/{template}/by-key`** (`upsertEntityByKey`) takes
  `{external_key, attributes}`. `attributes` can be `{}`. The call creates the record with the
  key (201) or partially updates the live record that holds the key (200). It returns
  `{id, created}`. Two concurrent upserts of a new key race on the index. The loser is retried
  once on the server as an update. A **409** means "send it again". Metrics in `attributes` are
  appended on both branches.
- **`GET /entities/template/{template}/by-key?key=`** (`getEntityByKey`) returns the live
  record, or 404.
- **`PATCH /entities/{id}`** accepts `external_key`. A value sets or changes the key. `null`
  clears it. An omitted field leaves it. A 409 means that another live record of the template
  holds the key.
- Create, batch (`op: upsert`), CSV import and export, search filters and sort, and
  automation templates (`{entity.external_key}` and `create_entity` actions) all know the key.
- **The lookup does not lag.** `GET .../by-key` resolves the key with a query on the entity
  table. It then reads the record like `GET /entities/{id}`. An upsert is visible to a lookup
  at once. Only search lags. So a key lookup needs no `settle` wait.
- **SDK decode bug (v1.0.18 and v1.0.20).** `EntityResponseAttributeValues` is a oneOf (map or
  array). Its generated decoder treats an empty object `{}` as a match for neither member and
  fails with "data failed to match schemas". The API returns `{}` for a record with no values,
  or for a `fields` projection that selects none. `omni.Client.EntityByKey` reads the `id` from
  the raw body in that case. Do not project lookups to `fields=id`.

## Reference attributes

- Create a reference with `attribute_type: 3` (data type 0) and
  `reference_config {target_template_id, target_attribute_id}`. **Both ids are required**: the
  display attribute is not optional. So a plan must create references after every other
  attribute. `schema.Diff` does this.
- Discovery reports `type: "reference"` and
  `reference {target_template_id, target_template_slug, target_attribute_id, target_attribute_slug}`.
- Write a reference value as the UUID of the referenced entity, like any other dimension
  (`{value: "<uuid>", updated_at}`). A read shows the display value of the target. The id is in
  `reference_entity_ids`.

## Writes are processed asynchronously

**The platform processes writes asynchronously**, entity creation included. The API
acknowledges a write (`201`, `200`, or `202`) before search, entity reads, metric series, and
discovery show it. The platform owner confirmed this, and measurements on a local API match:
after `POST /entities/template/{t}`, a search for the unique value of the new entity returned
nothing for **about 100 to 280 ms**.

What this means for your code and tests:

- **Take ids from write responses, not from a follow-up read.** The calls create template,
  create attribute, create list item (`POST /attributes/{id}/items` returns `{id}`), and create
  entity all return the new id. `schema.Apply` keeps these ids. A later discovery read that
  lacks them does not drop them.
- **When you must read your own write back, wait for it, with a bound.** Use package `settle`.
  It reads at once, then backs off from 100 ms, for about 3 s at most (`settle.Default()`).
  Treat "not visible yet" as unknown, not as absent. `schema.Apply` uses it for its re-read
  after a create that the platform refused as "already exists".
- **Never re-create an object because a read did not show it.** The platform may not have
  processed the write yet. To redo an idempotent write, such as a re-bind, is safe.
- **Tests.** The `omnitest` fake gives read-your-writes by default. Set `srv.SearchLag` and
  `srv.SchemaLag` (counted in reads, so the test stays deterministic) to test a path that reads
  back its own write.
- The metric ingest is asynchronous too (`202`). Wait for the series as well. Do not expect the
  last observations of a run in a chart at once.

## Reading an entity back

- **`GET /entities/{id}`.** By default `attribute_values` is a **map from slug to string**
  (`{"hostname": "fedora"}`). With `verbose=true` it is an **array** of
  `{id, slug, value, custom_value, reference_entity_id}`. Number dimensions come back as
  strings in both shapes (`"16"`, `"31820"`). The SDK decodes both shapes through the
  `EntityResponseAttributeValues` union. `omni.Client.EntityValues` accepts both.
- **An empty projection is `attribute_values: {}`.** The API leaves out empty values. When
  every requested field is empty, the object is empty. SDK v1.0.20 cannot decode it (the oneOf
  decoder fails on HTTP 200). `EntityValues` then reads the raw body and returns an empty map.
- **`fields` is an array parameter.** The OpenAPI contract declares it
  `type: array, style: form, explode: false`. That means one parameter with comma-separated
  values, `fields=a,b`, and the generated SDK sends it so. The server also accepts
  `fields[]=a&fields[]=b`. A **repeated** `fields=a&fields=b` is not an error, but the server
  keeps only the last value, so only `b` returns. Use the SDK, or one of the two accepted forms
  in a URL that you build by hand.
- A whole-number dimension (`mem_total_mib = 31820`) reads back exactly. With SDK v1.0.18, a
  two-decimal chart value reads back with float32 noise, for example `54.52000045776367`.
