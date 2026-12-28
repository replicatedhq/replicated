package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/pkg/errors"
	"github.com/replicatedhq/replicated/pkg/types"
)

var _ error = ErrCustomerNotFound{}

type ErrCustomerNotFound struct {
	Name string
	// Archived is set when the lookup only matched archived customers.
	Archived bool
}

func (e ErrCustomerNotFound) Error() string {
	if e.Archived {
		return fmt.Sprintf("no archived customer named %q found; it may not be archived", e.Name)
	}
	return fmt.Sprintf("customer %q not found", e.Name)
}

type CustomerListResponse struct {
	Customers      []types.Customer `json:"customers"`
	TotalCustomers int              `json:"totalCustomers"`
}

func (c *Client) ListCustomers(ctx context.Context, appID string, includeTest bool) ([]types.Customer, error) {
	allCustomers := []types.Customer{}
	page := 0
	for {
		resp := CustomerListResponse{}
		path := fmt.Sprintf("/v3/app/%s/customers?currentPage=%d", appID, page)
		if includeTest {
			path = fmt.Sprintf("%s&includeTest=true", path)
		}
		err := c.DoJSON(ctx, "GET", path, http.StatusOK, nil, &resp)
		if err != nil {
			return nil, errors.Wrapf(err, "list customers page %d", page)
		}

		allCustomers = append(allCustomers, resp.Customers...)

		if (resp.TotalCustomers > 0 && len(allCustomers) >= resp.TotalCustomers) || len(resp.Customers) == 0 {
			break
		}

		page = page + 1
	}

	return allCustomers, nil
}

func (c *Client) GetCustomerByNameOrId(ctx context.Context, appID string, nameOrId string) (*types.Customer, error) {
	customer, err := c.GetCustomerByID(ctx, nameOrId)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return nil, errors.Wrap(err, "get customer by id")
	}

	if customer != nil {
		return customer, nil
	}

	customer, err = c.GetCustomerByName(ctx, appID, nameOrId)
	if err != nil {
		return nil, errors.Wrap(err, "get customer by name")
	}

	return customer, nil
}

type CustomerGetResponse struct {
	Customer types.Customer `json:"customer"`
}

func (c *Client) GetCustomerByID(ctx context.Context, customerID string) (*types.Customer, error) {
	resp := CustomerGetResponse{}
	err := c.DoJSON(ctx, "GET", fmt.Sprintf("/v3/customer/%s", url.PathEscape(customerID)), http.StatusOK, nil, &resp)
	if err != nil {
		return nil, err
	}
	return &resp.Customer, nil
}

func (c *Client) GetCustomerByName(ctx context.Context, appID string, name string) (*types.Customer, error) {
	return c.getCustomerByName(ctx, appID, name, false)
}

// GetArchivedCustomerByName is like GetCustomerByName but only matches archived customers.
// An archived customer can share its name with an active one, so active customers are skipped.
func (c *Client) GetArchivedCustomerByName(ctx context.Context, appID string, name string) (*types.Customer, error) {
	return c.getCustomerByName(ctx, appID, name, true)
}

func (c *Client) getCustomerByName(ctx context.Context, appID string, name string, archived bool) (*types.Customer, error) {
	// Using the search API, we first to narrow down fuzzy matches to one exact match.
	// Since search API may return stale data, we then also need to use the customer ID to get the exact customer record.
	customers, err := c.listCustomersByName(ctx, appID, name, archived)
	if err != nil {
		return nil, err
	}

	if len(customers) == 0 {
		if archived {
			return nil, ErrCustomerNotFound{Name: name, Archived: true}
		}
		return nil, ErrNotFound
	}

	exactMatches := make([]*types.Customer, 0)
	for _, customer := range customers {
		// include_archived adds archived customers to the results but the search API has no archived-only filter, so filter here.
		// (include_active is unrelated: it filters on recent instance activity.)
		if customer.Name == name && customer.IsArchived == archived {
			exactMatches = append(exactMatches, &customer)
		}
	}

	if len(exactMatches) == 0 {
		return nil, ErrCustomerNotFound{Name: name, Archived: archived}
	}

	if len(exactMatches) > 1 {
		return nil, fmt.Errorf("customer %q is ambiguous, please use customer ID", name)
	}

	customer, err := c.GetCustomerByID(ctx, exactMatches[0].ID)
	if err != nil {
		return nil, err
	}

	return customer, nil
}

// This function will use the search API to find customers by name, which uses fuzzy matching, so it may return multiple customers with similar names.
// In most practical cases, this is still faster than using the /cutomers API to list all customers for the app.
func (c *Client) listCustomersByName(ctx context.Context, appID string, name string, includeArchived bool) ([]types.Customer, error) {
	if name == "" {
		return nil, errors.New("name is required to search customers")
	}

	allCustomers := []types.Customer{}
	offset := 0
	pageSize := 100
	for {
		payload := struct {
			AppID            string `json:"app_id"`
			Offset           int    `json:"offset"`
			PageSize         int    `json:"page_size"`
			Query            string `json:"query"`
			IncludeActive    bool   `json:"include_active"`
			IncluseArchived  bool   `json:"include_archived"`
			IncludeCommunity bool   `json:"include_community"`
			IncludeDev       bool   `json:"include_dev"`
			IncludeInactive  bool   `json:"include_inactive"`
			IncludePaid      bool   `json:"include_paid"`
			IncludeTrial     bool   `json:"include_trial"`
			InstancePreview  bool   `json:"instance_preview"`
		}{
			AppID:            appID,
			Offset:           offset,
			PageSize:         100,
			Query:            fmt.Sprintf("name:%s", name),
			IncludeActive:    true,
			IncluseArchived:  includeArchived,
			IncludeCommunity: true,
			IncludeDev:       true,
			IncludeInactive:  true,
			IncludePaid:      true,
			IncludeTrial:     true,
			InstancePreview:  false,
		}

		resp := struct {
			Customers []types.Customer `json:"customers"`
			TotalHits int              `json:"total_hits"`
		}{}

		err := c.DoJSON(ctx, "POST", "/v3/customers/search", http.StatusOK, payload, &resp)
		if err != nil {
			return nil, errors.Wrapf(err, "search customers offset %d", offset)
		}

		allCustomers = append(allCustomers, resp.Customers...)

		offset = offset + pageSize
		if offset >= resp.TotalHits || len(resp.Customers) == 0 {
			break
		}
	}

	return allCustomers, nil
}
