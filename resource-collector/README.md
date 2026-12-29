# Curated learning-resource catalogue

This feature is authorized by the user's request to collect legitimate learning resources and put them beside roadmap topics. It is an editorial catalogue, not an unrestricted crawler or a collection of search result links.

The first catalogue contains **264 public learning resources, including 28 YouTube videos**, mapped to **all 106 topic groups / 730 daily sessions**. **180 daily sessions** also have narrower daily references. Other days use broader topic guides, explicitly labelled in the UI. Mock interviews and revision blocks intentionally link reusable study guides instead of invented solutions.

Sources include official documentation, GeeksforGeeks, W3Schools, TutorialsPoint, CP-Algorithms, VisuAlgo, freeCodeCamp videos, TechWorld with Nana, Hugging Face, and provider documentation. The committed catalogue contains short labels, URLs, attribution, check evidence, and mappings; it does not copy tutorials, transcripts, thumbnails, or video content.

## Files

- `catalogue.py`: editorial candidate URLs, source/type labels, subject-qualified topic bindings, and constrained daily-reference rules.
- `verify.py`: checks public page metadata and YouTube oEmbed metadata. Writes `data/checks.json` and never writes to the app database.
- `build.py`: joins approved editorial candidates with successful checks and the real curriculum. Rejects missing topic coverage; emits `backend/internal/resourcecatalogue/catalogue.json` and `data/coverage.json`.
- `data/checks.json`: timestamp, HTTP status, final destination, page/video title, and video author where available. Failed candidates remain recorded and are excluded from publication.
- `data/coverage.json`: coverage totals and excluded candidates with reasons.

## Verification meaning

Article checks require a successful HTTP GET and a usable page title. The verifier rejects common access challenges and soft-404 titles. Redirect destinations and their returned titles are recorded for review. An HTTP 200 by itself does not establish editorial relevance; inspect the title and subject mapping before publishing. Avoid unrestricted scraping or submitting private material to third parties. Keep checks bounded and respect source access restrictions.

YouTube video IDs are checked using the public oEmbed endpoint; titles and channel names come from its response. These checks establish that YouTube returned public video metadata at the recorded time. They **do not guarantee playback**, regional/age availability, that every minute is current, or future availability. Never replace a failed video with a guessed ID.

Current documentation takes priority over historical video API details. Older/versioned courses and Oracle JDK 8 lessons have visible notes. Several algorithm references use C/C++; that is noted where applicable. Reading a hosted service's documentation is free; executing its examples can require an account or paid service. No paid API, video download, or external credit is used by this collector.

## Rebuild process

From the repository root:

```bash
# Only curriculum metadata is exported; no user records.
psql "$DATABASE_URL" -Atc "SELECT json_agg(x) FROM (SELECT s.code AS subject,t.slug AS topic,t.title AS topic_title,st.slug AS subtopic,st.title AS subtopic_title FROM subjects s JOIN topics t ON t.subject_id=s.id JOIN subtopics st ON st.topic_id=t.id ORDER BY s.display_order,t.display_order,st.display_order) x" > private/curriculum-resource-map.json

python3 resource-collector/verify.py
# To check selected candidates: append --keys key-one key-two
# To retry failed checks: append --retry-failed
python3 resource-collector/build.py --curriculum private/curriculum-resource-map.json
make resources-validate
```

Review the changed metadata and generated catalogue, then apply the catalogue you intend to publish:

```bash
make resources-load
```

The user's request authorizes the initial local load. The initial database has been backed up in private storage before loading it. Future collection changes should be reviewed before loading them; successful network checks alone do not publish anything.

## Storage and updates

The app uses existing `resources`, `resource_categories`, and `resource_topics` tables. No new schema is needed. Links are resolved by **subject code + topic slug + optional subtopic slug**, so identical titles in different subjects cannot be confused. The importer resolves every mapping before writing, then runs in one transaction.

Loading is idempotent. It inserts missing URLs and unions mappings, preserves existing titles/metadata/check timestamps, and leaves pending/rejected/deleted records alone. It never auto-approves or restores a conflicting record. Because existing rows are preserved, refreshing checks in the JSON **does not silently update existing database timestamps**; publish changed resource metadata through a reviewed database/admin update. Broken or outdated links should be unapproved or soft-deleted so they disappear from both roadmap and dashboard.

The normal **embedded** `seed` command loads the catalogue after the curriculum, so fresh Docker deployments get resources. Alternate `seed -dir` fixtures keep their own curriculum and do not assume production topic mappings. Existing deployments can use `make resources-load` or the compiled `resources -apply` command; Docker images include that binary.

## App behavior

The roadmap returns each resource once plus resource IDs on daily entries, rather than repeating whole metadata objects for every day. Database reads are batched, with no per-day query loop. Only approved, non-deleted resources are visible. Subtopic-specific mappings stay scoped to that subtopic. Leap-day review reuses February 28's resources.

Students expand **Resources** beside a topic, filter by type or source, and open a direct link in a new tab. Lists show attribution, check dates, historical-version notes, and the distinction between daily references and topic guides. The same resource control is available on today's dashboard. No third-party video iframe, tracking script, or thumbnail loads merely from viewing the roadmap.
