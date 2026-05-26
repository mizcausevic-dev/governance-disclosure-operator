# Changelog

## v0.1.0 — 2026-05-25

- Initial release: Kubernetes operator that publishes Kinetic Gain governance documents (AEO / Agent Card / Tool Card / disclosure) to `/.well-known/` paths.
- `GovernanceDisclosure` CRD (group `governance.kineticgain.com/v1alpha1`) with validation (type enum, well-known-path pattern, JSON payload), status subresource, and printer columns.
- Reconciler (controller-runtime) renders an owned ConfigMap and reports `Validated` / `Published` conditions; invalid specs are rejected, not silently shipped.
- Pure `internal/render` core (cluster-free) plus fake-client reconciler tests — full `go test ./...` runs without a cluster.
- Helm chart (CRD, least-privilege RBAC, non-root manager Deployment), raw `config/` manifests, distroless Dockerfile.
- CI: `go vet` / `go test` / `go build` + `helm lint`. AGPL-3.0-or-later, Dependabot (gomod / actions / docker).
