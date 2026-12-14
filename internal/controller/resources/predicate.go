package resources

import (
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	resourcesv1alpha1 "github.com/SigNoz/signoz-operator/api/resources/v1alpha1"
)

// Only filter the primary watch. Provider status changes must still enqueue
// every referencing resource, even if its own generation has not changed.
var mirroredResourceEvents = builder.WithPredicates(predicate.Funcs{UpdateFunc: shouldReconcileUpdate})

func shouldReconcileUpdate(update event.UpdateEvent) bool {
	old, current := update.ObjectOld, update.ObjectNew
	const pin = resourcesv1alpha1.AnnotationSigNozResourceID

	// Writing status, the finalizer or the create-attempt annotation must
	// not override the retry interval or restart a terminal reconcile.
	return old.GetUID() != current.GetUID() ||
		old.GetGeneration() != current.GetGeneration() ||
		!old.GetDeletionTimestamp().Equal(current.GetDeletionTimestamp()) ||
		old.GetAnnotations()[pin] != current.GetAnnotations()[pin]
}
