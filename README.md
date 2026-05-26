# governance-disclosure-operator

A Kubernetes operator that publishes **Kinetic Gain governance documents** — AEO docs, Agent Cards, Tool Cards, and generic disclosures — to `/.well-known/` paths, declaratively. You write a `GovernanceDisclosure` custom resource; the operator validates it and renders a `ConfigMap` your static server or ingress can serve at the declared well-known path.

The cloud-native control-plane lane of the [Kinetic Gain](https://suite.kineticgain.com) portfolio: the same `/.well-known/` distribution pattern the [Protocol Suite](https://github.com/mizcausevic-dev/kinetic-gain-protocol-suite) defines, made a first-class Kubernetes resource.

## Why

Governance disclosures are just JSON served at a well-known URL — but in a cluster that means someone hand-maintaining ConfigMaps, ingress paths, and validation. This operator makes the disclosure the desired state: declare *what* document goes at *which* path, and the controller keeps a validated ConfigMap in sync, reporting status. Invalid specs (wrong type, bad path, malformed JSON) are rejected with a clear `Validated=False` condition instead of silently shipping a broken disclosure.

## Custom resource

```yaml
apiVersion: governance.kineticgain.com/v1alpha1
kind: GovernanceDisclosure
metadata:
  name: acme-agent-card
spec:
  type: agent-card            # aeo | agent-card | tool-card | disclosure
  wellKnownPath: /.well-known/agent-card.json
  payload: |
    { "name": "acme-support-agent", "version": "1.0.0" }
```

The controller renders a ConfigMap (named after the resource) whose data keys the payload under the path's filename, labels it `governance.kineticgain.com/type`, owns it (garbage-collected with the CR), and sets `status.valid`, `status.publishedConfigMap`, and `Validated` / `Published` conditions.

## Install

```bash
helm install gov-disc charts/governance-disclosure-operator
kubectl apply -f config/samples/sample.yaml
kubectl get govdisc
```

The chart installs the CRD (`crds/`), a least-privilege ClusterRole/binding, a non-root ServiceAccount, and the manager Deployment. Build the image with the included multi-stage `Dockerfile` (distroless, non-root) and set `image.repository`/`image.tag`.

## Architecture

- `api/v1alpha1` — the `GovernanceDisclosure` CRD types.
- `internal/render` — **pure, cluster-free** validation + desired-ConfigMap logic (the unit-tested core).
- `internal/controller` — the controller-runtime reconciler wiring `render` into create-or-update + status.
- `cmd` — the manager entrypoint.

Tests run with no cluster: the render logic is unit-tested directly, and the reconciler is tested end-to-end with controller-runtime's fake client (publish, invalid-spec, and not-found paths). `go test ./...` is the full gate.

## License

AGPL-3.0-or-later — see [LICENSE](LICENSE).
