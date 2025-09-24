package main

import "context"

type mutationResolver struct {
	server *Server
}

func (r *mutationResolver) CreateAccount(ctx context.Context, account AccountInput) (*Account, error) {
	acc, err := r.server.accountClient.PostAccount(ctx, account.Name)
	if err != nil {
		return nil, err
	}

	return &Account{
		ID:     acc.ID,
		Name:   acc.Name,
		Orders: []*Order{}, // Empty orders for new account
	}, nil
}

func (r *mutationResolver) CreateProduct(ctx context.Context, product ProductInput) (*Product, error) {
	prod, err := r.server.catalogClient.PostProduct(ctx, product.Name, product.Description, product.Price)
	if err != nil {
		return nil, err
	}

	return &Product{
		ID:          prod.ID,
		Name:        prod.Name,
		Description: prod.Description,
		Price:       prod.Price,
	}, nil
}

func (r *mutationResolver) CreateOrder(ctx context.Context, order OrderInput) (*Order, error) {
	// This will be implemented when order service is available
	// For now, return a placeholder implementation
	return nil, nil
}