# Microcore Controller Service

[![Build](https://github.com/go-microcore/controller-service/actions/workflows/release.yaml/badge.svg)](https://github.com/go-microcore/controller-service/actions/workflows/release.yaml)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Docker Pulls](https://img.shields.io/docker/pulls/microcorelab/controller-service.svg)](https://hub.docker.com/r/microcorelab/controller-service)

> **⚠️ Release Candidate — Not Production Ready**
>
> This project is currently in Release Candidate (RC) status and is not yet recommended for production use. The core architecture and public APIs are established, but the project is still undergoing production hardening, including further testing, operational validation, and refinement of edge cases. The current release is intended for evaluation, development, experimentation, and early adoption. Production readiness is planned for a future stable release.

Controller Service provides shared domain logic and infrastructure for Microcore Controller services. It centralizes common components such as database migrations, persistence adapters, and reusable internal services, ensuring consistent implementation across Controller components without coupling them to each other.

## Features

- Shared domain logic
  - Reusable domain components for Controller services
  - Consistent business rules across Controller components
- Database
  - Shared database schema and migrations
  - Common persistence adapters
- Infrastructure
  - Reusable internal services and utilities
  - Shared infrastructure components
- Architecture
  - No network or transport-specific implementation
  - No dependency on Controller service implementations
  - Designed to be shared by Controller services

## Documentation

[https://microcore.dev/services/controller/service](https://microcore.dev/services/controller/service)

## License

This project is licensed under the terms of the [MIT License](LICENSE).

Copyright © 2026 Microcore