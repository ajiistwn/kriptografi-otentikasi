package bootstrap

import (
	"github.com/ajiistwn/kriptografi-otentikasi-go/config"
	"github.com/ajiistwn/kriptografi-otentikasi-go/database"
	"github.com/ajiistwn/kriptografi-otentikasi-go/external/mail"
	"github.com/ajiistwn/kriptografi-otentikasi-go/external/redis"

	// "github.com/ajiistwn/kriptografi-otentikasi-go/external/whatsapp"
	"github.com/ajiistwn/kriptografi-otentikasi-go/internal/handler"
	"github.com/ajiistwn/kriptografi-otentikasi-go/internal/repository"
	"github.com/ajiistwn/kriptografi-otentikasi-go/internal/service"
	"github.com/ajiistwn/kriptografi-otentikasi-go/internal/utils"
)

type Container struct {
	// Services
	UserAuthService *service.UserAuthService
	OTPService      *service.OTPService

	// Handlers
	UserAuthHandler handler.UserAuthHandler

	// Others
	JWTUtil *utils.JWTUtil
	Redis   *redis.RedisService
	// WhatsAppClient *whatsapp.Client
}

func NewContainer() *Container {
	// Load config
	// appConfig := config.LoadAppConfig()
	jwtCfg := config.LoadJWTConfig()
	redisCfg := config.LoadRedisConfig()
	emailCfg := config.LoadEmailConfig()
	cookieCfg := config.LoadCookieConfig()
	otpUtil := utils.NewOTPUtil()

	// Init external services
	mailer := mail.NewMailer(emailCfg)
	// cacheSvc := cache.NewCache()
	jwtUtil := utils.NewJWTUtil(jwtCfg.SecretKey)
	// otpUtil := utils.NewOTPUtil()
	redisSvc := redis.NewRedisService(redisCfg)
	// whatsappClient := whatsapp.NewClient(whatsappCfg.WhatsAppGatewayBaseURL)
	// oauthService := service.NewOAuthService(adminRepo, wargaRepo, googleOAuthClient, cacheSvc.Cache, jwtUtil, *redisSvc)

	// Init repositories
	userRepo := repository.NewUserRepository(database.DB)

	// Init services
	otpService := service.NewOTPService(*redisSvc, otpUtil)
	userAuthService := service.NewUserAuthService(userRepo, mailer, *redisSvc, jwtUtil, otpService) // Pass nil for otpService for now, will set it later

	// Init handlers

	userAuthHandler := handler.NewUserAuthHandler(userAuthService, cookieCfg)

	return &Container{
		OTPService:      &otpService,
		UserAuthService: &userAuthService,

		UserAuthHandler: userAuthHandler,

		JWTUtil: jwtUtil,
		Redis:   redisSvc,
	}
}
