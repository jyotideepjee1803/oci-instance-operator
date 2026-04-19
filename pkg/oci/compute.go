package oci

import (
	"context"

	infrav1 "github.com/jyotideepjee1803/oci-instance-operator/api/v1"

	"github.com/oracle/oci-go-sdk/v65/common"
	"github.com/oracle/oci-go-sdk/v65/core"
)

type ComputeService struct {
	Client core.ComputeClient
}

func NewComputeService() (*ComputeService, error) {
	provider := common.DefaultConfigProvider()
	client, err := core.NewComputeClientWithConfigurationProvider(provider)
	if err != nil {
		return nil, err
	}
	return &ComputeService{Client: client}, nil
}

func (s *ComputeService) GetInstanceByUID(ctx context.Context, uid string, compartmentID string) (*core.Instance, error) {
	req := core.ListInstancesRequest{
		CompartmentId: &compartmentID,
	}

	resp, err := s.Client.ListInstances(ctx, req)
	if err != nil {
		return nil, err
	}

	for _, inst := range resp.Items {
		if inst.FreeformTags != nil && inst.FreeformTags["k8s-uid"] == uid {
			return &inst, nil
		}
	}

	return nil, nil
}

func (s *ComputeService) CreateInstance(ctx context.Context, cr *infrav1.OCIInstance) (string, error) {
	req := core.LaunchInstanceRequest{
		LaunchInstanceDetails: core.LaunchInstanceDetails{
			CompartmentId:      &cr.Spec.CompartmentID,
			AvailabilityDomain: &cr.Spec.AvailabilityDomain,
			Shape:              &cr.Spec.Shape,
			DisplayName:        &cr.Spec.DisplayName,
			FreeformTags: map[string]string{
				"managed-by": "oci-operator",
				"k8s-uid":    string(cr.UID),
			},
			CreateVnicDetails: &core.CreateVnicDetails{
				SubnetId: &cr.Spec.SubnetID,
			},
			SourceDetails: core.InstanceSourceViaImageDetails{
				ImageId: &cr.Spec.ImageID,
			},
		},
	}

	resp, err := s.Client.LaunchInstance(ctx, req)
	if err != nil {
		return "", err
	}

	return *resp.Instance.Id, nil
}

func (s *ComputeService) DeleteInstance(ctx context.Context, id string) error {
	_, err := s.Client.TerminateInstance(ctx, core.TerminateInstanceRequest{
		InstanceId: &id,
	})
	return err
}
