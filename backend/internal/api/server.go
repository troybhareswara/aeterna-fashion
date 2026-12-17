package api

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/troybhareswara/aeterna-fashion/backend/internal/config"
	"github.com/troybhareswara/aeterna-fashion/backend/internal/security"
	"github.com/troybhareswara/aeterna-fashion/backend/internal/store"
)

const (
	sessionCookieName = "aeterna_session"
	csrfHeaderName    = "X-CSRF-Token"
)

type ctxKey string

const sessionCtxKey ctxKey = "session"

type Server struct {
	cfg        config.Config
	store      *store.Store
	mediaRoot  *os.Root
	proofRoot  *os.Root
	staticRoot *os.Root
	limiter    *ipLimiter
	router     chi.Router
}

func NewServer(cfg config.Config, st *store.Store, mediaRoot, proofRoot, staticRoot *os.Root) *Server {
	s := &Server{
		cfg:        cfg,
		store:      st,
		mediaRoot:  mediaRoot,
		proofRoot:  proofRoot,
		staticRoot: staticRoot,
		limiter:    newIPLimiter(30, time.Minute),
	}
	s.router = s.routes()
	return s
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	s.router.ServeHTTP(w, r)
}

func (s *Server) routes() chi.Router {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(s.corsMiddleware)
	r.Use(s.loadSessionMiddleware)

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", s.handleHealth)
		r.Get("/collections", s.handlePublicCollections)
		r.Get("/categories", s.handlePublicCategories)
		r.Get("/products", s.handlePublicProducts)
		r.Get("/products/{slug}", s.handlePublicProductDetail)
		r.Get("/media/{filename}", s.handleServeMedia)

		r.Route("/auth", func(r chi.Router) {
			r.With(s.rateLimitMiddleware).Post("/register", s.handleRegister)
			r.With(s.rateLimitMiddleware).Post("/login", s.handleLogin)
			r.Get("/me", s.handleMe)
			r.With(s.requireAuth, s.requireCSRF).Post("/logout", s.handleLogout)
		})

		r.With(s.requireAuth, s.requireCSRF, s.rateLimitMiddleware).Post("/checkout", s.handleCheckout)

		r.Route("/account", func(r chi.Router) {
			r.Use(s.requireAuth)
			r.Use(s.requireCSRF)

			r.Put("/profile", s.handleUpdateProfile)
			r.Put("/password", s.handleUpdatePassword)

			r.Get("/addresses", s.handleListAddresses)
			r.Post("/addresses", s.handleCreateAddress)
			r.Put("/addresses/{id}", s.handleUpdateAddress)
			r.Delete("/addresses/{id}", s.handleDeleteAddress)

			r.Get("/wishlist", s.handleListWishlist)
			r.Post("/wishlist/{productID}", s.handleAddWishlist)
			r.Delete("/wishlist/{productID}", s.handleRemoveWishlist)

			r.Get("/orders", s.handleListClientOrders)
			r.Get("/orders/{orderNumber}", s.handleGetClientOrder)
			r.Post("/orders/{orderNumber}/payment-proof", s.handleUploadPaymentProof)
			r.Get("/orders/{orderNumber}/payment-proof", s.handleServeClientPaymentProof)
		})

		r.Route("/admin", func(r chi.Router) {
			r.Use(s.requireAdmin)
			r.Use(s.requireCSRF)

			r.Get("/dashboard", s.handleAdminDashboard)
			r.Get("/customers", s.handleAdminCustomers)
			r.Get("/audit-logs", s.handleAdminAuditLogs)

			r.Get("/collections", s.handleAdminListCollections)
			r.Post("/collections", s.handleAdminCreateCollection)
			r.Put("/collections/{id}", s.handleAdminUpdateCollection)
			r.Delete("/collections/{id}", s.handleAdminDeleteCollection)

			r.Get("/products", s.handleAdminListProducts)
			r.Post("/products", s.handleAdminCreateProduct)
			r.Get("/products/{id}", s.handleAdminGetProduct)
			r.Put("/products/{id}", s.handleAdminUpdateProduct)
			r.Delete("/products/{id}", s.handleAdminDeleteProduct)

			r.Post("/products/{id}/variants", s.handleAdminCreateVariant)
			r.Put("/variants/{variantID}", s.handleAdminUpdateVariant)
			r.Delete("/variants/{variantID}", s.handleAdminDeleteVariant)

			r.Post("/products/{id}/media", s.handleAdminUploadProductMedia)
			r.Put("/media/{mediaID}", s.handleAdminUpdateProductMedia)
			r.Delete("/media/{mediaID}", s.handleAdminDeleteProductMedia)

			r.Get("/orders", s.handleAdminListOrders)
			r.Get("/orders/{id}", s.handleAdminGetOrder)
			r.Post("/orders/{id}/review-payment", s.handleAdminReviewPayment)
			r.Put("/orders/{id}/status", s.handleAdminUpdateOrderStatus)
			r.Get("/orders/{id}/payment-proof", s.handleAdminServePaymentProof)
		})
	})

	if s.staticRoot != nil {
		fileServer := http.FileServerFS(s.staticRoot.FS())
		r.NotFound(fileServer.ServeHTTP)
	}

	return r
}

func (s *Server) corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.AllowedOrigin != "" && r.Header.Get("Origin") == s.cfg.AllowedOrigin {
			w.Header().Set("Access-Control-Allow-Origin", s.cfg.AllowedOrigin)
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-CSRF-Token")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			w.Header().Set("Vary", "Origin")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) loadSessionMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookieName)
		if err == nil && cookie.Value != "" {
			if sess, err := s.store.GetSession(r.Context(), cookie.Value); err == nil {
				ctx := context.WithValue(r.Context(), sessionCtxKey, sess)
				r = r.WithContext(ctx)
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := sessionFromContext(r.Context()); !ok {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sess, ok := sessionFromContext(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
			return
		}
		if sess.User.Role != "ADMIN" {
			writeError(w, http.StatusForbidden, "FORBIDDEN", "administrator access required")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requireCSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet, http.MethodHead, http.MethodOptions:
			next.ServeHTTP(w, r)
			return
		}
		sess, ok := sessionFromContext(r.Context())
		if !ok {
			writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "authentication required")
			return
		}
		provided := r.Header.Get(csrfHeaderName)
		if provided == "" || subtle.ConstantTimeCompare([]byte(provided), []byte(sess.CSRFToken)) != 1 {
			writeError(w, http.StatusForbidden, "INVALID_CSRF", "invalid or missing CSRF token")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) rateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := clientIP(r)
		if !s.limiter.allow(ip) {
			writeError(w, http.StatusTooManyRequests, "RATE_LIMITED", "too many requests, please wait")
			return
		}
		next.ServeHTTP(w, r)
	})
}

func sessionFromContext(ctx context.Context) (store.Session, bool) {
	sess, ok := ctx.Value(sessionCtxKey).(store.Session)
	return sess, ok
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	// Trust X-Forwarded-For only when the immediate peer is local Caddy on loopback.
	ip := net.ParseIP(host)
	if ip != nil && ip.IsLoopback() {
		if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
			parts := strings.Split(xff, ",")
			if first := strings.TrimSpace(parts[0]); first != "" {
				return first
			}
		}
	}
	return host
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]string{
		"code":  code,
		"error": msg,
	})
}

func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, store.ErrConflict):
		writeError(w, http.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, store.ErrInsufficientStock):
		writeError(w, http.StatusConflict, "INSUFFICIENT_STOCK", err.Error())
	case errors.Is(err, store.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "INVALID_INPUT", err.Error())
	case errors.Is(err, store.ErrUnauthorized):
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return errors.New("request body must contain a single JSON object")
	}
	return nil
}

func parseIDParam(r *http.Request, name string) (int64, error) {
	raw := chi.URLParam(r, name)
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid numeric identifier")
	}
	return id, nil
}

func serveRootFile(w http.ResponseWriter, r *http.Request, root *os.Root, filename string, private bool) {
	if root == nil || !security.IsSafeFilename(filename) {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "file not found")
		return
	}
	f, err := root.Open(filename)
	if err != nil {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "file not found")
		return
	}
	defer func() { _ = f.Close() }()

	info, err := f.Stat()
	if err != nil || info.IsDir() {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "file not found")
		return
	}

	data, err := io.ReadAll(io.LimitReader(f, security.MaxUploadBytes+1))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to read file")
		return
	}

	if strings.EqualFold(filepath.Ext(filename), ".svg") {
		w.Header().Set("Content-Type", "image/svg+xml")
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'")
	if private {
		w.Header().Set("Cache-Control", "private, no-store")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=2592000, immutable")
	}
	http.ServeContent(w, r, filename, info.ModTime(), bytes.NewReader(data))
}

type ipBucket struct {
	count   int
	resetAt time.Time
}

type ipLimiter struct {
	mu      sync.Mutex
	max     int
	window  time.Duration
	buckets map[string]ipBucket
}

func newIPLimiter(max int, window time.Duration) *ipLimiter {
	return &ipLimiter{
		max:     max,
		window:  window,
		buckets: make(map[string]ipBucket),
	}
}

func (l *ipLimiter) allow(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	b, ok := l.buckets[ip]
	if !ok || now.After(b.resetAt) {
		if len(l.buckets) > 4096 {
			clear(l.buckets)
		}
		l.buckets[ip] = ipBucket{count: 1, resetAt: now.Add(l.window)}
		return true
	}
	if b.count >= l.max {
		return false
	}
	b.count++
	l.buckets[ip] = b
	return true
}
