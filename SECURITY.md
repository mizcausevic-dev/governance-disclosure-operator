# Security Policy

`governance-disclosure-operator` is a Kubernetes controller. It reconciles
`GovernanceDisclosure` resources into `ConfigMap` objects within the cluster it
runs in. It makes no outbound network calls and serves no public endpoint other
than the manager's metrics (`:8080`) and health (`:8081`) probes.

Operational notes:

- The bundled RBAC is least-privilege: it grants the manager access only to
  `governancedisclosures` (+ status/finalizers) and `configmaps` (+ events).
- The container runs as non-root, read-only root filesystem, no privilege
  escalation, all capabilities dropped (see chart `values.yaml`).
- Rendered ConfigMaps contain whatever JSON you place in `spec.payload`. Do not
  put secrets in a GovernanceDisclosure — disclosures are meant to be public.

## Supported versions

Only the latest tagged release is supported.

## Reporting a vulnerability

Please use GitHub Security Advisories for private disclosure:

- [Open a security advisory](https://github.com/mizcausevic-dev/governance-disclosure-operator/security/advisories/new)

Do not file public issues for security reports.
