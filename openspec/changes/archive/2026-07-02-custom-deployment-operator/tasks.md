## 1. Scaffold API and Controller

- [x] 1.1 Run `kubebuilder create api --group ldhq.io --version v1alpha1 --kind CustomDeployment` to scaffold the CRD types and controller
- [x] 1.2 Define `CustomDeploymentSpec` with `Image` (string, default `nginx:latest`) and `Replicas` (int32, default `2`) fields, including kubebuilder validation markers
- [x] 1.3 Define `CustomDeploymentStatus` with `Conditions` ([]metav1.Condition) and `PodIPs` ([]string) fields, including list/patch markers
- [x] 1.4 Add kubebuilder markers: `+kubebuilder:object:root`, `+kubebuilder:subresource:status`, `+kubebuilder:resource:scope=Namespaced`, `+kubebuilder:printcolumn`
- [x] 1.5 Run `make generate` to regenerate DeepCopy methods
- [x] 1.6 Run `make manifests` to generate CRD YAML and RBAC role from markers

## 2. Implement Controller Reconciliation

- [x] 2.1 Implement `Reconcile` method skeleton with structured logging following K8s conventions
- [x] 2.2 Add finalizer `customdeployment.ldhq.io/finalizer` — check if missing, add during initialization phase
- [x] 2.3 Check `deletionTimestamp` — if set, proceed to cleanup logic; if not, proceed to business logic
- [x] 2.4 Implement cleanup: delete owned Deployment with foreground cascading propagation, then remove finalizer after Deployment no longer exists
- [x] 2.5 Implement Deployment creation: build `appsv1.Deployment` from CR spec, set owner reference via `controllerutil.SetControllerReference`
- [x] 2.6 Implement Deployment update: compare existing Deployment spec with desired, update if `image` or `replicas` differ
- [x] 2.7 Register Deployment watch using `.Owns(&appsv1.Deployment{})` in controller builder

## 3. Implement Status Updates

- [x] 3.1 Fetch owned Deployment in reconciliation and check its existence
- [x] 3.2 Query Pods owned by the Deployment using label selector from Deployment spec
- [x] 3.3 Collect IP addresses from ready Pods into `status.PodIPs`
- [x] 3.4 Set `Ready` condition: `True` when all replicas ready, `False` when not ready, `Unknown` when no Deployment exists
- [x] 3.5 Set `observedGeneration` on conditions to match `metadata.generation`
- [x] 3.6 Update status via `r.Status().Update()` (not `r.Update()`) to avoid triggering reconciliation loops
- [x] 3.7 Handle status update conflicts by re-fetching CR before update

## 4. Register Controller and Update Main

- [x] 4.1 Add CustomDeployment controller registration in `cmd/main.go` using the kubebuilder scaffold marker
- [x] 4.2 Add RBAC markers for Deployment get/list/watch/create/update/patch and Pods get/list/watch
- [x] 4.3 Run `make manifests` to regenerate RBAC role.yaml with new permissions

## 5. Sample CR and Configuration

- [x] 5.1 Create `config/samples/customdeployment_v1alpha1_customdeployment.yaml` with default values (nginx:latest, replicas: 2)
- [x] 5.2 Verify CRD is installed with `make install`

## 6. Code Quality and Testing

- [x] 6.1 Run `make lint-fix` to auto-fix code style issues
- [x] 6.2 Run `make test` to verify unit tests pass
- [x] 6.3 Run `make run` to start operator locally in background
- [x] 6.4 Apply sample CR with `kubectl apply -f config/samples/` and verify Deployment is created
- [x] 6.5 Scale replicas up to 5 and verify status pod IP list grows
- [x] 6.6 Scale replicas down to 1 and verify status pod IP list shrinks
- [x] 6.7 Scale replicas to 0 and verify status pod IP list is empty
- [x] 6.8 Scale replicas back to 2 and verify status is populated
- [x] 6.9 Delete the CR and verify Deployment, Pods, and finalizer are all removed
- [x] 6.10 Run e2e tests
