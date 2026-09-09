# Publication Guide

## Current State

`go-drmanhattan` is structured as a standalone Go module.

Current coordinates:

- module: `github.com/animalab-netizen/go-drmanhattan`
- package: `drmanhattan`
- version: `0.1.2`
- repository: `github.com/animalab-netizen/go-drmanhattan`

## Distribution Model

The package is intended for:

- direct Go module consumption through public Git hosting and semantic tags
- consumption by validation projects and backend examples
- installation without any private registry requirement

## Installation

```bash
go get github.com/animalab-netizen/go-drmanhattan
```

## Release Checklist

1. Run `go test ./...`
2. Update `CHANGELOG.md`
3. Confirm module path in `go.mod`
4. Commit release metadata
5. Create and push tag `v0.1.2`
6. Validate consumption from a clean consumer
