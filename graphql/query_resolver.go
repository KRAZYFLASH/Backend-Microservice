package main

import "context"

type queryResolver struct {
	server *Server
}

func (r *queryResolver) Accounts(ctx context.Context, pagination *PaginationInput, id *string) ([]*Account, error) {
	if id != nil {
		acc, err := r.server.accountClient.GetAccount(ctx, *id)
		if err != nil {
			return nil, err
		}
		if acc == nil {
			return []*Account{}, nil
		}
		return []*Account{
			{
				ID:     acc.ID,
				Name:   acc.Name,
				Orders: []*Order{}, // To be implemented when order service is available
			},
		}, nil
	}

	skip := uint64(0)
	take := uint64(100)

	if pagination != nil {
		if pagination.Skip != nil {
			skip = uint64(*pagination.Skip)
		}
		if pagination.Take != nil {
			take = uint64(*pagination.Take)
		}
	}

	accounts, err := r.server.accountClient.GetAccounts(ctx, skip, take)
	if err != nil {
		return nil, err
	}

	result := []*Account{}
	for _, acc := range accounts {
		result = append(result, &Account{
			ID:     acc.ID,
			Name:   acc.Name,
			Orders: []*Order{}, // To be implemented when order service is available
		})
	}

	return result, nil
}

func (r *queryResolver) Products(ctx context.Context, pagination *PaginationInput, query *string, id *string) ([]*Product, error) {
	if id != nil {
		prod, err := r.server.catalogClient.GetProduct(ctx, *id)
		if err != nil {
			return nil, err
		}
		if prod == nil {
			return []*Product{}, nil
		}
		return []*Product{
			{
				ID:          prod.ID,
				Name:        prod.Name,
				Description: prod.Description,
				Price:       prod.Price,
			},
		}, nil
	}

	skip := uint64(0)
	take := uint64(100)
	searchQuery := ""

	if pagination != nil {
		if pagination.Skip != nil {
			skip = uint64(*pagination.Skip)
		}
		if pagination.Take != nil {
			take = uint64(*pagination.Take)
		}
	}

	if query != nil {
		searchQuery = *query
	}

	products, err := r.server.catalogClient.GetProducts(ctx, skip, take, searchQuery)
	if err != nil {
		return nil, err
	}

	result := []*Product{}
	for _, prod := range products {
		result = append(result, &Product{
			ID:          prod.ID,
			Name:        prod.Name,
			Description: prod.Description,
			Price:       prod.Price,
		})
	}

	return result, nil
}