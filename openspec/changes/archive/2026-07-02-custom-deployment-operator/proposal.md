## Why

Users currently must write and maintain Kubernetes Deployment manifests manually to run containerized workloads like nginx. A Custom Deployment Operator abstracts this away, allowing users to declare their desired state through a simple Custom Resource while the operator manages the underlying Deployment lifecycle, including graceful cleanup via finalizers.

## What Changes

- Introduce a new `CustomDeployment` CRD (v1alpha1) with `spec.image` (default: `nginx:latest`) and `spec.replicas` (default: `2`)
- Controller reconciles `CustomDeployment` resources by creating/managing a Kubernetes `Deployment` owned by the CR
- CR status exposes ready pod IPs and dynamic readiness conditions using `metav1.Condition`
- Finalizer ensures graceful cleanup of Deployment and Pods when CR is deleted
- Sample CR file in `config/samples/` with default values
- Structured logging following Kubernetes conventions for CR lifecycle events (created, changed, deleted, finalizer set/removed)

## Capabilities

### New Capabilities
- `custom-deployment`: Deploy and manage container workloads via a CustomDeployment CR that controls a Kubernetes Deployment with configurable image and replicas

### Modified Capabilities
<!-- None -->

## Impact

- **New files**: `api/v1alpha1/customdeployment_types.go`, `internal/controller/customdeployment_controller.go`, `config/samples/customdeployment_v1alpha1_customdeployment.yaml`
- **Generated files** (do not edit manually): `config/crd/bases/` CRD YAML, `config/rbac/role.yaml`, `**/zz_generated*.go`
- **Dependencies**: controller-runtime, controller-gen, kubebuilder CLI
- **No external image push required** per scope
