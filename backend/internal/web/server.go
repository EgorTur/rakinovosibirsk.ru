// Package web contains HTTP handlers and middleware for the public API.
package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/EgorTur/rakinovosibirsk.ru/backend/docs"
	"github.com/EgorTur/rakinovosibirsk.ru/backend/internal/domain"
	"github.com/EgorTur/rakinovosibirsk.ru/backend/internal/notify"
)

// Store is the persistence contract used by HTTP handlers.
type Store interface {
	Ping(ctx context.Context) error
	ListCatalog(ctx context.Context) ([]domain.Category, error)
	GetProductBySlug(ctx context.Context, slug string) (domain.Product, error)
	ListSizes(ctx context.Context) ([]domain.CrayfishSize, error)
	ListContacts(ctx context.Context) ([]domain.Contact, error)
	CreateOrder(ctx context.Context, params domain.CreateOrderParams) (domain.Order, error)
}

// Server wires HTTP routes with dependencies.
type Server struct {
	store    Store
	notifier notify.Notifier
	logger   *slog.Logger
	version  string
	mux      *http.ServeMux
	ordersRL *rateLimiter
}

// New creates a configured HTTP server.
func New(store Store, notifier notify.Notifier, logger *slog.Logger, version string) *Server {
	s := &Server{
		store:    store,
		notifier: notifier,
		logger:   logger,
		version:  version,
		mux:      http.NewServeMux(),
		ordersRL: newRateLimiter(20, time.Minute),
	}
	s.routes()
	return s
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	s.mux.HandleFunc("GET /api/v1/catalog", s.handleCatalog)
	s.mux.HandleFunc("GET /api/v1/products/{slug}", s.handleProduct)
	s.mux.HandleFunc("GET /api/v1/sizes", s.handleSizes)
	s.mux.HandleFunc("GET /api/v1/contacts", s.handleContacts)
	s.mux.HandleFunc("POST /api/v1/orders", s.handleCreateOrder)
	s.mux.HandleFunc("GET /openapi.yaml", s.handleOpenAPI)
	s.mux.HandleFunc("GET /docs", s.handleDocs)
	s.mux.HandleFunc("GET /docs/", s.handleDocs)
}

// Handler returns the HTTP handler with middleware applied.
func (s *Server) Handler() http.Handler {
	return s.recoverPanic(s.logRequests(s.securityHeaders(s.mux)))
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	status := http.StatusOK
	body := map[string]string{
		"status":   "ok",
		"version":  s.version,
		"database": "ok",
	}
	if err := s.store.Ping(ctx); err != nil {
		s.logger.Error("healthz: database ping failed", "error", err)
		status = http.StatusServiceUnavailable
		body["status"] = "error"
		body["database"] = "unavailable"
	}
	writeJSON(w, status, body)
}

func (s *Server) handleCatalog(w http.ResponseWriter, r *http.Request) {
	categories, err := s.store.ListCatalog(r.Context())
	if err != nil {
		s.serverError(w, "catalog", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"categories": categories})
}

func (s *Server) handleProduct(w http.ResponseWriter, r *http.Request) {
	product, err := s.store.GetProductBySlug(r.Context(), r.PathValue("slug"))
	if errors.Is(err, domain.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "Товар не найден", nil)
		return
	}
	if err != nil {
		s.serverError(w, "product", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"product": product})
}

func (s *Server) handleSizes(w http.ResponseWriter, r *http.Request) {
	sizes, err := s.store.ListSizes(r.Context())
	if err != nil {
		s.serverError(w, "sizes", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"sizes": sizes})
}

func (s *Server) handleContacts(w http.ResponseWriter, r *http.Request) {
	contacts, err := s.store.ListContacts(r.Context())
	if err != nil {
		s.serverError(w, "contacts", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"contacts": contacts})
}

func (s *Server) handleCreateOrder(w http.ResponseWriter, r *http.Request) {
	if !s.ordersRL.Allow(clientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "rate_limited", "Слишком много заявок, попробуйте позже", nil)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req createOrderRequest
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Некорректный запрос", nil)
		return
	}
	if err := ensureSingleJSON(dec); err != nil {
		writeError(w, http.StatusBadRequest, "bad_request", "Некорректный запрос", nil)
		return
	}
	if strings.TrimSpace(req.Company) != "" {
		writeError(w, http.StatusBadRequest, "bad_request", "Заявка отклонена", nil)
		return
	}

	params, fields := validateOrderRequest(req)
	if len(fields) > 0 {
		writeError(w, http.StatusUnprocessableEntity, "validation_error", "Проверьте поля формы", fields)
		return
	}

	order, err := s.store.CreateOrder(r.Context(), params)
	if errors.Is(err, domain.ErrProductNotFound) || errors.Is(err, domain.ErrProductUnavailable) {
		writeError(w, http.StatusUnprocessableEntity, "product_unavailable",
			"Один из товаров больше недоступен — обновите корзину", nil)
		return
	}
	if err != nil {
		s.serverError(w, "create order", err)
		return
	}

	notifyCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := s.notifier.OrderCreated(notifyCtx, order); err != nil {
		s.logger.Error("order notification failed", "order", order.Number, "error", err)
	}

	writeJSON(w, http.StatusCreated, map[string]any{"order": order})
}

func (s *Server) handleOpenAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(docs.OpenAPI)
}

func (s *Server) handleDocs(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(docs.SwaggerHTML)
}

func (s *Server) serverError(w http.ResponseWriter, action string, err error) {
	s.logger.Error(action+" failed", "error", err)
	writeError(w, http.StatusInternalServerError, "internal_error", "Внутренняя ошибка сервера", nil)
}

// --- middleware -----------------------------------------------------------

func (s *Server) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				s.logger.Error("panic recovered", "panic", rec, "path", r.URL.Path)
				writeError(w, http.StatusInternalServerError, "internal_error", "Внутренняя ошибка сервера", nil)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		s.logger.Info("http",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status,
			"duration_ms", time.Since(start).Milliseconds(),
		)
	})
}

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		next.ServeHTTP(w, r)
	})
}

// --- helpers --------------------------------------------------------------

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, message string, fields map[string]string) {
	errObj := map[string]any{"code": code, "message": message}
	if len(fields) > 0 {
		errObj["fields"] = fields
	}
	writeJSON(w, status, map[string]any{"error": errObj})
}

func ensureSingleJSON(dec *json.Decoder) error {
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return errors.New("unexpected trailing JSON")
	}
	return nil
}

func clientIP(r *http.Request) string {
	if ip := strings.TrimSpace(r.Header.Get("X-Real-IP")); ip != "" {
		return ip
	}
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		first := strings.TrimSpace(strings.Split(forwarded, ",")[0])
		if first != "" {
			return first
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}
