package models

// Category represents a pet category
type Category struct {
	ID   int64  `json:"id" xml:"id"`
	Name string `json:"name" xml:"name"`
}

// Tag represents a pet tag
type Tag struct {
	ID   int64  `json:"id" xml:"id"`
	Name string `json:"name" xml:"name"`
}

// Pet represents a pet in the store
type Pet struct {
	ID        int64     `json:"id,omitempty" xml:"id"`
	Category  *Category `json:"category,omitempty" xml:"category"`
	Name      string    `json:"name" xml:"name"`
	PhotoUrls []string  `json:"photoUrls" xml:"photoUrl"`
	Tags      []Tag     `json:"tags,omitempty" xml:"tag"`
	Status    string    `json:"status,omitempty" xml:"status"`
}

// ApiResponse represents a generic API response
type ApiResponse struct {
	Code    int    `json:"code,omitempty" xml:"code"`
	Type    string `json:"type,omitempty" xml:"type"`
	Message string `json:"message,omitempty" xml:"message"`
}

// Order represents a store order
type Order struct {
	ID       int64  `json:"id,omitempty" xml:"id"`
	PetID    int64  `json:"petId,omitempty" xml:"petId"`
	Quantity int32  `json:"quantity,omitempty" xml:"quantity"`
	ShipDate string `json:"shipDate,omitempty" xml:"shipDate"`
	Status   string `json:"status,omitempty" xml:"status"`
	Complete bool   `json:"complete,omitempty" xml:"complete"`
}

// User represents a user
type User struct {
	ID         int64  `json:"id,omitempty" xml:"id"`
	Username   string `json:"username,omitempty" xml:"username"`
	FirstName  string `json:"firstName,omitempty" xml:"firstName"`
	LastName   string `json:"lastName,omitempty" xml:"lastName"`
	Email      string `json:"email,omitempty" xml:"email"`
	Password   string `json:"password,omitempty" xml:"password"`
	Phone      string `json:"phone,omitempty" xml:"phone"`
	UserStatus int32  `json:"userStatus,omitempty" xml:"userStatus"`
}
