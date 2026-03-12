package types

type Student struct {
	Id    int64  `json:"id"`
	Name  string `json:"name" validate:"required,min=3"`
	Email string `json:"email" validate:"required,email"`
	Age   int    `json:"age" validate:"required"`
}

type UpdateStudent struct {
	Name  *string `json:"name" validate:"omitempty,min=3"`
	Email *string `json:"email" validate:"omitempty,email"`
	Age   *int    `json:"age" validate:"omitempty"`
}

type Response struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}
