# Curriculum seed format

`dsa.yaml` and `core_cs.yaml` in this directory are **generated** by [`scripts/build_curriculum.py`](../../../scripts/build_curriculum.py). Edit the generator and regenerate rather than editing these files by hand.

## Provenance

- **Days 1–182 (Jan 1 – Jul 1, 2027):** adapted from the user's `Software_Engineering_Beginner_Roadmap.xlsx` (`Daily Plan` and `Weekly Overview` sheets). The workbook's 182-day sequence starts on 2026-12-25; it is remapped to start on 2027-01-01 so no week is lost and weekdays still line up (both start on a Friday). The workbook's `Core topic` becomes the daily Core subtopic, `DSA` becomes the daily DSA subtopic, and `Revision` becomes part of the daily Core objectives. Workbook dates and status columns are ignored.
- **Days 183–365 (Jul 2 – Dec 31, 2027):** authored in the generator and follow the same weekly rhythm (six new days + a weekly review, with day 365 as the finale):
  - Advanced backend & reliability (weeks 27–28)
  - AI foundations: LLMs, prompting, embeddings/retrieval, RAG (weeks 29–31)
  - Agentic AI: agent loops, tool calling, Model Context Protocol, planning/orchestration, memory/context, multi-agent patterns (weeks 32–36)
  - Production AI & safety: evaluations, prompt injection/tool abuse, operations (weeks 37–39)
  - Three applied projects: RAG study assistant, tool-using personal agent, multi-agent workflow (weeks 40–42)
  - Distributed systems & design walkthroughs (weeks 43–44), Kubernetes/IaC/delivery (weeks 45–46), career interviews (weeks 47–48), capstone and spaced revision (weeks 49–52)

## Format

```yaml
version: 1
track: DSA                   # DSA or CORE_CS
subjects:
  - code: DSA                # DSA track: exactly one subject, code DSA
    name: Data Structures & Algorithms
    slug: dsa
    description: ...
    display_order: 1
    topics:
      - slug: algorithm-foundations
        title: Algorithm Foundations
        description: Week 1 · ...
        difficulty: EASY     # EASY | MEDIUM | HARD
        estimated_minutes: 420
        learning_objectives:
          - Complete the daily reps and weekly review.
        display_order: 1
        subtopics:
          - slug: day-001
            title: What is an algorithm; writing pseudocode
            description: Focused 60-minute DSA session.
            learning_objectives:
              - What is an algorithm; writing pseudocode
            estimated_minutes: 60
            display_order: 1
days:
  - day: 1
    subject: DSA             # subject code within this file
    topic: algorithm-foundations
    subtopic: day-001
```

For `CORE_CS`, `subjects` may contain any number of domain groups; each topic belongs to exactly one subject and each day references `subject`, `topic`, and `subtopic`.

## Authoring rules

- Slugs use lowercase letters, digits, and single hyphens. Keep slugs stable once seeded: resources and whiteboards reference topics by database ID, and external links may use slugs.
- Every topic needs at least one learning objective and at least one subtopic; every subtopic needs at least one objective.
- Each track must contain every day number 1..365 exactly once, with no gaps.
- Keep the weekly rhythm: six new days plus a weekly review, with day 365 as the finale.
- Do not include resource URLs, titles, or collections in seed files. Resources are a separate Phase 6 concern.
- Validate before loading: `cd backend && go run ./cmd/seed -validate-only`.
