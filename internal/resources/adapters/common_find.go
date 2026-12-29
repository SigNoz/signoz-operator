package adapters

import (
	"context"
	"maps"
	"net/http"
	"net/url"
	"strconv"

	"github.com/tidwall/gjson"

	"github.com/SigNoz/signoz-operator/api/resources/v1alpha1"
	"github.com/SigNoz/signoz-operator/internal/clients"
	"github.com/SigNoz/signoz-operator/internal/errors"
	"github.com/SigNoz/signoz-operator/internal/resources"
)

// findByField lists path and returns the metadata of every entry whose field
// holds the object's identity. It serves the kinds whose list endpoint answers
// with a flat data array and no server-side filter.
func findByField(ctx context.Context, c clients.SigNoz, obj resources.Object, path, field string) ([]*v1alpha1.SigNozResource, error) {
	identity, err := obj.Identity()
	if err != nil {
		return nil, err
	}

	status, result, err := c.Exchange(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	if err := errors.NewFromHTTPResponse(status, result); err != nil {
		return nil, err
	}

	data := gjson.GetBytes(result, "data")
	if !data.Exists() || !data.IsArray() {
		return nil, errors.New(errors.ReasonInternal, "find: response carries no data list")
	}

	var matches []*v1alpha1.SigNozResource

	for _, entry := range data.Array() {
		if entry.Get(field).String() != identity {
			continue
		}

		id := entry.Get("id").String()
		if id == "" {
			return nil, errors.New(errors.ReasonInternal, "find: list entry carries no id")
		}

		matches = append(matches, &v1alpha1.SigNozResource{ID: &id})
	}

	return matches, nil
}

const findPageLimit = 100

// Expects {data: {<listKey>: [...], total}} and walks every page because
// these endpoints cannot filter by the identity field.
func findByPage(ctx context.Context, c clients.SigNoz, obj resources.Object, path, listKey, field string) ([]*v1alpha1.SigNozResource, error) {
	identity, err := obj.Identity()
	if err != nil {
		return nil, err
	}

	return findByPageWithParams(ctx, c, path, nil, listKey, field, identity)
}

// findByPageWithParams is findByPage with query params, such as a filter, sent
// with every page request, and the identity to match given by the caller.
func findByPageWithParams(ctx context.Context, c clients.SigNoz, path string, params url.Values, listKey, field, identity string) ([]*v1alpha1.SigNozResource, error) {
	pageParams := url.Values{}
	maps.Copy(pageParams, params)
	pageParams.Set("limit", strconv.Itoa(findPageLimit))

	var matches []*v1alpha1.SigNozResource

	for offset := 0; ; offset += findPageLimit {
		pageParams.Set("offset", strconv.Itoa(offset))

		status, result, err := c.Exchange(ctx, http.MethodGet, path+"?"+pageParams.Encode(), nil)
		if err != nil {
			return nil, err
		}

		if err := errors.NewFromHTTPResponse(status, result); err != nil {
			return nil, err
		}

		data := gjson.GetBytes(result, "data")
		if !data.Exists() {
			return nil, errors.New(errors.ReasonInternal, "find: response carries no data")
		}

		list := data.Get(listKey)
		if list.Exists() && !list.IsArray() {
			return nil, errors.New(errors.ReasonInternal, "find: could not parse "+listKey+" list")
		}

		entries := list.Array()
		for _, entry := range entries {
			if entry.Get(field).String() != identity {
				continue
			}

			id := entry.Get("id").String()
			if id == "" {
				return nil, errors.New(errors.ReasonInternal, "find: list entry carries no id")
			}

			matches = append(matches, &v1alpha1.SigNozResource{ID: &id})
		}

		// The empty-page guard terminates the walk even if total overcounts.
		if len(entries) == 0 || offset+len(entries) >= int(data.Get("total").Int()) {
			return matches, nil
		}
	}
}
