package resources

import (
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	resourcesv1alpha1 "github.com/SigNoz/signoz-operator/api/resources/v1alpha1"
)

// resourcePredicates filters out self-inflicted metadata and status writes
// while passing spec/deletion changes and signoz-resource-id annotation edits.
func resourcePredicates() predicate.Predicate {
	return predicate.Or(
		predicate.GenerationChangedPredicate{},
		annotationChangedPredicate(resourcesv1alpha1.AnnotationSigNozResourceID),
	)
}

func annotationChangedPredicate(key string) predicate.Predicate {
	return predicate.Funcs{
		UpdateFunc: func(e event.UpdateEvent) bool {
			if e.ObjectOld == nil || e.ObjectNew == nil {
				return false
			}

			oldVal, oldOk := e.ObjectOld.GetAnnotations()[key]
			newVal, newOk := e.ObjectNew.GetAnnotations()[key]

			return oldOk != newOk || oldVal != newVal
		},
	}
}
