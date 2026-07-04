package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/portfolio/portfolio-api/internal/auth"
	"github.com/portfolio/portfolio-api/internal/http/docs"
	"github.com/portfolio/portfolio-api/internal/http/handlers"
	"github.com/portfolio/portfolio-api/internal/http/middleware"
	"github.com/portfolio/portfolio-api/internal/http/render"
	"github.com/portfolio/portfolio-api/internal/notify"
	"github.com/portfolio/portfolio-api/internal/repository"
	"github.com/portfolio/portfolio-api/internal/service"
)

// New builds the chi router for the Backend_API.
//
// NOTE: This is a minimal scaffolding router exposing the /api/v1 prefix and a
// health check. The full route table and middleware chain are assembled in
// later tasks (see Task 22).
//
// The optional blog endpoints are registered only when blogEnabled is true
// (Req 11.1).
//
// The contact notifier is the Contact_Notifier used for best-effort admin
// notifications on new contact submissions (Req 12.4).
//
// mediaStoragePath is the filesystem directory where uploaded Media_Assets are
// stored, and mediaBaseURL is the public base URL used to build retrievable
// media references (Req 14.1, 14.6).
//
// corsAllowedOrigins is the cross-origin allow-list (cfg.CORSAllowedOrigins)
// enforced by the global CORS middleware (Req 1.3, 1.4).
//
// The global middleware chain is applied at the router root in the fixed order
// correlation -> CORS -> recovery, wrapping the route-scoped rate-limit and
// auth middleware so that the overall order is
// correlation -> CORS -> recovery -> rate-limit -> auth (Req 1.1). Undefined
// routes return a JSON 404 envelope and all responses are JSON (Req 1.2, 1.6).
func New(pool *pgxpool.Pool, jwtSvc *auth.JWTService, blogEnabled bool, notifier notify.Notifier, mediaStoragePath, mediaBaseURL string, corsAllowedOrigins []string) http.Handler {
	r := chi.NewRouter()

	// Global middleware chain, applied in the fixed order
	// correlation -> CORS -> recovery (Req 1.1). The rate-limit and auth
	// middleware stay route-scoped (contact and admin groups respectively) so
	// they only run for the routes that require them; being inner to this
	// global chain, they execute after correlation/CORS/recovery, satisfying
	// the overall correlation -> CORS -> recovery -> rate-limit -> auth order.
	r.Use(middleware.CorrelationID)
	r.Use(middleware.CORS(corsAllowedOrigins))
	r.Use(middleware.Recovery)

	// JSON handlers for unmatched routes and methods so every response is JSON
	// (Req 1.2, 1.6).
	r.NotFound(func(w http.ResponseWriter, req *http.Request) {
		render.Error(w, req, render.NewNotFound("route not found"))
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, req *http.Request) {
		render.Error(w, req, render.NewValidationError("method not allowed"))
	})

	// Repositories
	userRepo := repository.NewUserRepository(pool)
	profileRepo := repository.NewProfileRepository(pool)
	socialLinkRepo := repository.NewSocialLinkRepository(pool)
	technologyRepo := repository.NewTechnologyRepository(pool)
	projectRepo := repository.NewProjectRepository(pool)
	skillRepo := repository.NewSkillRepository(pool)
	experienceRepo := repository.NewExperienceRepository(pool)
	educationRepo := repository.NewEducationRepository(pool)
	certificationRepo := repository.NewCertificationRepository(pool)
	blogRepo := repository.NewBlogRepository(pool)
	messageRepo := repository.NewMessageRepository(pool)
	mediaRepo := repository.NewMediaRepository(pool)
	dashboardRepo := repository.NewDashboardRepository(pool)

	// Services
	slugSvc := service.NewSlugService()
	profileSvc := service.NewProfileService(profileRepo, socialLinkRepo)
	socialLinkSvc := service.NewSocialLinkService(socialLinkRepo, profileRepo)
	technologySvc := service.NewTechnologyService(technologyRepo)
	projectSvc := service.NewProjectService(projectRepo, technologyRepo, slugSvc)
	skillSvc := service.NewSkillService(skillRepo)
	experienceSvc := service.NewExperienceService(experienceRepo)
	educationSvc := service.NewEducationService(educationRepo)
	certificationSvc := service.NewCertificationService(certificationRepo)
	blogSvc := service.NewBlogService(blogRepo, userRepo, slugSvc)
	contactSvc := service.NewContactService(messageRepo, notifier)
	messageSvc := service.NewMessageService(messageRepo)
	mediaSvc := service.NewMediaService(mediaRepo, mediaStoragePath)
	dashboardSvc := service.NewDashboardService(dashboardRepo)

	// Handlers
	authHandler := handlers.NewAuthHandler(userRepo, jwtSvc)
	userHandler := handlers.NewUserHandler(userRepo)
	profileHandler := handlers.NewProfileHandler(profileSvc)
	socialLinkHandler := handlers.NewSocialLinkHandler(socialLinkSvc)
	technologyHandler := handlers.NewTechnologyHandler(technologySvc)
	projectHandler := handlers.NewProjectHandler(projectSvc)
	skillHandler := handlers.NewSkillHandler(skillSvc)
	experienceHandler := handlers.NewExperienceHandler(experienceSvc)
	educationHandler := handlers.NewEducationHandler(educationSvc)
	certificationHandler := handlers.NewCertificationHandler(certificationSvc)
	blogHandler := handlers.NewBlogHandler(blogSvc)
	contactHandler := handlers.NewContactHandler(contactSvc)
	messageHandler := handlers.NewMessageHandler(messageSvc)
	mediaHandler := handlers.NewMediaHandler(mediaSvc, mediaBaseURL)
	dashboardHandler := handlers.NewDashboardHandler(dashboardSvc)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", healthHandler(pool))

		// API documentation: Swagger UI + embedded OpenAPI spec (public).
		r.Route("/docs", docs.Mount)

		// Authentication endpoints. Login is public; refresh verifies the
		// bearer token itself within the handler, so neither sits under the
		// JWTAuth-protected admin group (Req 2.1, 2.3).
		r.Post("/auth/login", authHandler.Login)
		r.Post("/auth/refresh", authHandler.Refresh)

		// Public endpoints
		// Create user (public) — creates a user with email + password.
		r.Post("/users", userHandler.Create)
		r.Get("/profile", profileHandler.GetPublic)
		r.Get("/technologies", technologyHandler.List)
		r.Get("/projects", projectHandler.List)
		r.Get("/projects/{slug}", projectHandler.GetBySlug)
		r.Get("/skills", skillHandler.ListGrouped)
		r.Get("/experience", experienceHandler.List)
		r.Get("/education", educationHandler.List)
		r.Get("/certifications", certificationHandler.List)

		// Public media retrieval by reference (Req 14.6, Visitor access).
		r.Get("/media/{ref}", mediaHandler.Get)

		// Public contact submission, scoped to its own rate-limit middleware:
		// at most 5 submissions per source IP per 60s window (Req 12.6, 12.7).
		r.Group(func(r chi.Router) {
			r.Use(middleware.RateLimit(0, 0))
			r.Post("/contact", contactHandler.Create)
		})

		// Public blog endpoints (only when the blog feature is enabled, Req 11.1).
		if blogEnabled {
			r.Get("/blog", blogHandler.List)
			r.Get("/blog/{slug}", blogHandler.GetBySlug)
		}

		// Admin endpoints (protected)
		r.Group(func(r chi.Router) {
			r.Use(middleware.JWTAuth(jwtSvc))
			r.Put("/admin/profile", profileHandler.UpdateAdmin)
			r.Post("/admin/social-links", socialLinkHandler.Create)
			r.Put("/admin/social-links/{id}", socialLinkHandler.Update)
			r.Delete("/admin/social-links/{id}", socialLinkHandler.Delete)
			r.Post("/admin/technologies", technologyHandler.Create)
			r.Delete("/admin/technologies/{id}", technologyHandler.Delete)
			r.Post("/admin/projects", projectHandler.Create)
			r.Put("/admin/projects/{id}", projectHandler.Update)
			r.Delete("/admin/projects/{id}", projectHandler.Delete)
			r.Post("/admin/skill-categories", skillHandler.CreateCategory)
			r.Put("/admin/skill-categories/{id}", skillHandler.UpdateCategory)
			r.Delete("/admin/skill-categories/{id}", skillHandler.DeleteCategory)
			r.Post("/admin/skills", skillHandler.CreateSkill)
			r.Put("/admin/skills/{id}", skillHandler.UpdateSkill)
			r.Delete("/admin/skills/{id}", skillHandler.DeleteSkill)
			r.Post("/admin/experience", experienceHandler.Create)
			r.Put("/admin/experience/{id}", experienceHandler.Update)
			r.Delete("/admin/experience/{id}", experienceHandler.Delete)
			r.Post("/admin/education", educationHandler.Create)
			r.Put("/admin/education/{id}", educationHandler.Update)
			r.Delete("/admin/education/{id}", educationHandler.Delete)
			r.Post("/admin/certifications", certificationHandler.Create)
			r.Put("/admin/certifications/{id}", certificationHandler.Update)
			r.Delete("/admin/certifications/{id}", certificationHandler.Delete)

			// Admin message endpoints (Req 13.1, 13.3, 13.4).
			r.Get("/admin/messages", messageHandler.List)
			r.Patch("/admin/messages/{id}/read", messageHandler.MarkRead)
			r.Delete("/admin/messages/{id}", messageHandler.Delete)

			// Admin media upload endpoint (Req 14.1).
			r.Post("/admin/media", mediaHandler.Upload)

			// Admin dashboard summary endpoint (Req 15.1, 15.2, 15.3).
			r.Get("/admin/dashboard", dashboardHandler.Get)

			// Admin blog endpoints (only when the blog feature is enabled, Req 11.1).
			if blogEnabled {
				r.Get("/admin/blog/posts", blogHandler.ListAdmin)
				r.Post("/admin/blog/posts", blogHandler.CreatePost)
				r.Put("/admin/blog/posts/{id}", blogHandler.UpdatePost)
				r.Delete("/admin/blog/posts/{id}", blogHandler.DeletePost)
				r.Get("/admin/blog/categories", blogHandler.ListCategories)
				r.Post("/admin/blog/categories", blogHandler.CreateCategory)
				r.Put("/admin/blog/categories/{id}", blogHandler.UpdateCategory)
				r.Delete("/admin/blog/categories/{id}", blogHandler.DeleteCategory)
				r.Get("/admin/blog/tags", blogHandler.ListTags)
				r.Post("/admin/blog/tags", blogHandler.CreateTag)
				r.Delete("/admin/blog/tags/{id}", blogHandler.DeleteTag)
			}
		})
	})

	return r
}

// healthHandler returns a JSON health-check response with the standardized
// envelope format. All API responses are JSON (Req 1.2).
func healthHandler(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		status := "ok"
		if pool == nil || pool.Ping(r.Context()) != nil {
			status = "degraded"
		}

		data := map[string]string{"status": status}
		render.JSONWithRequest(w, r, http.StatusOK, data)
	}
}
