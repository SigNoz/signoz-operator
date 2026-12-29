package adapters

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"github.com/tidwall/gjson"

	"github.com/SigNoz/signoz-operator/api/resources/v1alpha1"
	"github.com/SigNoz/signoz-operator/internal/clients"
	"github.com/SigNoz/signoz-operator/internal/errors"
	"github.com/SigNoz/signoz-operator/internal/resources"
)

const usersPath = "/api/v3/users"

var (
	_ resources.Adapter = &UserAdapter{}

	userFilterEscaper = strings.NewReplacer(`\`, `\\`, `'`, `\'`)
)

type UserAdapter struct {
	commonTransport
}

func NewUserAdapter() *UserAdapter {
	return &UserAdapter{}
}

func (*UserAdapter) Find(ctx context.Context, c clients.SigNoz, obj resources.Object) ([]*v1alpha1.SigNozResource, error) {
	identity, err := obj.Identity()
	if err != nil {
		return nil, err
	}

	// SigNoz stores emails trimmed and lowercased, and its filter is case-sensitive.
	email := strings.ToLower(strings.TrimSpace(identity))

	// SigNoz keeps deleted users, and their email can be used again.
	query := "email = '" + userFilterEscaper.Replace(email) + "' AND status != 'deleted'"

	status, result, err := c.Exchange(ctx, http.MethodGet, usersPath+"?query="+url.QueryEscape(query), nil)
	if err != nil {
		return nil, err
	}

	if err := errors.NewFromHTTPResponse(status, result); err != nil {
		return nil, err
	}

	data := gjson.GetBytes(result, "data.users")
	if !data.Exists() {
		return nil, errors.New(errors.ReasonInternal, "find: response carries no users")
	}

	var users []struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	}
	if err := json.Unmarshal([]byte(data.Raw), &users); err != nil {
		return nil, errors.Wrap(err, errors.ReasonInternal, "find: could not parse user list")
	}

	var matches []*v1alpha1.SigNozResource

	for _, user := range users {
		if user.Email == email {
			matches = append(matches, &v1alpha1.SigNozResource{ID: &user.ID})
		}
	}

	return matches, nil
}
