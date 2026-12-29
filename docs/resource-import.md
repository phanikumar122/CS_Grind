# Excel Resource Import — Design

**Status:** The generic Excel upload/import UI below remains a design. A separate, user-authorized curated learning-resource catalogue is now implemented and loaded; see [resource collector documentation](../resource-collector/README.md). It uses reviewed public links, successful metadata checks, and explicit curriculum mappings. The workbook supplied so far is a curriculum roadmap, not a resource URL sheet.
**Companion docs:** [`architecture.md`](./architecture.md), [`database-design.md`](./database-design.md)

---

## 1. Why the workbook is required

The Excel spreadsheet is the source of truth for learning resources. Column names, sheet layout, whether topics are in one column or several, how categories are expressed, and whether links are plain text or hyperlink objects all affect the final mapping.

The workbook in private storage supplied curriculum content. A future generic resource workbook importer would still need its own sheet/column mapping. This design does not assume that curriculum columns contain resource URLs.

The import design deliberately uses **admin-guided mapping** rather than hardcoded headers so the actual file can be supported without rewriting the importer.

---

## 2. Principles

1. **No invented resources.** Resource rows enter the database only from the user's workbook, an explicit admin creation, or an approved discovery candidate. The user-authorized curated catalogue is embedded separately with explicit mappings and check evidence; unreviewed discovery results are not published.
2. **Preview before write.** Uploading, inspecting, and mapping never write to `resources`. Only `commit` does, in one transaction.
3. **The original data survives.** Every source row's exact cell values are stored in `resource_import_rows.raw_data`. Admin edits change the canonical resource, not that audit trail.
4. **No silent overwrite.** A URL that already exists is never updated automatically. Preview shows a diff; the default action is `SKIP`; an admin must explicitly choose `UPDATE` or `RESTORE`.
5. **File-driven mapping.** Headers and values are discovered from the uploaded file. The importer does not assume column names such as "Title" or "Link".
6. **`xlsx` only.** `.xlsx` workbooks are parsed with `excelize/v2` in Go. Legacy `.xls` files must be converted to `.xlsx` before upload; this is reported clearly rather than silently mis-parsed.

---

## 3. Reading the workbook

### 3.1 Sheet and header selection

- On upload, the backend validates the file is a readable `.xlsx` (ZIP/XML), enforces the size limit (default 10 MB), and lists sheet names.
- The admin selects a sheet and a header row (1-based Excel row number; default is the first non-empty row). A workbook may be imported sheet by sheet; each sheet is a separate `resource_imports` record.
- After selection, the backend stages data rows (up to a configurable row cap, initial target 10,000 rows per import) and records detected headers.

### 3.2 Header handling

- Headers are trimmed. Blank headers receive a display label such as `Column C`.
- Duplicate header labels are disambiguated with stable internal keys (`h_007`, `h_008`, etc.) while preserving the original label and column index in `detected_headers`.
- `raw_data` is keyed by those stable keys so duplicate labels cannot collide and every cell value is retained.
- Merged cells: only the top-left cell holds a value in Excel. The importer does **not** silently fill down merged cells. If the workbook relies on merged topic/category cells, that becomes an explicit mapping option to carry the last non-empty value forward (confirmed against the real file).

### 3.3 Cell types and limits

- Cell values are read as displayed/stored text and trimmed. Numeric-looking titles are preserved as text.
- Formulas are **not** evaluated by our code; cached values are read. If an important column contains formulas without cached results, that will be visible as empty cells in preview and called out for the real workbook.
- Hyperlink cells: a cell may display "YouTube" while its hyperlink target is the actual URL. The inspect/mapping UI will show both the displayed value and the hyperlink target for URL-like columns so the admin can choose the right source. Supporting hyperlink targets is expected to be useful for a hand-maintained spreadsheet, but the final rule will be set after seeing the workbook.
- Empty rows are skipped. Rows with only formatting are not counted. Row numbers in preview and errors always refer to the original Excel row number.

### 3.4 Safety limits

- Max upload: 10 MB (configurable); max rows per import: 10,000 (configurable); max cell length: 4,096 characters for mapped fields.
- Uncompressed workbook size and per-entry limits are set through excelize options to reduce zip-bomb exposure.
- The stored file uses a random server-generated key under private storage; the original filename is stored only as a display/audit field. Staged files are never served directly to browsers and are deleted after commit/cancel or TTL cleanup.

---

## 4. Column mapping model

After inspecting headers, the admin maps source columns to canonical targets. Each source column gets one target:

| Target | Required | Destination | Notes |
|---|---|---|---|
| `title` | Yes | `resources.title` | Non-blank after trimming. |
| `url` | Yes | `resources.url` -> normalized/hash | Validated and canonicalized by the backend. |
| `description` | No | `resources.description` | |
| `category` | No | `resource_categories` via `category_id` | Source value mapped in the category mapping step. |
| `topic` | Conditional | `resource_topics` | Source value mapped to a canonical topic. |
| `subtopic` | No | `resource_topics.subtopic_id` | Source value mapped together with its topic. |
| `subject` | No | Mapping helper only | Used to disambiguate topic labels; never stored verbatim as a column. |
| `metadata.<key>` | No | `resources.metadata[key]` | Extra spreadsheet columns preserved without inventing canonical meaning (e.g., provider, author, duration, language, notes). |
| `ignore` | — | Dropped from canonical resource | Still preserved in `raw_data`. |

Rules:

- `title` and `url` must each map to exactly one column. If either is missing, preview cannot be generated (`422 MAPPING_INCOMPLETE`).
- At most one source column per canonical target. Additional descriptive columns go to `metadata.<key>` with an admin-chosen key name (default derived from the header, slugified, collisions avoided).
- The mapping is stored in `resource_imports.column_mapping` as JSON so preview/commit are reproducible.
- **No default column names are assumed.** Tier-1 canonical names are shown in the UI only as suggestions once the admin has seen the actual headers.

### 4.1 Topic resolution

Resources are associated with DSA or Core CS topics through `resource_topics`.

1. If a `topic` column is mapped, the backend collects every distinct trimmed source value (combined with `subject`/`subtopic` when mapped) and lists them in the mapping UI.
2. For each value the admin chooses:
   - a canonical `topic_id`, optionally narrowed to a `subtopic_id`, or
   - "unmapped" (rows using it become errors until resolved).
3. Matching suggestions may be shown by normalized title/slug, but nothing is associated automatically without admin confirmation.
4. If the workbook has no topic column, the admin may set a **single default topic/subtopic for the entire import** in the mapping step.
5. If one resource row legitimately belongs to several topics, the workbook can express that with multiple rows sharing the URL; topic links are unioned within the duplicate group (see §6.1). Multi-value cells can be supported only after seeing whether the real workbook uses them; they are not assumed.

If a mapped `subtopic` value has no resolved topic, the row is an error with code `TOPIC_UNMAPPED`.

### 4.2 Category resolution

1. Distinct trimmed values from the mapped `category` column are listed.
2. Each value maps to an existing `resource_categories` row or is marked "create new category" with an admin-editable name/slug.
3. New categories are inserted at commit only if referenced by at least one applied `CREATE`/`UPDATE`/`RESTORE` row.
4. Unmapped category values make the row an error (`CATEGORY_UNMAPPED`) unless the admin explicitly maps them to "no category". A blank category cell simply leaves the category unset.
5. One category per resource in v1. If the real workbook has multi-category cells, a delimiter rule will be confirmed before implementation.

### 4.3 Re-running mapping

The admin can change mapping without re-uploading. Each `PUT .../mapping` call re-evaluates all staged rows from `raw_data` (not from a previous preview), replaces preview statuses/actions, and keeps the import in `PREVIEW_READY`. Any prior per-row action overrides are reset, since row identities may have changed.

---

## 5. Validation and URL canonicalization

Validation runs per row during preview evaluation. Each problem is attached to the row with a field, code, and human-readable message.

### 5.1 Field validation

- `title`: required after trimming; max 300 characters.
- `url`: required; max 2,048 characters; no whitespace/control characters inside.
- `description`: optional; max 10,000 characters.
- `metadata` values: stringified, trimmed, max 2,000 characters each; total metadata JSON capped (target 16 KB per resource).
- `topic`/`category`: must resolve per §4.
- Rows failing a required check become `ERROR`; they are never partially imported. They remain visible in the error report so the admin can fix the spreadsheet and re-upload.

### 5.2 URL rules

1. Trim surrounding whitespace. If the value has no scheme and looks like a bare host/path (contains a dot, no spaces, no `javascript:`/`data:`/`mailto:` prefix), prepend `https://` and record warning `SCHEME_ADDED`. The clickable `resources.url` stores the scheme-completed URL; the exact original cell remains in `raw_data`.
2. Parse with Go's `net/url`. Accept only `http` and `https`.
3. Reject credentials in the URL (`user:pass@host`), empty hosts, and non-public hosts:
   - `localhost`, `.local`, `.internal`, single-label hostnames;
   - IP literals that are loopback, private, link-local, multicast, unspecified, or otherwise non-global unicast.
   These checks protect the availability checker from SSRF and reject links that would not work for students.
4. Reject invalid ports and malformed hosts.
5. Canonicalize for deduplication (`normalized_url`):
   - lowercase scheme and host; strip a trailing dot on the host; convert IDN hosts to ASCII (punycode) if present;
   - remove default ports (`:80` for http, `:443` for https);
   - drop the fragment;
   - drop known tracking parameters only (`utm_*`, `gclid`, `fbclid`, `mc_cid`, `mc_eid`, `igshid`, `si`); keep all other query parameters, including repeated keys;
   - sort remaining query parameters by key, then value;
   - normalize an empty path to `/` and remove a trailing slash from non-root paths;
   - normalize percent-encoding: uppercase hex digits and decode unreserved characters; leave reserved characters encoded;
   - do not lowercase the path; do not strip `www.`; do not apply provider-specific URL rewrites (e.g., `youtu.be` vs `youtube.com`).
6. Compute `url_hash = hex(SHA-256(normalized_url))`. Identity is `url_hash`, never the title.

`resources.url` keeps the display/clickable URL (original trimmed value or scheme-completed value). `normalized_url` and `url_hash` are derived only by the backend.

### 5.3 Warnings versus errors

| Code | Severity | Effect |
|---|---|---|
| `TITLE_MISSING`, `URL_MISSING`, `URL_INVALID`, `URL_SCHEME_UNSUPPORTED`, `URL_PRIVATE_HOST`, `TOPIC_UNMAPPED`, `CATEGORY_UNMAPPED` | Error | Row status `ERROR`; excluded from commit. |
| `SCHEME_ADDED` | Warning | Row remains valid. |
| `DUPLICATE_IN_FILE` | Info | Folded into a duplicate group. |
| `CONFLICTING_SCALAR_VALUES` | Warning | Duplicate rows disagree on title/description/category; first non-empty value wins, all raw values preserved. |
| `URL_UNREACHABLE` | Warning | Populated only when the admin explicitly runs availability checks; does not by itself invalidate a row. |

---

## 6. Duplicate detection and update semantics

### 6.1 Duplicates within the same workbook

- Rows are grouped by `url_hash` after normalization.
- The lowest-numbered non-error row in a group is the **leader**. Other rows become `DUPLICATE` with `merged_into_row_number = leader.row_number` and default action `SKIP`. They are not separately inserted.
- Topic links from every row in the group are unioned onto the leader's resource when the group is applied. This supports a sheet that lists one resource on several rows for different topics.
- Scalar fields (`title`, `url`, `description`, `category`, metadata keys) come from the leader's first non-empty mapped values. If duplicate rows disagree, `CONFLICTING_SCALAR_VALUES` is shown on the group. No data is discarded: every raw row is stored and visible.
- If the leader's row errors, the next-lowest valid row in the group becomes the leader. Errors are reported per row.
- A group with no valid row produces no resource.

### 6.2 Duplicates against existing resources

For each valid group leader, the backend looks up `resources` by `url_hash` (including soft-deleted rows):

| Existing record | Row status | Default action | Notes |
|---|---|---|---|
| None | `NEW` | `CREATE` | New resource. |
| Active, all mapped values and links identical | `UNCHANGED` | `SKIP` | No write. |
| Active, mapped fields and/or links differ | `UPDATE_AVAILABLE` | `SKIP` | Diff is shown; admin explicitly selects `UPDATE` to apply. |
| Soft-deleted (`deleted_at IS NOT NULL`) | `RESTORE_AVAILABLE` | `SKIP` | Admin selects `RESTORE` to clear `deleted_at` and apply merged fields. |

"Identical" compares normalized canonical fields, metadata keys produced by this mapping, and topic links. A resource is not considered unchanged merely because the raw spreadsheet row matches an older import; the comparison is against the current canonical resource.

### 6.3 What `UPDATE` and `RESTORE` do

Only rows explicitly set to `UPDATE` or `RESTORE` are applied. The merge is non-destructive:

- **Title, description, url, category:** non-empty incoming values replace existing values. Blank incoming cells do **not** erase existing data (clear those in the admin UI if intentional). Category is replaced only when a non-empty mapped value resolves.
- **URL:** matched by `url_hash`. If the incoming display URL differs only in canonicalization details (tracking parameters, trailing slash, etc.), the incoming non-empty URL replaces the display URL; `normalized_url`/`url_hash` are recomputed and must still hash to the matched identity. A genuinely different URL never matches and would be a new resource instead.
- **Metadata:** incoming keys are merged into existing `metadata`; non-empty values overwrite the same key, new keys are added, existing keys not present in this mapping are preserved. Blank incoming values do not erase existing keys.
- **Topic links:** incoming links are added as a union. Existing links are never removed by an import; removal is an explicit admin action in resource management.
- **Approval status:** not changed by `UPDATE` or `RESTORE`; it remains whatever it was. Newly created resources may be approved at commit (§8.3).
- **`row_version`:** incremented on every update/restore/approval/edit.

This preserves manually curated edits unless the admin explicitly applies a row that overwrites a field, and the preview shows the exact old -> new diff before that happens.

### 6.4 Stale preview protection

Preview stores `matched_resource_version` for every row that matches an existing resource. At commit, the backend locks and re-reads each applied resource and compares `row_version`. If anything changed since preview (another import, an admin edit, approval, or deletion), the entire commit aborts with `409 IMPORT_PREVIEW_STALE`; no partial writes occur. The admin re-runs preview and reviews the new diff.

A concurrent insert with the same `url_hash` during commit is also detected (unique constraint / conditional insert) and aborts with a stale-preview conflict rather than creating a duplicate.

---

## 7. End-to-end workflow

| Step | Actor | API | Database effect |
|---|---|---|---|
| 1. Upload | Admin | `POST /api/v1/admin/resource-imports` (multipart `file`) | Staging file stored; `resource_imports` row with status `UPLOADED`; response lists sheets. |
| 2. Inspect | Admin | `POST /api/v1/admin/resource-imports/{id}/inspect` `{sheet_name, header_row?}` | Raw rows staged in `resource_import_rows` with status `STAGED`; headers recorded; import status `PARSED`. Returns detected headers, row count, and a small sample (including hyperlink targets for URL-like columns). |
| 3. Map | Admin | `PUT /api/v1/admin/resource-imports/{id}/mapping` `{column_mapping, topic_value_mapping, category_value_mapping, default_topic?}` | Re-evaluates rows from raw data; writes status/action/diff/error fields; status `PREVIEW_READY`; summary counts updated. No `resources` writes. |
| 4. Review | Admin | `GET /api/v1/admin/resource-imports/{id}/preview?page=&page_size=&status=` | Read-only paginated preview: status, raw values, normalized values, diff, errors, warnings, allowed actions. |
| 5. Adjust actions | Admin | `PATCH /api/v1/admin/resource-imports/{id}/rows/{rowNumber}` `{proposed_action}` | Only transitions allowed by §8.1; summary updated. |
| 6. Commit | Admin | `POST /api/v1/admin/resource-imports/{id}/commit` `{approve_new_resources: boolean}` | One transaction applies selected rows, writes resources/links/categories, finalizes rows, marks `IMPORTED`; staging file deleted. |
| 7. Cancel | Admin | `POST /api/v1/admin/resource-imports/{id}/cancel` | Allowed before `IMPORTING`/`IMPORTED`; status `CANCELLED`; staging file deleted; rows retained as audit. |

Additional read endpoints:

- `GET /api/v1/admin/resource-imports` — paginated history with status, uploader, filename, timestamps, and summary counts.
- `GET /api/v1/admin/resource-imports/{id}` — detail: metadata, detected headers, current mapping, summary, staged file state.

Only `ADMIN` users can reach these endpoints. Ownership is not enough; role middleware enforces admin access.

### 7.1 Status guards

- Inspect requires `UPLOADED`, `PARSED`, `PREVIEW_READY`, or `FAILED` (re-selecting a sheet re-stages rows and resets to `PARSED`; existing resource rows are untouched).
- Mapping requires `PARSED` or `PREVIEW_READY`; a previously `FAILED` import must be inspected again if no staged rows exist.
- Row action changes and commit require `PREVIEW_READY`.
- Commit locks the import row (`SELECT ... FOR UPDATE`); two simultaneous commits cannot both proceed.
- Imported/cancelled imports are read-only.

---

## 8. Preview, actions, and commit

### 8.1 Row actions

| Row status | Admin-selectable action |
|---|---|
| `NEW` | `CREATE` or `SKIP` |
| `UNCHANGED` | `SKIP` only |
| `UPDATE_AVAILABLE` | `SKIP` or `UPDATE` |
| `RESTORE_AVAILABLE` | `SKIP` or `RESTORE` |
| `DUPLICATE` | `SKIP` only (folded into leader) |
| `ERROR` | `ERROR` only (excluded from commit) |

Bulk actions in the UI ("select all visible update candidates") are conveniences that call the per-row rule; they never override the allowed transitions.

### 8.2 Preview contents

For each row/group the API returns:

- Original Excel row number(s) and duplicate group membership.
- `raw_data` for the leader and merged duplicate rows on demand.
- Normalized values: title, clickable URL, normalized URL (for transparency), description, category, topic/subtopic links, metadata.
- For existing matches: `diff` (`field`, current value, incoming value), existing approval status, soft-delete flag, and current topic links versus incoming links.
- Errors and warnings with field, code, and message.
- Current `proposed_action` and allowed actions.

The UI groups or filters by status (`ERROR`, `UPDATE_AVAILABLE`, `RESTORE_AVAILABLE`, `NEW`, `DUPLICATE`, `UNCHANGED`) and shows summary counts. A preview is not valid forever: if resources change, commit rejects it (§6.4).

### 8.3 Commit transaction

1. Begin transaction. Lock `resource_imports` row; require `PREVIEW_READY`; set `IMPORTING` **inside** the transaction (rolled back automatically on failure).
2. Load all rows and group leaders in row order. Ignore `ERROR`, `SKIP`, and merged `DUPLICATE` rows for resource writes.
3. For every applied row with `matched_resource_id`, verify `resources.row_version = matched_resource_version`; abort with 409 on mismatch. Also verify the referenced resource still exists.
4. Pre-create any new categories required by applied rows (`INSERT ... ON CONFLICT DO NOTHING` / unique checks); resolve IDs.
5. Apply groups in ascending leader row number:
   - **`CREATE`:** insert resource with `url`, derived `normalized_url`/`url_hash`, canonical fields, `metadata`, category, `source = 'EXCEL_IMPORT'`, `source_import_id = import.id`, `row_version = 1`. If `approve_new_resources` is true, set `approval_status = 'APPROVED'`, `approved_by = uploaded_by`, `approved_at = now()`. If the insert conflicts on `url_hash`, abort with stale-preview conflict. Insert unioned `resource_topics` links.
   - **`UPDATE`:** conditional update by `id` and `row_version`, incrementing `row_version`; apply the merge rules in §6.3. Insert new topic links with `ON CONFLICT DO NOTHING`. Category links use the resolved existing/new category.
   - **`RESTORE`:** conditional update by `id` and `row_version`; clear `deleted_at`; apply merge rules; increment `row_version`; add new topic links. Approval status is preserved.
6. Set `final_resource_id` on rows that resolved to a created or matched resource (including merged duplicates and unchanged rows); leave null for skipped-new and error rows.
7. Update summary counts, `completed_at`, `status = 'IMPORTED'`, clear `storage_key`/`source_deleted_at` bookkeeping as appropriate, and commit.
8. After commit, delete the staged file. A cleanup failure is logged and left for the TTL sweeper; it does not roll back the import.

If any row fails unexpectedly, the transaction rolls back, the import status remains as it was before the attempt (effectively `PREVIEW_READY`), and the API returns a generic error with `request_id`. Expected validation problems are already represented as `ERROR` rows and do not abort valid rows.

### 8.4 Approval on commit

- `approve_new_resources` defaults to `true` in the UI because the admin has reviewed the preview and is committing it. This is the approval for newly created resources.
- If set to `false`, new resources start `PENDING` and are invisible to students until approved from resource management.
- Existing resources keep their approval status on `UPDATE`/`RESTORE`; approve or reject them separately. This prevents a spreadsheet refresh from silently re-publishing a resource an admin rejected.

---

## 9. Error reporting

- **Row-level errors** are stored in `resource_import_rows.errors` as `[{field, code, message}]` and shown in the preview and after commit. They never block valid rows.
- **Import-level errors** (unreadable file, missing sheet, workbook too large, header row out of range, commit-level conflict) are returned in the standard error envelope with a code and `request_id`. If `FAILED`, `resource_imports.error_message` holds a sanitized summary.
- The preview API supports filtering to `ERROR` rows and pagination. The frontend builds a CSV/JSON download from those rows (original row number + original values + messages) for fixing the spreadsheet.
- Re-uploading a corrected workbook is a new import. There is no in-place cell editing in preview in v1; admins fix the spreadsheet and re-import, which is safer for source fidelity.

---

## 10. URL availability checks (optional, explicit)

- Not run during upload or mapping. An admin may trigger a check for selected rows or all approved resources; results set `last_checked_at` and `last_http_status` and add `URL_UNREACHABLE` warnings in preview.
- Checker uses `HEAD` only, short timeout, limited redirects (revalidated against private-host rules on every hop), per-host concurrency/rate limits, and an identifying `User-Agent`. No page bodies are downloaded or stored.
- `401`/`403`/`429` responses are reported as "could not verify" rather than "invalid". Availability is advisory; only syntactic validation blocks a row.
- The checker runs only from the backend, never the browser, and never follows non-http(s) redirects.

---

## 11. Resource discovery utility (optional, deferred)

Not part of the committed implementation phases. If separately approved after the core platform is working:

- Implemented in Go under `resource-collector/`, or as an admin-only job, using only permitted public sources and APIs.
- Respects `robots.txt`, site terms, rate limits, and copyright. Stores only page titles, URLs, and short admin-entered notes — never full articles or paywalled content.
- Does not bypass logins, paywalls, CAPTCHAs, or other access controls.
- Inserts candidates as `resources` with `source = 'DISCOVERY'`, `approval_status = 'PENDING'`, deduplicated by the same URL hash, linked to topics by the admin. Candidates are invisible to students until approved.
- Discovery never replaces or overwrites the Excel-sourced collection.

---

## 12. What is needed from the workbook

To finalize the mapping in Phase 6, please provide:

1. The `.xlsx` file (preferred), placed in `cs-grind-2027/private/` so it is not committed. If it contains private notes, a copy with those columns removed is fine.
2. If the full file cannot be shared: each sheet name and purpose, the header row, and 3–5 representative rows with real column labels and example values.
3. Confirmation of any of these that apply:
   - Are links plain text, Excel hyperlinks, or both?
   - Are topics in one column or spread across subject/topic/subtopic columns? Do cells ever list multiple topics/categories?
   - Are topic/category cells merged across rows?
   - Are there multiple sheets that should be combined, or is each sheet a separate subject/category?
   - Which columns, if any, should never be exposed to students (internal notes)?

Once the file is available, I will inspect it read-only, confirm the exact header mapping and value-resolution rules, and update this document before implementing Phase 6.
