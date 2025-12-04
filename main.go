package main

import (
	"ecommerce/config"
	"ecommerce/rest"
	"fmt"
)

func main() {
	rest.Start()
}

func init() {
	err := config.LoadEnv(".env")
	if err != nil {
		fmt.Println("Error loading .env file:", err)
		return
	}
	fmt.Println("Environment variables loaded successfully")

}
