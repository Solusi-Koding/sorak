package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	ID              int64      `db:"id" json:"id"`
	Name            string     `db:"name" json:"name"`
	Email           string     `db:"email" json:"email"`
	Role            string     `db:"role" json:"role"`
	GateAssignment  string     `db:"gate_assignment" json:"gate_assignment"`
	EmailVerifiedAt *time.Time `db:"email_verified_at" json:"email_verified_at"`
	Password        string     `db:"password" json:"-"`
	RememberToken   *string    `db:"remember_token" json:"-"`
	CreatedAt       *time.Time `db:"created_at" json:"created_at"`
	UpdatedAt       *time.Time `db:"updated_at" json:"updated_at"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}
	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

type CompanySetting struct {
	ID                int64      `db:"id" json:"id"`
	CompanyName       string     `db:"company_name" json:"company_name"`
	Tagline           string     `db:"tagline" json:"tagline"`
	Description       string     `db:"description" json:"description"`
	Address           string     `db:"address" json:"address"`
	City              string     `db:"city" json:"city"`
	Phone             string     `db:"phone" json:"phone"`
	Whatsapp          string     `db:"whatsapp" json:"whatsapp"`
	Email             string     `db:"email" json:"email"`
	Website           string     `db:"website" json:"website"`
	NPWP              string     `db:"npwp" json:"npwp"`
	BankName          string     `db:"bank_name" json:"bank_name"`
	BankAccountNumber string     `db:"bank_account_number" json:"bank_account_number"`
	BankAccountHolder string     `db:"bank_account_holder" json:"bank_account_holder"`
	QRISLabel         string     `db:"qris_label" json:"qris_label"`
	LogoURL           string     `db:"logo_url" json:"logo_url"`
	LogoInDocs        bool       `db:"logo_in_docs" json:"logo_in_docs"`
	OrderPrefix       string     `db:"order_prefix" json:"order_prefix"`
	TicketPrefix      string     `db:"ticket_prefix" json:"ticket_prefix"`
	InvoicePrefix     string     `db:"invoice_prefix" json:"invoice_prefix"`
	ServiceFeePercent int        `db:"service_fee_percent" json:"service_fee_percent"`
	AutoApproveFree   bool       `db:"auto_approve_free" json:"auto_approve_free"`
	CreatedAt         *time.Time `db:"created_at" json:"created_at"`
	UpdatedAt         *time.Time `db:"updated_at" json:"updated_at"`
}

type Venue struct {
	ID             int64      `db:"id" json:"id"`
	Code           string     `db:"code" json:"code"`
	Name           string     `db:"name" json:"name"`
	City           string     `db:"city" json:"city"`
	Address        string     `db:"address" json:"address"`
	VenueType      string     `db:"venue_type" json:"venue_type"`
	Capacity       int        `db:"capacity" json:"capacity"`
	Latitude       float64    `db:"latitude" json:"latitude"`
	Longitude      float64    `db:"longitude" json:"longitude"`
	FacilitiesJSON string     `db:"facilities_json" json:"facilities_json"`
	CreatedAt      *time.Time `db:"created_at" json:"created_at"`
	UpdatedAt      *time.Time `db:"updated_at" json:"updated_at"`
}

type VenueLayout struct {
	ID          int64      `db:"id" json:"id"`
	Code        string     `db:"code" json:"code"`
	Name        string     `db:"name" json:"name"`
	LayoutType  string     `db:"layout_type" json:"layout_type"`
	HasSeatMap  bool       `db:"has_seat_map" json:"has_seat_map"`
	SeatMapJSON string     `db:"seat_map_json" json:"seat_map_json"`
	Description string     `db:"description" json:"description"`
	CreatedAt   *time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   *time.Time `db:"updated_at" json:"updated_at"`
}

type Event struct {
	ID            int64      `db:"id" json:"id"`
	Title         string     `db:"title" json:"title"`
	Slug          string     `db:"slug" json:"slug"`
	Category      string     `db:"category" json:"category"`
	Status        string     `db:"status" json:"status"`
	VenueID       int64      `db:"venue_id" json:"venue_id"`
	OrganizerName string     `db:"organizer_name" json:"organizer_name"`
	Tagline       string     `db:"tagline" json:"tagline"`
	Description   string     `db:"description" json:"description"`
	CoverImageURL string     `db:"cover_image_url" json:"cover_image_url"`
	StartAt       time.Time  `db:"start_at" json:"start_at"`
	EndAt         time.Time  `db:"end_at" json:"end_at"`
	GatesJSON     string     `db:"gates_json" json:"gates_json"`
	LineupJSON    string     `db:"lineup_json" json:"lineup_json"`
	HasSeatMap    bool       `db:"has_seat_map" json:"has_seat_map"`
	SeatMapJSON   string     `db:"seat_map_json" json:"seat_map_json"`
	IsFeatured    bool       `db:"is_featured" json:"is_featured"`
	CreatedAt     *time.Time `db:"created_at" json:"created_at"`
	UpdatedAt     *time.Time `db:"updated_at" json:"updated_at"`

	VenueName     string       `db:"-" json:"venue_name,omitempty"`
	VenueCity     string       `db:"-" json:"venue_city,omitempty"`
	VenueAddress  string       `db:"-" json:"venue_address,omitempty"`
	Venue         *Venue       `db:"-" json:"venue,omitempty"`
	Tiers         []TicketTier `db:"-" json:"tiers,omitempty"`
	MinPrice      int64        `db:"-" json:"min_price,omitempty"`
	TotalQuota    int          `db:"-" json:"total_quota,omitempty"`
	TotalSold     int          `db:"-" json:"total_sold,omitempty"`
	CheckedIn     int          `db:"-" json:"checked_in,omitempty"`
	OccupiedSeats []string     `db:"-" json:"occupied_seats,omitempty"`
	QueueInfo     *QueueInfo   `db:"-" json:"queue_info,omitempty"`
}

type QueueInfo struct {
	MaxActive    int  `json:"max_active"`
	ActiveCount  int  `json:"active_count"`
	WaitingCount int  `json:"waiting_count"`
	IsBusy       bool `json:"is_busy"`
	HighDemand   bool `json:"high_demand"`
}

type TicketTier struct {
	ID          int64      `db:"id" json:"id"`
	EventID     int64      `db:"event_id" json:"event_id"`
	Name        string     `db:"name" json:"name"`
	Code        string     `db:"code" json:"code"`
	BadgeColor  string     `db:"badge_color" json:"badge_color"`
	Price       int64      `db:"price" json:"price"`
	Quota       int        `db:"quota" json:"quota"`
	SoldCount   int        `db:"sold_count" json:"sold_count"`
	Perks       string     `db:"perks" json:"perks"`
	SeatPrefix  string     `db:"seat_prefix" json:"seat_prefix"`
	MaxPerOrder int        `db:"max_per_order" json:"max_per_order"`
	SortOrder   int        `db:"sort_order" json:"sort_order"`
	CreatedAt   *time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   *time.Time `db:"updated_at" json:"updated_at"`

	Remaining int `db:"-" json:"remaining"`
}

type PromoCode struct {
	ID            int64      `db:"id" json:"id"`
	Code          string     `db:"code" json:"code"`
	Description   string     `db:"description" json:"description"`
	DiscountType  string     `db:"discount_type" json:"discount_type"`
	DiscountValue int64      `db:"discount_value" json:"discount_value"`
	MinSubtotal   int64      `db:"min_subtotal" json:"min_subtotal"`
	MaxDiscount   int64      `db:"max_discount" json:"max_discount"`
	Quota         int        `db:"quota" json:"quota"`
	UsedCount     int        `db:"used_count" json:"used_count"`
	EventID       *int64     `db:"event_id" json:"event_id"`
	ValidUntil    *time.Time `db:"valid_until" json:"valid_until"`
	IsActive      bool       `db:"is_active" json:"is_active"`
	CreatedAt     *time.Time `db:"created_at" json:"created_at"`
	UpdatedAt     *time.Time `db:"updated_at" json:"updated_at"`
}

type Order struct {
	ID                int64      `db:"id" json:"id"`
	OrderCode         string     `db:"order_code" json:"order_code"`
	EventID           int64      `db:"event_id" json:"event_id"`
	PromoCode         string     `db:"promo_code" json:"promo_code"`
	BuyerName         string     `db:"buyer_name" json:"buyer_name"`
	BuyerEmail        string     `db:"buyer_email" json:"buyer_email"`
	BuyerPhone        string     `db:"buyer_phone" json:"buyer_phone"`
	BuyerCity         string     `db:"buyer_city" json:"buyer_city"`
	Subtotal          int64      `db:"subtotal" json:"subtotal"`
	DiscountAmount    int64      `db:"discount_amount" json:"discount_amount"`
	ServiceFee        int64      `db:"service_fee" json:"service_fee"`
	TotalAmount       int64      `db:"total_amount" json:"total_amount"`
	Status            string     `db:"status" json:"status"`
	PaymentMethod     string     `db:"payment_method" json:"payment_method"`
	PaymentProofURL   string     `db:"payment_proof_url" json:"payment_proof_url"`
	PaymentNote       string     `db:"payment_note" json:"payment_note"`
	PaymentUploadedAt *time.Time `db:"payment_uploaded_at" json:"payment_uploaded_at"`
	ConfirmedAt       *time.Time `db:"confirmed_at" json:"confirmed_at"`
	ConfirmedBy       string     `db:"confirmed_by" json:"confirmed_by"`
	Notes             string     `db:"notes" json:"notes"`
	CreatedAt         *time.Time `db:"created_at" json:"created_at"`
	UpdatedAt         *time.Time `db:"updated_at" json:"updated_at"`

	EventTitle   string   `db:"-" json:"event_title,omitempty"`
	EventSlug    string   `db:"-" json:"event_slug,omitempty"`
	VenueName    string   `db:"-" json:"venue_name,omitempty"`
	EventStartAt *time.Time `db:"-" json:"event_start_at,omitempty"`
	TicketCount  int      `db:"-" json:"ticket_count,omitempty"`
	Tickets      []Ticket `db:"-" json:"tickets,omitempty"`
	Invoice      *Invoice `db:"-" json:"invoice,omitempty"`
}

type Ticket struct {
	ID            int64      `db:"id" json:"id"`
	OrderID       int64      `db:"order_id" json:"order_id"`
	EventID       int64      `db:"event_id" json:"event_id"`
	TierID        int64      `db:"tier_id" json:"tier_id"`
	TicketCode    string     `db:"ticket_code" json:"ticket_code"`
	QRToken       string     `db:"qr_token" json:"qr_token"`
	HolderName    string     `db:"holder_name" json:"holder_name"`
	HolderEmail   string     `db:"holder_email" json:"holder_email"`
	SeatCode      string     `db:"seat_code" json:"seat_code"`
	Status        string     `db:"status" json:"status"`
	CheckedInAt   *time.Time `db:"checked_in_at" json:"checked_in_at"`
	CheckedInGate string     `db:"checked_in_gate" json:"checked_in_gate"`
	CheckedInBy   string     `db:"checked_in_by" json:"checked_in_by"`
	CreatedAt     *time.Time `db:"created_at" json:"created_at"`
	UpdatedAt     *time.Time `db:"updated_at" json:"updated_at"`

	TierName    string `db:"-" json:"tier_name,omitempty"`
	TierCode    string `db:"-" json:"tier_code,omitempty"`
	BadgeColor  string `db:"-" json:"badge_color,omitempty"`
	TierPrice   int64  `db:"-" json:"tier_price,omitempty"`
	OrderCode   string `db:"-" json:"order_code,omitempty"`
	OrderStatus string `db:"-" json:"order_status,omitempty"`
	EventTitle  string `db:"-" json:"event_title,omitempty"`
}

type GateScanLog struct {
	ID          int64     `db:"id" json:"id"`
	EventID     *int64    `db:"event_id" json:"event_id"`
	TicketID    *int64    `db:"ticket_id" json:"ticket_id"`
	ScannedCode string    `db:"scanned_code" json:"scanned_code"`
	GateName    string    `db:"gate_name" json:"gate_name"`
	ScannerName string    `db:"scanner_name" json:"scanner_name"`
	Result      string    `db:"result" json:"result"`
	Message     string    `db:"message" json:"message"`
	ScannedAt   time.Time `db:"scanned_at" json:"scanned_at"`

	EventTitle string `db:"-" json:"event_title,omitempty"`
	TicketCode string `db:"-" json:"ticket_code,omitempty"`
	HolderName string `db:"-" json:"holder_name,omitempty"`
	TierName   string `db:"-" json:"tier_name,omitempty"`
}

type Invoice struct {
	ID            int64      `db:"id" json:"id"`
	InvoiceNumber string     `db:"invoice_number" json:"invoice_number"`
	OrderID       *int64     `db:"order_id" json:"order_id"`
	EventID       *int64     `db:"event_id" json:"event_id"`
	Title         string     `db:"title" json:"title"`
	TotalAmount   int64      `db:"total_amount" json:"total_amount"`
	PaidAmount    int64      `db:"paid_amount" json:"paid_amount"`
	Status        string     `db:"status" json:"status"`
	DueDate       *time.Time `db:"due_date" json:"due_date"`
	PaidAt        *time.Time `db:"paid_at" json:"paid_at"`
	CreatedAt     *time.Time `db:"created_at" json:"created_at"`
	UpdatedAt     *time.Time `db:"updated_at" json:"updated_at"`

	OrderCode  string `db:"-" json:"order_code,omitempty"`
	BuyerName  string `db:"-" json:"buyer_name,omitempty"`
	EventTitle string `db:"-" json:"event_title,omitempty"`
}

type Expense struct {
	ID          int64      `db:"id" json:"id"`
	EventID     *int64     `db:"event_id" json:"event_id"`
	Category    string     `db:"category" json:"category"`
	Title       string     `db:"title" json:"title"`
	Vendor      string     `db:"vendor" json:"vendor"`
	Amount      int64      `db:"amount" json:"amount"`
	ExpenseDate time.Time  `db:"expense_date" json:"expense_date"`
	Notes       string     `db:"notes" json:"notes"`
	CreatedAt   *time.Time `db:"created_at" json:"created_at"`
	UpdatedAt   *time.Time `db:"updated_at" json:"updated_at"`

	EventTitle string `db:"-" json:"event_title,omitempty"`
}

type GalleryAlbum struct {
	ID          int64          `db:"id" json:"id"`
	Title       string         `db:"title" json:"title"`
	Slug        string         `db:"slug" json:"slug"`
	EventName   string         `db:"event_name" json:"event_name"`
	AlbumDate   string         `db:"album_date" json:"album_date"`
	Description string         `db:"description" json:"description"`
	CoverURL    string         `db:"cover_url" json:"cover_url"`
	IsPublished bool           `db:"is_published" json:"is_published"`
	SortOrder   int            `db:"sort_order" json:"sort_order"`
	CreatedAt   *time.Time     `db:"created_at" json:"created_at"`
	UpdatedAt   *time.Time     `db:"updated_at" json:"updated_at"`
	Photos      []GalleryPhoto `db:"-" json:"photos,omitempty"`
	PhotoCount  int            `db:"-" json:"photo_count,omitempty"`
}

type GalleryPhoto struct {
	ID        int64      `db:"id" json:"id"`
	AlbumID   int64      `db:"album_id" json:"album_id"`
	Title     string     `db:"title" json:"title"`
	Caption   string     `db:"caption" json:"caption"`
	ImageURL  string     `db:"image_url" json:"image_url"`
	SortOrder int        `db:"sort_order" json:"sort_order"`
	CreatedAt *time.Time `db:"created_at" json:"created_at"`
	UpdatedAt *time.Time `db:"updated_at" json:"updated_at"`
}
