package main

import "context"

type accountResolver struct {
	server *Server
}

func (r *accountResolver) Orders(ctx context.Context, obj *Account) ([]*Order, error) {
	// This will be implemented when order service is available
	// For now, return empty orders
	return []*Order{}, nil
}