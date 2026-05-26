package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// DisclosureType enumerates the Kinetic Gain governance document kinds.
// +kubebuilder:validation:Enum=aeo;agent-card;tool-card;disclosure
type DisclosureType string

const (
	DisclosureAEO       DisclosureType = "aeo"
	DisclosureAgentCard DisclosureType = "agent-card"
	DisclosureToolCard  DisclosureType = "tool-card"
	DisclosureGeneric   DisclosureType = "disclosure"
)

// GovernanceDisclosureSpec declares a governance document to publish.
type GovernanceDisclosureSpec struct {
	// Type of governance document.
	// +kubebuilder:validation:Required
	Type DisclosureType `json:"type"`

	// WellKnownPath is the absolute path the document is served at,
	// e.g. "/.well-known/agent-card.json".
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Pattern=`^/\.well-known/.+`
	WellKnownPath string `json:"wellKnownPath"`

	// Payload is the document body as a JSON string.
	// +kubebuilder:validation:Required
	Payload string `json:"payload"`

	// ConfigMapName overrides the rendered ConfigMap name (defaults to the
	// resource name).
	// +optional
	ConfigMapName string `json:"configMapName,omitempty"`
}

// GovernanceDisclosureStatus reports the observed publish state.
type GovernanceDisclosureStatus struct {
	// Valid is true when the spec passed validation.
	// +optional
	Valid bool `json:"valid,omitempty"`

	// PublishedConfigMap is the name of the rendered ConfigMap, when published.
	// +optional
	PublishedConfigMap string `json:"publishedConfigMap,omitempty"`

	// Conditions follow the standard Kubernetes condition convention.
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=govdisc
// +kubebuilder:printcolumn:name="Type",type=string,JSONPath=`.spec.type`
// +kubebuilder:printcolumn:name="Path",type=string,JSONPath=`.spec.wellKnownPath`
// +kubebuilder:printcolumn:name="Valid",type=boolean,JSONPath=`.status.valid`

// GovernanceDisclosure is a governance document published to a /.well-known/ path.
type GovernanceDisclosure struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   GovernanceDisclosureSpec   `json:"spec,omitempty"`
	Status GovernanceDisclosureStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// GovernanceDisclosureList is a list of GovernanceDisclosure resources.
type GovernanceDisclosureList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []GovernanceDisclosure `json:"items"`
}
