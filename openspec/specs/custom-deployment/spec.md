## Purpose

Define the requirements for the CustomDeployment operator, which manages Kubernetes Deployments via a CustomResourceDefinition (CRD).

## Requirements

### Requirement: CustomDeployment CR defines image and replicas
The CustomDeployment CRD SHALL expose `spec.image` (string, default `nginx:latest`) and `spec.replicas` (integer, default `2`) fields. The CRD SHALL be namespaced and expose a `Ready` condition in status.

#### Scenario: Default CR values
- **WHEN** a CustomDeployment CR is created without specifying image or replicas
- **THEN** the controller uses `nginx:latest` as the image and `2` as the replica count

#### Scenario: Custom image and replicas
- **WHEN** a CustomDeployment CR is created with `spec.image: redis:7-alpine` and `spec.replicas: 3`
- **THEN** the controller creates a Deployment with the specified image and replica count

### Requirement: Controller creates and manages Deployment
The controller SHALL create a Kubernetes Deployment owned by the CustomDeployment CR with an owner reference. The Deployment SHALL use the image and replicas from the CR spec. The controller SHALL update the Deployment when the CR spec changes.

#### Scenario: Deployment created on CR creation
- **WHEN** a CustomDeployment CR is applied to the cluster
- **THEN** a Deployment with the matching image and replicas is created and owned by the CR

#### Scenario: Deployment updated on spec change
- **WHEN** the `spec.replicas` field is changed on an existing CustomDeployment CR
- **THEN** the controller updates the owned Deployment to match the new replica count

#### Scenario: Deployment image updated on spec change
- **WHEN** the `spec.image` field is changed on an existing CustomDeployment CR
- **THEN** the controller updates the owned Deployment container image to match

### Requirement: CR status reports pod IPs and conditions
The CustomDeployment status SHALL expose a `conditions` list using `metav1.Condition` with a `Ready` condition. The status SHALL also expose a list of ready pod IPs. Status updates SHALL use the `/status` subresource to avoid triggering reconciliation loops.

#### Scenario: Ready condition set when pods are running
- **WHEN** the owned Deployment has all replicas running and ready
- **THEN** the `Ready` condition is set to `True` and pod IPs are listed in status

#### Scenario: Ready condition false when pods are not ready
- **WHEN** the owned Deployment has fewer ready replicas than desired
- **THEN** the `Ready` condition is set to `False` with an appropriate reason

#### Scenario: Ready condition unknown when no deployment exists
- **WHEN** the CustomDeployment CR has no owned Deployment yet
- **THEN** the `Ready` condition is set to `Unknown`

#### Scenario: Pod IPs reflect current ready pods
- **WHEN** pods scale up or down
- **THEN** the status pod IP list grows or shrinks to match ready pods

### Requirement: Finalizer ensures graceful cleanup
The CustomDeployment CR SHALL have a finalizer that prevents deletion until the owned Deployment and its Pods are cleaned up. The finalizer SHALL be removed after successful cleanup.

#### Scenario: Finalizer added on CR creation
- **WHEN** a CustomDeployment CR is created
- **THEN** the controller adds its managed finalizer to the CR

#### Scenario: CR deletion triggers cleanup
- **WHEN** a CustomDeployment CR is deleted
- **THEN** the controller deletes the owned Deployment and waits for all Pods to terminate before removing the finalizer

#### Scenario: Finalizer removed after cleanup
- **WHEN** the owned Deployment and all Pods are terminated
- **THEN** the controller removes its finalizer and the CR is fully deleted

### Requirement: Structured logging follows Kubernetes conventions
All controller log messages SHALL follow Kubernetes logging message style guidelines: start with a capital letter, no period at the end, active voice, past tense, specify object type, and use structured key-value pairs.

#### Scenario: CR created event logged
- **WHEN** a CustomDeployment CR is reconciled for the first time
- **THEN** the controller logs a message starting with a capital letter, past tense, specifying "CustomDeployment" as the object type, with structured key-value pairs

#### Scenario: Finalizer events logged
- **WHEN** a finalizer is added or removed from a CustomDeployment CR
- **THEN** the controller logs the event with the CR name and namespace as structured key-value pairs
