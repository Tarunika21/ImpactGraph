# ImpactGraph

**API contract comparison, downstream consumer impact analysis, and release risk assessment.**

ImpactGraph is a full-stack developer tool that helps engineering teams evaluate the consequences of API contract changes before releasing a new version of a service. It compares OpenAPI specifications, identifies breaking changes, matches those changes against registered consumer dependencies, calculates release risk, and saves the resulting analysis for future review.

[GitHub Actions](https://github.com/Tarunika21/ImpactGraph/actions) · [Reusable OpenAPI diff package](https://github.com/Tarunika21/ImpactGraph/tree/main/packages/openapi-diff)

## Why ImpactGraph?

A producer service can remove a response field or an endpoint without knowing which downstream applications rely on it. A contract comparison can identify the change, but that alone does not establish which consumers are affected.

ImpactGraph combines three questions in one workflow:

- **What changed?** Compare two API contracts and classify detected changes.
- **Who is affected?** Identify registered consumers that depend on the changed endpoint or field.
- **How risky is the release?** Calculate a release risk score and a recommendation, and retain the analysis as a report.

## Features

- Side-by-side JSON API specification editors and breaking-change detection.
- Consumer and endpoint/field dependency registration through REST APIs.
- Consumer impact analysis using registered dependencies, including reasons for each match.
- Spring Boot release risk assessment with a 0–100 score, severity, and recommendation.
- PostgreSQL persistence for API contracts, consumers, dependencies, and analysis reports.
- Searchable report history, expanded report details, and dashboard metrics.
- A separately maintained, reusable Go OpenAPI diff package.
- Automated tests, container integration checks, commit-SHA-tagged Docker images, and an AWS EC2 deployment.

## Application demo

The following example was verified against the application deployed on AWS EC2:

| Item | Example |
| --- | --- |
| Producer service | `user-service` |
| Version change | `1.0.0` → `2.0.0` |
| Endpoint | `GET /users/{id}` |
| Breaking change | Response field `name` removed |
| Registered consumer | `frontend-app` (Frontend Application) |
| Consumer dependency | `id`, `name`, `email` |

| Result | Before registering the consumer | After registering the consumer |
| --- | ---: | ---: |
| Breaking changes | 1 | 1 |
| Impacted consumer entries | 0 | 1 |
| Release risk score | 20/100 | 30/100 |
| Risk severity | MEDIUM | MEDIUM |

The change itself did not change between the two analyses. Registering the downstream dependency allowed ImpactGraph to identify the affected frontend application and include its impact in the release risk assessment.

### Dashboard

![ImpactGraph overview dashboard with saved analysis reports](docs/screenshots/04-dashboard.png)

### Contract comparison

![Side-by-side API specification editors](docs/screenshots/05-api-comparison.png)

![Comparison result identifying the removed response field as a breaking change](docs/screenshots/06-breaking-changes.png)

### Release risk assessment

![Release risk assessment showing a score of 30 out of 100](docs/screenshots/07-risk-assessment.png)

### Consumer impact and report history

![Consumer impact analysis identifying the affected frontend application](docs/screenshots/08-consumer-impact.png)

![Saved report history](docs/screenshots/09-report-history.png)

### Saved report details

![Persisted analysis showing the detected API change and affected frontend application](docs/screenshots/10-report-details.png)

## Technology stack

| Layer | Technology |
| --- | --- |
| Web application | React, TypeScript, Vite |
| Web serving and reverse proxy | Nginx |
| Core API | Go, standard library HTTP server, pgx |
| Contract comparison | Reusable Go module (`packages/openapi-diff`) |
| Risk analyzer | Java 21, Spring Boot, Maven, Actuator |
| Database | PostgreSQL 17 |
| Testing | Go testing, Vitest, React Testing Library, Maven tests, Docker integration checks |
| Containers | Docker, Docker Compose |
| Build and publishing automation | GitHub Actions, GitHub Container Registry (GHCR) |
| Cloud environment | AWS EC2, Ubuntu, encrypted EBS storage |

## System architecture

```mermaid
flowchart LR
    User["Developer / API owner"]
    subgraph Web["Web container"]
        Nginx["Nginx<br/>Static files and reverse proxy"]
        UI["React + TypeScript UI"]
    end
    subgraph API["Go API container"]
        Handlers["HTTP handlers"]
        Services["Comparison and impact services"]
        Diff["Reusable OpenAPI diff module"]
        Repos["PostgreSQL repositories"]
        Client["Risk analyzer HTTP client"]
    end
    Analyzer["Spring Boot analyzer<br/>Risk scoring API"]
    DB[("PostgreSQL 17<br/>Contracts, consumers, dependencies, reports")]
    Migration["One-time migration container"]
    User -->|Browser| Nginx
    Nginx -->|Serves| UI
    UI -->|Same-origin REST and health requests| Nginx
    Nginx -->|HTTP proxy| Handlers
    Handlers --> Services
    Services --> Diff
    Handlers --> Repos
    Repos --> DB
    Handlers --> Client
    Client -->|HTTP / JSON| Analyzer
    Migration -->|Applies initial schema| DB
```

The Go API orchestrates the workflow. The comparison engine is a Go module consumed by the API, not an independently deployed service. The Spring Boot analyzer is a separate HTTP service responsible for risk scoring. Nginx serves the frontend and forwards API requests to the Go service, so the browser uses a single origin.

### Analysis request flow

```mermaid
sequenceDiagram
    actor User
    participant Web as React / Nginx
    participant API as Go API
    participant Diff as OpenAPI diff package
    participant DB as PostgreSQL
    participant Risk as Spring Boot analyzer

    User->>Web: Enter service, versions and both specifications
    Web->>API: POST /api/v1/analyze
    API->>API: Validate request
    API->>Diff: Compare old and new contracts
    Diff-->>API: Changes and breaking-change count
    API->>DB: Load registered consumer dependencies
    DB-->>API: Consumers, endpoints and fields
    API->>API: Match breaking changes to dependencies
    API->>Risk: POST /api/v1/risk/analyze
    alt Valid risk assessment
        Risk-->>API: Score, severity and recommendation
    else Risk service unavailable or invalid response
        API->>API: Mark riskStatus as unavailable
    end
    API->>DB: Persist comparison, impact and risk result
    DB-->>API: Saved report ID
    API-->>Web: Analysis result and report ID
    Web-->>User: Display changes, impact and risk
```

Consumer matching uses the registered endpoint and field names, including nested-field prefix matching. Whole-endpoint changes can affect a consumer regardless of its field list. The analyzer receives counts of breaking and non-breaking changes and **distinct impacted consumer IDs**. If risk scoring is unavailable, comparison and consumer impact can still be saved, with the risk status explicitly marked unavailable.

## Database design

The logical data model derives from the Go repositories and models. The migration in `services/api/migrations/001_initial_schema.up.sql` is the source of truth for SQL types, indexes, and constraints.

```mermaid
erDiagram
    CONSUMERS ||--o{ CONSUMER_DEPENDENCIES : registers
    CONSUMERS {
        string id PK
        string name
        timestamp created_at
    }
    CONSUMER_DEPENDENCIES {
        int64 id PK
        string consumer_id FK
        string service_name
        string endpoint
        json fields
        timestamp created_at
    }
    API_CONTRACTS {
        int64 id PK
        string service_name
        string version
        json specification
        timestamp created_at
    }
    IMPACT_REPORTS {
        int64 id PK
        string service_name
        string old_version
        string new_version
        json result
        timestamp created_at
    }
```

| Table | Responsibility |
| --- | --- |
| `api_contracts` | Stores registered, versioned API specifications. |
| `consumers` | Stores identities and names of downstream applications. |
| `consumer_dependencies` | Associates a consumer with a producer service, endpoint, and dependent fields. |
| `impact_reports` | Stores a historical analysis result and its service/version metadata. |

A consumer can register multiple dependencies. Reports are historical snapshots; the analysis request supplies the old and new specifications directly and does not require both versions to be registered in the contract table. The service name connects the analysis to its dependency records logically.

## API reference

The following routes are exposed through the Go API. Local Docker Compose examples use `http://localhost:8080`.

| Method | Endpoint | Purpose |
| --- | --- | --- |
| GET | `/health` | Go API liveness response |
| POST | `/api/v1/compare` | Compare old and new API specifications |
| GET / POST | `/api/v1/contracts` | List or register API contract versions |
| GET / POST | `/api/v1/consumers` | List or register consumers |
| GET / POST | `/api/v1/dependencies` | List or register consumer dependencies |
| POST | `/api/v1/impact` | Analyze supplied changes and consumer definitions |
| POST | `/api/v1/impact/stored` | Analyze supplied changes against stored dependencies |
| POST | `/api/v1/analyze` | Compare, analyze impact, score risk, and save a report |
| GET | `/api/v1/reports` | List saved reports; optional `serviceName` query filter |
| GET | `/api/v1/reports/{id}` | Retrieve a saved report |

The internal Spring Boot service exposes `POST /api/v1/risk/analyze` and `GET /actuator/health`. It does not need to be exposed to the public internet.

## Repository structure

```text
ImpactGraph/
├── .github/workflows/ci.yml   # Test, integrate, publish
├── apps/web/                  # React + TypeScript web application
├── services/
│   ├── api/                   # Go HTTP API
│   │   ├── internal/
│   │   │   ├── clients/       # HTTP client for risk analyzer
│   │   │   ├── config/        # Service configuration
│   │   │   ├── database/      # PostgreSQL connection
│   │   │   ├── handlers/      # HTTP endpoints
│   │   │   ├── models/        # Request, domain and response types
│   │   │   ├── repositories/  # Database access
│   │   │   └── services/      # Comparison and impact logic
│   │   ├── migrations/        # Database schema
│   │   └── main.go
│   └── analyzer/              # Java / Spring Boot risk service
├── packages/openapi-diff/       # Reusable Go comparison module
├── infrastructure/            # Supporting infrastructure configuration
├── samples/                   # Example API request payloads
├── docs/screenshots/          # Application and deployment screenshots
├── compose.yaml               # Build locally from source
└── compose.prod.yaml          # Run versioned registry images
```

## Run locally with Docker

Prerequisites: Git, Docker Engine or Docker Desktop with Docker Compose, and an available local port 8080.

Clone the repository:

```bash
git clone https://github.com/Tarunika21/ImpactGraph.git
cd ImpactGraph
```

Set a password for the local development database. The example below is only for a disposable local development environment; reuse the same password with that database volume.

Windows Command Prompt:

```bat
set POSTGRES_PASSWORD=impactgraph_local_dev_only
docker compose config --quiet
docker compose up --build -d
docker compose ps -a
```

Linux/macOS shell equivalent:

```bash
export POSTGRES_PASSWORD=impactgraph_local_dev_only
docker compose config --quiet
docker compose up --build -d
docker compose ps -a
```

Open **http://localhost:8080** and check **http://localhost:8080/health**.

The application runs four long-lived services (web, API, analyzer and database). The migration container should finish successfully and may appear as `Exited (0)`; this is expected.

### Try consumer impact analysis

From the repository root, register the supplied sample consumer and dependency in a fresh database:

```bash
curl -X POST http://localhost:8080/api/v1/consumers -H "Content-Type: application/json" --data-binary "@samples/consumer-request.json"
curl -X POST http://localhost:8080/api/v1/dependencies -H "Content-Type: application/json" --data-binary "@samples/dependency-request.json"
```

If a sample was previously registered, a duplicate request may return HTTP 409. Inspect existing entries with the corresponding GET endpoints instead of repeatedly registering them.

In the web application, open **Consumer Impact**, use the preloaded `user-service` example, and select **Run Impact Analysis**. The saved result should be accessible from **Report History**. The sample dependency is what enables the example to identify the frontend application as an impacted consumer.

Stop the local stack when finished:

```bash
docker compose down
```

The named database volume is retained by default. Do not remove volumes unless the stored data is intentionally being discarded.

## Testing and CI/CD

The CI workflow runs on pushes and pull requests targeting `main` and supports manual invocation. Publishing runs only for a push or manual invocation on `main` after all verification jobs succeed.

```mermaid
flowchart TD
    Trigger["Push / pull request / manual workflow"]
    Trigger --> Go["Go API<br/>Tests + database integration + build"]
    Trigger --> React["React web<br/>Tests + lint + build"]
    Trigger --> Diff["OpenAPI diff module<br/>Tests + coverage + vet + build"]
    Trigger --> Java["Spring Boot analyzer<br/>Maven verify"]
    Go --> Integration
    React --> Integration
    Diff --> Integration
    Java --> Integration
    Integration["Docker integration<br/>Health checks, risk analysis, report persistence"]
    Integration --> Main{"Push or manual run on main?"}
    Main -->|Yes| Publish["Build and publish linux/amd64 images"]
    Main -->|No| End["Verification complete"]
    Publish --> GHCR["GitHub Container Registry<br/>sha-commit images"]
    GHCR --> Deploy["Manual EC2 deployment<br/>Pull and run selected image tag"]
```

The Docker integration job starts the entire stack, checks Go and Spring Boot health, submits an analysis, validates the risk result, and retrieves the saved report to verify persistence. The pipeline then publishes three images:

- `ghcr.io/tarunika21/impactgraph-api:sha-<commit>`
- `ghcr.io/tarunika21/impactgraph-analyzer:sha-<commit>`
- `ghcr.io/tarunika21/impactgraph-web:sha-<commit>`

Commit-SHA tags make it possible to select the same source revision for each service and to redeploy an earlier published revision. Image publication is automated; deployment to EC2 is currently manual, not an automatic deployment on every push.

### Component verification

Run in the indicated directories after installing the relevant language toolchain and dependencies:

| Directory | Commands |
| --- | --- |
| `services/api` | `go mod verify`, `go test ./...`, `go build .` |
| `apps/web` | `npm ci`, `npm run test`, `npm run lint`, `npm run build` |
| `packages/openapi-diff` | `go test ./...`, `go test -cover ./...`, `go vet ./...` |
| `services/analyzer` | `mvn -B -ntp verify` |

Use the Go versions specified by the relevant `go.mod` files, Node.js 22 (as configured in CI), and Java 21. The CI backend job creates a dedicated PostgreSQL test database, applies the schema, and supplies `TEST_DATABASE_URL` for database integration tests. Follow the same isolation locally rather than pointing tests at a real deployment database.

## AWS deployment

ImpactGraph was deployed and verified on an Ubuntu EC2 `t3.micro` instance using an encrypted 20 GiB EBS volume, Docker Compose, GitHub Container Registry images, and a 2 GiB swap file. This was a small, private demonstration deployment, not a publicly available or load-tested production service.

```mermaid
flowchart LR
    Dev["Local developer / browser"]
    GitHub["GitHub repository"]
    Actions["GitHub Actions"]
    GHCR["GHCR<br/>Versioned images"]
    Dev -->|Git push| GitHub
    GitHub --> Actions
    Actions -->|Build and publish| GHCR
    subgraph EC2["AWS EC2 - Ubuntu"]
        Loopback["127.0.0.1:8088"]
        subgraph Docker["Docker Compose private network"]
            Web["Nginx + React<br/>80"]
            API["Go API<br/>8081"]
            Analyzer["Spring Boot<br/>8082"]
            DB[("PostgreSQL<br/>5432")]
            Migration["One-time schema migration"]
        end
        EBS[("Encrypted EBS<br/>Persistent Docker volume")]
        Loopback --> Web
        Web --> API
        API --> Analyzer
        API --> DB
        Migration --> DB
        DB --> EBS
    end
    Dev -->|SSH tunnel: local 18088 to server 8088| Loopback
    EC2 -.->|Pull selected release images| GHCR
```

The application was accessed through an SSH tunnel. The web container was bound to the server loopback address, and PostgreSQL, the Go API, and the analyzer were not published as independent public host ports.

### Deployment commands

On the EC2 host, from the cloned repository, use a private environment file containing the full, successfully published image tag, a secure database password, and `WEB_PORT=8088`. Keep that file outside the repository, restricted to the deployment user. Retain the existing database password for an already initialized volume. After provisioning it and setting `IMAGE_TAG` to the desired published release:

```bash
cd ~/ImpactGraph
sudo docker compose -p impactgraph-prod --env-file ~/impactgraph-prod.env -f compose.prod.yaml config --quiet
sudo docker compose -p impactgraph-prod --env-file ~/impactgraph-prod.env -f compose.prod.yaml pull
sudo docker compose -p impactgraph-prod --env-file ~/impactgraph-prod.env -f compose.prod.yaml up -d --no-build
sudo docker compose -p impactgraph-prod --env-file ~/impactgraph-prod.env -f compose.prod.yaml ps -a
curl -I http://127.0.0.1:8088/
```

From the local computer, establish a tunnel using the current EC2 public DNS name or IP and the private SSH key:

```bash
ssh -N -L 18088:127.0.0.1:8088 -i /path/to/ssh-key.pem ubuntu@EC2_PUBLIC_ADDRESS
```

Then open `http://localhost:18088` in a local browser. Replace the placeholders with local values; never commit a private key, environment file, database password, or infrastructure credentials.

### Deployment evidence

![AWS EC2 instance running with status checks passed](docs/screenshots/01-aws-ec2.png)

![Docker containers running, including healthy database and analyzer and successful migration](docs/screenshots/02-docker-containers.png)

![Server verification showing Docker resource usage, swap, and HTTP 200 response](docs/screenshots/03-server-verification.png)

The AWS verification included EC2 status checks, health/readiness of the services, an HTTP 200 response from Nginx, API contract comparison, consumer impact analysis, risk scoring, and persisted report retrieval. The instance can remain stopped when not needed; the screenshots document the completed private deployment.

The application screenshots show the previously verified AWS deployment, before the dashboard refresh and build-label corrections.

## Engineering decisions

- **Reusable comparison logic:** The diff module separates change detection from HTTP, database, and frontend concerns.
- **Separate risk service:** Go manages the analysis workflow while a focused Java service provides release risk scoring behind a small HTTP interface.
- **Registered dependencies:** Consumers explicitly declare the endpoints and fields they use, making impact explanations traceable to concrete contract changes.
- **Graceful degradation:** If the risk service fails, valid comparison and impact results are not discarded.
- **Persistent reports:** Stored analysis results support review and comparison without rerunning earlier analyses.
- **Build once, deploy a selected revision:** Versioned registry images avoid building the application from source on the EC2 instance.

## Scope and future improvements

ImpactGraph is an engineering portfolio project. The current comparison engine implements selected OpenAPI compatibility rules rather than claiming exhaustive support for the entire specification. Consumer dependencies are registered explicitly rather than automatically discovered from live service traffic. Risk scoring is rule-based and is a release decision aid, not a guarantee of compatibility.

Potential extensions include authentication and authorization, automatic consumer discovery, richer dependency graph visualization, more OpenAPI rules, pull-request release checks, monitoring and backups, and secure public hosting with HTTPS. The demonstrated EC2 deployment is private; these improvements are not presented as already implemented.

## Engineering Documentation

The complete 250-page engineering handbook covers
system architecture, implementation, database design,
API contracts, testing, CI/CD, Docker, AWS deployment,
troubleshooting, and engineering decisions.

[Download the Complete Engineering Handbook](docs/ImpactGraph_Complete_Engineering_Handbook.docx)

## Author

**Tarunika V** — Full-stack software engineer

[GitHub](https://github.com/Tarunika21) · [Portfolio](https://tarunika.vercel.app/)
