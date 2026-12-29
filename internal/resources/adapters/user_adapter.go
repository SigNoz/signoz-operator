package adapters

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/SigNoz/signoz-operator/api/resources/v1alpha1"
	"github.com/SigNoz/signoz-operator/internal/clients"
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
	query := fmt.Sprintf("email = '%s' AND status != 'deleted'", userFilterEscaper.Replace(email))

	return findByPageWithParams(ctx, c, usersPath, url.Values{"query": {query}}, "users", "email", email)
}
