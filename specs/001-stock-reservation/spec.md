# Feature Specification: Stock Reservation System

**Feature Branch**: `001-stock-reservation`

**Created**: 2026-05-19

**Status**: Draft

**Input**: User description: "Build a Stock Reservation System that allows users to hold items
for a limited window"

---

## User Scenarios & Testing *(mandatory)*

### User Story 1 — Browse Inventory Dashboard (Priority: P1)

A visitor opens the application ("Atomic Inventory") for the first time. They are assigned
an anonymous session (UUID stored in localStorage). The screen is divided into two panels:
a left "Available Inventory" section showing items as a card grid, and a right "Your
Reservations" sidebar. The header shows the app title, a live SSE connection indicator
("Status: ● Live"), and a manual Refresh button. Each item card shows a circular avatar
(first letter of item name), the item name, a "Total Stock Meter" progress bar, the
available/total count with a percentage, and a "Reserve Item" action button. Items with
zero stock show an "Out of Stock" button in a disabled state.

**Why this priority**: Without a working inventory view, no other user story is accessible.
This is the entry point for all interactions.

**Independent Test**: Load the application in a browser with no prior state. Verify that a
card grid of items is displayed, each card showing name, progress bar, available/total count,
and a Reserve Item button. Verify the header shows "Status: ● Live". Verify that a
session ID (UUID) is assigned and stored in localStorage.

**Acceptance Scenarios**:

1. **Given** a new visitor opens the app, **When** the page loads, **Then** a session UUID
   is created and stored in localStorage, and items are displayed as a card grid showing
   each item's circular avatar, name, "Total Stock Meter" progress bar, available/total count
   with percentage, and action button.
2. **Given** an item has 5 total units and 2 are reserved, **When** the inventory card
   renders, **Then** it shows "3 / 5 Available" with a progress bar at 60% fill and a
   "Reserve Item" button.
3. **Given** an item has 0 available units, **When** its card renders, **Then** the action
   button shows "Out of Stock" and is disabled (non-clickable).
4. **Given** the server is unreachable, **When** the page loads, **Then** a user-friendly
   error state is displayed without crashing the application.
5. **Given** a user has an active reservation and refreshes the page, **When** the app
   reloads, **Then** the reservation is restored from the server and the countdown resumes
   from the actual remaining time (e.g., if 37 s remain, the timer starts at 37 s, not 60 s).

---

### User Story 2 — Reserve Items (Priority: P1)

A user clicks "Reserve Item" on an item card. The system instantly reserves exactly 1 unit,
atomically decrements available stock, creates a 60-second TTL reservation, and returns the
reservation details. The user immediately sees a live countdown timer in the "Your
Reservations" sidebar. If the item is taken by someone else between the user looking and
clicking, a clear "Item Taken" toast is shown.

**Why this priority**: Reservation is the core value proposition of the system.

**Independent Test**: Click "Reserve Item" on an item with available stock. Verify that
available stock decreases by 1, a 60-second countdown timer appears in the reservations
sidebar showing "1 Unit Held", and the reservation is assigned a `#RES-NNN` ID.

**Acceptance Scenarios**:

1. **Given** an item has 8 available units, **When** a user clicks "Reserve Item" with a
   valid Idempotency-Key, **Then** available stock drops to 7, a reservation record is
   created with quantity = 1, a 60-second countdown timer is shown in the sidebar as
   "1 Unit Held", and the reservation ID is returned in `#RES-NNN` format.
2. **Given** two users simultaneously try to reserve the last 2 units of an item with
   10 units available where 9 are already reserved, **When** both requests arrive
   concurrently, **Then** exactly one succeeds and the other sees a top-center red toast
   notification with the title "Item Taken" and the message "Sorry, the [Item Name] was
   just reserved by another user."; stock never goes below zero.
3. **Given** a user sends the same POST /reservations with the same Idempotency-Key twice,
   **When** both requests are processed, **Then** only one reservation is created; stock
   is decremented only once; both responses return the same reservation ID.
4. **Given** a user sends POST /reservations with the same Idempotency-Key but a different
   payload (different item or quantity), **When** the second request is processed,
   **Then** it is rejected with a 409 Conflict describing the key collision.
5. **Given** a user already has an active reservation for item X, **When** they try to
   create a second reservation for item X, **Then** the request is rejected with a clear
   message asking them to confirm or release the existing reservation first.
6. **Given** a reservation POST arrives with a quantity other than 1, **When** the server
   processes it, **Then** it is rejected with a 422 Unprocessable Entity explaining that
   only 1 unit per reservation is permitted.

---

### User Story 3 — Live Countdown & Automatic Expiry (Priority: P1)

Once a reservation exists, the user sees a countdown timer (60 s → 0). When the timer
reaches zero, the reservation is automatically removed from the UI and the available stock
on the inventory list updates — without requiring a page refresh. All other open sessions
also see the updated stock count when any reservation expires.

**Why this priority**: The TTL is a core functional requirement that drives user behavior.
The automatic, real-time update is what distinguishes this system from a simple lock.

**Independent Test**: Create a reservation. Open the same app in a second browser tab.
Wait 60 seconds. Verify that in both tabs the reservation disappears and the available
stock updates without a manual refresh.

**Acceptance Scenarios**:

1. **Given** a reservation is created, **When** 60 seconds elapse, **Then** the reservation
   is automatically removed from the user's active reservations view and the available count
   for that item increases by the previously reserved quantity.
2. **Given** two browser sessions are open, **When** a reservation expires in one session,
   **Then** both sessions show the updated available stock within a short lag (≤ 2 s) without
   any user interaction.
3. **Given** the frontend countdown reaches 0, **When** the optimistic TTL fires, **Then**
   the reservation is removed from the UI immediately; the server-side expiry event
   confirms the removal when it arrives.
4. **Given** the same session is open in two browser tabs, **When** a reservation is created
   in Tab 1, **Then** Tab 2 shows the reservation and its accurate countdown on next load;
   both tabs receive the global `inventory-updated` SSE event; only connections presenting
   that session_id receive the session-scoped `reservation-expired` or `reservation-released`
   events.

---

### User Story 4 — Manual Release (Priority: P2)

A user decides they no longer want their reservation and clicks "Release." The reservation is
cancelled, stock is returned to the available pool, and the item's available count updates.
If the user clicks "Release" again (network retry, double-click), the operation is idempotent
and does not over-return stock.

**Why this priority**: Manual release improves inventory throughput and is a key UX feature,
but the system still functions without it via TTL expiry.

**Independent Test**: Create a reservation, then click Release. Verify the reservation
disappears from the active reservations view and the available count increases by the
released quantity. Click Release again (or replay the DELETE request); verify no additional
stock is returned.

**Acceptance Scenarios**:

1. **Given** a user has an active reservation ("1 Unit Held"), **When** they click Release,
   **Then** the reservation is released, available stock increases by 1, and the reservation
   card disappears from the "Your Reservations" sidebar.
2. **Given** an already-released (or expired) reservation ID, **When** DELETE /reservations/:id
   is called, **Then** the response is success (200 or 204) and stock is not incremented again.
3. **Given** a user from session A tries to release a reservation created by session B,
   **When** the DELETE request is submitted, **Then** it is rejected with a 403 Forbidden.

---

### Edge Cases

- What happens when an API request arrives with quantity ≠ 1? → Rejected with 422 Unprocessable Entity; the "Reserve Item" button never sends a quantity — it is always 1.
- What happens when an item has 0 available units? → Reserve button is disabled in the UI;
  API returns 409 Conflict if called directly.
- What happens when the SSE connection drops mid-session? → The browser reconnects
  automatically (native SSE reconnect); during the gap, the optimistic countdown continues
  locally; on reconnect, the client reconciles available stock with the server state.
- What happens if the server clock and client clock are out of sync? → The server is
  authoritative for TTL; the client countdown is optimistic and may be off by a few seconds;
  server push corrects discrepancies on expiry.
- What happens when localStorage is unavailable (private browsing restrictions)? → Session
  falls back to an in-memory UUID for the tab's lifetime with a visible warning.

---

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The application is titled "Atomic Inventory." The main page MUST use a
  two-panel layout: a left panel ("Available Inventory") displaying all items as a
  responsive 3-column card grid, and a right sidebar ("Your Reservations") showing the
  current session's active reservations. The header MUST display the app title, a live SSE
  connection status indicator ("Status: ● Live" with a green dot when connected), and a
  manual "Refresh" button.
- **FR-002**: The system MUST create a UUID session record server-side on the client's first
  API call, return the UUID in the response, and persist it client-side in localStorage.
  The server MUST reject any session_id it has not itself issued. No user account or login
  is required.
- **FR-003**: Each reservation MUST hold exactly 1 unit of an item. The "Reserve Item"
  button triggers an immediate 1-unit reservation with no quantity prompt. Requests
  specifying any quantity other than 1 MUST be rejected with 422 Unprocessable Entity.
- **FR-004**: A session MUST NOT hold more than one active reservation per item simultaneously.
- **FR-005**: The system MUST atomically prevent over-reservation; available stock MUST NOT
  go below zero under any concurrent load scenario.
- **FR-006**: Every reservation MUST automatically expire after exactly 60 seconds if not
  released manually, returning the reserved units to the available pool.
- **FR-007**: POST /reservations MUST accept an `Idempotency-Key` header; duplicate requests
  with the same key and same payload MUST return the same reservation without side effects.
  Idempotency records MUST be retained for 7 days; a request arriving after 7 days with
  a previously used key MUST be treated as a new request.
- **FR-008**: Duplicate requests with the same `Idempotency-Key` but different payload MUST
  be rejected with a 409 Conflict and a descriptive error.
- **FR-009**: DELETE /reservations/:id MUST be idempotent; repeated calls MUST NOT return
  stock more than once.
- **FR-010**: Cross-session release MUST be forbidden; only the session that created a
  reservation may release it.
- **FR-011**: The UI MUST display a live countdown timer for each active reservation
  immediately after creation. On page load or refresh, active reservations MUST be fetched
  from the server and the countdown MUST resume from the actual remaining TTL (derived from
  the reservation's `expires_at` timestamp), not restarted from 60 seconds.
- **FR-012**: The UI MUST automatically remove expired reservations and update available
  stock without requiring a page reload.
- **FR-013**: The server MUST push real-time inventory events via SSE (Server-Sent Events)
  using two event scopes:
  - **Global stock events** (`inventory-updated`): broadcast to all connected clients
    whenever available stock for any item changes (reservation created, released, or expired).
  - **Session reservation events** (`reservation-expired`, `reservation-released`): delivered
    only to SSE connections that present a valid session_id matching the reservation owner.
  The SSE endpoint MUST be included in the OpenAPI contract.
- **FR-014**: The UI MUST show loading states during in-flight requests and display
  user-friendly error messages for all failure scenarios (insufficient stock, validation
  errors, conflict, server errors).
- **FR-015**: The system MUST expose a versioned OpenAPI contract describing all REST
  endpoints, request/response schemas, and error codes.
- **FR-016**: Each inventory item MUST be displayed as a card containing: (a) a circular
  avatar showing the item name's first letter on a dark background; (b) the item name in
  bold; (c) a "Total Stock Meter" label above a horizontal progress bar filled proportionally
  to available/total stock; (d) an "X / Y Available" label and percentage; (e) a "Reserve
  Item" action button, or an "Out of Stock" button in a disabled state when available = 0.
- **FR-017**: Each active reservation in the "Your Reservations" sidebar MUST be displayed
  as a card containing: (a) item name in bold; (b) reservation identifier in `#RES-NNN`
  format (right-aligned); (c) a "Countdown" label above the remaining time in `MM:SS`
  format; (d) the number of units held ("N Unit Held"); (e) a "Release" button.
- **FR-018**: The countdown timer MUST use color to communicate urgency: amber/orange when
  more than 10 seconds remain; red when 10 seconds or fewer remain.
- **FR-019**: When a reservation attempt fails due to a concurrent conflict, the UI MUST
  display a top-center red toast notification with the title "Item Taken" and the message
  "Sorry, the [Item Name] was just reserved by another user."

### Key Entities

- **Item**: Represents a product in the inventory. Attributes: unique ID, name, total stock,
  current reserved count. Derived: available stock = total − reserved.
- **Reservation**: Represents a hold on exactly 1 unit of an Item by a Session. Attributes:
  unique ID (displayed as `#RES-NNN`), item reference, session ID, quantity (always 1),
  creation timestamp, expiry timestamp (`expires_at` = creation + 60 s), status
  (active | released | expired). The `expires_at` field MUST be returned in all reservation
  responses so clients can compute the accurate remaining TTL at any point, including after
  a page refresh.
- **Session**: An anonymous client identity created server-side on first contact. Attributes:
  UUID session ID (server-generated and stored; returned to client for localStorage
  persistence), creation time. The server MUST NOT accept a session_id it has not issued.
  A session may hold at most one active reservation per item. Because localStorage is
  shared across tabs of the same origin, multiple tabs share the same session; active
  reservations are fetched on each tab load so all tabs reflect consistent state.
- **IdempotencyRecord**: Links an Idempotency-Key to its first-seen payload hash and the
  resulting reservation ID, enabling safe replay detection. Records MUST be retained for
  exactly 7 days from creation, then may be garbage-collected.

---

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A user can browse the inventory, create a reservation, and see the countdown
  timer start within 3 seconds of page load on a standard connection.
- **SC-002**: Under simulated concurrent load of 100 simultaneous reservation attempts for
  the same item with 1 available unit, exactly 1 reservation succeeds and the available
  count never goes below 0.
- **SC-003**: Reservation expiry events propagate to all connected clients within 2 seconds
  of the server-side TTL firing.
- **SC-004**: Submitting the same reservation request twice (same Idempotency-Key) results
  in a single stock decrement, verified by checking stock levels before and after.
- **SC-005**: Releasing a reservation and immediately calling release again results in no
  additional stock change (idempotency verified by comparing stock before and after the
  second call).
- **SC-006**: 95% of users can complete a reserve-then-release flow without encountering
  an unhandled error state, validated via usability testing with 20 participants.
- **SC-007**: The OpenAPI contract is machine-readable, passes schema validation, and all
  documented endpoints are exercised by the integration test suite.

---

## Assumptions

- Items are pre-loaded in the system; item creation/management is out of scope for this feature.
- Session lifecycle management (expiry of inactive sessions, session cleanup) is out of scope for v1; sessions are retained indefinitely.
- "Confirmed" state (i.e., completing a purchase after reservation) is out of scope; the
  system only models reserve and release within the 60-second window.
- The system targets a single-region deployment; global consistency and geo-distributed
  scenarios are out of scope for v1.
- SSE (Server-Sent Events) is the chosen real-time protocol; SSE infrastructure must be
  available and accessible from the frontend. The SSE connection is server-to-client only.
- Concurrent load handling relies on the persistence layer's atomic operations (e.g.,
  compare-and-swap or optimistic locking); the specific mechanism is an implementation choice.
- Mobile responsiveness is a nice-to-have; the primary target is desktop browsers.
- The 60-second TTL is fixed and not configurable per-item for v1.

---

## Clarifications

### Session 2026-05-19

- Q: How does the server validate session ownership to enforce FR-010 (cross-session release protection)? → A: Server-generated sessions — the server creates and stores the session UUID on the client's first API call, returns it to the client, and rejects any session_id it has not itself issued. FR-002 and the Session entity updated accordingly.
- Q: Should the real-time push channel use WebSocket or SSE? → A: SSE (Server-Sent Events) — server-to-client only, native browser reconnect, HTTP/2 compatible. FR-013 and Assumptions updated; "WebSocket/SSE" references normalized to "SSE" throughout.
- Q: When a user refreshes the page, how should active reservations and their timers behave? → A: Restore with accurate remaining time — on load the app fetches active reservations; each reservation includes `expires_at`; the countdown resumes from actual time remaining. FR-011 updated; `expires_at` added as a mandatory field on the Reservation entity; acceptance scenario 4 added to US1.
- Q: How long should idempotency records be retained? → A: 7 days — maximum safety window covering all realistic retry scenarios. IdempotencyRecord entity and FR-007 updated with the 7-day retention rule.
- Q: When the same session is open in two browser tabs, how should reservation state be reflected across tabs? → A: Shared session state with session-scoped SSE — both tabs fetch active reservations on load; SSE broadcasts global `inventory-updated` events to all clients; session-scoped `reservation-expired` / `reservation-released` events are delivered only to connections presenting the matching session_id. FR-013, Session entity, and US3 acceptance scenarios updated.
- Visual reference provided for the frontend. Encoded: app title "Atomic Inventory"; two-panel layout (card grid left, reservations sidebar right); header with SSE status indicator and Refresh button; item card structure (avatar, name, stock meter progress bar, available/total %, Reserve Item / Out of Stock button); reservation card structure (name, #RES-NNN ID, MM:SS countdown, units held, Release button); countdown color coding (amber > 10 s, red ≤ 10 s); red "Item Taken" toast for conflicts. FR-001 and FR-016–FR-019 added; US1 and US2 scenarios updated.
- Q: How does a user specify the number of units to reserve? → A: Always 1 unit — "Reserve Item" instantly reserves exactly 1 unit with no quantity prompt. FR-003 updated (quantity fixed at 1, 422 for any other value); Reservation entity updated (quantity always 1); US2 and US4 scenarios simplified; 0-unit edge case reframed as quantity ≠ 1 API guard.
