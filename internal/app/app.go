package app

import (
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/kakarotDevs/mygoilerplate/internal/config"
	"github.com/kakarotDevs/mygoilerplate/internal/db"
	"github.com/kakarotDevs/mygoilerplate/internal/repository"
	"github.com/kakarotDevs/mygoilerplate/internal/service"
	"github.com/kakarotDevs/mygoilerplate/internal/storage"
)

type App struct {
	Cfg            *config.Config
	DB             *sqlx.DB
	AuthService    *service.AuthService
	UserService    *service.UserService
	ProfileService *service.ProfileService
	EmailService   *service.EmailService
	FileService    *service.FileService
	GoalService    *service.GoalService
	BlogService    *service.BlogService
	ShopService    *service.ShopService
	CartService    *service.CartService
	OrderService   *service.OrderService
	LegalService   *service.LegalService
}

func New(cfg *config.Config) (*App, error) {
	// Initialize database
	database, err := db.Init(cfg.DBDriver, cfg.DBConnection)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %v", err)
	}

	// Run database migrations
	err = db.RunMigrations(database.DB, cfg.DBDriver)
	if err != nil {
		return nil, fmt.Errorf("failed to run migrations: %v", err)
	}

	// Repositories
	userRepository := repository.NewUserRepository(database)
	profileRepository := repository.NewProfileRepository(database)
	tokenRepository := repository.NewTokenRepository(database)
	fileRepository := repository.NewFileRepository(database)
	goalRepository := repository.NewGoalRepository(database)
	goalEntryRepository := repository.NewGoalEntryRepository(database)
	orderRepository := repository.NewOrderRepository(database)

	// Storage
	fileStorage, err := storage.New(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize storage: %v", err)
	}

	// Services
	emailService := service.NewEmailService(
		cfg.ResendAPIKey,
		cfg.EmailFrom,
		cfg.ResendAudienceID,
		cfg.AppURL,
		cfg.AppName,
		cfg.IsDevelopment(),
	)
	fileService := service.NewFileService(fileRepository, fileStorage)
	shopService := service.NewShopService(cfg.ContentPath)
	cartService := service.NewCartService(cfg.JWTSecret, shopService)
	orderService := service.NewOrderService(orderRepository)
	goalService := service.NewGoalService(goalRepository, goalEntryRepository, fileRepository)
	authService := service.NewAuthService(
		userRepository,
		profileRepository,
		tokenRepository,
		emailService,
		cfg.JWTSecret,
		cfg.IsProduction(),
		cfg.JWTExpiry,
		cfg.TokenEmailVerifyExpiry,
		cfg.TokenPasswordResetExpiry,
		cfg.TokenEmailChangeExpiry,
		cfg.TokenMagicLinkExpiry,
	)
	userService := service.NewUserService(userRepository, profileRepository, fileService, emailService)
	profileService := service.NewProfileService(profileRepository)
	blogService := service.NewBlogService(cfg.ContentPath)
	legalService := service.NewLegalService(cfg.ContentPath)

	return &App{
		Cfg:            cfg,
		DB:             database,
		AuthService:    authService,
		UserService:    userService,
		ProfileService: profileService,
		EmailService:   emailService,
		FileService:    fileService,
		GoalService:    goalService,
		BlogService:    blogService,
		ShopService:    shopService,
		CartService:    cartService,
		OrderService:   orderService,
		LegalService:   legalService,
	}, nil
}

func (a *App) Close() error {
	if a.DB != nil {
		return a.DB.Close()
	}
	return nil
}
