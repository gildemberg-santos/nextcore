// Package httpapi exposes the admin API.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gildemberg-santos/nextcore/api/internal/domain"
	"github.com/gildemberg-santos/nextcore/api/internal/platform/ratelimit"
	"github.com/gildemberg-santos/nextcore/api/internal/platform/token"
	"github.com/gildemberg-santos/nextcore/api/internal/service"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const maxBodyBytes = 1 << 16

type Dependencies struct {
	Auth         *service.Auth
	Business     *service.Business
	Ping         func(context.Context) error
	CookieName   string
	CookieSecure bool
	// AllowedOrigin is accepted besides the request host (see config).
	AllowedOrigin string
	LoginLimiter  *ratelimit.Limiter
	Logger        *slog.Logger
}

type api struct{ Dependencies }

type userKey struct{}

func NewRouter(deps Dependencies) http.Handler {
	a := &api{deps}
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Recoverer)

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	r.Get("/readyz", a.ready)

	r.Route("/api/v1/admin", func(r chi.Router) {
		r.Use(noStore, a.sameOrigin)
		r.Post("/auth/login", a.login)
		r.Post("/auth/logout", a.logout)

		r.Group(func(r chi.Router) {
			r.Use(a.requireAdmin)
			r.Get("/auth/me", func(w http.ResponseWriter, r *http.Request) {
				writeData(w, http.StatusOK, r.Context().Value(userKey{}))
			})
			r.Post("/auth/password", a.changePassword)
			business := a.Business
			r.Get("/dashboard", query(a, func(r *http.Request) (service.Dashboard, error) {
				return business.Dashboard(r.Context())
			}))
			resource(r, a, "/customers", business.Customers, business.SaveCustomer, business.DeleteCustomer)
			resource(r, a, "/orders", business.Orders, business.SaveOrder, business.DeleteOrder)
			resource(r, a, "/subscriptions", business.Subscriptions, business.SaveSubscription, business.DeleteSubscription)

			r.Get("/referrals", query(a, func(r *http.Request) ([]service.Referrer, error) {
				return business.Referrals(r.Context())
			}))
			r.Get("/charges", query(a, func(r *http.Request) ([]domain.Charge, error) {
				return business.Charges(r.Context())
			}))
			r.Post("/charges/{id}/pay", a.payCharge)
			r.Post("/charges/{id}/unpay", query(a, func(r *http.Request) (domain.Charge, error) {
				return business.UnpayCharge(r.Context(), chi.URLParam(r, "id"))
			}))
			r.Delete("/charges/{id}", a.remove(business.DeleteCharge))

			r.Get("/cash", query(a, func(r *http.Request) (service.CashFlow, error) {
				return business.CashFlow(r.Context(), r.URL.Query().Get("month"))
			}))
			r.Post("/cash", save(a, business.SaveCashEntry))
			r.Put("/cash/{id}", save(a, business.SaveCashEntry))
			r.Delete("/cash/{id}", a.remove(business.DeleteCashEntry))
		})
	})
	return r
}

func resource[T any](
	r chi.Router, a *api, path string,
	list func(context.Context) ([]T, error),
	store func(context.Context, string, T) (T, error),
	remove func(context.Context, string) error,
) {
	r.Get(path, query(a, func(r *http.Request) ([]T, error) { return list(r.Context()) }))
	r.Post(path, save(a, store))
	r.Put(path+"/{id}", save(a, store))
	r.Delete(path+"/{id}", a.remove(remove))
}

func query[T any](a *api, run func(*http.Request) (T, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		result, err := run(r)
		if err != nil {
			a.writeError(w, r, err)
			return
		}
		writeData(w, http.StatusOK, result)
	}
}

func save[T any](a *api, store func(context.Context, string, T) (T, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var input T
		if err := decode(w, r, &input); err != nil {
			a.writeError(w, r, err)
			return
		}
		id := chi.URLParam(r, "id")
		result, err := store(r.Context(), id, input)
		if err != nil {
			a.writeError(w, r, err)
			return
		}
		status := http.StatusOK
		if id == "" {
			status = http.StatusCreated
		}
		writeData(w, status, result)
	}
}

func (a *api) remove(run func(context.Context, string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := run(r.Context(), chi.URLParam(r, "id")); err != nil {
			a.writeError(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func (a *api) payCharge(w http.ResponseWriter, r *http.Request) {
	var input struct {
		PaidDate string `json:"paidDate"`
	}
	if err := decode(w, r, &input); err != nil {
		a.writeError(w, r, err)
		return
	}
	charge, err := a.Business.PayCharge(r.Context(), chi.URLParam(r, "id"), input.PaidDate)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	writeData(w, http.StatusOK, charge)
}

func (a *api) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if a.Ping != nil && a.Ping(ctx) != nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (a *api) login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decode(w, r, &input); err != nil {
		a.writeError(w, r, err)
		return
	}
	// Keyed by the e-mail hash so no personal data stays in memory.
	key := clientIP(r) + "|" + token.Hash(domain.NormalizeEmail(input.Email))
	if a.LoginLimiter != nil && !a.LoginLimiter.Allow(key) {
		w.Header().Set("Retry-After", "60")
		a.writeError(w, r, domain.ErrRateLimited)
		return
	}
	user, raw, err := a.Auth.Login(r.Context(), input.Email, input.Password)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	http.SetCookie(w, a.cookie(raw, 0))
	writeData(w, http.StatusOK, user)
}

func (a *api) changePassword(w http.ResponseWriter, r *http.Request) {
	var input struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if err := decode(w, r, &input); err != nil {
		a.writeError(w, r, err)
		return
	}
	user, ok := r.Context().Value(userKey{}).(domain.AdminUser)
	if !ok {
		a.writeError(w, r, domain.ErrUnauthorized)
		return
	}
	// Limits guessing of the current password from a stolen session.
	if a.LoginLimiter != nil && !a.LoginLimiter.Allow("password|"+user.ID) {
		w.Header().Set("Retry-After", "60")
		a.writeError(w, r, domain.ErrRateLimited)
		return
	}
	raw, err := a.Auth.ChangePassword(r.Context(), user.ID, input.CurrentPassword, input.NewPassword)
	if err != nil {
		a.writeError(w, r, err)
		return
	}
	http.SetCookie(w, a.cookie(raw, 0))
	w.WriteHeader(http.StatusNoContent)
}

func (a *api) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(a.CookieName); err == nil {
		if err := a.Auth.Logout(r.Context(), cookie.Value); err != nil {
			a.writeError(w, r, err)
			return
		}
	}
	http.SetCookie(w, a.cookie("", -1))
	w.WriteHeader(http.StatusNoContent)
}

func (a *api) cookie(value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name: a.CookieName, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: a.CookieSecure, SameSite: http.SameSiteLaxMode,
	}
}

func (a *api) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(a.CookieName)
		if err != nil || cookie.Value == "" {
			a.writeError(w, r, domain.ErrUnauthorized)
			return
		}
		user, err := a.Auth.Authenticate(r.Context(), cookie.Value)
		if err != nil {
			a.writeError(w, r, err)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, user)))
	})
}

func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// sameOrigin rejects cross-origin mutations (CSRF). Requests without Origin or
// Referer come from non-browser clients and rely on SameSite=Lax.
func (a *api) sameOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			candidate := r.Header.Get("Origin")
			if candidate == "" {
				candidate = r.Header.Get("Referer")
			}
			if candidate != "" {
				parsed, err := url.Parse(candidate)
				allowed := err == nil && (strings.EqualFold(parsed.Host, r.Host) ||
					(a.AllowedOrigin != "" && strings.EqualFold(parsed.Scheme+"://"+parsed.Host, a.AllowedOrigin)))
				if !allowed {
					writeErrorBody(w, http.StatusForbidden, "Origem não permitida.")
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

// clientIP trusts X-Real-IP, set by the nginx in front of the API.
func clientIP(r *http.Request) string {
	if ip := r.Header.Get("X-Real-IP"); ip != "" {
		return ip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func decode(w http.ResponseWriter, r *http.Request, out any) error {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(out); err != nil {
		return &domain.RuleError{Message: "Dados inválidos."}
	}
	return nil
}

func writeData(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"data": data})
}

func writeErrorBody(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": map[string]string{"message": message}})
}

func (a *api) writeError(w http.ResponseWriter, r *http.Request, err error) {
	var ruleError *domain.RuleError
	switch {
	case errors.As(err, &ruleError):
		writeErrorBody(w, http.StatusUnprocessableEntity, ruleError.Message)
	case errors.Is(err, domain.ErrUnauthorized):
		writeErrorBody(w, http.StatusUnauthorized, "E-mail ou senha inválidos, ou sessão expirada.")
	case errors.Is(err, domain.ErrNotFound):
		writeErrorBody(w, http.StatusNotFound, "Registro não encontrado.")
	case errors.Is(err, domain.ErrConflict):
		writeErrorBody(w, http.StatusConflict, "O registro já foi alterado. Atualize a página.")
	case errors.Is(err, domain.ErrRateLimited):
		writeErrorBody(w, http.StatusTooManyRequests, "Muitas tentativas. Aguarde um minuto.")
	default:
		a.Logger.Error("request failed", "request_id", middleware.GetReqID(r.Context()), "error", err)
		writeErrorBody(w, http.StatusInternalServerError, "Erro interno. Tente novamente.")
	}
}
