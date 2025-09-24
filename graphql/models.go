package main

// type Order struct {
// 	ID        string  `json:"id"`
// 	ProductID string  `json:"productId"`
// 	Quantity  int     `json:"quantity"`
// 	Price     float64 `json:"price"`
// }

type Account struct {
	ID     string   `json:"id"`
	Name   string   `json:"name"`
	Orders []*Order `json:"orders"`
}