package main

import (
	"log"

	"kindee-vocab-backend/internal/config"
	"kindee-vocab-backend/internal/database"
	"kindee-vocab-backend/internal/handler"
	"kindee-vocab-backend/internal/middleware"
	"kindee-vocab-backend/internal/repository"
	"kindee-vocab-backend/internal/router"
	"kindee-vocab-backend/internal/usecase"
	"kindee-vocab-backend/pkg/mailer"
	"kindee-vocab-backend/pkg/supabase"
	"kindee-vocab-backend/pkg/webpush"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/compress"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func main() {
	cfg := config.Load()

	// 1. Direct PostgreSQL connection via Supabase Session Pooler (GORM)
	db, err := database.Connect(cfg.DatabaseURL, cfg.AppEnv)
	if err != nil {
		log.Fatalf("Database initialization failed: %v", err)
	}

	// 2. External Supabase clients (Auth & Storage proxy)
	authClient := supabase.NewAuthClient(cfg.SupabaseURL, cfg.SupabaseAnonKey)
	storageClient := supabase.NewStorageClient(
		cfg.SupabaseURL,
		cfg.SupabaseAnonKey,
		cfg.SupabaseServiceRoleKey,
		cfg.SupabaseStorageBucket,
	)

	// 3. Repositories (Raw SQL for GET queries, GORM ORM for Create/Update/Delete)
	vocabRepo := repository.NewVocabularyRepository(db)
	gameSessionRepo := repository.NewGameSessionRepository(db)
	blogRepo := repository.NewBlogRepository(db)
	storyRepo := repository.NewStoryRepository(db)
	ticketRepo := repository.NewTicketRepository(db)
	userSettingRepo := repository.NewUserSettingRepository(db)
	publicWordRepo := repository.NewPublicWordRepository(db)
	bannerRepo := repository.NewBannerRepository(db)
	systemSettingRepo := repository.NewSystemSettingRepository(db)
	pushSubRepo := repository.NewPushSubscriptionRepository(db)

	mailClient := mailer.New(mailer.Config{
		ResendAPIKey: cfg.ResendAPIKey,
		SMTPHost:     cfg.SMTPHost,
		SMTPPort:     cfg.SMTPPort,
		SMTPUser:     cfg.SMTPUser,
		SMTPPass:     cfg.SMTPPass,
		From:         cfg.MailFrom,
	})

	// 4. Usecases
	authUC := usecase.NewAuthUsecase(authClient, userSettingRepo, mailClient, cfg.SupabaseServiceRoleKey)
	vocabUC := usecase.NewVocabularyUsecase(vocabRepo, userSettingRepo)
	gameSessionUC := usecase.NewGameSessionUsecase(gameSessionRepo, userSettingRepo, vocabRepo)
	blogUC := usecase.NewBlogUsecase(blogRepo)
	storyUC := usecase.NewStoryUsecase(storyRepo)
	ticketUC := usecase.NewTicketUsecase(ticketRepo, systemSettingRepo, storageClient)
	userSettingUC := usecase.NewUserSettingUsecase(userSettingRepo)
	publicWordUC := usecase.NewPublicWordUsecase(publicWordRepo)
	bannerUC := usecase.NewBannerUsecase(bannerRepo)
	systemSettingUC := usecase.NewSystemSettingUsecase(systemSettingRepo)
	pushSender := webpush.NewSender(cfg.VAPIDPublicKey, cfg.VAPIDPrivateKey, cfg.VAPIDSubject)
	pushUC := usecase.NewPushUsecase(pushSubRepo, pushSender)
	pushUC.StartDailyScheduler()

	// 5. Handlers & Middleware
	authMW := middleware.NewAuthMiddleware(authClient, userSettingRepo, cfg)
	handlers := &router.Handlers{
		Auth:          handler.NewAuthHandler(authUC, cfg),
		Vocabulary:    handler.NewVocabularyHandler(vocabUC),
		GameSession:   handler.NewGameSessionHandler(gameSessionUC),
		Blog:          handler.NewBlogHandler(blogUC),
		Story:         handler.NewStoryHandler(storyUC),
		Ticket:        handler.NewTicketHandler(ticketUC),
		UserSetting:   handler.NewUserSettingHandler(userSettingUC),
		PublicWord:    handler.NewPublicWordHandler(publicWordUC),
		Banner:        handler.NewBannerHandler(bannerUC),
		SystemSetting: handler.NewSystemSettingHandler(systemSettingUC),
		Upload:        handler.NewUploadHandler(storageClient),
		Push:          handler.NewPushHandler(pushUC),
	}

	// 6. Fiber App
	app := fiber.New(fiber.Config{
		AppName:         "Kindee Vocab API",
		BodyLimit:       10 * 1024 * 1024, // 10MB for image uploads
		ReadBufferSize:  32 * 1024,        // 32KB to accommodate Vercel proxy headers + cookies (avoids HTTP 431)
		WriteBufferSize: 32 * 1024,
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(compress.New(compress.Config{
		Level: compress.LevelDefault,
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSOrigins,
		AllowCredentials: true,
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowMethods:     "GET, POST, PUT, PATCH, DELETE, OPTIONS",
	}))

	router.Setup(app, handlers, authMW)

	log.Printf("Kindee Vocab Go API listening on :%s", cfg.Port)
	if err := app.Listen(":" + cfg.Port); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
