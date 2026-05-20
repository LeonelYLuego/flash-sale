<!-- SYNC IMPACT REPORT
Version change: N/A → 1.0.0
Status: Initial ratification — new constitution.

Principles added (11):
  I.   Clean Code
  II.  Clean Architecture
  III. Spec-Driven Development
  IV.  Domain-Driven Design
  V.   Security First
  VI.  No Boilerplate — Generics & Abstractions
  VII. Performance & Optimization
  VIII.Testing at Every Level
  IX.  REST & WebSocket Best Practices
  X.   SOLID Principles
  XI.  Structured Error Handling

Sections added: Core Principles, Quality Gates, Development Workflow, Governance

Templates reviewed:
  ✅ .specify/templates/plan-template.md  — Constitution Check section aligns with all 11 principles
  ✅ .specify/templates/spec-template.md  — User scenarios, requirements, and success criteria align with
                                            DDD, security, and testing principles
  ✅ .specify/templates/tasks-template.md — Phase structure, TDD ordering, and test gates align with
                                            principles VIII (Testing), X (SOLID), II (Clean Architecture)

Follow-up TODOs: None — all fields resolved.
-->

# Flash Sale Constitution

## Core Principles

### I. Clean Code (NON-NEGOTIABLE)

All code MUST be readable, self-documenting, and purposeful. Functions MUST do one
thing and reveal their intent through their name alone. Dead code, commented-out
blocks, and magic literals MUST NOT be committed. Every identifier — variable,
function, type, module — MUST communicate its domain meaning without requiring a
comment. Clever code that requires explanation is a defect; rewrite it.

### II. Clean Architecture

The system MUST be structured in concentric layers:
**Domain → Application → Infrastructure → Presentation**.
Dependencies MUST point inward only — inner layers MUST NOT import or reference
outer layers. Framework and transport details (HTTP handlers, WebSocket adapters,
database drivers, ORMs) belong exclusively in the outermost layer. Swapping a
framework MUST require changes only in the infrastructure/presentation ring.

### III. Spec-Driven Development

Every feature MUST begin with a written `spec.md` approved before a single line of
implementation is written. Implementation MUST NOT diverge from the approved spec
without a documented amendment committed to the repository. Specs are the source of
truth for WHAT is built and WHY; code explains HOW. Ambiguities discovered during
implementation MUST be resolved in the spec first, then in code.

### IV. Domain-Driven Design

Core business logic (flash sale activation, reservation lifecycle, inventory
management, coupon redemption) MUST live exclusively in domain entities and domain
services — never in controllers, handlers, or infrastructure adapters. The ubiquitous
language of the domain MUST be used consistently across code identifiers, specs,
data models, and team communication. Bounded contexts MUST be explicit with clear
anti-corruption layers preventing domain model pollution across context boundaries.

### V. Security First

- Authentication MUST use JWT with short-lived access tokens (≤ 15 min) and
  HttpOnly, Secure, SameSite=Strict refresh cookies.
- Secrets and credentials MUST NEVER be committed — `.gitignore` MUST exclude `.env`
  and all credential files before the first commit.
- JWT signing keys MUST be stored in environment variables; hardcoded keys are
  strictly forbidden and constitute a critical security defect.
- All API inputs MUST be validated and sanitized at the system boundary (controllers/
  handlers). Trust MUST NOT flow inward into domain or application layers unchecked.
- Security-sensitive operations (token issuance, privilege escalation) MUST be logged
  with sufficient context for audit.

### VI. No Boilerplate — Generics & Abstractions

Repetition is a defect. Cross-cutting patterns (generic repository, service layer,
response envelope, error wrapper) MUST be expressed using generics so concrete types
contribute only domain-specific logic and nothing more. Any pattern that appears more
than twice MUST be extracted into a shared generic abstraction before the PR is
merged. Boilerplate detected in review is a blocking issue, not a style note.

### VII. Performance & Optimization

- Hot paths (sale activation, reservation claim, inventory decrement) MUST meet a
  p95 latency SLO of < 100 ms under expected peak load.
- Premature optimization is forbidden: profile first, optimize second, commit the
  benchmark that justified the change.
- Every database query introduced MUST be reviewed for N+1 patterns; required indexes
  MUST be specified in `data-model.md` before implementation.
- Caching strategies MUST be documented in the plan; cache invalidation logic MUST
  have integration test coverage.

### VIII. Testing at Every Level (NON-NEGOTIABLE)

Testing is not optional at any layer:

- **Unit**: Every domain entity, value object, and pure function MUST have unit tests.
  Line coverage MUST NOT drop below 80 % on domain and application layers.
- **Integration**: Every service-to-service and service-to-database interaction MUST
  have integration tests running against real dependencies — no mocks of owned
  services.
- **Usability / E2E**: Each user story MUST have at least one end-to-end acceptance
  scenario executed against a fully running environment before the story is closed.

TDD cycle (Red → Green → Refactor) is REQUIRED for all domain logic. Tests MUST be
written, reviewed, and confirmed FAILING before implementation begins. Merging
implementation before failing tests exist is a process violation.

### IX. REST & WebSocket Best Practices

- REST endpoints MUST follow RFC 7231 semantics: correct HTTP verbs, idempotent
  PUT/DELETE, meaningful and consistent status codes.
- API versioning MUST appear in the URL path (e.g., `/api/v1/`). Backward-
  incompatible changes MUST increment the major version; clients MUST NOT silently
  break.
- Rate limiting and back-pressure controls MUST be applied to all public-facing
  endpoints before they reach production.
- WebSocket channels MUST define a versioned, schema-validated message contract.
  Breaking changes to message shape require a new channel version — old channels
  MUST remain supported for at least one deprecation cycle.
- All WebSocket connections MUST be authenticated; unauthenticated upgrade requests
  MUST be rejected with 401.

### X. SOLID Principles

- **Single Responsibility**: Each class or module has exactly one reason to change.
  Combining unrelated concerns in a single type is a structural defect.
- **Open/Closed**: Behavior is extended via new types, strategy injection, or
  composition. Stable, tested code MUST NOT be modified to add new features.
- **Liskov Substitution**: Subtypes MUST be fully substitutable for their declared
  base type or interface without behavioral surprises.
- **Interface Segregation**: Clients MUST NOT depend on methods they do not use.
  Prefer narrow, role-specific contracts over fat interfaces.
- **Dependency Inversion**: High-level modules MUST depend on abstractions.
  Concrete implementations are injected; MUST NOT be instantiated inside domain or
  application logic.

### XI. Structured Error Handling

- All errors MUST be typed, domain-meaningful, and propagated via a consistent error
  envelope containing: error code, human-readable message, and optional details.
- Panics and untyped/generic errors are NOT permitted beyond infrastructure boundary
  adapters. Domain and application layers MUST use typed errors only.
- Errors MUST be logged at their point of origin with sufficient context (request ID,
  user ID if available, operation name). Silent error swallowing is a critical defect.
- Client-facing error responses MUST NEVER expose stack traces, internal file paths,
  SQL queries, or any implementation detail. Map internal errors to safe public codes.

## Quality Gates

Every PR MUST satisfy all applicable gates before merge:

1. **Constitution Check** — reviewer verifies compliance with all 11 principles;
   any justified exception MUST be documented in the feature's Complexity Tracking
   table in `plan.md`.
2. **Spec Coverage** — every implemented behavior traces to an acceptance scenario
   in `spec.md`; undocumented behavior is rejected.
3. **Test Gate** — unit coverage ≥ 80 % on domain/application layers; integration
   tests green; E2E acceptance scenarios pass against a running environment.
4. **Security Gate** — no secrets in the diff; JWT handling reviewed; all inputs
   validated at the boundary; `.gitignore` covers credential files.
5. **No Boilerplate Gate** — no repeated patterns that could be expressed as
   generics; abstractions are in place before merge.
6. **Performance Gate** — p95 latency measured for hot paths; regressions against
   the documented SLO block the merge.

## Development Workflow

1. Write or amend `spec.md` → obtain approval → create feature branch.
2. Run `/speckit-clarify` to resolve ambiguities; encode answers back into the spec.
3. Run `/speckit-plan` → produce `plan.md`, `research.md`, `data-model.md`,
   and API contracts.
4. Run `/speckit-tasks` → produce `tasks.md` with TDD-ordered, priority-grouped
   tasks.
5. Implement task by task: write failing test → implement → refactor → commit using
   the task ID as the commit title.
6. All Quality Gates pass → PR opened with Constitution Check section completed.

## Governance

- This constitution supersedes all other development practices, style guides, and
  verbal agreements. When conflict arises, the constitution is authoritative.
- Amendments require: (a) written rationale, (b) version bump per the semver rules
  below, (c) propagation check across all templates and all existing feature specs.
- All PRs MUST include a "Constitution Check" section confirming compliance with
  applicable principles. Omitting it is a process violation.
- Complexity exceptions (e.g., justified boilerplate) MUST be documented in the
  feature's `plan.md` Complexity Tracking table before the PR is opened.
- Versioning rules:
  - **MAJOR**: A principle is removed or redefined in a backward-incompatible way.
  - **MINOR**: A new principle or section is added, or guidance is materially expanded.
  - **PATCH**: Clarifications, wording improvements, or non-semantic refinements.

**Version**: 1.0.0 | **Ratified**: 2026-05-19 | **Last Amended**: 2026-05-19
