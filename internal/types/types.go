package types

type Student struct {
	ID    int64  `json:"id"`
	Name  string `validate:"required" json:"name"`
	Email string `validate:"required,email" json:"email"`
	Age   int    `validate:"required,min=0,max=120" json:"age"`
}
