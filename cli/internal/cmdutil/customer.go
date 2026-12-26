package cmdutil

import (
	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/kotsclient"
	"github.com/replicatedhq/replicated/pkg/platformclient"
	"github.com/replicatedhq/replicated/pkg/types"
)

// ResolveCustomer looks up a customer by ID first, then by name in the current app.
// archived controls whether the name lookup matches archived or active customers.
func (r *Dependencies) ResolveCustomer(nameOrID string, archived bool) (*types.Customer, error) {
	c, err := r.API.GetCustomerByID(nameOrID)
	if err == nil {
		return c, nil
	}
	if errors.Cause(err) != platformclient.ErrNotFound {
		return nil, errors.Wrapf(err, "find customer %q", nameOrID)
	}

	if !r.HasApp() {
		return nil, errors.New("no app specified: app is required when looking up customers by name")
	}

	if archived {
		c, err = r.API.GetArchivedCustomerByName(r.AppID, nameOrID)
	} else {
		c, err = r.API.GetCustomerByName(r.AppID, nameOrID)
	}
	if err != nil {
		// ErrCustomerNotFound already names the customer.
		var notFound kotsclient.ErrCustomerNotFound
		if errors.As(err, &notFound) {
			return nil, err
		}
		return nil, errors.Wrapf(err, "find customer %q", nameOrID)
	}

	return c, nil
}
