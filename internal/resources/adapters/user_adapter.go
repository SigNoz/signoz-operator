package adapters

import (
	"context"
	"fmt"
	"net/url"

	"github.com/SigNoz/signoz-operator/api/resources/v1alpha1"
	"github.com/SigNoz/signoz-operator/internal/clients"
	"github.com/SigNoz/signoz-operator/internal/resources"
)

const usersPath = "/api/v3/users"

var (
	_ resources.Adapter = &UserAdapter{}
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

	// SigNoz keeps deleted users, and their email can be used again.
	query := fmt.Sprintf("email = '%s' AND status != 'deleted'", identity)

	return findByPageWithParams(ctx, c, usersPath, url.Values{"query": {query}}, "users", "email", identity)
}
