## Context

The project has been initialized with `kubebuilder init --domain ldhq.io --repo ldhq.io/operator`. The scaffolded project includes `cmd/main.go` with a manager setup, standard kubebuilder imports, metrics/webhook configuration, and health probes. No APIs or controllers exist yet. The goal is to add a single CRD and controller that manages Kubernetes Deployments on behalf of a CustomDeployment CR.

## Goals / Non-Goals

**Goals:**
- Define and scaffold a `CustomDeployment` CRD under `api/v1alpha1` with `image` and `replicas` spec fields
- Implement a reconciler that creates/updates a Kubernetes Deployment owned by the CR
- Report pod IPs and `Ready` conditions in CR status via the `/status` subresource
- Implement a finalizer for graceful cleanup of owned resources on CR deletion
- Add a sample CR in `config/samples/`
- Follow all Kubebuilder and Kubernetes API conventions (idempotent reconciliation, status conditions, owner references, structured logging)

**Non-Goals:**
- Building and pushing a container image for the operator
- Webhooks (validation/defaulting) — syntactic validation via CRD OpenAPI markers is sufficient
- Multi-version API support (no conversion webhook)
- Watching external resources beyond the CR and its owned Deployment/Pods

## Decisions

### Decision 1: Use `kubebuilder create api` with deploy-image plugin as reference
**Choice:** Scaffold the API with `kubebuilder create api --group ldhq.io --version v1alpha1 --kind CustomDeployment`, then implement the controller manually (not via deploy-image plugin, since deploy-image targets container images as operands, not Deployments).

**Rationale:** The deploy-image plugin scaffolds code for deploying a container directly as a Pod spec. Our use case requires managing a `Deployment` resource with owner references, which the plugin does not provide. Manual implementation gives full control over the reconciliation logic while using kubebuilder for CRD/RBAC scaffolding.

**Alternatives considered:**
- Using deploy-image plugin and modifying heavily — rejected due to architectural mismatch
- Writing all files manually — rejected because kubebuilder markers generate CRDs, RBAC, and DeepCopy methods automatically

### Decision 2: Status subresource with `metav1.Condition`
**Choice:** Use `+kubebuilder:subresource:status` marker and `metav1.Condition` list for the `Ready` condition. Pod IPs stored as a `[]string` in status.

**Rationale:** The Kubernetes API conventions mandate `metav1.Condition` for status reporting. The `/status` subresource avoids triggering reconciliation on status writes (since `status` updates do not increment `metadata.generation`). This is critical to prevent infinite reconcile loops.

**Alternatives considered:**
- Custom status string field — rejected because it does not follow K8s conventions and cannot be used with the status subresource properly
- Phase enum — rejected per K8s API conventions (deprecated pattern, breaks backward compatibility)

### Decision 3: Finalizer pattern with deletion timestamp check
**Choice:** Add finalizer `customdeployment.ldhq.io/finalizer` during initialization. On each reconcile, check `deletionTimestamp != nil` to detect CR deletion. Delete owned Deployment, then wait for it to be fully garbage-collected before removing the finalizer.

**Rationale:** This is the standard kubebuilder finalizer pattern. Checking `deletionTimestamp` is the idiomatic way to detect graceful deletion in controller-runtime. The finalizer is only removed after the Deployment no longer exists, ensuring clean teardown.

**Alternatives considered:**
- Deleting Deployment in the finalizer cleanup and immediately removing finalizer — rejected because pods may still be terminating; better to wait for Deployment to be fully gone
- Using owner reference cascade delete without finalizer — rejected because we need to log cleanup events and ensure deterministic ordering

### Decision 4: Watch Deployment with `.Owns()`
**Choice:** Use `.Owns(&appsv1.Deployment{})` in the controller builder to automatically requeue the owning CustomDeployment when the Deployment changes.

**Rationale:** `.Owns()` automatically sets up a watch with `EnqueueRequestForOwner`, which requeues the parent CR when owned resources change. This ensures the controller reacts to Deployment status changes (pods coming up/down) without manual event handling.

**Alternatives considered:**
- Manual `Watches()` with custom predicate — rejected because `.Owns()` is simpler and handles owner requeuing correctly
- `RequeueAfter` polling — rejected because it is less responsive and wastes reconciliation cycles

### Decision 5: Group/version = `ldhq.io/v1alpha1`
**Choice:** Use `ldhq.io` as the API group and `v1alpha1` as the version, matching the project's `--domain` and `--repo` flags from `kubebuilder init`.

**Rationale:** Consistent with the project initialization. `v1alpha1` is appropriate for a new CRD that is still evolving.

## Risks / Trade-offs

| Risk | Mitigation |
|------|------------|
| Status update conflicts during concurrent edits | Re-fetch CR before status update; return error for retry (controller-runtime handles requeue) |
| Finalizer cleanup stuck if Deployment delete fails | Use `Delete(ctx, deployment, client.PropagationPolicy(...))` with foreground cascading; log error and requeue |
| Pod IP list grows unbounded for very large deployments | Pod IPs are derived from current ready pods only (bounded by replicas); no historical tracking |
| Image pull failures not surfaced to user | `Ready` condition set to `False` with reason `ImagePullBackOff` or `ContainersNotReady`; message includes pod status details |
| CR spec with invalid image format accepted by CRD | OpenAPI validation marker on `image` field with regex pattern for valid container image references |

## Open Questions

1. Should the Deployment use a specific pod template label selector, or derive it from the CR name? (Decision: derive from CR name for uniqueness — e.g., `<cr-name>-deployment`)
2. Should the operator support additional Deployment spec fields (e.g., strategy, labels, annotations)? (Decision: out of scope for v1; extensible later)
3. Should the sample CR use a specific image tag (e.g., `nginx:1.27`) instead of `latest` for reproducibility? (Decision: use `nginx:latest` as specified in requirements)
