package resources

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"

	resourcesv1alpha1 "github.com/SigNoz/signoz-operator/api/resources/v1alpha1"
)

func TestResourcePredicates_Update(t *testing.T) {
	pred := resourcePredicates()

	testCases := []struct {
		name     string
		oldObj   client.Object
		newObj   client.Object
		expected bool
	}{
		{
			name:     "GenerationChanged_Passes",
			oldObj:   &resourcesv1alpha1.Rule{Generation: 1},
			newObj:   &resourcesv1alpha1.Rule{Generation: 2},
			expected: true,
		},
		{
			name:     "SameGeneration_NoMetadataChange_Ignored",
			oldObj:   &resourcesv1alpha1.Rule{Generation: 3, ResourceVersion: "10"},
			newObj:   &resourcesv1alpha1.Rule{Generation: 3, ResourceVersion: "11"},
			expected: false,
		},
		{
			name:   "SameGeneration_CreateAttemptAnnotationAdded_Ignored",
			oldObj: &resourcesv1alpha1.Rule{Generation: 4},
			newObj: &resourcesv1alpha1.Rule{
				Generation:  4,
				Annotations: map[string]string{resourcesv1alpha1.AnnotationCreateAttempt: "2026-01-01T00:00:00Z"},
			},
			expected: false,
		},
		{
			name: "SameGeneration_CreateAttemptAnnotationRemoved_Ignored",
			oldObj: &resourcesv1alpha1.Rule{
				Generation:  5,
				Annotations: map[string]string{resourcesv1alpha1.AnnotationCreateAttempt: "2026-02-02T00:00:00Z"},
			},
			newObj:   &resourcesv1alpha1.Rule{Generation: 5},
			expected: false,
		},
		{
			name:   "SameGeneration_FinalizerAdded_Ignored",
			oldObj: &resourcesv1alpha1.Rule{Generation: 6},
			newObj: &resourcesv1alpha1.Rule{
				Generation: 6,
				Finalizers: []string{resourcesv1alpha1.ResourceFinalizer},
			},
			expected: false,
		},
		{
			name:   "SameGeneration_UnrelatedAnnotationChanged_Ignored",
			oldObj: &resourcesv1alpha1.Rule{Generation: 7},
			newObj: &resourcesv1alpha1.Rule{
				Generation:  7,
				Annotations: map[string]string{"example.com/note": "hello"},
			},
			expected: false,
		},
		{
			name:   "SameGeneration_SigNozResourceIDAdded_Passes",
			oldObj: &resourcesv1alpha1.Rule{Generation: 8},
			newObj: &resourcesv1alpha1.Rule{
				Generation:  8,
				Annotations: map[string]string{resourcesv1alpha1.AnnotationSigNozResourceID: "id-added"},
			},
			expected: true,
		},
		{
			name: "SameGeneration_SigNozResourceIDChanged_Passes",
			oldObj: &resourcesv1alpha1.Rule{
				Generation:  9,
				Annotations: map[string]string{resourcesv1alpha1.AnnotationSigNozResourceID: "id-old"},
			},
			newObj: &resourcesv1alpha1.Rule{
				Generation:  9,
				Annotations: map[string]string{resourcesv1alpha1.AnnotationSigNozResourceID: "id-new"},
			},
			expected: true,
		},
		{
			name: "SameGeneration_SigNozResourceIDRemoved_Passes",
			oldObj: &resourcesv1alpha1.Rule{
				Generation:  10,
				Annotations: map[string]string{resourcesv1alpha1.AnnotationSigNozResourceID: "id-removed"},
			},
			newObj:   &resourcesv1alpha1.Rule{Generation: 10},
			expected: true,
		},
		{
			name:     "NilOldObject_Ignored",
			oldObj:   nil,
			newObj:   &resourcesv1alpha1.Rule{Generation: 11},
			expected: false,
		},
		{
			name:     "NilNewObject_Ignored",
			oldObj:   &resourcesv1alpha1.Rule{Generation: 12},
			newObj:   nil,
			expected: false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got := pred.Update(event.UpdateEvent{
				ObjectOld: testCase.oldObj,
				ObjectNew: testCase.newObj,
			})

			assert.Equal(t, testCase.expected, got)
		})
	}
}

func TestResourcePredicates_NonUpdateEventsPass(t *testing.T) {
	pred := resourcePredicates()
	obj := &resourcesv1alpha1.Rule{Name: "rule-lifecycle"}

	assert.True(t, pred.Create(event.CreateEvent{Object: obj}))
	assert.True(t, pred.Delete(event.DeleteEvent{Object: obj}))
	assert.True(t, pred.Generic(event.GenericEvent{Object: obj}))
}
