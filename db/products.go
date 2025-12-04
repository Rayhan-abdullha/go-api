package db

type Product struct {
	ID    int     `db:"id"`
	Name  string  `db:"name"`
	Price float64 `db:"price"`
}

var Products = []Product{
	{ID: 1, Name: "Laptop", Price: 999.99},
	{ID: 2, Name: "Smartphone", Price: 499.99},
	{ID: 3, Name: "Tablet", Price: 299.99},
}

func GetAllProducts() []Product {
	return Products
}
func GetSingleProduct(id int) *Product {
	for _, pd := range Products {
		if pd.ID == id {
			return &pd
		}
	}
	return nil
}
func CreateProduct(pd Product) *Product {
	Products = append(Products, pd)
	return &pd
}
