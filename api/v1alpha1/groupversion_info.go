// Package v1alpha1 contains the GovernanceDisclosure API for publishing
// Kinetic Gain governance documents to /.well-known/ paths via Kubernetes.
// +kubebuilder:object:generate=true
// +groupName=governance.kineticgain.com
package v1alpha1

import (
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/scheme"
)

// GroupVersion is the group/version for this API.
var GroupVersion = schema.GroupVersion{Group: "governance.kineticgain.com", Version: "v1alpha1"}

// SchemeBuilder registers the API types with a runtime scheme.
var SchemeBuilder = &scheme.Builder{GroupVersion: GroupVersion}

// AddToScheme adds the API types to a scheme.
var AddToScheme = SchemeBuilder.AddToScheme

func init() {
	SchemeBuilder.Register(&GovernanceDisclosure{}, &GovernanceDisclosureList{})
}
