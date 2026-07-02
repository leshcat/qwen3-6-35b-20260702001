# Custom Deployment Operator

## Pre-Work Checklist (BLOCKING)

Do NOT proceed to artifact creation until ALL items below are checked off
with actual output evidence. The agent MUST pause and show the summary
before any `openspec` or file creation commands.

- [ ] Read `@AGENTS.md`
- [ ] `webfetch https://www.redhat.com/en/blog/kubernetes-operators-best-practices`
- [ ] `webfetch https://book.kubebuilder.io/reference/good-practices.html`
- [ ] `webfetch https://github.com/kubernetes/community/blob/main/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties`

### Required Summary (output this BEFORE creating any artifacts)

Paste a 3-5 bullet summary of key patterns found:
- Idempotent reconciliation patterns
- Status conditions and observedGeneration conventions
- Owner reference and controller-runtime patterns
- Kubebuilder markers and RBAC conventions
- Kubernetes logging message style guidelines

Only after this summary is visible should you run `openspec new change`
or create any artifact files.

## Background

Operator creates k8s pods via a Kubernetes Deployment, managed through a Custom Resource.

## Business Value

- **Simplicity**: Users deploy nginx by creating a CR instead of writing Deployment manifests.

## Bootstrap

Commands already executed:
- `kubebuilder init --domain ldhq.io --repo ldhq.io/operator`

## Scope In

CR User can set:
- `image` with tag (default: `nginx:latest`)
- `replicas` count (default: `2`)

Status must show:
- Pod IPs from ready pods
- Status updates dynamically as pods come and go

Architecture:
- Pods are created and controlled by a Kubernetes Deployment
- Deployment is owned by the CR (owner reference)
- Sample CR file in `config/samples/` must be created/updated
- Finalizer must be present on the CR for graceful cleanup

Logging requirements (structured, following K8s conventions):
- CR created / changed / deleted events
- Finalizer set / removed events

Boilerplate:
- Run `make lint-fix` and `make test` after code changes
- Install CRDs with `make install`
- Run operator locally with `make run`

## Scope Out

- Do NOT create or push an operator container image

## Testing Strategy

Execute these tests in order after implementation:

- Deploy operator with `make run` (ensure its in background so you can continue tests)
- Deploy sample CR with default values via `kubectl apply`
- Scale replicas up (e.g., to 5) - verify CR status pod IP list grows
- Scale replicas down (e.g., to 1) - verify CR status pod IP list shrinks
- Scale replicas to 0 - verify CR status pod IP list is empty
- Scale replicas back to default (2) - verify CR status pod IP list is populated
- Delete the CR - verify Deployment, Pods, and Finalizer are all removed
- Test concurrent modifications: run `kubectl edit` on the CR while the operator is reconciling to verify conflict error handling and graceful requeue
- Run built-in e2e tests
- Stop the operator after all tests pass
