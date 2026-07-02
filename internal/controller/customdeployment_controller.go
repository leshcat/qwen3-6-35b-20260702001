/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controller

import (
	"context"
	"fmt"
	"strings"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/log"

	ldhqiov1alpha1 "ldhq.io/operator/api/v1alpha1"
)

const (
	finalizerName      = "customdeployment.ldhq.io/finalizer"
	deploymentLabelKey = "customdeployment"
)

// CustomDeploymentReconciler reconciles a CustomDeployment object.
type CustomDeploymentReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=ldhq.io,resources=customdeployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=ldhq.io,resources=customdeployments/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=ldhq.io,resources=customdeployments/finalizers,verbs=update
// +kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core,resources=pods,verbs=get;list;watch

func (r *CustomDeploymentReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	// Fetch the CustomDeployment instance.
	cd := &ldhqiov1alpha1.CustomDeployment{}
	if err := r.Get(ctx, req.NamespacedName, cd); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	// Handle deletion: if deletionTimestamp is set, run cleanup logic.
	if !cd.DeletionTimestamp.IsZero() {
		return r.reconcileDelete(ctx, cd)
	}

	// Add finalizer if not present.
	if !controllerutil.ContainsFinalizer(cd, finalizerName) {
		logger.Info("Adding finalizer", "customdeployment", cd.Name, "namespace", cd.Namespace)
		controllerutil.AddFinalizer(cd, finalizerName)
		if err := r.Update(ctx, cd); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{}, nil
	}

	// Business logic: reconcile the Deployment.
	return r.reconcileDeployment(ctx, cd)
}

func (r *CustomDeploymentReconciler) reconcileDelete(ctx context.Context, cd *ldhqiov1alpha1.CustomDeployment) (ctrl.Result, error) {
	logger := log.FromContext(ctx).WithValues("customdeployment", cd.Name, "namespace", cd.Namespace)
	logger.Info("Handling CR deletion")

	// Delete the owned Deployment.
	deployment := &appsv1.Deployment{}
	deploymentKey := types.NamespacedName{
		Name:      deploymentName(cd),
		Namespace: cd.Namespace,
	}
	if err := r.Get(ctx, deploymentKey, deployment); err != nil {
		if !errors.IsNotFound(err) {
			logger.Error(err, "Failed to get Deployment for deletion")
			return ctrl.Result{}, err
		}
		// Deployment already gone, remove finalizer.
		logger.Info("Deployment already deleted, removing finalizer")
		controllerutil.RemoveFinalizer(cd, finalizerName)
		if err := r.Update(ctx, cd); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{}, nil
	}

	// Delete Deployment with foreground cascading propagation.
	if err := r.Delete(ctx, deployment, client.PropagationPolicy(metav1.DeletePropagationForeground)); err != nil && !errors.IsNotFound(err) {
		logger.Error(err, "Failed to delete Deployment")
		return ctrl.Result{}, err
	}

	// Check if Deployment is still present (waiting for garbage collection).
	if err := r.Get(ctx, deploymentKey, deployment); err != nil {
		if errors.IsNotFound(err) {
			logger.Info("Deployment deleted, removing finalizer")
			controllerutil.RemoveFinalizer(cd, finalizerName)
			if err := r.Update(ctx, cd); err != nil {
				return ctrl.Result{}, err
			}
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	// Deployment still exists, requeue.
	logger.Info("Waiting for Deployment to be deleted")
	return ctrl.Result{RequeueAfter: time.Second}, nil
}

func (r *CustomDeploymentReconciler) reconcileDeployment(ctx context.Context, cd *ldhqiov1alpha1.CustomDeployment) (ctrl.Result, error) {
	logger := log.FromContext(ctx).WithValues("customdeployment", cd.Name, "namespace", cd.Namespace)

	// Build the desired Deployment.
	desired := r.newDeployment(cd)

	// Check if Deployment already exists.
	existing := &appsv1.Deployment{}
	err := r.Get(ctx, types.NamespacedName{Name: desired.Name, Namespace: desired.Namespace}, existing)
	if err != nil {
		if !errors.IsNotFound(err) {
			logger.Error(err, "Failed to get Deployment")
			return ctrl.Result{}, err
		}
		// Create Deployment.
		logger.Info("Creating Deployment", "deployment", desired.Name)
		if err := controllerutil.SetControllerReference(cd, desired, r.Scheme); err != nil {
			logger.Error(err, "Failed to set owner reference")
			return ctrl.Result{}, err
		}
		if err := r.Create(ctx, desired); err != nil {
			logger.Error(err, "Failed to create Deployment")
			return ctrl.Result{}, err
		}
		return ctrl.Result{}, nil
	}

	// Deployment exists — update if needed.
	needsUpdate := false
	existingReplicas := int32(1)
	if existing.Spec.Replicas != nil {
		existingReplicas = *existing.Spec.Replicas
	}
	if existingReplicas != cd.Spec.Replicas {
		needsUpdate = true
	}
	if len(existing.Spec.Template.Spec.Containers) == 0 ||
		existing.Spec.Template.Spec.Containers[0].Image != cd.Spec.Image {
		needsUpdate = true
	}

	if needsUpdate {
		logger.Info("Updating Deployment", "deployment", existing.Name)
		existing.Spec.Replicas = ptrInt32(cd.Spec.Replicas)
		existing.Spec.Template.Spec.Containers[0].Image = cd.Spec.Image
		if err := r.Update(ctx, existing); err != nil {
			logger.Error(err, "Failed to update Deployment")
			return ctrl.Result{}, err
		}
	}

	// Update status.
	return r.updateStatus(ctx, cd)
}

func (r *CustomDeploymentReconciler) updateStatus(ctx context.Context, cd *ldhqiov1alpha1.CustomDeployment) (ctrl.Result, error) {
	logger := log.FromContext(ctx).WithValues("customdeployment", cd.Name, "namespace", cd.Namespace)

	// Fetch the owned Deployment.
	deployment := &appsv1.Deployment{}
	if err := r.Get(ctx, types.NamespacedName{Name: deploymentName(cd), Namespace: cd.Namespace}, deployment); err != nil {
		if errors.IsNotFound(err) {
			// No Deployment yet — set Unknown.
			logger.Info("Deployment not found, setting Unknown condition")
			return r.setStatus(ctx, cd, cd.Generation, func(status *ldhqiov1alpha1.CustomDeploymentStatus) {
				setReadyCondition(&status.Conditions, metav1.ConditionUnknown, "NoDeployment", "Deployment not yet created")
				status.PodIPs = nil
			})
		}
		return ctrl.Result{}, err
	}

	// Fetch pods owned by the Deployment.
	podList := &corev1.PodList{}
	if err := r.List(ctx, podList, client.InNamespace(cd.Namespace), client.MatchingLabels(deployment.Spec.Selector.MatchLabels)); err != nil {
		logger.Error(err, "Failed to list Pods")
		return ctrl.Result{}, err
	}

	// Collect ready pod IPs.
	var podIPs []string
	for _, pod := range podList.Items {
		if pod.Status.Phase == corev1.PodRunning || pod.Status.Phase == corev1.PodSucceeded {
			allReady := true
			for _, cond := range pod.Status.Conditions {
				if cond.Type == corev1.PodReady && cond.Status != corev1.ConditionTrue {
					allReady = false
					break
				}
			}
			if allReady && pod.Status.PodIP != "" {
				podIPs = append(podIPs, pod.Status.PodIP)
			}
		}
	}

	// Determine ready condition.
	readyReplicas := deployment.Status.ReadyReplicas
	desiredReplicas := int32(1)
	if deployment.Spec.Replicas != nil {
		desiredReplicas = *deployment.Spec.Replicas
	}

	var conditionStatus metav1.ConditionStatus
	var reason, message string
	if readyReplicas == desiredReplicas && desiredReplicas > 0 {
		conditionStatus = metav1.ConditionTrue
		reason = "Ready"
		message = fmt.Sprintf("All %d replicas are ready", readyReplicas)
	} else if readyReplicas == 0 && desiredReplicas > 0 {
		conditionStatus = metav1.ConditionFalse
		reason = "NotReady"
		message = fmt.Sprintf("0 of %d replicas are ready", desiredReplicas)
	} else if desiredReplicas == 0 {
		conditionStatus = metav1.ConditionTrue
		reason = "ScaledDown"
		message = "Deployment scaled to 0 replicas"
	} else {
		conditionStatus = metav1.ConditionFalse
		reason = "Progressing"
		message = fmt.Sprintf("%d of %d replicas are ready", readyReplicas, desiredReplicas)
	}

	logger.Info("Updating status", "readyReplicas", readyReplicas, "podIPs", len(podIPs))
	return r.setStatus(ctx, cd, cd.Generation, func(status *ldhqiov1alpha1.CustomDeploymentStatus) {
		setReadyCondition(&status.Conditions, conditionStatus, reason, message)
		status.PodIPs = podIPs
	})
}

func (r *CustomDeploymentReconciler) setStatus(ctx context.Context, cd *ldhqiov1alpha1.CustomDeployment, observedGen int64, fn func(*ldhqiov1alpha1.CustomDeploymentStatus)) (ctrl.Result, error) {
	logger := log.FromContext(ctx).WithValues("customdeployment", cd.Name, "namespace", cd.Namespace)

	for retries := range 5 {
		// Re-fetch to get the latest resourceVersion.
		current := &ldhqiov1alpha1.CustomDeployment{}
		if err := r.Get(ctx, types.NamespacedName{Name: cd.Name, Namespace: cd.Namespace}, current); err != nil {
			return ctrl.Result{}, client.IgnoreNotFound(err)
		}

		fn(&current.Status)
		// Set observedGeneration on the Ready condition.
		for i := range current.Status.Conditions {
			if current.Status.Conditions[i].Type == "Ready" {
				current.Status.Conditions[i].ObservedGeneration = observedGen
				break
			}
		}

		if err := r.Status().Update(ctx, current); err != nil {
			if errors.IsConflict(err) {
				logger.V(4).Info("Status update conflict, retrying", "retry", retries+1)
				continue
			}
			logger.Error(err, "Failed to update status")
			return ctrl.Result{}, err
		}
		return ctrl.Result{}, nil
	}
	logger.Error(nil, "Failed to update status after retries")
	return ctrl.Result{Requeue: true}, nil
}

func (r *CustomDeploymentReconciler) newDeployment(cd *ldhqiov1alpha1.CustomDeployment) *appsv1.Deployment {
	replicas := cd.Spec.Replicas
	if replicas == 0 {
		replicas = 2 // default
	}
	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      deploymentName(cd),
			Namespace: cd.Namespace,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: ptrInt32(replicas),
			Selector: &metav1.LabelSelector{
				MatchLabels: map[string]string{
					deploymentLabelKey: cd.Name,
				},
			},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						deploymentLabelKey: cd.Name,
					},
				},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{
							Name:  "app",
							Image: cd.Spec.Image,
						},
					},
				},
			},
		},
	}
}

func deploymentName(cd *ldhqiov1alpha1.CustomDeployment) string {
	return strings.ToLower(cd.Name) + "-deployment"
}

func setReadyCondition(conditions *[]metav1.Condition, status metav1.ConditionStatus, reason, message string) {
	meta.SetStatusCondition(conditions, metav1.Condition{
		Type:               "Ready",
		Status:             status,
		LastTransitionTime: metav1.Now(),
		Reason:             reason,
		Message:            message,
	})
}

func ptrInt32(i int32) *int32 { return &i }

// SetupWithManager sets up the controller with the Manager.
func (r *CustomDeploymentReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&ldhqiov1alpha1.CustomDeployment{}).
		Owns(&appsv1.Deployment{}).
		Named("customdeployment").
		Complete(r)
}
