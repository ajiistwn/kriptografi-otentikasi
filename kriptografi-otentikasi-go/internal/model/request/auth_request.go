package request

type UserRegisterRequest struct {
	Nama     string `json:"nama" validate:"required"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=6"`
}

type VerifyOTPRequest struct {
	TmpToken string `json:"tmp_token" validate:"required"`
	OtpToken string `json:"otp_token" validate:"required"`
	OTP      string `json:"otp" validate:"required,len=4"`
}

type RequestOTPRequest struct {
	TmpToken string `json:"tmp_token" validate:"required"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type UserLoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}
