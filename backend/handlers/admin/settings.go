package admin

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"sorak/models"
)

func GetSettings(r *web.Request) *web.Response {
	setting, err := db.Table("company_settings").First[models.CompanySetting](r.Context())
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"settings": setting})
}

type CompanySettingsForm struct {
	CompanyName       string `json:"company_name"`
	Tagline           string `json:"tagline"`
	Description       string `json:"description"`
	Address           string `json:"address"`
	City              string `json:"city"`
	Phone             string `json:"phone"`
	Whatsapp          string `json:"whatsapp"`
	Email             string `json:"email"`
	Website           string `json:"website"`
	NPWP              string `json:"npwp"`
	BankName          string `json:"bank_name"`
	BankAccountNumber string `json:"bank_account_number"`
	BankAccountHolder string `json:"bank_account_holder"`
	QRISLabel         string `json:"qris_label"`
	LogoInDocs        bool   `json:"logo_in_docs"`
	OrderPrefix       string `json:"order_prefix"`
	TicketPrefix      string `json:"ticket_prefix"`
	InvoicePrefix     string `json:"invoice_prefix"`
	ServiceFeePercent int    `json:"service_fee_percent"`
	AutoApproveFree   bool   `json:"auto_approve_free"`
}

func (f *CompanySettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CompanyName, rule.Required, rule.Min(2)),
	)
}

func UpdateSettings(r *web.Request) *web.Response {
	form, err := r.Validate[CompanySettingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	ctx := r.Context()
	existing, err := db.Table("company_settings").First[models.CompanySetting](ctx)
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	if _, err := db.Table("company_settings").Where("id", "=", existing.ID).Update(ctx, db.Values{
		"company_name":        strings.TrimSpace(form.CompanyName),
		"tagline":             strings.TrimSpace(form.Tagline),
		"description":         strings.TrimSpace(form.Description),
		"address":             strings.TrimSpace(form.Address),
		"city":                strings.TrimSpace(form.City),
		"phone":               strings.TrimSpace(form.Phone),
		"whatsapp":            strings.TrimSpace(form.Whatsapp),
		"email":               strings.TrimSpace(form.Email),
		"website":             strings.TrimSpace(form.Website),
		"npwp":                strings.TrimSpace(form.NPWP),
		"bank_name":           strings.TrimSpace(form.BankName),
		"bank_account_number": strings.TrimSpace(form.BankAccountNumber),
		"bank_account_holder": strings.TrimSpace(form.BankAccountHolder),
		"qris_label":          strings.TrimSpace(form.QRISLabel),
		"logo_in_docs":        form.LogoInDocs,
		"order_prefix":        strings.ToUpper(strings.TrimSpace(form.OrderPrefix)),
		"ticket_prefix":       strings.ToUpper(strings.TrimSpace(form.TicketPrefix)),
		"invoice_prefix":      strings.ToUpper(strings.TrimSpace(form.InvoicePrefix)),
		"service_fee_percent": max(0, min(25, form.ServiceFeePercent)),
		"auto_approve_free":   form.AutoApproveFree,
		"updated_at":          now,
	}); err != nil {
		return web.Fail(err)
	}
	updated, _ := db.Table("company_settings").Where("id", "=", existing.ID).First[models.CompanySetting](ctx)
	return web.JSON(map[string]any{"settings": updated})
}

func ListUsers(r *web.Request) *web.Response {
	users, err := db.Table("users").OrderBy("id").Get[models.User](r.Context())
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"users": users})
}

type UserCreateForm struct {
	Name           string `json:"name"`
	Email          string `json:"email"`
	Role           string `json:"role"`
	GateAssignment string `json:"gate_assignment"`
	Password       string `json:"password"`
}

func (f *UserCreateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(2)),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Role, rule.Required, rule.In("owner", "admin_event", "petugas_gate", "kasir")),
		rule.Field(&f.Password, rule.Required, rule.Min(6)),
	)
}

func CreateUser(r *web.Request) *web.Response {
	form, err := r.Validate[UserCreateForm]()
	if err != nil {
		return web.Fail(err)
	}
	pw, err := hash.Make(r.Context(), form.Password)
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	id, err := db.Table("users").InsertGetID(r.Context(), db.Values{
		"name":            strings.TrimSpace(form.Name),
		"email":           strings.ToLower(strings.TrimSpace(form.Email)),
		"role":            form.Role,
		"gate_assignment": strings.TrimSpace(form.GateAssignment),
		"password":        pw,
		"created_at":      now,
		"updated_at":      now,
	})
	if err != nil {
		return web.Invalid("email", "Email pengguna sudah terdaftar.")
	}
	u, _ := db.Table("users").Where("id", "=", id).First[models.User](r.Context())
	return web.JSON(map[string]any{"user": u}).WithStatus(http.StatusCreated)
}

type UserUpdateForm struct {
	Name           string `json:"name"`
	Role           string `json:"role"`
	GateAssignment string `json:"gate_assignment"`
	Password       string `json:"password"`
}

func UpdateUser(r *web.Request) *web.Response {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	form, err := r.Bind[UserUpdateForm]()
	if err != nil {
		return web.Invalid("user", "Data staf tidak valid.")
	}
	vals := db.Values{
		"name":            strings.TrimSpace(form.Name),
		"role":            form.Role,
		"gate_assignment": strings.TrimSpace(form.GateAssignment),
		"updated_at":      time.Now(),
	}
	if strings.TrimSpace(form.Password) != "" {
		if pw, hErr := hash.Make(r.Context(), form.Password); hErr == nil {
			vals["password"] = pw
		}
	}
	_, _ = db.Table("users").Where("id", "=", id).Update(r.Context(), vals)
	u, _ := db.Table("users").Where("id", "=", id).First[models.User](r.Context())
	return web.JSON(map[string]any{"user": u})
}
