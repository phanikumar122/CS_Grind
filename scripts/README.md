# Scripts

## `build_curriculum.py`

Builds the production curriculum seed files:

- `backend/seeds/curriculum/dsa.yaml`
- `backend/seeds/curriculum/core_cs.yaml`

Sources:

1. `private/Software_Engineering_Beginner_Roadmap.xlsx` — the user's roadmap workbook (`Daily Plan`, `Weekly Overview`). The workbook's 182-day sequence is mapped to program days 1–182 (Jan 1 – Jul 1, 2027). The workbook's original Dec 25, 2026 start is ignored so the full 26-week sequence is kept; weekdays still line up because both start on a Friday.
2. Authored extension in the script for weeks 27–52 and day 365 (Jul 2 – Dec 31, 2027): advanced backend, AI foundations, the full Agentic AI track, production AI & safety, three applied AI projects, distributed systems, Kubernetes, career interviews, a capstone, and spaced revision.

Requirements: Python 3 with `openpyxl` and `PyYAML` (for example in a virtualenv). The workbook is private and gitignored; it is not needed at runtime or build time because the generated YAML is committed.

```bash
python scripts/build_curriculum.py
cd backend && go run ./cmd/seed -validate-only   # validates 365 days per track
```

The seed loader rejects: wrong subject codes for the DSA track, days outside 1..365, missing days, duplicate topics/subtopics, unknown subject/topic references, empty objectives, and any track/count mismatch. Edit the generator (not the YAML) when changing curriculum content, then regenerate and reload with `go run ./cmd/seed`.
