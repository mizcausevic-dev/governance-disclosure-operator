package controller

import (
	"context"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	logf "sigs.k8s.io/controller-runtime/pkg/log"

	govv1alpha1 "github.com/mizcausevic-dev/governance-disclosure-operator/api/v1alpha1"
	"github.com/mizcausevic-dev/governance-disclosure-operator/internal/render"
)

// GovernanceDisclosureReconciler reconciles GovernanceDisclosure objects into
// a published ConfigMap.
type GovernanceDisclosureReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=governance.kineticgain.com,resources=governancedisclosures,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=governance.kineticgain.com,resources=governancedisclosures/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=governance.kineticgain.com,resources=governancedisclosures/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=configmaps,verbs=get;list;watch;create;update;patch;delete

// Reconcile validates a GovernanceDisclosure and publishes its ConfigMap.
func (r *GovernanceDisclosureReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := logf.FromContext(ctx)

	var cr govv1alpha1.GovernanceDisclosure
	if err := r.Get(ctx, req.NamespacedName, &cr); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	// Validation gate — invalid specs are recorded and not requeued; a spec
	// edit re-triggers reconcile.
	if err := render.Validate(cr.Spec); err != nil {
		log.Info("invalid GovernanceDisclosure", "error", err.Error())
		cr.Status.Valid = false
		meta.SetStatusCondition(&cr.Status.Conditions, metav1.Condition{
			Type:    "Validated",
			Status:  metav1.ConditionFalse,
			Reason:  "InvalidSpec",
			Message: err.Error(),
		})
		return ctrl.Result{}, r.Status().Update(ctx, &cr)
	}

	cm := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      render.ConfigMapName(&cr),
			Namespace: cr.Namespace,
		},
	}
	op, err := controllerutil.CreateOrUpdate(ctx, r.Client, cm, func() error {
		desired, derr := render.DesiredConfigMap(&cr)
		if derr != nil {
			return derr
		}
		cm.Labels = desired.Labels
		cm.Data = desired.Data
		return ctrl.SetControllerReference(&cr, cm, r.Scheme)
	})
	if err != nil {
		if apierrors.IsConflict(err) {
			return ctrl.Result{Requeue: true}, nil
		}
		return ctrl.Result{}, err
	}
	if op != controllerutil.OperationResultNone {
		log.Info("published disclosure ConfigMap", "configmap", cm.Name, "op", op)
	}

	cr.Status.Valid = true
	cr.Status.PublishedConfigMap = cm.Name
	meta.SetStatusCondition(&cr.Status.Conditions, metav1.Condition{
		Type:    "Validated",
		Status:  metav1.ConditionTrue,
		Reason:  "SpecValid",
		Message: "spec passed validation",
	})
	meta.SetStatusCondition(&cr.Status.Conditions, metav1.Condition{
		Type:    "Published",
		Status:  metav1.ConditionTrue,
		Reason:  "ConfigMapReady",
		Message: "disclosure published to ConfigMap " + cm.Name,
	})
	return ctrl.Result{}, r.Status().Update(ctx, &cr)
}

// SetupWithManager wires the reconciler into the manager.
func (r *GovernanceDisclosureReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&govv1alpha1.GovernanceDisclosure{}).
		Owns(&corev1.ConfigMap{}).
		Complete(r)
}
