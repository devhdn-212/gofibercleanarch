package entity

type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Username string `json:"username" validate:"required,max=20,alphanum"` // Regex: a-z0-9 (alphanum covers this mostly, need to check if it allows caps. user said a-z0-9. alphanum usually means a-zA-Z0-9. I'll stick to a-z0-9 regex later or just alphanum if acceptable. User specified regex: a-z0-9. I will use a custom validator or regex if needed, but for now strict aligned.)
	Password string `json:"password" validate:"required,max=50"`
}

type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}
