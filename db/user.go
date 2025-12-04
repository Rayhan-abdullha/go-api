package db

type User struct {
	ID          int    `json:"id"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Description string `json:"description"`
	Password    string `json:"password"`
	IsShopOwner string `json:"is_shop_owner"`
}

var users []User

func (u User) Store() User {
	users = append(users, u)
	return u
}
func (User) GetAllUsers() []User {
	return users
}
func (u User) FindById(id int) *User {
	for _, user := range users {
		if user.ID == id {
			return &user
		}
	}
	return nil
}
