#!/usr/bin/env python3
"""Build the 365-day DSA and Core CS curriculum seed files.

Sources:
  * private/Software_Engineering_Beginner_Roadmap.xlsx (user's roadmap, 182 days)
  * Authored extension for weeks 27-52 + day 365 (advanced SWE, systems, Agentic AI)

Program mapping:
  Workbook day 1..182 -> CS Grind 2027 program day 1..182 (Jan 1 - Jul 1, 2027).
  Workbook dates are ignored because the workbook starts on 2026-12-25 while the
  program starts on 2027-01-01; weekdays line up because both start on a Friday.
  Extension days 183..365 cover Jul 2 - Dec 31, 2027.

Requires: Python 3 with openpyxl and PyYAML.
Usage: python scripts/build_curriculum.py [--workbook PATH] [--out-dir DIR]
"""
from __future__ import annotations

import argparse
import re
import unicodedata
from collections import defaultdict
from pathlib import Path

import openpyxl
import yaml

ROOT = Path(__file__).resolve().parents[1]


def slugify(value: str) -> str:
    value = unicodedata.normalize("NFKD", value).encode("ascii", "ignore").decode("ascii")
    value = re.sub(r"[^a-zA-Z0-9]+", "-", value).strip("-").lower()
    return value or "item"


# ---------------------------------------------------------------------------
# Core track: subject groups (ordered) and the weeks each owns.
# ---------------------------------------------------------------------------
CORE_SUBJECTS = [
    (
        "FOUNDATIONS",
        "Programming Foundations & Tooling",
        "programming-foundations",
        "Java, OOP, collections, modern tooling, Git, and Linux: the base layer for everything that follows.",
        [1, 2, 3, 4, 5, 6, 7],
    ),
    (
        "DATA_NETWORKS",
        "Data & Networks",
        "data-and-networks",
        "SQL, database internals, and the networking/HTTP path from browser to server.",
        [8, 9, 10],
    ),
    (
        "BACKEND",
        "Backend Engineering",
        "backend-engineering",
        "REST APIs, Spring, persistence, security, testing, and observability.",
        [11, 12, 13, 14],
    ),
    (
        "FRONTEND",
        "Frontend Engineering",
        "frontend-engineering",
        "HTML, CSS, JavaScript, TypeScript, React, and Next.js.",
        [15, 16, 17, 18, 19, 20, 21],
    ),
    (
        "DEVOPS",
        "DevOps & Cloud",
        "devops-and-cloud",
        "Containers, CI/CD, cloud deployment, and running services securely.",
        [22, 23, 24],
    ),
    (
        "ARCHITECTURE",
        "Architecture & Design",
        "architecture-and-design",
        "System design, design principles, distributed systems, and end-to-end walkthroughs.",
        [25, 26, 43, 44],
    ),
    (
        "ADV_BACKEND",
        "Advanced Backend & Reliability",
        "advanced-backend",
        "Concurrency, caching, queues, idempotency, retries, and performance under load.",
        [27, 28],
    ),
    (
        "AI_FOUNDATIONS",
        "AI Foundations",
        "ai-foundations",
        "How LLMs work, prompting, structured outputs, embeddings, retrieval, and RAG.",
        [29, 30, 31],
    ),
    (
        "AGENTIC_AI",
        "Agentic AI",
        "agentic-ai",
        "Agent loops, tool calling, Model Context Protocol, planning, memory, and multi-agent systems.",
        [32, 33, 34, 35, 36],
    ),
    (
        "AI_PRODUCTION",
        "Production AI & Safety",
        "production-ai-and-safety",
        "Evaluation, prompt-injection defence, observability, cost control, and operating AI features.",
        [37, 38, 39],
    ),
    (
        "AI_PROJECTS",
        "Applied Agentic AI Projects",
        "applied-agentic-ai-projects",
        "Three shipped projects: a RAG study assistant, a tool-using agent, and a multi-agent workflow.",
        [40, 41, 42],
    ),
    (
        "CLOUD_PLATFORM",
        "Cloud & Platform Engineering",
        "cloud-and-platform-engineering",
        "Kubernetes, infrastructure as code, progressive delivery, and incident response.",
        [45, 46],
    ),
    (
        "CAREER",
        "Interview & Career",
        "interview-and-career",
        "Behavioural stories, project deep-dives, and AI engineer interviews.",
        [47, 48],
    ),
    (
        "CAPSTONE",
        "Capstone & Revision",
        "capstone-and-revision",
        "A two-week capstone sprint, spaced revision of the whole stack, and final mock loops.",
        [49, 50, 51, 52],
    ),
]

WEEK_TO_CORE_SUBJECT = {week: code for code, _, _, _, weeks in CORE_SUBJECTS for week in weeks}
assert len(WEEK_TO_CORE_SUBJECT) == 52

# ---------------------------------------------------------------------------
# DSA topics for weeks 1-52. Each tuple is (slug, title, description).
# ---------------------------------------------------------------------------
DSA_TOPICS = {
    1: ("algorithm-foundations", "Algorithm Foundations", "Pseudocode, dry runs, number logic, loops, patterns, and a first look at complexity."),
    2: ("complexity-arrays-strings", "Complexity, Arrays & Strings", "Big-O, array traversal, rotations, matrices, strings, and character counting."),
    3: ("searching-sorting-prefix", "Searching, Sorting & Prefix Sums", "Linear and binary search, elementary sorts, prefix sums, and subarray sums."),
    4: ("recursion-sorting-pointers", "Recursion, Sorting & Two Pointers", "Call stacks, recursive search, merge/quick sort, and opposite-end two pointers."),
    5: ("hashing-sliding-window", "Hashing & Sliding Window", "Same-direction pointers, sets, frequency maps, two-sum, and fixed/variable windows."),
    6: ("arrays-hashing-mixed", "Arrays & Hashing Mixed Practice", "Kadane, substring windows, anagrams, prefix maps, three-sum, and mixed drills."),
    7: ("linked-lists", "Linked Lists", "Singly and doubly linked lists, reversal, fast/slow pointers, cycles, and merging."),
    8: ("stacks-and-queues", "Stacks & Queues", "Stack and queue implementations, parentheses, monotonic stacks, deques, and window maxima."),
    9: ("binary-search-intervals", "Binary Search & Intervals", "Boundary search, rotated arrays, answer-space search, comparators, and interval merging."),
    10: ("binary-trees", "Binary Trees", "Traversal orders, iterative and level-order walks, height, diameter, balance, and path sums."),
    11: ("binary-search-trees", "Binary Search Trees", "BST search, insertion, deletion, validation, order statistics, and lowest common ancestors."),
    12: ("heaps-priority-queues", "Heaps & Priority Queues", "Heap mechanics, Java PriorityQueue, heap sort, top-K, K-way merges, and streaming medians."),
    13: ("backtracking", "Backtracking", "Decision trees, subsets, permutations, combination sum, grid search, and N-Queens."),
    14: ("greedy", "Greedy Algorithms", "Greedy choice properties, activity selection, jump games, meetings, and timed mixed practice."),
    15: ("graphs-traversal", "Graphs: Traversal & Components", "Representations, BFS, DFS, connected components, grid islands, cycles, and bipartite checks."),
    16: ("graphs-advanced", "Graphs: Topological Sort, Union-Find & Shortest Paths", "Topological order, course scheduling, DSU, unweighted BFS paths, Dijkstra, and MST."),
    17: ("dp-1d", "Dynamic Programming I: 1D", "Memoization, tabulation, climbing stairs, house robber, coin change, and state design."),
    18: ("dp-knapsack-grid", "Dynamic Programming II: Knapsack & Grids", "Grid paths, subset sum, partition, 0/1 and unbounded knapsack."),
    19: ("dp-strings-subsequences", "Dynamic Programming III: Strings & Subsequences", "LCS, edit distance, LIS, palindromic substrings, stock DP, and mixed practice."),
    20: ("tries-bits-math", "Tries, Bit Manipulation & Number Theory", "Trie insert/search, prefix problems, bit operators, XOR, masks, modular arithmetic, and sieves."),
    21: ("revision-linear", "Revision Block I: Arrays to Queues", "Spaced revision of arrays, strings, hashing, windows, binary search, linked lists, stacks, and queues."),
    22: ("revision-trees", "Revision Block II: Trees, Heaps, Backtracking & Greedy", "Spaced revision of trees, BSTs, heaps, backtracking, greedy, and intervals."),
    23: ("revision-graphs-dp", "Revision Block III: Graphs & DP", "Spaced revision of graph traversal, topological sort, DSU, shortest paths, and 1D/2D DP."),
    24: ("weak-area-repair", "Weak-Area Repair & Mixed Mocks", "Targeted repair of missed array, tree, graph, and DP problems, plus timed mocks."),
    25: ("mock-block-1", "Mock Interview Block I", "Timed mocks across arrays, strings, hashing, pointers, linked lists, stacks, search, trees, and heaps."),
    26: ("mock-block-2", "Mock Interview Block II & Final Revision", "Timed mocks for backtracking, greedy, graphs, and DP, a full mock interview, and weak-area planning."),
    27: ("advanced-array-string", "Advanced Array & String Patterns", "Harder window, prefix, and in-place array/string problems under time pressure."),
    28: ("advanced-window-hashing", "Advanced Hashing & Window Techniques", "Subarray constraints, anagram windows, and frequency-driven sliding windows."),
    29: ("window-mastery", "Window & Substring Mastery", "Counting windows, distinct-character constraints, and multi-pointer window variants."),
    30: ("search-on-answer", "Binary Search on Answers & Partitions", "Monotonic predicates, partition search, matrix search, and peak finding."),
    31: ("advanced-trees", "Advanced Tree Patterns", "Path sums, tree serialization, reconstruction, and iterative traversal depth."),
    32: ("heaps-streams-design", "Heaps, Streams & Top-K Designs", "Selection, streaming medians, scheduling with heaps, and bounded-memory top-K."),
    33: ("constraint-backtracking", "Backtracking & Constraint Search", "Partitioning, grids, expression construction, and constraint-heavy search with pruning."),
    34: ("graphs-connectivity", "Graph Algorithms I: Traversals & Connectivity", "Multi-source BFS, grid reachability, cloning, components, and bipartite structure."),
    35: ("graphs-weighted", "Graph Algorithms II: Shortest Paths & MST", "Weighted shortest paths, constrained paths, bridges, SCCs, and minimum spanning trees."),
    36: ("dp-intervals-stocks", "Dynamic Programming IV: Intervals & Stocks", "Interval DP, stock-state machines, and partition costs."),
    37: ("dp-strings-hard", "Dynamic Programming V: Hard Strings & Grids", "Edit-style recurrences, wildcard matching, maximal rectangles, and hard subsequences."),
    38: ("dp-advanced", "Dynamic Programming VI: Advanced Patterns", "Sequence counting, range sums, reverse pairs, and 2D trapping-style state."),
    39: ("design-ds", "Design-Style Data Structures", "LRU/LFU caches, O(1) random sets, feeds, autocomplete, and rate limiters."),
    40: ("trie-bit-patterns", "Tries, XOR & Bit Patterns", "Trie-heavy search, maximum XOR, bitmask subsets, and set-bit identities."),
    41: ("greedy-scheduling", "Greedy & Scheduling", "Exchange arguments, refuelling, profit scheduling, and constructive greedy."),
    42: ("interval-sweep", "Intervals & Sweep Patterns", "Sorting by endpoints, overlap counting, and greedy interval selection."),
    43: ("timed-mock-1", "Timed Mock Block I", "Mixed medium/hard sets with strict time limits and written post-mortems."),
    44: ("weak-area-drill-1", "Weak-Area Drill I", "Target the patterns with the lowest solve rate and highest interview frequency."),
    45: ("timed-mock-2", "Timed Mock Block II", "More mixed sets with emphasis on explaining trade-offs while coding."),
    46: ("timed-mock-3", "Timed Mock Block III", "Graph, DP, and tree-heavy mocks under interview conditions."),
    47: ("pattern-integration", "Pattern Integration", "Problems that combine two or more patterns and require decomposition."),
    48: ("timed-mock-4", "Timed Mock Block IV", "Full interview simulations: clarify, plan, code, test, and analyse complexity."),
    49: ("revision-linear-final", "Revision: Linear Structures & Search", "Blank-page recall and timed reps for arrays, strings, hashing, lists, stacks, queues, and search."),
    50: ("revision-trees-graphs-dp", "Revision: Trees, Graphs & DP", "Blank-page recall and timed reps for trees, heaps, backtracking, graphs, and DP."),
    51: ("full-mock-loops", "Full Mock Loops", "Complete two-problem interviews with communication, testing, and complexity analysis."),
    52: ("final-pattern-review", "Final Pattern Review", "Your personal pattern checklist, templates, and confidence calibration before the finale."),
}

EXT_DSA = {
    27: [
        "Subarrays with sum divisible by K",
        "Longest subarray with at most K distinct values",
        "Minimum window substring (hard variant)",
        "Trapping rain water: two-pointer and stack review",
        "Product of array except self with O(1) extra space",
        "First missing positive using index placement",
    ],
    28: [
        "Longest repeating character replacement",
        "Find all anagrams in a string",
        "Minimum size subarray sum",
        "Max consecutive ones III",
        "Fruit into baskets",
        "Permutation in string",
    ],
    29: [
        "Longest substring without repeating characters",
        "Smallest window containing all distinct characters of itself",
        "Count occurrences of anagrams",
        "Substring with concatenation of all words",
        "Longest substring with at most two distinct characters",
        "Replace the substring for balanced string",
    ],
    30: [
        "Split array largest sum",
        "Koko eating bananas",
        "Capacity to ship packages within D days",
        "Median of two sorted arrays",
        "Search a 2D matrix II",
        "Find peak element in O(log n)",
    ],
    31: [
        "Count good nodes in a binary tree",
        "Binary tree maximum path sum",
        "Diameter of a binary tree iteratively",
        "Lowest common ancestor of a binary tree",
        "Serialize and deserialize a binary tree",
        "Construct a binary tree from preorder and inorder",
    ],
    32: [
        "Kth largest element in an array",
        "Top K frequent words",
        "Find median from a data stream",
        "Merge K sorted lists",
        "Task scheduler",
        "Reorganize string",
    ],
    33: [
        "Combination sum II",
        "Palindrome partitioning",
        "Restore IP addresses",
        "Letter combinations of a phone number",
        "Sudoku solver",
        "Word break II",
    ],
    34: [
        "Word ladder",
        "Rotting oranges",
        "01 matrix",
        "Pacific Atlantic water flow",
        "Clone graph",
        "Number of provinces",
    ],
    35: [
        "Network delay time",
        "Cheapest flights within K stops",
        "Path with minimum effort",
        "Course schedule II",
        "Minimum height trees",
        "Redundant connection",
    ],
    36: [
        "Best time to buy and sell stock with cooldown",
        "Best time to buy and sell stock IV",
        "Burst balloons",
        "Palindrome partitioning II",
        "Minimum cost to cut a stick",
        "Remove boxes",
    ],
    37: [
        "Distinct subsequences",
        "Regular expression matching",
        "Wildcard matching",
        "Scramble string",
        "Longest valid parentheses",
        "Maximal rectangle",
    ],
    38: [
        "Minimum window subsequence",
        "Count of range sum",
        "Reverse pairs",
        "Trapping rain water II",
        "Shortest subarray with sum at least K",
        "Frog jump",
    ],
    39: [
        "LRU cache",
        "LFU cache",
        "Insert delete getRandom in O(1)",
        "Design Twitter feed merge",
        "Design a token-bucket rate limiter",
        "Design an in-memory file system",
    ],
    40: [
        "Word search II",
        "Design add and search words data structure",
        "Maximum XOR of two numbers in an array",
        "Longest duplicate substring",
        "Replace words using a trie",
        "Maximum XOR pair with a trie",
    ],
    41: [
        "Minimum number of refuelling stops",
        "Maximum profit job scheduling",
        "Candy distribution",
        "Jump game II",
        "Remove K digits",
        "Create maximum number",
    ],
    42: [
        "Non-overlapping intervals",
        "Minimum arrows to burst balloons",
        "Meeting rooms II",
        "Queue reconstruction by height",
        "Two city scheduling",
        "Maximum points from cards",
    ],
    43: [
        "Timed mock: 2 mixed medium problems",
        "Post-mortem: rewrite the slower solution cleanly",
        "Timed mock: 2 mixed medium/hard problems",
        "Post-mortem: list every missed edge case",
        "Timed mock: 2 mixed problems",
        "Pattern drill: 3 problems from your error log",
    ],
    44: [
        "Weak-area drill: 2 array/string problems",
        "Weak-area drill: 2 tree/graph problems",
        "Timed mock: 2 problems",
        "Post-mortem: compare your plan with the editorial",
        "Weak-area drill: 2 DP problems",
        "Explain three hard solutions aloud from scratch",
    ],
    45: [
        "Timed mock: 2 medium problems",
        "Timed mock: 1 medium + 1 hard problem",
        "Post-mortem: tighten your complexity analysis",
        "Timed mock: 2 problems with verbal walkthrough",
        "Pattern drill: graphs and intervals",
        "Redo two previously failed problems",
    ],
    46: [
        "Timed mock: 2 graph problems",
        "Timed mock: 2 DP problems",
        "Post-mortem: simplify state definitions",
        "Timed mock: 2 tree/heap problems",
        "Post-mortem: improve naming and structure",
        "Redo two previously failed problems",
    ],
    47: [
        "Monotonic stack plus binary search hybrid",
        "Sliding window plus heap hybrid",
        "Tree traversal plus hash map hybrid",
        "Graph search plus state compression",
        "DP on intervals plus greedy pre-processing",
        "Design a data structure for a given operation mix",
    ],
    48: [
        "Full mock interview: clarify, code, test",
        "Full mock interview: one medium, one hard",
        "Post-mortem: communication and pacing",
        "Full mock interview: graphs and DP mix",
        "Post-mortem: build a reusable checklist",
        "Full mock interview: random pair",
    ],
    49: [
        "Blank-page recall: arrays, strings, and hashing patterns",
        "Timed set: two pointers, windows, and binary search",
        "Timed set: linked lists, stacks, queues, and heaps",
        "Blank-page recall: tree and heap templates",
        "Timed set: graph traversal and shortest paths",
        "Timed set: 1D and 2D DP patterns",
    ],
    50: [
        "Blank-page recall: backtracking and greedy",
        "Timed set: trees, tries, and heaps",
        "Timed set: graph connectivity and weighted graphs",
        "Blank-page recall: knapsack and string DP",
        "Timed set: advanced DP and intervals",
        "Rewrite your DSA pattern cheat sheet from memory",
    ],
    51: [
        "Full mock loop: two problems in 45 minutes",
        "Review: slowest step in your solving process",
        "Full mock loop: two problems in 45 minutes",
        "Review: edge-case checklist and test strategy",
        "Full mock loop: two problems in 45 minutes",
        "Review: complexity explanation on camera",
    ],
    52: [
        "Timed mock: 2 mixed problems",
        "Review mock: identify one remaining weak pattern",
        "Timed mock: 2 mixed problems",
        "Review mock: finalize two reusable templates",
        "Timed mock: 2 mixed problems",
        "Final pattern checklist and confidence review",
    ],
}

# ---------------------------------------------------------------------------
# Extension Core topics for weeks 27-52 (six new days + an auto weekly review).
# ---------------------------------------------------------------------------
EXT_CORE = {
    27: {
        "title": "Concurrency & Performance",
        "outcome": "Reason about threads, races, backpressure, caching, and performance bottlenecks.",
        "review": "explain a race condition and fix it from memory",
        "days": [
            "Threads vs processes; context switching and scheduling intuition",
            "Shared state, race conditions and locks; deadlocks and starvation",
            "Immutability, thread pools and structured concurrency",
            "Blocking vs non-blocking I/O; asynchronous request handling",
            "Caching layers: local, distributed, TTLs and cache stampedes",
            "Profiling: CPU, memory, latency percentiles and flame graphs",
        ],
    },
    28: {
        "title": "Reliable Messaging & Caching",
        "outcome": "Design retries, queues, idempotency, and caching that survive failure.",
        "review": "sketch an idempotent payment retry flow",
        "days": [
            "Synchronous vs asynchronous communication; when to use a queue",
            "Delivery semantics: at-most-once, at-least-once, and exactly-once effects",
            "Idempotency keys and deduplication stores",
            "Retries, exponential backoff, jitter and dead-letter queues",
            "Cache invalidation: write-through, write-behind, TTL and versioned keys",
            "Rate limiting and load shedding under pressure",
        ],
    },
    29: {
        "title": "LLM Foundations",
        "outcome": "Explain how LLM applications work and choose models by latency, cost, and capability.",
        "review": "explain an LLM request lifecycle from prompt to token stream",
        "days": [
            "How LLMs predict tokens: next-token probability and sampling",
            "Context windows, system prompts, and message roles",
            "Temperature, top-p, stop sequences, and determinism",
            "Model families and trade-offs: small, frontier, reasoning, and multimodal",
            "Token accounting, latency, and cost per request",
            "Why LLMs hallucinate and what grounding changes",
        ],
    },
    30: {
        "title": "Prompting & Structured Output",
        "outcome": "Write reliable prompts and make models return validated structured data.",
        "review": "rewrite a vague prompt into a testable specification",
        "days": [
            "Instruction design: task, context, constraints, and examples",
            "Few-shot prompting and when examples beat explanations",
            "Decomposition and self-checking without relying on hidden reasoning",
            "Structured outputs: JSON schema and typed responses",
            "Tool-ready response formats and error feedback loops",
            "Prompt regression tests and versioned prompt templates",
        ],
    },
    31: {
        "title": "Embeddings & Retrieval",
        "outcome": "Build a retrieval pipeline and judge whether its answers are grounded.",
        "review": "design the retrieval flow for a documentation assistant",
        "days": [
            "Embeddings: meaning as vectors and similarity metrics",
            "Chunking strategies: size, overlap, and document structure",
            "Vector indexes and approximate nearest-neighbour search",
            "Hybrid retrieval: keyword search, vectors, and reranking",
            "RAG pipeline: ingest, retrieve, ground, and cite",
            "Retrieval evaluation: recall@k, precision, and failure analysis",
        ],
    },
    32: {
        "title": "Agents 101",
        "outcome": "Explain the agent loop, select safe tools, and identify failure modes.",
        "review": "trace an agent solving a multi-step task and mark each decision",
        "days": [
            "What makes a system agentic: goals, tools, feedback, and autonomy",
            "The agent loop: observe, decide, act, reflect, and stop",
            "Tool calling and function schemas as the agent's API",
            "Action spaces, permissions, and least-privilege tools",
            "Short-term state, scratchpads, and termination conditions",
            "Agent failure modes: loops, drift, hallucinated tools, and premature stops",
        ],
    },
    33: {
        "title": "Tool Use & Model Context Protocol",
        "outcome": "Design tools an agent can use safely and explain MCP's client-server model.",
        "review": "sketch an MCP server for one read-only study tool",
        "days": [
            "Designing tool names, descriptions, and typed input schemas",
            "Tool selection and argument validation; returning useful errors",
            "Model Context Protocol: hosts, clients, servers, and transports",
            "MCP tools, resources, and prompts; when to expose each",
            "Building an MCP server for a local database or file search",
            "Tool security: allow-lists, sandboxing, and confirmation gates",
        ],
    },
    34: {
        "title": "Planning & Orchestration",
        "outcome": "Choose between a workflow, a planner-executor, and an autonomous loop.",
        "review": "model a research-and-summarize workflow as a state machine",
        "days": [
            "Workflows vs agents: predictability, cost, and control",
            "Task decomposition and goal graphs",
            "Planner-executor and ReAct-style agent loops",
            "State machines and graphs for agent orchestration",
            "Reflection, critique, and retry budgets",
            "Human-in-the-loop approvals and escalation paths",
        ],
    },
    35: {
        "title": "Memory & Context Engineering",
        "outcome": "Manage agent memory and context budgets without losing what matters.",
        "review": "design the memory policy for a multi-session tutor agent",
        "days": [
            "Short-term memory: conversation history and working state",
            "Compaction: summaries, rolling windows, and pinned facts",
            "Long-term memory: profiles, episodic stores, and retrieval",
            "Context budgeting: tokens, priorities, and retrieval-on-demand",
            "State stores, checkpoints, and resumable agent runs",
            "Memory privacy: consent, deletion, and least retention",
        ],
    },
    36: {
        "title": "Multi-Agent Patterns",
        "outcome": "Use multiple agents only when the coordination cost pays for itself.",
        "review": "compare single-agent and multi-agent designs for a code-review task",
        "days": [
            "When one agent is enough; the cost of coordination",
            "Supervisor-worker and router patterns",
            "Critic-reviewer and debate patterns",
            "Handoffs, shared artifacts, and message contracts",
            "Shared state, locking, and avoiding duplicated work",
            "Evaluating multi-agent systems for latency, cost, and quality",
        ],
    },
    37: {
        "title": "Evaluating Agents",
        "outcome": "Build an evaluation suite that measures outcomes, trajectories, and regressions.",
        "review": "write an evaluation plan for a tool-using assistant",
        "days": [
            "Offline evals vs online monitoring: what each answers",
            "Outcome metrics and trajectory metrics for agents",
            "Golden datasets, synthetic cases, and edge-case taxonomies",
            "LLM-as-judge: useful signals and known biases",
            "Regression suites and gating prompt or tool changes",
            "Red teaming: adversarial tasks, ambiguity, and failure injection",
        ],
    },
    38: {
        "title": "Securing Agentic Systems",
        "outcome": "Threat-model an agentic app and apply practical controls against prompt injection and tool abuse.",
        "review": "threat-model a browsing agent with three concrete controls",
        "days": [
            "Direct and indirect prompt injection across untrusted content",
            "Tool abuse, confused-deputy problems, and excessive agency",
            "Least privilege, scoped credentials, and sandboxed execution",
            "Data exfiltration paths and output filtering",
            "Secrets, PII, and retention boundaries for model calls",
            "Approval gates, audit logs, and safe failure modes",
        ],
    },
    39: {
        "title": "Operating LLM Apps",
        "outcome": "Run AI features with observability, budgets, and graceful degradation.",
        "review": "design an on-call dashboard for an agent product",
        "days": [
            "Tracing prompts, tools, and token usage in production",
            "Cost budgets, quotas, and per-tenant accounting",
            "Caching, batching, and streaming for better latency",
            "Model routing, fallbacks, and provider outages",
            "Queueing, rate limits, and async job patterns for long tasks",
            "Incident playbooks for AI features and rollback switches",
        ],
    },
    40: {
        "title": "Project 1: RAG Study Assistant",
        "outcome": "Ship a grounded RAG assistant with citations and an evaluation report.",
        "review": "run a failure review on your RAG assistant",
        "days": [
            "Project brief: user, questions, sources, and success criteria",
            "Ingestion pipeline: load, clean, chunk, and index documents",
            "Retrieval and reranking tuned to real study questions",
            "Answer generation with citations and refusal when unsure",
            "API and UI: streaming answers, sources, and feedback capture",
            "Evaluation report, demo script, and README",
        ],
    },
    41: {
        "title": "Project 2: Tool-Using Personal Agent",
        "outcome": "Ship a tool-using agent with memory, confirmations, and measurable reliability.",
        "review": "record a trajectory and improve one failure",
        "days": [
            "Project brief: choose a narrow job the agent must do end to end",
            "Tool inventory, schemas, mock tools, and permission tiers",
            "Planner loop, stopping rules, and task state",
            "Memory: session state, user preferences, and saved artifacts",
            "Guardrails: confirmations, allow-lists, and failure recovery",
            "Evaluation suite, cost profile, deployment, and demo",
        ],
    },
    42: {
        "title": "Project 3: Multi-Agent Workflow",
        "outcome": "Ship a small multi-agent workflow with clear roles, handoffs, and tracing.",
        "review": "defend why each agent exists; remove one if you cannot",
        "days": [
            "Project brief: pick a workflow that genuinely benefits from roles",
            "Role design: planner, researcher, builder, and reviewer",
            "Handoff contracts and shared artifacts",
            "Orchestration graph, retries, and budget caps",
            "Tracing, evaluation, and failure analysis across agents",
            "Deployment, demo, and architectural write-up",
        ],
    },
    43: {
        "title": "Distributed Systems in Practice",
        "outcome": "Explain consistency, idempotency, and failure handling in real distributed systems.",
        "review": "walk through an order flow that survives a crash",
        "days": [
            "Consistency models: strong, eventual, and read-your-writes",
            "CAP and PACELC intuition without slogans",
            "Idempotent APIs, deduplication, and exactly-once effects",
            "Distributed transactions, sagas, and the outbox pattern",
            "Queues, retries, and dead-letter handling at system scale",
            "SLOs, error budgets, and observability by design",
        ],
    },
    44: {
        "title": "Design Walkthroughs",
        "outcome": "Structure a system design answer around requirements, trade-offs, and failure modes.",
        "review": "present one design in eight minutes and list its trade-offs",
        "days": [
            "A repeatable design framework: scope, estimate, sketch, deep-dive",
            "Design a rate limiter and API gateway",
            "Design a news feed and notification system",
            "Design a chat system with presence and delivery states",
            "Design a file storage service with resumable uploads",
            "Design the control plane for an agent platform",
        ],
    },
    45: {
        "title": "Containers at Scale",
        "outcome": "Run services on Kubernetes with health, scaling, configuration, and cost discipline.",
        "review": "sketch the manifests for a three-service app",
        "days": [
            "From Docker Compose to Kubernetes: pods, deployments, and services",
            "Configuration, secrets, and environment promotion",
            "Health probes, resource requests, limits, and autoscaling",
            "Ingress, service discovery, and internal networking",
            "Rolling updates, rollbacks, and graceful shutdown",
            "Kubernetes cost and reliability hygiene for small teams",
        ],
    },
    46: {
        "title": "Infrastructure as Code & Delivery",
        "outcome": "Design a delivery pipeline with automated gates, progressive rollout, and fast recovery.",
        "review": "trace one commit from push to production",
        "days": [
            "Infrastructure as code: declarative, reviewable, and repeatable",
            "CI pipelines: build once, test, scan, sign, and promote",
            "CD strategies: rolling, blue-green, and canary releases",
            "Metrics, logs, traces, and alerting that people trust",
            "Incident response: detect, mitigate, communicate, and learn",
            "Supply-chain security: dependencies, images, and secrets",
        ],
    },
    47: {
        "title": "Behavioral & Project Storytelling",
        "outcome": "Tell clear, honest stories about your work and answer behavioral interviews with evidence.",
        "review": "run a mock behavioral interview and score your answers",
        "days": [
            "STAR and CAR: structure without sounding rehearsed",
            "Ownership, initiative, and going beyond the ticket",
            "Conflict, feedback, and disagreement done respectfully",
            "Failure stories: what changed in how you work",
            "Project deep-dives: problem, constraints, decisions, and impact",
            "Resume bullets and portfolio READMEs that prove claims",
        ],
    },
    48: {
        "title": "AI Engineer Interviews",
        "outcome": "Answer AI engineering and agent design interviews with concrete trade-offs.",
        "review": "run a full mock AI engineer interview",
        "days": [
            "LLM fundamentals interview questions: tokens, sampling, and context",
            "RAG design interview: chunking, retrieval quality, and citations",
            "Agent design interview: tools, loops, memory, and guardrails",
            "Evaluation interview: metrics, datasets, and LLM-as-judge cautions",
            "Safety interview: prompt injection and least-privilege tools",
            "System design for AI: latency, cost, caching, and fallbacks",
        ],
    },
    49: {
        "title": "Capstone Sprint I",
        "outcome": "Turn your capstone idea into a working, tested core.",
        "review": "demo the walking skeleton and cut scope if needed",
        "days": [
            "Scope the capstone: user, problem, demo, and non-goals",
            "Architecture and data model; pick boring, reliable pieces",
            "Backend core: API, persistence, and authentication",
            "AI core: retrieval or agent workflow with typed tools",
            "Frontend integration and failure states",
            "Test plan: unit, integration, and one end-to-end path",
        ],
    },
    50: {
        "title": "Capstone Sprint II",
        "outcome": "Make the capstone observable, safe, deployed, and easy to demo.",
        "review": "run the capstone end to end on a clean environment",
        "days": [
            "Evaluation and guardrails for the capstone's AI behavior",
            "Deployment: containers, environment config, and migrations",
            "Observability: logs, metrics, traces, and alert thresholds",
            "Security review: authorization, secrets, inputs, and AI-specific risks",
            "Documentation: README, architecture note, and demo script",
            "Mock demo interview: pitch, trade-offs, and next steps",
        ],
    },
    51: {
        "title": "Spaced Revision I",
        "outcome": "Recall the full software engineering stack without notes.",
        "review": "blank-page recall map of the backend and frontend stack",
        "days": [
            "Revise programming, OOP, collections, and modern Java",
            "Revise SQL, indexing, transactions, and query plans",
            "Revise networking, HTTP, and web security basics",
            "Revise Spring, REST, JPA, and backend testing",
            "Revise JavaScript, TypeScript, React, and Next.js",
            "Revise Docker, CI/CD, cloud, and observability",
        ],
    },
    52: {
        "title": "Spaced Revision II",
        "outcome": "Recall AI, agentic systems, and system design, and leave with a 2028 plan.",
        "review": "full mock loop: one DSA, one design, and one behavioral",
        "days": [
            "Revise LLM foundations, prompting, and structured outputs",
            "Revise embeddings, retrieval, RAG, and evaluation",
            "Revise agent loops, tools, MCP, planning, and memory",
            "Revise multi-agent patterns, safety, and production operations",
            "Revise system design, distributed systems, and trade-offs",
            "Revise behavioral stories, projects, and AI interview answers",
        ],
    },
}

FINAL_DAY = {
    "core_title": "2027 retrospective: what you shipped, what you learned, and your 2028 growth plan",
    "core_revision": "Write your next 90-day plan and pick your first 2028 project",
    "core_outcome": "Close the year with evidence and a clear next plan.",
    "dsa_title": "Final mixed set: three timed problems and a written reflection",
}


def core_difficulty(week: int) -> str:
    if week <= 6:
        return "EASY"
    if week <= 26:
        return "MEDIUM"
    if week <= 48:
        return "HARD"
    if week <= 52:
        return "MEDIUM"
    return "EASY"


def dsa_difficulty(week: int) -> str:
    if week <= 6:
        return "EASY"
    if week <= 14:
        return "MEDIUM"
    if week <= 20:
        return "HARD"
    if week <= 26:
        return "MEDIUM"
    if week <= 48:
        return "HARD"
    if week <= 52:
        return "MEDIUM"
    return "EASY"


def load_workbook(path: Path):
    wb = openpyxl.load_workbook(path, read_only=True, data_only=True)
    daily = wb["Daily Plan"]
    rows = [r for r in daily.iter_rows(min_row=2, values_only=True) if r and r[0] is not None]
    if len(rows) != 182:
        raise SystemExit(f"expected 182 daily rows, found {len(rows)}")
    by_week: dict[int, list] = defaultdict(list)
    for r in rows:
        by_week[int(r[3])].append(r)
    for week in range(1, 27):
        days = sorted(int(r[0]) for r in by_week[week])
        start = 1 + (week - 1) * 7
        if days != list(range(start, start + 7)):
            raise SystemExit(f"week {week} has non-contiguous days: {days}")
    overview = wb["Weekly Overview"]
    outcomes: dict[int, str] = {}
    for r in overview.iter_rows(min_row=2, values_only=True):
        if r and r[0] is not None:
            outcomes[int(r[0])] = str(r[3]).strip()
    wb.close()
    if len(outcomes) != 26:
        raise SystemExit(f"expected 26 weekly outcomes, found {len(outcomes)}")
    return by_week, outcomes


def build(workbook_path: Path):
    by_week, outcomes = load_workbook(workbook_path)

    core_subjects = {}
    for order, (code, name, slug, description, weeks) in enumerate(CORE_SUBJECTS, 1):
        core_subjects[code] = {
            "code": code,
            "name": name,
            "slug": slug,
            "description": description,
            "display_order": order,
            "topics": [],
            "_slug_seen": set(),
        }
        for week in weeks:
            if WEEK_TO_CORE_SUBJECT.get(week) != code:
                raise SystemExit(f"subject {code} lists week {week}, mapping disagrees")

    dsa_subject = {
        "code": "DSA",
        "name": "Data Structures & Algorithms",
        "slug": "dsa",
        "description": "Daily interview-grade DSA: patterns, problem reps, timed mocks, and spaced revision from day one to day 365.",
        "display_order": 1,
        "topics": [],
        "_slug_seen": set(),
    }

    dsa_days = []
    core_days = []

    for week in range(1, 53):
        day_start = 1 + (week - 1) * 7
        dsa_title_slug, dsa_title, dsa_description = DSA_TOPICS[week]
        dsa_week_difficulty = dsa_difficulty(week)

        if week <= 26:
            rows = sorted(by_week[week], key=lambda r: int(r[0]))
            core_week_title = str(rows[0][4]).strip()
            core_outcome = outcomes[week]
            core_days_week = []
            dsa_days_week = []
            for r in rows:
                day = int(r[0])
                core_title = str(r[5]).strip()
                revision = str(r[7]).strip() if r[7] not in (None, "") else "Explain today's topic aloud; write short notes"
                dsa_title_day = str(r[6]).strip()
                core_days_week.append((day, core_title, revision))
                dsa_days_week.append((day, dsa_title_day))
            core_review = None
        else:
            ext = EXT_CORE[week]
            if len(ext["days"]) != 6:
                raise SystemExit(f"week {week} must have 6 new core days, got {len(ext['days'])}")
            core_week_title = ext["title"]
            core_outcome = ext["outcome"]
            core_review = ext["review"]
            core_days_week = []
            for i, title in enumerate(ext["days"]):
                core_days_week.append((day_start + i, title, "Explain today's topic aloud; write short notes"))
            core_days_week.append((
                day_start + 6,
                f"WEEKLY REVIEW: {core_review}",
                f"Self-test: {core_outcome}",
            ))
            dsa_titles = EXT_DSA[week]
            if len(dsa_titles) != 6:
                raise SystemExit(f"week {week} must have 6 new DSA days, got {len(dsa_titles)}")
            dsa_days_week = [(day_start + i, title) for i, title in enumerate(dsa_titles)]
            dsa_days_week.append((
                day_start + 6,
                "Weekly review: re-solve 3 hard problems plus a timed mixed set",
            ))

        # ---- Core topic for the week -------------------------------------
        subject_code = WEEK_TO_CORE_SUBJECT[week]
        subject = core_subjects[subject_code]
        topic_slug = slugify(core_week_title)
        if topic_slug in subject["_slug_seen"]:
            topic_slug = f"{topic_slug}-w{week}"
        subject["_slug_seen"].add(topic_slug)

        core_subtopics = []
        for idx, (day, title, revision) in enumerate(core_days_week, 1):
            parts = [p.strip() for p in title.split(";") if p.strip()] or [title]
            objectives = parts + [f"Revision: {revision}"]
            core_subtopics.append({
                "slug": f"day-{day:03d}",
                "title": title,
                "description": f"Week {week} · {revision}",
                "learning_objectives": objectives,
                "estimated_minutes": 120,
                "display_order": idx,
            })
            core_days.append({
                "day": day,
                "subject": subject_code,
                "topic": topic_slug,
                "subtopic": f"day-{day:03d}",
            })
        subject["topics"].append({
            "slug": topic_slug,
            "title": core_week_title,
            "description": f"Week {week} · {core_outcome}",
            "difficulty": core_difficulty(week),
            "estimated_minutes": 120 * len(core_subtopics),
            "learning_objectives": [core_outcome],
            "display_order": len(subject["topics"]) + 1,
            "subtopics": core_subtopics,
        })

        # ---- DSA topic for the week --------------------------------------
        dsa_subtopics = []
        for idx, (day, title) in enumerate(dsa_days_week, 1):
            dsa_subtopics.append({
                "slug": f"day-{day:03d}",
                "title": title,
                "description": "Focused 60-minute DSA session. Write the complexity and edge cases before coding.",
                "learning_objectives": [title, "State time and space complexity before and after coding"],
                "estimated_minutes": 60,
                "display_order": idx,
            })
            dsa_days.append({
                "day": day,
                "subject": "DSA",
                "topic": dsa_title_slug,
                "subtopic": f"day-{day:03d}",
            })
        dsa_subject["topics"].append({
            "slug": dsa_title_slug,
            "title": dsa_title,
            "description": f"Week {week} · {dsa_description}",
            "difficulty": dsa_week_difficulty,
            "estimated_minutes": 60 * len(dsa_subtopics),
            "learning_objectives": [f"Complete the daily DSA reps and weekly review for {dsa_title}."],
            "display_order": len(dsa_subject["topics"]) + 1,
            "subtopics": dsa_subtopics,
        })

    # ---- Day 365: program finale -----------------------------------------
    finale_core_topic = {
        "slug": "program-finale",
        "title": "Program Finale",
        "description": "Day 365 · Close the year with evidence, a retrospective, and a clear next plan.",
        "difficulty": "EASY",
        "estimated_minutes": 120,
        "learning_objectives": [FINAL_DAY["core_outcome"]],
        "display_order": len(core_subjects["CAPSTONE"]["topics"]) + 1,
        "subtopics": [{
            "slug": "day-365",
            "title": FINAL_DAY["core_title"],
            "description": f"Revision: {FINAL_DAY['core_revision']}",
            "learning_objectives": [FINAL_DAY["core_title"], f"Revision: {FINAL_DAY['core_revision']}"],
            "estimated_minutes": 120,
            "display_order": 1,
        }],
    }
    core_subjects["CAPSTONE"]["topics"].append(finale_core_topic)
    core_days.append({"day": 365, "subject": "CAPSTONE", "topic": "program-finale", "subtopic": "day-365"})

    dsa_subject["topics"].append({
        "slug": "program-finale",
        "title": "Program Finale",
        "description": "Day 365 · Final mixed set and a written reflection on your problem-solving process.",
        "difficulty": "EASY",
        "estimated_minutes": 60,
        "learning_objectives": ["Complete the final timed set and write your reflection."],
        "display_order": len(dsa_subject["topics"]) + 1,
        "subtopics": [{
            "slug": "day-365",
            "title": FINAL_DAY["dsa_title"],
            "description": "Final 60-minute mixed set. Reflect on the patterns you now recognise automatically.",
            "learning_objectives": [FINAL_DAY["dsa_title"]],
            "estimated_minutes": 60,
            "display_order": 1,
        }],
    })
    dsa_days.append({"day": 365, "subject": "DSA", "topic": "program-finale", "subtopic": "day-365"})

    # ---- Sanity checks ----------------------------------------------------
    dsa_days.sort(key=lambda d: d["day"])
    core_days.sort(key=lambda d: d["day"])
    for label, days in (("DSA", dsa_days), ("Core", core_days)):
        if [d["day"] for d in days] != list(range(1, 366)):
            raise SystemExit(f"{label} schedule does not cover days 1..365 exactly")
    for subject in [dsa_subject, *core_subjects.values()]:
        subject.pop("_slug_seen", None)
        subject["topics"].sort(key=lambda t: t["display_order"])
        for i, topic in enumerate(subject["topics"], 1):
            topic["display_order"] = i
            if not topic["subtopics"]:
                raise SystemExit(f"topic {topic['title']} has no subtopics")
            for j, st in enumerate(topic["subtopics"], 1):
                st["display_order"] = j
                if not st["title"].strip():
                    raise SystemExit(f"empty subtopic title in {topic['title']}")

    dsa_doc = {
        "version": 1,
        "track": "DSA",
        "subjects": [dsa_subject],
        "days": dsa_days,
    }
    core_doc = {
        "version": 1,
        "track": "CORE_CS",
        "subjects": [core_subjects[code] for code, _, _, _, _ in CORE_SUBJECTS],
        "days": core_days,
    }
    return dsa_doc, core_doc


def summarize(label: str, doc: dict):
    subjects = doc["subjects"]
    topics = sum(len(s["topics"]) for s in subjects)
    subtopics = sum(len(t["subtopics"]) for s in subjects for t in s["topics"])
    print(f"{label}: subjects={len(subjects)} topics={topics} subtopics={subtopics} days={len(doc['days'])}")
    for s in subjects:
        weeks = [t["description"].split(" ")[1] for t in s["topics"] if t["description"].startswith("Week ")]
        print(f"  {s['code']:<16} topics={len(s['topics']):>2}  weeks={','.join(weeks)}")


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--workbook", default=str(ROOT / "private" / "Software_Engineering_Beginner_Roadmap.xlsx"))
    parser.add_argument("--out-dir", default=str(ROOT / "backend" / "seeds" / "curriculum"))
    args = parser.parse_args()

    dsa_doc, core_doc = build(Path(args.workbook))
    out = Path(args.out_dir)
    out.mkdir(parents=True, exist_ok=True)
    (out / "dsa.yaml").write_text(
        "# Generated by scripts/build_curriculum.py — edit the generator, not this file.\n"
        + yaml.safe_dump(dsa_doc, sort_keys=False, allow_unicode=True, width=1000),
        encoding="utf-8",
    )
    (out / "core_cs.yaml").write_text(
        "# Generated by scripts/build_curriculum.py — edit the generator, not this file.\n"
        + yaml.safe_dump(core_doc, sort_keys=False, allow_unicode=True, width=1000),
        encoding="utf-8",
    )
    summarize("DSA", dsa_doc)
    summarize("CORE_CS", core_doc)


if __name__ == "__main__":
    main()
