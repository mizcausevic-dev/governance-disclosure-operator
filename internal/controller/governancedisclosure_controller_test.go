package controller

import (
	"context"
	"testing"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	govv1alpha1 "github.com/mizcausevic-dev/governance-disclosure-operator/api/v1alpha1"
)

func newScheme(t *testing.T) *runtime.Scheme {
	t.Helper()
	s := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(s); err != nil {
		t.Fatal(err)
	}
	if err := govv1alpha1.AddToScheme(s); err != nil {
		t.Fatal(err)
	}
	return s
}

func reconcilerFor(t *testing.T, cr *govv1alpha1.GovernanceDisclosure) (*GovernanceDisclosureReconciler, client.Client) {
	t.Helper()
	s := newScheme(t)
	cl := fake.NewClientBuilder().
		WithScheme(s).
		WithObjects(cr).
		WithStatusSubresource(cr).
		Build()
	return &GovernanceDisclosureReconciler{Client: cl, Scheme: s}, cl
}

func validCR() *govv1alpha1.GovernanceDisclosure {
	return &govv1alpha1.GovernanceDisclosure{
		ObjectMeta: metav1.ObjectMeta{Name: "doc1", Namespace: "ns1"},
		Spec: govv1alpha1.GovernanceDisclosureSpec{
			Type:          govv1alpha1.DisclosureAgentCard,
			WellKnownPath: "/.well-known/agent-card.json",
			Payload:       `{"name":"acme"}`,
		},
	}
}

func reqFor(cr *govv1alpha1.GovernanceDisclosure) ctrl.Request {
	return ctrl.Request{NamespacedName: types.NamespacedName{Name: cr.Name, Namespace: cr.Namespace}}
}

func TestReconcile_PublishesConfigMap(t *testing.T) {
	cr := validCR()
	r, cl := reconcilerFor(t, cr)

	if _, err := r.Reconcile(context.Background(), reqFor(cr)); err != nil {
		t.Fatalf("reconcile error: %v", err)
	}

	var cm corev1.ConfigMap
	if err := cl.Get(context.Background(), types.NamespacedName{Name: "doc1", Namespace: "ns1"}, &cm); err != nil {
		t.Fatalf("expected ConfigMap to be created: %v", err)
	}
	if cm.Data["agent-card.json"] != `{"name":"acme"}` {
		t.Fatalf("unexpected ConfigMap data: %v", cm.Data)
	}
	if len(cm.OwnerReferences) != 1 || cm.OwnerReferences[0].Name != "doc1" {
		t.Fatalf("expected owner reference to the CR, got %v", cm.OwnerReferences)
	}

	var got govv1alpha1.GovernanceDisclosure
	if err := cl.Get(context.Background(), reqFor(cr).NamespacedName, &got); err != nil {
		t.Fatal(err)
	}
	if !got.Status.Valid || got.Status.PublishedConfigMap != "doc1" {
		t.Fatalf("status not updated: %+v", got.Status)
	}
	if c := meta.FindStatusCondition(got.Status.Conditions, "Published"); c == nil || c.Status != metav1.ConditionTrue {
		t.Fatalf("expected Published=True condition, got %v", got.Status.Conditions)
	}
}

func TestReconcile_InvalidSpec(t *testing.T) {
	cr := validCR()
	cr.Spec.Payload = "{not json"
	r, cl := reconcilerFor(t, cr)

	if _, err := r.Reconcile(context.Background(), reqFor(cr)); err != nil {
		t.Fatalf("reconcile should not error on invalid spec: %v", err)
	}

	var cm corev1.ConfigMap
	err := cl.Get(context.Background(), types.NamespacedName{Name: "doc1", Namespace: "ns1"}, &cm)
	if !apierrors.IsNotFound(err) {
		t.Fatalf("expected no ConfigMap for invalid spec, got err=%v", err)
	}

	var got govv1alpha1.GovernanceDisclosure
	if err := cl.Get(context.Background(), reqFor(cr).NamespacedName, &got); err != nil {
		t.Fatal(err)
	}
	if got.Status.Valid {
		t.Fatal("expected Valid=false for invalid spec")
	}
	if c := meta.FindStatusCondition(got.Status.Conditions, "Validated"); c == nil || c.Status != metav1.ConditionFalse {
		t.Fatalf("expected Validated=False, got %v", got.Status.Conditions)
	}
}

func TestReconcile_NotFound(t *testing.T) {
	s := newScheme(t)
	cl := fake.NewClientBuilder().WithScheme(s).Build()
	r := &GovernanceDisclosureReconciler{Client: cl, Scheme: s}
	if _, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: types.NamespacedName{Name: "ghost", Namespace: "ns1"}}); err != nil {
		t.Fatalf("reconcile of missing object should be a no-op, got %v", err)
	}
}
