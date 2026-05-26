// Package render holds the pure (cluster-free) logic of the operator:
// validating a GovernanceDisclosure spec and computing the desired ConfigMap.
// Keeping it dependency-light makes the reconcile behavior unit-testable.
package render

import (
	"encoding/json"
	"fmt"
	"path"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	govv1alpha1 "github.com/mizcausevic-dev/governance-disclosure-operator/api/v1alpha1"
)

var validTypes = map[govv1alpha1.DisclosureType]bool{
	govv1alpha1.DisclosureAEO:       true,
	govv1alpha1.DisclosureAgentCard: true,
	govv1alpha1.DisclosureToolCard:  true,
	govv1alpha1.DisclosureGeneric:   true,
}

// Validate checks a spec independently of the cluster. It returns a non-nil
// error describing the first problem found.
func Validate(spec govv1alpha1.GovernanceDisclosureSpec) error {
	if !validTypes[spec.Type] {
		return fmt.Errorf("invalid type %q (want aeo, agent-card, tool-card, or disclosure)", spec.Type)
	}
	if !strings.HasPrefix(spec.WellKnownPath, "/.well-known/") {
		return fmt.Errorf("wellKnownPath %q must start with /.well-known/", spec.WellKnownPath)
	}
	if path.Base(spec.WellKnownPath) == ".well-known" || strings.HasSuffix(spec.WellKnownPath, "/") {
		return fmt.Errorf("wellKnownPath %q must name a file under /.well-known/", spec.WellKnownPath)
	}
	if strings.TrimSpace(spec.Payload) == "" {
		return fmt.Errorf("payload must not be empty")
	}
	if !json.Valid([]byte(spec.Payload)) {
		return fmt.Errorf("payload is not valid JSON")
	}
	return nil
}

// ConfigMapName returns the name of the ConfigMap the operator will manage.
func ConfigMapName(cr *govv1alpha1.GovernanceDisclosure) string {
	if cr.Spec.ConfigMapName != "" {
		return cr.Spec.ConfigMapName
	}
	return cr.Name
}

// DesiredConfigMap computes the ConfigMap that should exist for a valid CR.
// It returns an error if the spec is invalid.
func DesiredConfigMap(cr *govv1alpha1.GovernanceDisclosure) (*corev1.ConfigMap, error) {
	if err := Validate(cr.Spec); err != nil {
		return nil, err
	}
	filename := path.Base(cr.Spec.WellKnownPath)
	return &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      ConfigMapName(cr),
			Namespace: cr.Namespace,
			Labels: map[string]string{
				"app.kubernetes.io/managed-by":      "governance-disclosure-operator",
				"governance.kineticgain.com/type":   string(cr.Spec.Type),
				"governance.kineticgain.com/source": cr.Name,
			},
		},
		Data: map[string]string{
			filename:           cr.Spec.Payload,
			"well-known-path":  cr.Spec.WellKnownPath,
			"disclosure-type":  string(cr.Spec.Type),
		},
	}, nil
}
