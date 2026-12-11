package routes

import (
	"net/http"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"sorak/handlers/admin"
	authhandler "sorak/handlers/auth"
	"sorak/handlers/public"
	"sorak/models"
)

func requireRole(roles ...string) web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		u := models.CurrentUser(r)
		if u == nil {
			return web.Abort(http.StatusUnauthorized)
		}
		if !slices.Contains(roles, u.Role) {
			return web.JSON(map[string]any{"message": "Anda tidak memiliki izin untuk mengakses fitur ini."}).WithStatus(http.StatusForbidden)
		}
		return next(r)
	})
}

func API(route *routing.Router, cfg *config.Config) {
	// Public Event Ticketing API
	route.Get("/public/profile", public.Profile)
	route.Get("/public/venues", public.Venues)
	route.Get("/public/events", public.Events)
	route.Get("/public/events/{slug}", public.EventDetail)
	route.Post("/public/events/{slug}/queue/join", public.JoinEventQueue)
	route.Get("/public/events/{slug}/queue/status", public.EventQueueStatus)
	route.Post("/public/events/{slug}/queue/leave", public.LeaveEventQueue)
	route.Post("/public/events/{slug}/queue/fast-track", public.FastTrackEventQueue)
	route.Post("/public/promo/check", public.CheckPromo)
	route.Post("/public/orders", public.CreateOrder)
	route.Get("/public/orders", public.LookupOrders)
	route.Get("/public/orders/{code}", public.GetOrder)
	route.Post("/public/orders/{code}/payment", public.UploadPaymentProof)
	route.Get("/public/orders/{code}/invoice.pdf", public.OrderInvoicePDF)
	route.Get("/public/orders/{code}/eticket.pdf", public.OrderETicketPDF)

	route.Get("/public/gallery", public.Gallery)
	route.Get("/public/media/gallery/{file}", public.GalleryMedia)
	route.Get("/public/media/payments/{file}", public.PaymentMedia)
	route.Get("/public/media/brand/{file}", public.BrandMedia)

	// Auth API
	route.Post("/auth/login", authhandler.Login)
	route.Post("/auth/logout", authhandler.Logout)
	route.Middleware(auth.Authenticate{}).Get("/auth/me", authhandler.Me)

	// Admin Backoffice & Gate Scanner API
	protected := route.Prefix("/admin").Middleware(auth.Authenticate{})

	// Read routes open to all authenticated staff (owner, admin_event, petugas_gate, kasir)
	protected.Get("/dashboard", admin.Dashboard)
	protected.Get("/venues", admin.ListVenues)
	protected.Get("/layouts", admin.ListLayouts)
	protected.Get("/events", admin.ListEvents)
	protected.Get("/events/{id}/manifest.pdf", admin.EventManifestPDF)
	protected.Get("/orders", admin.ListOrders)
	protected.Get("/orders/{id}", admin.GetOrder)
	protected.Get("/promos", admin.ListPromos)
	protected.Get("/scanner/logs", admin.ListScanLogs)
	protected.Get("/scanner/tickets", admin.ListEventTickets)
	protected.Get("/invoices", admin.ListInvoices)
	protected.Get("/expenses", admin.ListExpenses)
	protected.Get("/reports/finance", admin.FinanceReport)
	protected.Get("/reports/finance/pdf", admin.FinanceReportPDF)
	protected.Get("/gallery", admin.ListGalleryAlbums)
	protected.Get("/settings", admin.GetSettings)

	// Gate scanner check-in (owner, admin_event, petugas_gate)
	gateAccess := protected.Middleware(requireRole("owner", "admin_event", "petugas_gate"))
	gateAccess.Post("/scanner/scan", admin.ScanTicket)

	// Order operations & payment verification (owner, admin_event, kasir)
	orderOps := protected.Middleware(requireRole("owner", "admin_event", "kasir"))
	orderOps.Post("/orders", admin.CreateOrder)
	orderOps.Post("/orders/{id}/confirm-payment", admin.ConfirmOrderPayment)
	orderOps.Post("/orders/{id}/cancel", admin.CancelOrder)

	// Event & catalogue management (owner, admin_event)
	eventOps := protected.Middleware(requireRole("owner", "admin_event"))
	eventOps.Post("/venues", admin.CreateVenue)
	eventOps.Put("/venues/{id}", admin.UpdateVenue)
	eventOps.Post("/layouts", admin.CreateLayout)
	eventOps.Put("/layouts/{id}", admin.UpdateLayout)
	eventOps.Delete("/layouts/{id}", admin.DeleteLayout)
	eventOps.Post("/events", admin.CreateEvent)
	eventOps.Put("/events/{id}", admin.UpdateEvent)
	eventOps.Post("/events/{id}/tiers", admin.CreateEventTier)
	eventOps.Put("/tiers/{id}", admin.UpdateTier)
	eventOps.Post("/events/upload-image", admin.UploadEventImage)

	eventOps.Post("/promos", admin.CreatePromo)
	eventOps.Put("/promos/{id}", admin.UpdatePromo)
	eventOps.Delete("/promos/{id}", admin.DeletePromo)

	eventOps.Post("/gallery/upload", admin.UploadGalleryImage)
	eventOps.Post("/gallery/albums", admin.CreateGalleryAlbum)
	eventOps.Put("/gallery/albums/{id}", admin.UpdateGalleryAlbum)
	eventOps.Delete("/gallery/albums/{id}", admin.DeleteGalleryAlbum)
	eventOps.Post("/gallery/albums/{id}/photos", admin.AddGalleryPhoto)
	eventOps.Delete("/gallery/photos/{id}", admin.DeleteGalleryPhoto)

	// Finance expenses (owner, kasir, admin_event)
	financeOps := protected.Middleware(requireRole("owner", "kasir", "admin_event"))
	financeOps.Post("/expenses", admin.CreateExpense)
	financeOps.Delete("/expenses/{id}", admin.DeleteExpense)

	// Owner-only settings, brand logo & team management
	ownerOnly := protected.Middleware(requireRole("owner"))
	ownerOnly.Put("/settings", admin.UpdateSettings)
	ownerOnly.Post("/settings/logo", admin.UploadBrandLogo)
	ownerOnly.Delete("/settings/logo", admin.DeleteBrandLogo)
	ownerOnly.Get("/users", admin.ListUsers)
	ownerOnly.Post("/users", admin.CreateUser)
	ownerOnly.Put("/users/{id}", admin.UpdateUser)
}
