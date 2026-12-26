package cmdutil

import (
	"context"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/api"
	"github.com/replicatedhq/replicated/pkg/types"
)

// ResolveCustomer looks up a customer by ID first, then by name in the current app.
// archived controls whether the name lookup matches archived or active customers.
func (r *Application) ResolveCustomer(ctx context.Context, client *api.Client, nameOrID string, archived bool) (*types.Customer, error) {
	c, err := client.GetCustomerByID(ctx, nameOrID)
	if err == nil {
		return c, nil
	}
	if !errors.Is(err, api.ErrNotFound) {
		return nil, errors.Wrapf(err, "find customer %q", nameOrID)
	}

	if !r.HasApp() {
		return nil, errors.New("no app specified: app is required when looking up customers by name")
	}

	if archived {
		c, err = client.GetArchivedCustomerByName(ctx, r.AppID, nameOrID)
	} else {
		c, err = client.GetCustomerByName(ctx, r.AppID, nameOrID)
	}
	if err != nil {
		// ErrCustomerNotFound already names the customer.
		var notFound api.ErrCustomerNotFound
		if errors.As(err, &notFound) {
			return nil, err
		}
		return nil, errors.Wrapf(err, "find customer %q", nameOrID)
	}

	return c, nil
}
