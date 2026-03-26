# TheCube CORE Go SDK

This repository is the home for the Go SDK used to integrate Go applications and services with TheCube CORE.

## Purpose

The planned role of this SDK is to provide a self-contained Go interface for:

- Connecting to the device-local TheCube CORE API
- Modeling requests and responses for supported CORE features
- Packaging deployable Go binaries for TheCube runtime deployment
- Supplying examples, tests, and reference implementation code for Go consumers

Planning documents currently describe TheCube CORE as exposing a device-local API through `TheCube.local` or `localhost`, typically on port `55280` or a Unix socket, while native Go applications package a binary and manifest metadata.

## Expected Scope

- API client library for local CORE services
- Manifest and packaging helpers for native Go applications
- Example applications and integration samples
- Automated tests and release tooling

## Proposed Layout

- `sdk/` or `pkg/` for reusable library code
- `cmd/` for example or utility entry points
- `examples/` for sample integrations and apps
- `tests/` for integration coverage where needed

## Runtime Notes

Current planning guidance for native Go apps assumes single-binary deployment and treats Go as a good fit for services, utilities, and network-heavy integrations.

## Status

This folder is currently an SDK scaffold. No public API is implemented yet.

## Shared Contract Docs

Cross-SDK transport, endpoint, auth, schema, reliability, and error docs live in `../docs/`.

The first-pass typed endpoint catalog for this SDK lives at `sdk/endpoint_catalog.go` and mirrors the shared discovery contract in `../docs/endpoint-catalog.json`.

## Initial Priorities

- Define the Go client surface for local CORE services
- Add manifest and packaging support for deployable binaries
- Add an example that exercises a real CORE endpoint
- Establish module, testing, and release conventions
