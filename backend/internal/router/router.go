package router

import (
	"kindee-vocab-backend/internal/handler"
	"kindee-vocab-backend/internal/middleware"

	"github.com/gofiber/fiber/v2"
)

type Handlers struct {
	Auth          *handler.AuthHandler
	Vocabulary    *handler.VocabularyHandler
	GameSession   *handler.GameSessionHandler
	Blog          *handler.BlogHandler
	Story         *handler.StoryHandler
	Ticket        *handler.TicketHandler
	UserSetting   *handler.UserSettingHandler
	PublicWord    *handler.PublicWordHandler
	Banner        *handler.BannerHandler
	SystemSetting *handler.SystemSettingHandler
	Upload        *handler.UploadHandler
	Push          *handler.PushHandler
}

func Setup(app *fiber.App, h *Handlers, authMW *middleware.AuthMiddleware) {
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	api := app.Group("/api/v1")

	// Auth routes (proxied to Supabase Auth)
	auth := api.Group("/auth")
	auth.Post("/login", h.Auth.Login)
	auth.Post("/register", h.Auth.Register)
	auth.Post("/logout", h.Auth.Logout)
	auth.Post("/refresh", h.Auth.Refresh)
	auth.Post("/forgot-password", h.Auth.ForgotPassword)
	auth.Post("/exchange-code", h.Auth.ExchangeCode)
	auth.Post("/verify-recovery", h.Auth.VerifyRecovery)
	auth.Get("/me", authMW.RequireAuth(), h.Auth.Me)
	auth.Put("/password", h.Auth.UpdatePassword)

	// Public data routes (Raw SQL via direct Session Pooler DB connection)
	pub := api.Group("/public")
	pub.Get("/tags", h.PublicWord.GetTags)
	pub.Get("/words", h.PublicWord.GetWords)
	pub.Get("/lookup", h.PublicWord.LookupWord)

	api.Get("/blogs", h.Blog.ListPublished)
	api.Get("/stories", h.Story.ListPublished)
	api.Get("/stories/:slug", h.Story.GetBySlug)
	api.Get("/banners", h.Banner.ListByPosition)
	api.Get("/system-settings", h.SystemSetting.GetPublic)
	api.Get("/leaderboard", h.UserSetting.GetLeaderboard)

	// Authenticated user routes
	vocab := api.Group("/vocabularies", authMW.RequireAuth())
	vocab.Get("/", h.Vocabulary.List)
	vocab.Get("/all", h.Vocabulary.ListAll)
	vocab.Get("/weak", h.Vocabulary.ListWeak)
	vocab.Post("/", h.Vocabulary.Create)
	vocab.Post("/bulk", h.Vocabulary.BulkCreate)
	vocab.Put("/:id", h.Vocabulary.Update)
	vocab.Patch("/:id/memorized", h.Vocabulary.UpdateMemorized)
	vocab.Post("/:id/review", h.Vocabulary.Review)
	vocab.Delete("/:id", h.Vocabulary.Delete)

	sessions := api.Group("/game-sessions", authMW.RequireAuth())
	sessions.Get("/daily-stats", h.GameSession.GetDailyStats)
	sessions.Post("/", h.GameSession.Create)
	sessions.Put("/:id", h.GameSession.Update)

	settings := api.Group("/user-settings", authMW.RequireAuth())
	settings.Get("/", h.UserSetting.Get)
	settings.Put("/", h.UserSetting.Update)

	profile := api.Group("/profile", authMW.RequireAuth())
	profile.Get("/", h.UserSetting.GetProfile)
	profile.Put("/", h.UserSetting.UpdateProfile)

	tickets := api.Group("/tickets", authMW.RequireAuth())
	tickets.Post("/", h.Ticket.Create)

	// PWA Web Push Notification routes
	api.Get("/push/vapid-public-key", h.Push.GetVAPIDPublicKey)
	push := api.Group("/push", authMW.RequireAuth())
	push.Get("/status", h.Push.GetStatus)
	push.Post("/subscribe", h.Push.Subscribe)
	push.Post("/unsubscribe", h.Push.Unsubscribe)
	push.Post("/test", h.Push.SendTest)

	api.Post("/upload", authMW.RequireAuth(), h.Upload.UploadImage)

	// Admin backoffice routes
	admin := api.Group("/admin", authMW.RequireAuth(), authMW.RequireAdmin())
	admin.Get("/blogs", h.Blog.ListAllAdmin)
	admin.Post("/blogs", h.Blog.Create)
	admin.Put("/blogs/:id", h.Blog.Update)
	admin.Delete("/blogs/:id", h.Blog.Delete)

	admin.Get("/stories", h.Story.ListAllAdmin)
	admin.Post("/stories", h.Story.Create)
	admin.Put("/stories/:id", h.Story.Update)
	admin.Delete("/stories/:id", h.Story.Delete)

	admin.Get("/tickets", h.Ticket.ListAllAdmin)
	admin.Patch("/tickets/:id/resolve", h.Ticket.Resolve)
	admin.Delete("/tickets/:id", h.Ticket.Delete)
}
