package utils

import (
	"ecommerce/db"
)

func GetProducts() []db.Product {
	return db.Products
}

func AddProduct(product db.Product) {
	db.Products = append(db.Products, product)
}
