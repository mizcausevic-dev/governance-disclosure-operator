package render

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	govv1alpha1 "github.com/mizcausevic-dev/governance-disclosure-operator/api/v1alpha1"
)

func spec() govv1alpha1.GovernanceDisclosureSpec {
	return govv1alpha1.GovernanceDisclosureSpec{
		Type:          govv1alpha1.DisclosureAgentCard,
		WellKnownPath: "/.well-known/agent-card.json",
		Payload:       `{"name":"acme-agent","version":"1.0"}`,
	}
}

func TestValidate_OK(t *testing.T) {
	if err := Validate(spec()); err != nil {
		t.Fatalf("expected valid spec, got %v", err)
	}
}

func TestValidate_Errors(t *testing.T) {
	cases := []struct {
		name string
		mut  func(s *govv1alpha1.GovernanceDisclosureSpec)
		want string
	}{
		{"bad type", func(s *govv1alpha1.GovernanceDisclosureSpec) { s.Type = "nope" }, "invalid type"},
		{"bad path prefix", func(s *govv1alpha1.GovernanceDisclosureSpec) { s.WellKnownPath = "/public/x.json" }, "must start with"},
		{"path is dir", func(s *govv1alpha1.GovernanceDisclosureSpec) { s.WellKnownPath = "/.well-known/" }, "must name a file"},
		{"empty payload", func(s *govv1alpha1.GovernanceDisclosureSpec) { s.Payload = "   " }, "must not be empty"},
		{"bad json", func(s *govv1alpha1.GovernanceDisclosureSpec) { s.Payload = "{not json" }, "not valid JSON"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := spec()
			c.mut(&s)
			err := Validate(s)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", c.want)
			}
			if !contains(err.Error(), c.want) {
				t.Fatalf("error %q does not contain %q", err.Error(), c.want)
			}
		})
	}
}

func TestConfigMapName(t *testing.T) {
	cr := &govv1alpha1.GovernanceDisclosure{ObjectMeta: metav1.ObjectMeta{Name: "doc1"}, Spec: spec()}
	if got := ConfigMapName(cr); got != "doc1" {
		t.Fatalf("want doc1, got %s", got)
	}
	cr.Spec.ConfigMapName = "override"
	if got := ConfigMapName(cr); got != "override" {
		t.Fatalf("want override, got %s", got)
	}
}

func TestDesiredConfigMap(t *testing.T) {
	cr := &govv1alpha1.GovernanceDisclosure{
		ObjectMeta: metav1.ObjectMeta{Name: "doc1", Namespace: "ns1"},
		Spec:       spec(),
	}
	cm, err := DesiredConfigMap(cr)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cm.Name != "doc1" || cm.Namespace != "ns1" {
		t.Fatalf("bad name/ns: %s/%s", cm.Name, cm.Namespace)
	}
	if cm.Data["agent-card.json"] != cr.Spec.Payload {
		t.Fatalf("payload not keyed by filename; data=%v", cm.Data)
	}
	if cm.Data["well-known-path"] != "/.well-known/agent-card.json" {
		t.Fatalf("missing well-known-path; data=%v", cm.Data)
	}
	if cm.Labels["governance.kineticgain.com/type"] != "agent-card" {
		t.Fatalf("missing type label; labels=%v", cm.Labels)
	}
	if cm.Labels["app.kubernetes.io/managed-by"] != "governance-disclosure-operator" {
		t.Fatalf("missing managed-by label")
	}
}

func TestDesiredConfigMap_InvalidSpec(t *testing.T) {
	cr := &govv1alpha1.GovernanceDisclosure{Spec: spec()}
	cr.Spec.Payload = "{bad"
	if _, err := DesiredConfigMap(cr); err == nil {
		t.Fatal("expected error for invalid payload")
	}
}

func contains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
