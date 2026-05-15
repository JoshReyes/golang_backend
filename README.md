# Golang Backend Service

## Overview

This backend service is meant to be used with the front end repository I made at https://github.com/JoshReyes/flutter_ui.

This project was based on a template found here: https://github.com/LAA-Software-Engineering/golang-rest-api-template. The original readme file can be found at `OLD-README.md`.

This is a simple service meant to handle viewing a list of books and adding to it.

## Features

- RESTful API endpoints for CRUD operations.
- JWT Authentication.
- Rate Limiting.
- Swagger Documentation.
- PostgreSQL database integration using GORM.
- Redis cache (book list invalidation bumps a generation counter; no Redis KEYS on the keyspace).
- MongoDB for logging storage.
- Dockerized application for easy setup and deployment.

## Using this Service

### Prerequisites

- Go 1.25.10 or newer (see `go.mod`; aligns CI and Docker with `govulncheck` / patched stdlib)
- Docker
- Docker Compose
- Makefile

### Startup Instructions

1. Copy the `.env.example` file into `.env`. For the sake of this demonstration, you can use the following values:

```
POSTGRES_PASSWORD=password
JWT_SECRET_KEY=otNkjiEUGjPfO1tIrJ7+sO2GknyP4I/OB79C1AAVEZg=
API_SECRET_KEY=EnKWUPUVtRSPKm0qBzfqbfXYE4lMA+ZBWlZUe13CH14=
```

2. Run `make build-docker`

3. Run `make up`

## To Do / Room for Improvement

- Initialize database with 1 user and 10 books to more easily test features of the app, even on a new machine.

- Methods related to users should ideally be split off into their own microservice.

- Implement refresh tokens.
