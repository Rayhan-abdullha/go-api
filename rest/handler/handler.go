package handler

import (
	"crypto/sha256"
	"ecommerce/db"
	"ecommerce/utils"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
)

func HelloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, World again!")
}

func ProductsHandler(w http.ResponseWriter, r *http.Request) {
	products := utils.GetProducts()

	encode := json.NewEncoder(w)
	encode.Encode(products)
}

func CreateProductHandler(w http.ResponseWriter, r *http.Request) {
	var product db.Product
	err := json.NewDecoder(r.Body).Decode(&product)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	product.ID = len(utils.GetProducts()) + 1
	utils.AddProduct(product)
	w.WriteHeader(201)
	fmt.Fprintf(w, "Product created with ID: %d", product.ID)
}
func base64Convert(pass string) string {
	byteArr := []byte(pass)
	enc := base64.StdEncoding.WithPadding(base64.NoPadding)
	return enc.EncodeToString(byteArr)
}
func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	var user db.User
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	user.ID = len(db.User{}.GetAllUsers()) + 1
	if user.FirstName == "" || user.LastName == "" || user.Description == "" || user.Password == "" || user.IsShopOwner == "" {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	base4Pass := base64Convert(user.Password)
	data := []byte(base4Pass)
	hash := sha256.Sum256(data)
	enc := base64.StdEncoding.WithPadding(base64.NoPadding)
	hasingPass := enc.EncodeToString(hash[:])
	user.Password = hasingPass
	user.Store()
	w.WriteHeader(201)
	fmt.Fprintf(w, "User created with ID: %d", user.ID)
}
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	type Claim struct {
		FirstName string `json:"first_name"`
		Password  string `json:"password"`
	}
	d := &Claim{}
	data := json.NewDecoder(r.Body)
	data.Decode(&d)

	jwt := utils.CreateJwt("secret", utils.Claim{
		Sub:         "1",
		FirstName:   d.FirstName,
		LastName:    "last_name",
		Email:       "email",
		IsShopOwner: "false",
	})

	encode := json.NewEncoder(w)
	type Res struct {
		JWT  string "json:jwt"
		data Claim
	}
	encode.Encode(Res{
		JWT: jwt,
		data: Claim{
			FirstName: d.FirstName,
			Password:  d.Password,
		},
	})
}
func GetUserHandler(w http.ResponseWriter, r *http.Request) {
	users := db.User{}.GetAllUsers()
	encode := json.NewEncoder(w)
	encode.Encode(users)
}
