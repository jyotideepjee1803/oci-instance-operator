package v1

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

type OCIInstancePhase string

const (
	PhasePending      OCIInstancePhase = "Pending"
	PhaseProvisioning OCIInstancePhase = "Provisioning"
	PhaseRunning      OCIInstancePhase = "Running"
	PhaseUpdating     OCIInstancePhase = "Updating"
	PhaseFailed       OCIInstancePhase = "Failed"
)

type OCIInstanceSpec struct {
	CompartmentID      string `json:"compartmentId"`
	AvailabilityDomain string `json:"availabilityDomain"`
	Shape              string `json:"shape"`
	ImageID            string `json:"imageId"`
	SubnetID           string `json:"subnetId"`
	DisplayName        string `json:"displayName"`
}

type OCIInstanceStatus struct {
	InstanceID     string             `json:"instanceId,omitempty"`
	LifecycleState string             `json:"lifecycleState,omitempty"`
	Phase          OCIInstancePhase   `json:"phase,omitempty"`
	Conditions     []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

type OCIInstance struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   OCIInstanceSpec   `json:"spec"`
	Status OCIInstanceStatus `json:"status"`
}

// +kubebuilder:object:root=true

type OCIInstanceList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata"`
	Items           []OCIInstance `json:"items"`
}
