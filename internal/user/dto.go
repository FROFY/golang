package user

type UserRequest struct {
	Name       string `json:"name" binding:"required"`
	SecondName string `json:"second_name" binding:"required"`
	Age        *uint  `json:"age,omitempty"`
	Email      string `json:"email" binding:"required,email"`
}

type UserResponse struct {
	ID         uint   `json:"id"`
	Name       string `json:"name"`
	SecondName string `json:"second_name,omitempty"`
	Age        *uint  `json:"age,omitempty"`
	Email      string `json:"email"`
}

type UserRequestFilter struct {
	Limit  int `form:"limit"`
	Offset int `form:"offset"`
}

func (urf *UserRequestFilter) Normalize() {
	if urf.Limit <= 0 {
		urf.Limit = 10
	}
	if urf.Limit > 100 {
		urf.Limit = 100
	}
	if urf.Offset <= 0 {
		urf.Offset = 0
	}
}

func toResponse(user *User) UserResponse {
	return UserResponse{
		ID:         user.ID,
		Name:       user.Name,
		SecondName: user.SecondName,
		Age:        user.Age,
		Email:      user.Email,
	}
}
