package adapters

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/SigNoz/signoz-operator/internal/clients"
	"github.com/SigNoz/signoz-operator/internal/errors"
	"github.com/SigNoz/signoz-operator/internal/providerconfig"
	"github.com/SigNoz/signoz-operator/internal/resources/resourcestest"
)

const (
	nameField    = "name"
	prodIdentity = "prod"
)

func TestFindByField(t *testing.T) {
	testCases := []struct {
		name        string
		field       string
		identity    string
		status      int
		body        string
		expectedIDs []string
		expectedErr string
	}{
		{
			name:        "NameMatches_OneID",
			field:       nameField,
			identity:    prodIdentity,
			status:      http.StatusOK,
			body:        `{"status":"success","data":[{"id":"1","name":"dev"},{"id":"2","name":"prod"}]}`,
			expectedIDs: []string{"2"},
		},
		{
			name:     "NoEntryMatches_NoID",
			field:    nameField,
			identity: prodIdentity,
			status:   http.StatusOK,
			body:     `{"status":"success","data":[{"id":"1","name":"dev"}]}`,
		},
		{
			name:        "TwoEntriesShareTheName_BothIDs",
			field:       nameField,
			identity:    prodIdentity,
			status:      http.StatusOK,
			body:        `{"status":"success","data":[{"id":"1","name":"prod"},{"id":"2","name":"prod"}]}`,
			expectedIDs: []string{"1", "2"},
		},
		{
			name:        "IdentityInAnotherField_OneID",
			field:       "alert",
			identity:    "high latency",
			status:      http.StatusOK,
			body:        `{"status":"success","data":[{"id":"1","alert":"high latency"},{"id":"2","alert":"low disk"}]}`,
			expectedIDs: []string{"1"},
		},
		{
			name:     "NameMatchIsCaseSensitive_NoID",
			field:    nameField,
			identity: prodIdentity,
			status:   http.StatusOK,
			body:     `{"status":"success","data":[{"id":"1","name":"Prod"}]}`,
		},
		{
			name:        "EmptyList_NoID",
			field:       nameField,
			identity:    prodIdentity,
			status:      http.StatusOK,
			body:        `{"status":"success","data":[]}`,
			expectedIDs: nil,
		},
		{
			name:        "ResponseCarriesNoData_Error",
			field:       nameField,
			identity:    prodIdentity,
			status:      http.StatusOK,
			body:        `{"status":"success"}`,
			expectedErr: "response carries no data list",
		},
		{
			name:        "DataIsNotAList_Error",
			field:       nameField,
			identity:    prodIdentity,
			status:      http.StatusOK,
			body:        `{"status":"success","data":{"id":"1","name":"prod"}}`,
			expectedErr: "response carries no data list",
		},
		{
			name:        "MatchingEntryCarriesNoID_Error",
			field:       nameField,
			identity:    prodIdentity,
			status:      http.StatusOK,
			body:        `{"status":"success","data":[{"name":"prod"}]}`,
			expectedErr: "list entry carries no id",
		},
		{
			name:        "ServerRejectsTheRequest_Error",
			field:       nameField,
			identity:    prodIdentity,
			status:      http.StatusForbidden,
			body:        `{"error":"no access"}`,
			expectedErr: "the server rejected the credential (HTTP 403)",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var requested *http.Request

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requested = r

				w.WriteHeader(testCase.status)
				_, _ = w.Write([]byte(testCase.body))
			}))
			defer server.Close()

			endpoint, err := url.Parse(server.URL)
			require.NoError(t, err)

			obj := resourcestest.NewMockObject(t)
			obj.EXPECT().Identity().Return(testCase.identity, nil)

			c := clients.New(&providerconfig.ResolvedProviderConfigSpec{Endpoint: endpoint})

			matches, err := findByField(context.Background(), c, obj, "/api/v1/things", testCase.field)

			require.Equal(t, http.MethodGet, requested.Method)
			assert.Equal(t, "/api/v1/things", requested.URL.Path)

			if testCase.expectedErr != "" {
				assert.ErrorContains(t, err, testCase.expectedErr)
				return
			}

			require.NoError(t, err)
			require.Len(t, matches, len(testCase.expectedIDs))

			for i, expectedID := range testCase.expectedIDs {
				require.NotNil(t, matches[i].ID)
				assert.Equal(t, expectedID, *matches[i].ID)
			}
		})
	}
}

func TestFindByFieldIdentityError(t *testing.T) {
	obj := resourcestest.NewMockObject(t)
	obj.EXPECT().Identity().Return("", errors.New(errors.ReasonInvalidInput, "objectTemplate: not valid JSON"))

	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("Find reached the server without an identity")
	}))
	defer server.Close()

	endpoint, err := url.Parse(server.URL)
	require.NoError(t, err)

	c := clients.New(&providerconfig.ResolvedProviderConfigSpec{Endpoint: endpoint})

	matches, err := findByField(context.Background(), c, obj, "/api/v1/things", nameField)

	assert.Nil(t, matches)
	assert.ErrorContains(t, err, "objectTemplate: not valid JSON")
}

func TestFindByPage(t *testing.T) {
	const pagedPath = "/api/v2/things"

	testCases := []struct {
		name          string
		field         string
		identity      string
		pages         []string
		status        int
		expectedPages int
		expectedIDs   []string
		expectedErr   string
	}{
		{
			name:     "MatchesAcrossPages_AllIDs",
			field:    nameField,
			identity: prodIdentity,
			pages: []string{
				`{"status":"success","data":{"things":[{"id":"1","name":"prod"},{"id":"2","name":"dev"}],"total":101}}`,
				`{"status":"success","data":{"things":[{"id":"3","name":"prod"}],"total":101}}`,
			},
			status:        http.StatusOK,
			expectedPages: 2,
			expectedIDs:   []string{"1", "3"},
		},
		{
			name:          "TotalReachedOnFirstPage_OnePage",
			field:         nameField,
			identity:      prodIdentity,
			pages:         []string{`{"status":"success","data":{"things":[{"id":"1","name":"prod"}],"total":1}}`},
			status:        http.StatusOK,
			expectedPages: 1,
			expectedIDs:   []string{"1"},
		},
		{
			name:     "TotalOvercounts_StopsOnEmptyPage",
			field:    nameField,
			identity: prodIdentity,
			pages: []string{
				`{"status":"success","data":{"things":[{"id":"1","name":"dev"}],"total":500}}`,
				`{"status":"success","data":{"things":[],"total":500}}`,
			},
			status:        http.StatusOK,
			expectedPages: 2,
		},
		{
			name:     "IdentityInAnotherField_OneID",
			field:    "alert",
			identity: "high latency",
			pages: []string{
				`{"status":"success","data":{"things":[{"id":"1","alert":"high latency","name":"high latency copy"},{"id":"2","alert":"low disk"}],"total":2}}`,
			},
			status:        http.StatusOK,
			expectedPages: 1,
			expectedIDs:   []string{"1"},
		},
		{
			name:          "NameMatchIsCaseSensitive_NoID",
			field:         nameField,
			identity:      prodIdentity,
			pages:         []string{`{"status":"success","data":{"things":[{"id":"1","name":"Prod"}],"total":1}}`},
			status:        http.StatusOK,
			expectedPages: 1,
		},
		{
			name:          "ResponseCarriesNoData_Error",
			field:         nameField,
			identity:      prodIdentity,
			pages:         []string{`{"status":"success"}`},
			status:        http.StatusOK,
			expectedPages: 1,
			expectedErr:   "response carries no data",
		},
		{
			name:          "ListIsNotAnArray_Error",
			field:         nameField,
			identity:      prodIdentity,
			pages:         []string{`{"status":"success","data":{"things":{"id":"1","name":"prod"},"total":1}}`},
			status:        http.StatusOK,
			expectedPages: 1,
			expectedErr:   "could not parse things list",
		},
		{
			name:          "MatchingEntryCarriesNoID_Error",
			field:         nameField,
			identity:      prodIdentity,
			pages:         []string{`{"status":"success","data":{"things":[{"name":"prod"}],"total":1}}`},
			status:        http.StatusOK,
			expectedPages: 1,
			expectedErr:   "list entry carries no id",
		},
		{
			name:          "ServerRejectsTheRequest_Error",
			field:         nameField,
			identity:      prodIdentity,
			pages:         []string{`{"error":"no access"}`},
			status:        http.StatusForbidden,
			expectedPages: 1,
			expectedErr:   "the server rejected the credential (HTTP 403)",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			requestedPages := 0

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, pagedPath, r.URL.Path)
				assert.Equal(t, strconv.Itoa(findPageLimit), r.URL.Query().Get("limit"))
				assert.Equal(t, strconv.Itoa(requestedPages*findPageLimit), r.URL.Query().Get("offset"))

				if requestedPages >= len(testCase.pages) {
					t.Errorf("unexpected request for page %d", requestedPages)
					w.WriteHeader(http.StatusNotFound)
					return
				}

				body := testCase.pages[requestedPages]
				requestedPages++

				w.WriteHeader(testCase.status)
				_, _ = w.Write([]byte(body))
			}))
			defer server.Close()

			endpoint, err := url.Parse(server.URL)
			require.NoError(t, err)

			obj := resourcestest.NewMockObject(t)
			obj.EXPECT().Identity().Return(testCase.identity, nil)

			matches, err := findByPage(context.Background(), clients.New(&providerconfig.ResolvedProviderConfigSpec{Endpoint: endpoint}), obj, pagedPath, "things", testCase.field)

			assert.Equal(t, testCase.expectedPages, requestedPages)

			if testCase.expectedErr != "" {
				assert.ErrorContains(t, err, testCase.expectedErr)
				return
			}

			require.NoError(t, err)

			ids := make([]string, 0, len(matches))
			for _, match := range matches {
				require.NotNil(t, match.ID)
				ids = append(ids, *match.ID)
			}

			assert.ElementsMatch(t, testCase.expectedIDs, ids)
		})
	}
}

func TestFindByPageWithParams(t *testing.T) {
	testCases := []struct {
		name        string
		params      url.Values
		identity    string
		pages       []string
		expectedIDs []string
	}{
		{
			name:     "FilterSentWithEveryPage_AllIDs",
			params:   url.Values{"query": {`owner = 'o\'neil+ops' AND state != 'gone'`}},
			identity: "billing",
			pages: []string{
				`{"status":"success","data":{"items":[{"id":"1","title":"billing"}],"total":101}}`,
				`{"status":"success","data":{"items":[{"id":"2","title":"billing"}],"total":101}}`,
			},
			expectedIDs: []string{"1", "2"},
		},
		{
			name:        "FilterReturnsAnotherEntry_SkipsIt",
			params:      url.Values{"query": {"title CONTAINS 'search'"}},
			identity:    "search",
			pages:       []string{`{"status":"success","data":{"items":[{"id":"3","title":"search-old"},{"id":"4","title":"search"}],"total":2}}`},
			expectedIDs: []string{"4"},
		},
		{
			name:     "NoParams_NoID",
			identity: "checkout",
			pages:    []string{`{"status":"success","data":{"items":[],"total":0}}`},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			requestedPages := 0

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, testCase.params.Get("query"), r.URL.Query().Get("query"))
				assert.Equal(t, strconv.Itoa(requestedPages*findPageLimit), r.URL.Query().Get("offset"))

				if requestedPages >= len(testCase.pages) {
					t.Errorf("unexpected request for page %d", requestedPages)
					w.WriteHeader(http.StatusNotFound)
					return
				}

				body := testCase.pages[requestedPages]
				requestedPages++

				_, _ = w.Write([]byte(body))
			}))
			defer server.Close()

			endpoint, err := url.Parse(server.URL)
			require.NoError(t, err)

			c := clients.New(&providerconfig.ResolvedProviderConfigSpec{Endpoint: endpoint})

			matches, err := findByPageWithParams(context.Background(), c, "/api/v3/items", testCase.params, "items", "title", testCase.identity)
			require.NoError(t, err)

			assert.Equal(t, len(testCase.pages), requestedPages)

			ids := make([]string, 0, len(matches))
			for _, match := range matches {
				require.NotNil(t, match.ID)
				ids = append(ids, *match.ID)
			}

			assert.ElementsMatch(t, testCase.expectedIDs, ids)
		})
	}
}
