package model

type CartItem struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

type CartLine struct {
	Product   *Product
	Quantity  int
	LineTotal int
}

type Cart struct {
	Lines    []CartLine
	Subtotal int
	Tax      int
	Shipping int
	Total    int
	Currency string
}
