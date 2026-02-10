package handlers

type RegisterRequest struct {
	Name               string   `json:"name" binding:"required"`
	Email              string   `json:"email" binding:"required,email"`
	Password           string   `json:"password" binding:"required,min=8"`
	PasswordConfirm    string   `json:"password_confirm" binding:"required,eqfield=Password"`
	Gender             string   `json:"gender" binding:"required,oneof=male female non-binary other"`
	Location           string   `json:"location" binding:"required"`
	Age                int      `json:"age" binding:"required,min=18,max=100"`
	Work               string   `json:"work,omitempty"`
	Education          string   `json:"education,omitempty"`
	ReasonOnApp        string   `json:"reason_on_app" binding:"required,oneof=here_to_date looking_for_friends networking something_casual long_term_relationship"`
	Biography          string   `json:"biography,omitempty"`
	Languages          []string `json:"languages,omitempty"`
	Height             float32  `json:"height,omitempty"`
	DrinkingHabits     string   `json:"drinking_habits,omitempty" binding:"omitempty,oneof=never socially regularly prefer_not_to_say"`
	Pets               string   `json:"pets,omitempty" binding:"omitempty,oneof=cats dogs both none other"`
	RelationshipStatus string   `json:"relationship_status,omitempty" binding:"omitempty,oneof=single divorced separated widowed"`
	StarSign           string   `json:"star_sign,omitempty"`
	Interests          []string `json:"interests,omitempty"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type UpdateProfileRequest struct {
	Name               *string  `json:"name,omitempty"`
	Gender             *string  `json:"gender,omitempty" binding:"omitempty,oneof=male female non-binary other"`
	Location           *string  `json:"location,omitempty"`
	Age                *int     `json:"age,omitempty" binding:"omitempty,min=18,max=100"`
	Work               *string  `json:"work,omitempty"`
	Education          *string  `json:"education,omitempty"`
	ReasonOnApp        *string  `json:"reason_on_app,omitempty" binding:"omitempty,oneof=here_to_date looking_for_friends networking something_casual long_term_relationship"`
	Biography          *string  `json:"biography,omitempty"`
	Languages          []string `json:"languages,omitempty"`
	Height             *int     `json:"height,omitempty" binding:"omitempty,min=100,max=250"`
	DrinkingHabits     *string  `json:"drinking_habits,omitempty" binding:"omitempty,oneof=never socially regularly prefer_not_to_say"`
	Pets               *string  `json:"pets,omitempty" binding:"omitempty,oneof=cats dogs both none other"`
	RelationshipStatus *string  `json:"relationship_status,omitempty" binding:"omitempty,oneof=single divorced separated widowed"`
	StarSign           *string  `json:"star_sign,omitempty"`
	Interests          []string `json:"interests,omitempty"`
}

type SendMessageRequest struct {
	Message string `json:"message" binding:"required,max=1000"`
}

type UploadPhotoRequest struct {
	Order *int `form:"order,omitempty" binding:"omitempty,min=0"`
}

type ReorderPhotosRequest struct {
	Photos []PhotoOrder `json:"photos" binding:"required"`
}

type PhotoOrder struct {
	ID    uint `json:"id" binding:"required"`
	Order int  `json:"order" binding:"required,min=0"`
}

type ExploreFilterRequest struct {
	MinAge             *int     `form:"min_age" binding:"omitempty,min=18"`
	MaxAge             *int     `form:"max_age" binding:"omitempty,max=100"`
	Gender             *string  `form:"gender" binding:"omitempty,oneof=male female non-binary other"`
	Location           *string  `form:"location"`
	MinHeight          *int     `form:"min_height" binding:"omitempty,min=100"`
	MaxHeight          *int     `form:"max_height" binding:"omitempty,max=250"`
	DrinkingHabits     []string `form:"drinking_habits" binding:"omitempty,dive,oneof=never socially regularly prefer_not_to_say"`
	Pets               []string `form:"pets" binding:"omitempty,dive,oneof=cats dogs both none other"`
	RelationshipStatus []string `form:"relationship_status" binding:"omitempty,dive,oneof=single divorced separated widowed"`
	Interests          []string `form:"interests"`
	ReasonOnApp        []string `form:"reason_on_app" binding:"omitempty,dive,oneof=here_to_date looking_for_friends networking something_casual long_term_relationship"`
	Limit              *int     `form:"limit" binding:"omitempty,min=1,max=50"`
}
