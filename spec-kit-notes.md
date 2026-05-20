# Proceso del Challenge

## 1. Investigación inicial

El primer paso fue investigar sobre **Spec-Driven Development** a partir del enlace enviado en el correo. Leí la documentación y creé un proyecto de prueba para entender cómo funciona la herramienta: cómo se ingresan las especificaciones, qué documentos genera y qué pasos sigue el agente.

---

## 2. Configuración inicial del proyecto

Una vez concluida la investigación, tomé la información del documento de referencia y comencé a ajustar el contenido para especificar con mayor exactitud qué debía realizar el agente. El primer comando enviado fue:

```
Your are an expert creating programs using Spec-Driven Development, for get more information you are going to access to the repository https://github.com/github/spec-kit and understand toolkit, the command for creating the project has been executed and the current folder has all the skills.

Create a .gitignore to no upload the toolkit files and IGNORE when you have to create a new branch or pull request.

You are going to create commits when this happen:
1. the constitution.md and specs/reservation/spec.md files are created
2. When revision of ambiguities are solved
3. plan.md file is created
4. task.md file is created
5. when each task is solved with its id as title and its verification has been accepted
```

El objetivo era darle contexto sobre Spec-Driven Development e indicarle cuándo debía realizar cada commit.

---

## 3. Constitución del proyecto

A continuación se ejecutó el comando `/speckit-constitution` para definir los principios que debía seguir el proyecto:

```
/speckit-constitution
- Clean Code
- Clean Architecture
- Spec-Driven Development
- Domain-Driven Design
- Security (JWT, cookies, .gitignore)
- No Boilerplate (generics usage)
- Optimized
- Testing at every level (Unit, Integration, Usability)
- REST & WebSocket Best Practices
- SOLID principles
- Error handling
```

Cada principio fue elegido por las siguientes razones:

| Principio | Razón |
|---|---|
| **Clean Code** | Hacer que el código sea legible y esté bien organizado |
| **Clean Architecture** | Facilitar cambios y tener una estructura inicial clara |
| **Spec-Driven Development** | Reiterar que se usará esta metodología para el desarrollo |
| **Domain-Driven Design** | Separar el código por caso de uso |
| **Security** | Implementar medidas de seguridad (JWT, cookies, `.gitignore`) |
| **No Boilerplate** | Evitar código repetido mediante el uso sugerido de genéricos |
| **Optimized** | Ejecuciones rápidas con bajo consumo de memoria |
| **Testing at every level** | Pruebas unitarias, de integración y de usabilidad |
| **REST & WebSocket Best Practices** | Aplicar las mejores prácticas para APIs |
| **SOLID principles** | Aplicar los principios SOLID para un código más mantenible |
| **Error handling** | Garantizar que los errores se procesen correctamente |

---

## 4. Especificación funcional

Antes de ejecutar `/speckit-specify`, se revisaron los requerimientos funcionales con el agente en otro chat para refinarlos y agregar lo que hiciera falta. Luego se ejecutó el siguiente comando:

```
/speckit-specify Build a Stock Reservation System that allows users to hold items for a limited window

## Functional Requirements
- Inventory Dashboard: Display items with their current "Reserved" and "Available" (Total - Reserved) counts.
- Atomic Reservations: Users can reserve N units of an item. The system must prevent over-reservation even under high concurrent load.
- Reservation TTL: Reservations must automatically expire after 60 seconds if not "confirmed," returning the stock to the "Available" pool.
- Manual Release: Users should be able to manually cancel/release their reservation.
- Conflict Handling: The UI must gracefully handle and display errors when a user tries to reserve an item that was just taken by someone else.
- OpenAPI Contract: Provide the Open API contract for the REST API implemented.

## Idempotency Requirement
Both reserve and release must be idempotent. Network retries, double-clicks, and at-least-once delivery from the frontend must not produce duplicate state changes.
- POST /reservations must accept an Idempotency-Key header. Two requests with the same key and the same payload must return the same reservation (same ID, same outcome) and must not decrement stock twice. Two requests with the same key but different payloads must be rejected with a clear error.
- DELETE /reservations/:id must be safe to call repeatedly. Releasing an already-released reservation must succeed (or return a well-defined no-op response) and must not return stock units to the pool more than once.

## UI/UX Requirements
- Layout: A list view with item name, total stock, available stock, and a reserve action.
- User Feedback: Visible feedback for reserve success, validation errors (insufficient stock, invalid quantity), and release.
- Status: A view of the user's active reservations with a release button.
- Misc: Loading and error states.
- Visual Reference: Use this reference as the design guideline for the Frontend.

- Reservations are session-based and anonymous. Each client receives a `session_id` (UUID) on first load, stored in `localStorage`. A reservation belongs to the session that created it. No authentication is required. Cross-session release is not permitted.
- A single reservation request is capped at **10 units per item**. A session may not hold more than **one active reservation per item** at a time. The user must confirm or release their current reservation before creating a new one for the same item.
- Once a reservation is created, the user must see a **live countdown timer** (60s → 0). This is a functional requirement — it drives user action to confirm or lose the reservation.
- The UI must update automatically upon expiry without requiring user interaction.
- **Optimistic TTL**: the frontend counts down locally and removes the reservation at 0.
- **Real-time sync**: the server pushes expiry events via WebSocket or SSE so all sessions reflect accurate available stock when any reservation expires.
```

---

## 5. Clarificación de ambigüedades

Para detectar puntos sin aclarar se ejecutó:

```
/speckit-clarify
```

Los resultados mostraron el siguiente estado de cada categoría. Dado el tiempo disponible para el challenge, me tomé la libertad de seleccionar las opciones directamente; en un entorno de desarrollo real, cada pregunta debería analizarse con mayor profundidad.

| Categoría | Estado | Notas |
|---|---|---|
| Functional Scope & Behavior | ✅ Clear | All user stories, FRs, and scope boundaries defined |
| Domain & Data Model | ✅ Resolved | Session (server-generated), Reservation (expires_at), IdempotencyRecord (7-day TTL) all complete |
| Interaction & UX Flow | ✅ Resolved | Refresh restore, multi-tab behavior, loading/error states all specified |
| Non-Functional — Performance | ✅ Clear | SC-001 (3 s load), SC-003 (≤ 2 s propagation) defined |
| Non-Functional — Security | ✅ Resolved | Server-generated sessions, cross-session protection enforceable |
| Integration & External Dependencies | ✅ Resolved | SSE chosen; both global + session-scoped event types defined; OpenAPI to cover SSE endpoint |
| Edge Cases & Failure Handling | ✅ Clear | 0-unit reservation, 0-stock item, SSE reconnect, clock skew, localStorage fallback |
| Idempotency | ✅ Resolved | 7-day key retention, payload-hash conflict detection |
| Terminology | ✅ Clear | "Release" normalized throughout (US4, FR-009, FR-010) |
| Completion Signals | ✅ Clear | All acceptance scenarios in Given/When/Then; 7 measurable SCs |

Una vez contestadas las preguntas, recordé que no había adjuntado la captura de pantalla con el diseño esperado de la app. Usando el mismo skill, la pasé y el agente realizó los ajustes pertinentes.

De igual forma, los requerimientos no funcionales se refinaron con el agente en otro chat antes de continuar.

---

## 6. Planeación e implementación

Se ejecutó el comando de planeación con los siguientes parámetros:

```
/speckit-plan
- Time Budget: ~8–10 hours of focused work. Submit what you have at 12 hours; do not exceed.
- Backend: Go (standard library or lightweight router like Chi/Gin), HUMA framework. Using their latest versions.
- Database: Use a PostgreSQL database. You must handle race conditions.
- Frontend: React + Vite + TypeScript (using their latest versions). Focus on clean component composition and handling "loading error" states for asynchronous actions, use tailwind and shadcn.
- Testing:
    ○ Go:
        i. A concurrency test that simulates 50+ simultaneous reservation requests for the last remaining item.
        ii. A test where 100 concurrent reserve requests for 10 units must result in exactly 10 successful reservations and 90 rejections, with no negative stock.
        iii. An idempotency test for reserve: the same Idempotency-Key sent twice in parallel results in one reservation and one stock decrement.
        iv. An idempotency test for release: calling release twice on the same reservation results in stock returned exactly once.
    ○ React:
        i. Unit tests for the reservation timer logic.
        ii. At least one component test covering the reserve flow happy path and one covering an error state (e.g., insufficient stock).
- Containers: create a docker-compose.yml for 3rd party elements, download the latest version. For frontend and backend create a Dockerfile for each and build them in the compose. For the database, add seed data on first run.
- POST /reservations and DELETE /reservations/:id must respond in under 200ms at p99 under normal load.
- The system must handle up to 100 concurrent users without degraded response times or stock inconsistencies.
- On database connection failure the API must return 503 Service Unavailable with a descriptive error body. No request should hang indefinitely — a 5 second query timeout is enforced.
- If the TTL expiry job fails to process a batch, it must retry up to 3 times with exponential backoff before logging the failure. Expired reservations must never silently remain active.
- Each session_id is rate limited to 10 reservation requests per minute. Exceeding the limit returns 429 Too Many Requests.
- CORS must explicitly whitelist the frontend origin only. All other origins are rejected.
- All user inputs (quantity, item ID, idempotency key) must be validated and sanitized before reaching the database. Invalid inputs return 422 Unprocessable Entity.
- All logs must be structured JSON with at minimum: timestamp, level, method, path, status, latency, session_id.
- Log levels: DEBUG in development, INFO in production, ERROR on all 5xx responses.
- A GET /health endpoint must be exposed returning 200 OK with database connectivity status. Used by Docker for container health checks.
- All configuration must be provided via environment variables with a .env.example file committed to the repository. No hardcoded credentials anywhere.
- Default ports:
  - Frontend: 3000
  - Backend: 8080
  - PostgreSQL: 5432
```

Una vez generado el plan, se lanzó la generación de tareas con verificación:

```
/speckit-tasks has to be ordered by id and dependencies, each task MUST include a verification step
```

Al ejecutarlo, noté que el agente decidió continuar con la implementación sin que yo se lo indicara explícitamente. También noté que los commits se realizaron por fases en lugar de por tarea, lo cual difería de las instrucciones iniciales. Decidí dejar que el agente continuara de esa manera, ya que corregirlo habría requerido investigar cómo las skills de la herramienta manejan ese comportamiento, regresar varios pasos y volver a intentarlo, lo que implicaría tiempo adicional.

---

## 7. Verificación y README

Una vez terminada la implementación, probé la aplicación y encontré varios errores: el usuario aparecía como desconectado, hacer doble clic en "reservar" generaba un error, entre otros. Para diagnosticarlos, le pedí al agente que se conectara vía MCP al navegador y revisara qué estaba ocurriendo.

Tras verificar que la aplicación funcionaba correctamente, le pedí al agente que generara el `README.md` con las especificaciones indicadas en el documento. Finalmente redacté este archivo de notas y se lo pasé al agente para que lo reescribiera con mejor formato y markdown.

---

## Oportunidades de mejora

Al ser mi primer contacto con la herramienta y con Spec-Driven Development, identifiqué algunas áreas que me gustaría explorar más a fondo:

- **Mayor participación en los requerimientos**: involucrarme más en la definición de los requerimientos funcionales y no funcionales desde el inicio.
- **Prototipado previo**: crear prototipos para evaluar tecnologías o soluciones antes de que el agente los implemente, ya que la herramienta actualmente solo pide los requerimientos no funcionales.
- **Seguimiento de decisiones**: cuando el agente ejecuta todo de forma autónoma se pierde parte del entendimiento del qué y el por qué. Me gustaría tomar más tiempo para revisar las decisiones que toma.
- **Clarificación contextualizada**: responder las ambigüedades del agente con mayor profundidad según el contexto real del proyecto.
- **Escalabilidad de la herramienta**: explorar cómo se comporta Spec-Driven Development en proyectos de mayor tamaño y complejidad.
- **Pruebas adicionales y MCPs**: investigar qué otros tipos de pruebas se pueden generar y qué MCPs se pueden conectar para ayudar al agente a resolver problemáticas.
- **Exploración general**: en general, seguir experimentando con la herramienta para aprovechar mejor su potencial.
