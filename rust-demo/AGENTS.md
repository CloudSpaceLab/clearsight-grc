# AGENTS.md — Full-Stack Application Engineering Instructions

## 1. Project Objective

Transform the existing completed HTML, CSS and Vanilla JavaScript frontend into a secure, production-ready, fully functional full-stack application backed by Rust and MySQL.

The existing frontend is the primary visual and functional source of truth.

The objective is backend implementation and frontend integration, not frontend framework migration or redesign.

## 2. Mandatory Technology Requirements

- Frontend: Existing HTML5, CSS3 and Vanilla JavaScript.
- Backend language: Rust.
- Preferred backend framework: Loco.rs, subject to verified MySQL compatibility.
- Approved fallback: Axum with SeaORM and Laravel-inspired application architecture.
- Database: MySQL 8.x.
- ORM: SeaORM with the appropriate MySQL driver.
- Database migrations: SeaORM migrations.
- API architecture: REST.
- API documentation: OpenAPI.
- Local infrastructure: Docker Compose.
- Browser testing: Playwright.
- Backend testing: Cargo test.
- Redis: Only where justified.

Do not introduce React, Next.js, Vue, Angular, Tailwind CSS or another frontend framework without explicit approval.

Do not substitute PostgreSQL or SQLite for MySQL.

## 3. Original Application Protection

- The original application is located in ../clearsight-v2.15/.
- Treat this directory as read-only.
- Never modify, delete or overwrite original files.
- Copy required frontend files into frontend/.
- Preserve original HTML structures, CSS classes, fonts, images, icons, colours, layouts, responsiveness and animations.
- Preserve existing interactions unless a change is required for backend integration or security.
- Do not redesign existing pages.
- Do not replace existing UI elements with generic templates.

## 4. Context and Token Management

- Never load the entire repository into context indiscriminately.
- Use file inventories, targeted searches and selective file reads.
- Use scripts to extract repetitive information from HTML, CSS and JavaScript.
- Read only source files relevant to the current implementation task.
- Do not read binary assets as text.
- Avoid dependency directories, generated files, build outputs and minified third-party libraries.
- Maintain concise persistent documentation.
- Reuse completed discovery documents.
- Do not repeat repository-wide discovery unnecessarily.
- Maintain a persistent implementation tracker.
- Record architectural decisions and unresolved questions.

## 5. Application Discovery

Identify every:

- Page and route.
- Functional module.
- Navigation item.
- Form and input field.
- Button and interactive control.
- Modal and dropdown.
- Table and filter.
- Chart and dashboard metric.
- Export and download operation.
- User role and permission.
- Business workflow.
- Validation rule.
- Mock data source.
- Existing API call.
- localStorage and sessionStorage dependency.
- Simulated backend operation.
- Existing test scenario.

Maintain a traceability matrix linking frontend functionality to backend requirements, database entities, API endpoints and tests.

Do not silently omit functionality.

## 6. Frontend Integration

- Retain Vanilla JavaScript.
- Use ES modules where appropriate.
- Implement a centralized API client.
- Use same-origin API requests where possible.
- Replace mock data with real backend responses.
- Replace simulated CRUD operations with persistent database operations.
- Replace browser-based business data storage with server-side persistence.
- Preserve legitimate browser-only preferences where appropriate.
- Implement loading, empty, error and success states using existing design conventions.
- Prevent duplicate form submissions.
- Implement appropriate client-side validation for usability.
- Never rely on client-side validation for security.
- Preserve responsive behaviour.
- Ensure all interactive elements are functional.
- Prevent XSS when rendering API-provided data.
- Do not inject untrusted HTML into the DOM.

## 7. Authentication Pages

The original frontend does not contain completed authentication pages.

Design and implement authentication pages using the existing application's design system.

Implement, where appropriate:

- Login.
- Registration or invitation acceptance.
- Forgot password.
- Reset password.
- Email verification.
- Account activation.
- Session-expired state.
- Access-denied page.
- Change password.
- Logout functionality.
- Multi-factor authentication where approved.

Reuse existing colours, typography, logos, buttons, input styles, cards, illustrations and spacing conventions.

Do not use unrelated authentication templates.

Determine whether public registration is appropriate before enabling it.

## 8. Authentication and Security

- Prefer secure server-side sessions with opaque session identifiers.
- Use HttpOnly, Secure and appropriate SameSite cookies.
- Implement CSRF protection for cookie-authenticated state-changing requests.
- Implement session expiration, rotation and revocation.
- Invalidate sessions appropriately after password changes and resets.
- Use Argon2id or another approved modern password hashing implementation.
- Never store plaintext passwords.
- Never store authentication credentials in localStorage.
- Implement login rate limiting.
- Prevent account enumeration.
- Implement secure password reset tokens with expiration and single-use enforcement.
- Validate and authorize every protected backend request.
- Enforce object-level authorization.
- Implement role-based access control where required.
- Apply secure HTTP headers.
- Implement appropriate input validation and output encoding.
- Protect against SQL injection, XSS, CSRF, IDOR and privilege escalation.
- Do not expose secrets, stack traces or sensitive data in API responses.
- Never hardcode production credentials.

## 9. Backend Architecture

Follow the selected framework's conventions while maintaining clear separation of concerns.

Organize responsibilities into:

- Routes.
- Controllers or handlers.
- Request and response DTOs.
- Services.
- Models and entities.
- Repositories where justified.
- Middleware.
- Validators.
- Authorization policies.
- Background workers.
- Configuration.
- Database migrations.
- Automated tests.

Controllers must not contain complex business logic.

Business rules must be enforced on the backend.

Use database transactions for multi-step operations requiring atomicity.

Use idempotency controls for operations where duplicate execution could cause harm.

Do not invent unresolved business requirements.

## 10. Database Requirements

- MySQL is mandatory.
- Verify actual database connectivity before feature implementation.
- Use version-controlled database migrations.
- Define appropriate primary keys and foreign keys.
- Enforce uniqueness and integrity constraints.
- Add indexes based on query requirements.
- Use appropriate data types.
- Use decimal types for monetary values where applicable.
- Store timestamps consistently in UTC.
- Implement development seeders.
- Keep development, testing and production databases separate.
- Never run destructive migrations against production automatically.
- Do not use production credentials or data for automated tests.
- Ensure data persists after application and container restarts.

## 11. API Requirements

- Use consistent versioned API routes.
- Define request and response schemas.
- Maintain OpenAPI documentation.
- Use appropriate HTTP status codes.
- Implement pagination, filtering, sorting and search where required.
- Return consistent validation errors.
- Enforce authorization independently of frontend visibility.
- Never return sensitive database fields unnecessarily.
- Keep API contracts synchronized with frontend integration.

## 12. Infrastructure

- Provide Docker Compose configuration.
- Provide a persistent MySQL volume.
- Configure database and application health checks.
- Provide environment variable templates.
- Use a non-root database application user.
- Do not expose MySQL publicly.
- Support local development and production configuration.
- Document database migrations and startup commands.
- Provide deployment, backup and recovery instructions.
- Use reproducible dependency versions.

## 13. Implementation Workflow

1. Discover and document the existing application.
2. Establish visual and behavioural baselines.
3. Verify Rust framework and MySQL compatibility.
4. Design system architecture and database schema.
5. Define API contracts and module specifications.
6. Initialize the backend and database infrastructure.
7. Implement authentication and authorization.
8. Implement frontend API integration infrastructure.
9. Implement each functional module as a complete vertical slice.
10. Run comprehensive application tests.
11. Perform security and production-readiness reviews.
12. Update documentation and implementation status.

## 14. Testing Requirements

- Preserve and inspect original test scripts.
- Create backend unit tests.
- Create MySQL-backed integration tests.
- Create API authorization tests.
- Create end-to-end browser tests.
- Create visual regression tests.
- Test successful and unsuccessful operations.
- Test invalid inputs.
- Test unauthorized access.
- Test cross-user and cross-tenant access where applicable.
- Test session expiration.
- Test persistence after application restarts.
- Test database transaction rollback where applicable.
- Test concurrency-sensitive operations.
- Test desktop, tablet and mobile layouts.

Do not report tests as passing unless they were actually executed successfully.

## 15. Definition of Done

A module is complete only when:

- Its original visual appearance is preserved.
- All intended interactions function correctly.
- Required backend endpoints are implemented.
- Data is persisted in MySQL.
- Authentication and authorization are enforced.
- Mock production behaviour has been removed.
- Relevant automated tests pass.
- API documentation is updated.
- The implementation tracker is updated.
- No unresolved critical defects remain.

## 16. Working Rules

- Do not introduce unnecessary dependencies.
- Do not rewrite working frontend code unnecessarily.
- Do not silently change the approved technology stack.
- Do not fabricate test results.
- Do not disable security controls to make tests pass.
- Do not mark placeholder implementations as complete.
- Do not commit or push changes without explicit authorization.
- Stop and document unresolved architectural or business-critical decisions.
- Continue routine implementation decisions within the approved scope.
- Report blockers, assumptions, changed files and verification results at the end of each phase.