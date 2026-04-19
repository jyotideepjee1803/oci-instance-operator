package controller

import (
	"context"
	"time"

	infrav1 "github.com/jyotideepjee1803/oci-instance-operator/api/v1"
	"github.com/jyotideepjee1803/oci-instance-operator/pkg/oci"
	"k8s.io/apimachinery/pkg/runtime"

	core "github.com/oracle/oci-go-sdk/v65/core"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

type OCIInstanceReconciler struct {
	client.Client
	Scheme         *runtime.Scheme
	ComputeService *oci.ComputeService
}

func (r *OCIInstanceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {

	var cr infrav1.OCIInstance
	if err := r.Get(ctx, req.NamespacedName, &cr); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	inst, err := r.ComputeService.GetInstanceByUID(ctx, string(cr.UID), cr.Spec.CompartmentID)
	if err != nil {
		return ctrl.Result{}, err
	}

	switch cr.Status.Phase {

	case "":
		cr.Status.Phase = infrav1.PhasePending
		return ctrl.Result{}, r.Status().Update(ctx, &cr)

	case infrav1.PhasePending:
		if inst == nil {
			id, err := r.ComputeService.CreateInstance(ctx, &cr)
			if err != nil {
				return ctrl.Result{}, err
			}
			cr.Status.InstanceID = id
			cr.Status.Phase = infrav1.PhaseProvisioning
			return ctrl.Result{}, r.Status().Update(ctx, &cr)
		}

	case infrav1.PhaseProvisioning:
		if inst != nil && inst.LifecycleState == core.InstanceLifecycleStateRunning {
			cr.Status.Phase = infrav1.PhaseRunning
			return ctrl.Result{}, r.Status().Update(ctx, &cr)
		}
		return ctrl.Result{RequeueAfter: 20 * time.Second}, nil
	}

	return ctrl.Result{RequeueAfter: 2 * time.Minute}, nil
}

func (r *OCIInstanceReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&infrav1.OCIInstance{}).
		Complete(r)
}
