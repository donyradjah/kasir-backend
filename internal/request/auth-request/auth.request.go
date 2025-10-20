package auth_request

type LoginPayload struct {
	Username string `json:"username" validate:"required,min=3,username_format"`
	Password string `json:"password" validate:"required,min=8"`
}
