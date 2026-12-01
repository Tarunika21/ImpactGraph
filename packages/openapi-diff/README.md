
# ImpactGraph OpenAPI Diff

[![Go Reference](https://pkg.go.dev/badge/github.com/Tarunika21/ImpactGraph/packages/openapi-diff.svg)](https://pkg.go.dev/github.com/Tarunika21/ImpactGraph/packages/openapi-diff)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![ImpactGraph CI](https://github.com/Tarunika21/ImpactGraph/actions/workflows/ci.yml/badge.svg)](https://github.com/Tarunika21/ImpactGraph/actions/workflows/ci.yml)

A lightweight, reusable Go library for detecting breaking and non-breaking changes between API specifications.

Originally developed as the core comparison engine of ImpactGraph, an API contract comparison and consumer impact analysis platform.

## Features

- Endpoint addition and removal detection
- Response field addition and removal detection
- Schema type change detection
- Required response field change detection
- API parameter comparison
- HTTP response status code comparison
- Nested object and array comparison
- Local schema reference resolution
- Circular and missing reference error handling
- Deterministic comparison results
- Breaking change classification
- No external runtime dependencies

## Installation

```bash
go get github.com/Tarunika21/ImpactGraph/packages/openapi-diff@v0.1.0
```

## Quick Start

```go
package main

import (
    "encoding/json"
    "fmt"
    "log"

    openapidiff "github.com/Tarunika21/ImpactGraph/packages/openapi-diff"
)

func main() {
    oldJSON := `{
        "paths": {
            "/users": {
                "get": {
                    "responses": {
                        "200": {
                            "content": {
                                "application/json": {
                                    "schema": {
                                        "type": "object",
                                        "properties": {
                                            "id": {"type": "integer"},
                                            "name": {"type": "string"}
                                        }
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }
    }`

    newJSON := `{
        "paths": {
            "/users": {
                "get": {
                    "responses": {
                        "200": {
                            "content": {
                                "application/json": {
                                    "schema": {
                                        "type": "object",
                                        "properties": {
                                            "id": {"type": "integer"},
                                            "fullName": {"type": "string"}
                                        }
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }
    }`

    var oldSpec, newSpec openapidiff.OpenAPISpec

    if err := json.Unmarshal([]byte(oldJSON), &oldSpec); err != nil {
        log.Fatal(err)
    }

    if err := json.Unmarshal([]byte(newJSON), &newSpec); err != nil {
        log.Fatal(err)
    }

    result, err := openapidiff.Compare(oldSpec, newSpec)
    if err != nil {
        log.Fatal(err)
    }

    output, err := json.MarshalIndent(result, "", "  ")
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(string(output))
}
```

## Example Output

```json
{
  "changes": [
    {
      "type": "FIELD_ADDED",
      "endpoint": "GET /users",
      "field": "fullName",
      "breaking": false
    },
    {
      "type": "FIELD_REMOVED",
      "endpoint": "GET /users",
      "field": "name",
      "breaking": true
    }
  ],
  "totalChanges": 2,
  "breakingCount": 1
}
```

## Public API

### Compare

```go
func Compare(
    oldSpec OpenAPISpec,
    newSpec OpenAPISpec,
) (ComparisonResponse, error)
```

Compares two API specifications and returns detected changes, total change count and breaking change count.

An error is returned when a schema reference cannot be resolved.

## Use Cases

- API backward compatibility validation
- CI/CD contract validation
- Microservice API governance
- API version comparison
- Developer tooling
- Consumer impact analysis systems

## Architecture

The library is independent of the ImpactGraph application.

It does not require:

- PostgreSQL
- Docker
- HTTP servers
- Frontend applications
- Cloud infrastructure

## Current Limitations

This package implements a selected subset of OpenAPI comparison functionality.

Response body comparison currently focuses on HTTP 200 responses with application/json content.

Full OpenAPI validation, external references, request body comparison, YAML parsing and advanced schema composition are outside the current implementation.

## Development

```bash
go test ./...
go test -cover ./...
go vet ./...
```

## Project

ImpactGraph:
https://github.com/Tarunika21/ImpactGraph

## License

This package is licensed under the [MIT License](LICENSE).

Copyright (c) 2026 Tarunika V.
