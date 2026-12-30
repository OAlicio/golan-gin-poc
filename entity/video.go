package entity

type Person struct {
	FirstName string `json:"firstname" binding:"required"`
	LastName  string `json:"lastname" binding:"required"`
	Age       int8   `json:"age" binding:"gte=1,lte=130"` //greater than or equal, lower than or equal
	Email     string `json:"email" binding:"required,email"`
}

type Video struct {
	Title       string `json:"title" binding:"min=2,max=255" validate:"is-cool"`
	Description string `json:"description" binding:"max=126"`
	URL         string `json:"url" binding:"required,url"` //url expects a valid url
	Author      Person `json:"author" binding:"required"`
}
