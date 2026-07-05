package models

type Product struct {
	Code    string
	Name    string
	Price   int64
	TaxRate float64
}

type LineItem struct {
	Product  Product
	Quantity int
}

func (i LineItem) LineTotal() int64 {
	return i.Product.Price * int64(i.Quantity)
}

func (i LineItem) Tax() int64 {
	return int64(float64(i.LineTotal()) * i.Product.TaxRate)
}
