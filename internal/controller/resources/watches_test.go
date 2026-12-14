package resources

import (
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/event"

	resourcesv1alpha1 "github.com/SigNoz/signoz-operator/api/resources/v1alpha1"
	"github.com/SigNoz/signoz-operator/internal/providerconfig"
	"github.com/SigNoz/signoz-operator/internal/providerconfig/providerconfigtest"
	"github.com/SigNoz/signoz-operator/internal/resources"
	"github.com/SigNoz/signoz-operator/internal/resources/adapters"
	"github.com/SigNoz/signoz-operator/internal/resources/reconcilers"
)

func TestRejectedRuleCreate(t *testing.T) {
	var creates atomic.Int64
	closed := make(chan struct{}, 2)
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(`{"data":{"rules":[],"total":0}}`))
			return
		}

		assert.Equal(t, http.MethodPost, r.Method)
		creates.Add(1)
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"at least one channel is required"}`))
	}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateClosed {
			closed <- struct{}{}
		}
	}
	server.Start()
	defer server.Close()

	endpoint, err := url.Parse(server.URL)
	require.NoError(t, err)
	resolver := providerconfigtest.NewMockResolver(t)
	resolver.EXPECT().ResolveRef(mock.Anything, mock.Anything, mock.Anything, mock.Anything).
		Return(&providerconfig.ResolvedProviderConfigSpec{Endpoint: endpoint}, nil)

	scheme := runtime.NewScheme()
	require.NoError(t, resourcesv1alpha1.AddToScheme(scheme))
	rule := &resourcesv1alpha1.Rule{ObjectMeta: metav1.ObjectMeta{Name: "rejected", Namespace: "default", Generation: 1}}
	spec := `{"alert":"no-channel"}`
	rule.Spec.ObjectTemplate.JSONSpec = &spec
	kube := fake.NewClientBuilder().WithScheme(scheme).WithStatusSubresource(rule).WithObjects(rule).Build()
	watcher, err := kube.Watch(t.Context(), &resourcesv1alpha1.RuleList{})
	require.NoError(t, err)

	controller := RuleReconciler{
		Client: kube,
		CommonReconciler: reconcilers.NewCommonReconciler(
			kube, resolver, adapters.NewRuleAdapter(), time.Minute, time.Second, 5*time.Second, "operator",
		),
	}
	result, err := controller.Reconcile(t.Context(), ctrl.Request{NamespacedName: client.ObjectKeyFromObject(rule)})
	watcher.Stop()
	require.NoError(t, err)
	assert.Equal(t, ctrl.Result{}, result)

	// Replay the updates emitted by the fake API server through the primary watch.
	for change := range watcher.ResultChan() {
		updated := change.Object.(*resourcesv1alpha1.Rule)
		assert.False(t, shouldReconcileUpdate(event.UpdateEvent{ObjectOld: rule, ObjectNew: updated}))
		rule = updated
	}

	assert.Equal(t, int64(1), creates.Load())
	terminal := meta.FindStatusCondition(rule.Status.Conditions, resources.ConditionTerminal.String())
	if assert.NotNil(t, terminal) {
		assert.Equal(t, resources.ReasonRejected.String(), terminal.Reason)
		assert.Contains(t, terminal.Message, "at least one channel is required")
	}

	assert.NotContains(t, rule.Annotations, resourcesv1alpha1.AnnotationCreateAttempt)

	select {
	case <-closed:
	case <-time.After(2 * time.Second):
		t.Fatal("reconcile left the SigNoz connection idle")
	}
}

func TestMirroredResourceInputs(t *testing.T) {
	rule := &resourcesv1alpha1.Rule{ObjectMeta: metav1.ObjectMeta{Generation: 1, UID: "original"}}
	edited := rule.DeepCopy()
	edited.Generation++

	pinned := rule.DeepCopy()
	pinned.Annotations = map[string]string{resourcesv1alpha1.AnnotationSigNozResourceID: "remote-id"}

	deleting := rule.DeepCopy()
	now := metav1.Now()
	deleting.DeletionTimestamp = &now

	replaced := rule.DeepCopy()
	replaced.UID = "replacement"

	testCases := []struct {
		name         string
		old, updated *resourcesv1alpha1.Rule
	}{
		{"ChangeSpec", rule, edited},
		{"PinRemote", rule, pinned},
		{"UnpinRemote", pinned, rule},
		{"StartDeletion", rule, deleting},
		{"ReplaceWithSameName", rule, replaced},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			update := event.UpdateEvent{ObjectOld: testCase.old, ObjectNew: testCase.updated}
			assert.True(t, shouldReconcileUpdate(update))
		})
	}
}
