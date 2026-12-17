package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/troybhareswara/aeterna-fashion/backend/internal/api"
	"github.com/troybhareswara/aeterna-fashion/backend/internal/config"
	"github.com/troybhareswara/aeterna-fashion/backend/internal/db"
	"github.com/troybhareswara/aeterna-fashion/backend/internal/security"
	"github.com/troybhareswara/aeterna-fashion/backend/internal/store"
)

type testEnv struct {
	server        *httptest.Server
	adminEmail    string
	adminSecret   string
	clientEmail   string
	clientSecret  string
	clientHTTP    *http.Client
	adminHTTP     *http.Client
	clientCSRF    string
	adminCSRF     string
}

func setupTestEnv(t *testing.T) *testEnv {
	t.Helper()
	tmp := t.TempDir()
	dbPath := filepath.Join(tmp, "test.db")
	mediaDir := filepath.Join(tmp, "media")
	proofDir := filepath.Join(tmp, "proofs")

	if err := os.MkdirAll(mediaDir, 0o750); err != nil {
		t.Fatalf("mkdir media: %v", err)
	}
	if err := os.MkdirAll(proofDir, 0o750); err != nil {
		t.Fatalf("mkdir proofs: %v", err)
	}

	mediaRoot, err := os.OpenRoot(mediaDir)
	if err != nil {
		t.Fatalf("open media root: %v", err)
	}
	t.Cleanup(func() { _ = mediaRoot.Close() })

	proofRoot, err := os.OpenRoot(proofDir)
	if err != nil {
		t.Fatalf("open proof root: %v", err)
	}
	t.Cleanup(func() { _ = proofRoot.Close() })

	sqlDB, err := db.Open(context.Background(), dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	t.Cleanup(func() { _ = sqlDB.Close() })

	adminSecret, err := security.RandomHex(12)
	if err != nil {
		t.Fatalf("random admin secret: %v", err)
	}
	clientSecret, err := security.RandomHex(12)
	if err != nil {
		t.Fatalf("random client secret: %v", err)
	}
	adminEmail := "admin@aeterna.test"

	if err := db.Seed(context.Background(), sqlDB, mediaRoot, adminEmail, adminSecret); err != nil {
		t.Fatalf("seed db: %v", err)
	}

	cfg := config.Config{
		ListenAddr:   "127.0.0.1:0",
		DBPath:       dbPath,
		MediaDir:     mediaDir,
		ProofDir:     proofDir,
		CookieSecure: true,
	}
	srv := httptest.NewTLSServer(api.NewServer(cfg, store.New(sqlDB), mediaRoot, proofRoot, nil))
	t.Cleanup(srv.Close)

	clientJar, _ := cookiejar.New(nil)
	adminJar, _ := cookiejar.New(nil)
	clientHTTP := &http.Client{Transport: srv.Client().Transport, Jar: clientJar}
	adminHTTP := &http.Client{Transport: srv.Client().Transport, Jar: adminJar}

	return &testEnv{
		server:       srv,
		adminEmail:   adminEmail,
		adminSecret:  adminSecret,
		clientEmail:  "client@aeterna.test",
		clientSecret: clientSecret,
		clientHTTP:   clientHTTP,
		adminHTTP:    adminHTTP,
	}
}

func (e *testEnv) doJSON(t *testing.T, hc *http.Client, method, path, csrf string, body any) (*http.Response, []byte) {
	t.Helper()
	var r io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		r = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, e.server.URL+path, r)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	resp, err := hc.Do(req)
	if err != nil {
		t.Fatalf("http %s %s: %v", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return resp, data
}

func (e *testEnv) uploadFile(t *testing.T, hc *http.Client, path, csrf, fieldName, filename string, content []byte, extraFields map[string]string) (*http.Response, []byte) {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range extraFields {
		if err := mw.WriteField(k, v); err != nil {
			t.Fatalf("write field %s: %v", k, err)
		}
	}
	part, err := mw.CreateFormFile(fieldName, filename)
	if err != nil {
		t.Fatalf("create form file: %v", err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatalf("write part: %v", err)
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart: %v", err)
	}

	req, err := http.NewRequest(http.MethodPost, e.server.URL+path, &buf)
	if err != nil {
		t.Fatalf("new upload req: %v", err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if csrf != "" {
		req.Header.Set("X-CSRF-Token", csrf)
	}
	resp, err := hc.Do(req)
	if err != nil {
		t.Fatalf("upload %s: %v", path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read upload response: %v", err)
	}
	return resp, data
}

func makeValidPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 10))
	img.Set(0, 0, color.RGBA{R: 246, G: 245, B: 243, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestEndToEndStorefrontClientAndAdminFlows(t *testing.T) {
	env := setupTestEnv(t)

	publicHTTP := env.server.Client()

	// Public health and seeded catalog checks.
	resp, data := env.doJSON(t, publicHTTP, http.MethodGet, "/api/health", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 health, got %d: %s", resp.StatusCode, data)
	}

	resp, data = env.doJSON(t, publicHTTP, http.MethodGet, "/api/collections", "", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), "WOMEN'S AUTUMN 26") {
		t.Fatalf("expected seeded collections, got %d: %s", resp.StatusCode, data)
	}

	resp, data = env.doJSON(t, publicHTTP, http.MethodGet, "/api/products?gender=WOMEN&q=NOCTURNE", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 products, got %d: %s", resp.StatusCode, data)
	}
	var productList struct {
		Items []store.Product `json:"items"`
		Total int64           `json:"total"`
	}
	if err := json.Unmarshal(data, &productList); err != nil || productList.Total != 1 {
		t.Fatalf("expected 1 matching product, got total=%d err=%v", productList.Total, err)
	}
	seededProduct := productList.Items[0]
	if len(seededProduct.Media) < 2 {
		t.Fatalf("expected studio and editorial media, got %d", len(seededProduct.Media))
	}

	// Verify seeded media plate is served with anti-XSS CSP.
	mediaResp, err := publicHTTP.Get(env.server.URL + seededProduct.Media[0].FilePath)
	if err != nil {
		t.Fatalf("get media: %v", err)
	}
	_ = mediaResp.Body.Close()
	if mediaResp.StatusCode != http.StatusOK || mediaResp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("unexpected media response status=%d headers=%v", mediaResp.StatusCode, mediaResp.Header)
	}

	// Fetch PDP to get a variant ID and initial stock.
	resp, data = env.doJSON(t, publicHTTP, http.MethodGet, "/api/products/"+seededProduct.Slug, "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 PDP, got %d: %s", resp.StatusCode, data)
	}
	var pdp struct {
		Product store.Product `json:"product"`
	}
	if err := json.Unmarshal(data, &pdp); err != nil || len(pdp.Product.Variants) == 0 {
		t.Fatalf("invalid PDP payload: %v", err)
	}
	targetVariant := pdp.Product.Variants[0]
	initialStock := targetVariant.StockOnHand

	// Client registration and auth/me.
	resp, data = env.doJSON(t, env.clientHTTP, http.MethodPost, "/api/auth/register", "", map[string]string{
		"email":      env.clientEmail,
		"password":   env.clientSecret,
		"salutation": "MR",
		"first_name": "TROY",
		"last_name":  "BHARESWARA",
		"phone":      "+628123456789",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 register, got %d: %s", resp.StatusCode, data)
	}
	var authResp struct {
		User      store.User `json:"user"`
		CSRFToken string     `json:"csrf_token"`
	}
	if err := json.Unmarshal(data, &authResp); err != nil || authResp.CSRFToken == "" {
		t.Fatalf("invalid register response: %v", err)
	}
	env.clientCSRF = authResp.CSRFToken

	// CSRF protection check: mutating request without X-CSRF-Token must fail 403.
	resp, _ = env.doJSON(t, env.clientHTTP, http.MethodPost, "/api/account/wishlist/"+fmt.Sprintf("%d", seededProduct.ID), "", nil)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 without CSRF token, got %d", resp.StatusCode)
	}

	// RBAC check: CLIENT must not access /api/admin/dashboard.
	resp, _ = env.doJSON(t, env.clientHTTP, http.MethodGet, "/api/admin/dashboard", env.clientCSRF, nil)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for client hitting admin dashboard, got %d", resp.StatusCode)
	}

	// Client wishlist + address book.
	resp, _ = env.doJSON(t, env.clientHTTP, http.MethodPost, "/api/account/wishlist/"+fmt.Sprintf("%d", seededProduct.ID), env.clientCSRF, nil)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 wishlist add, got %d", resp.StatusCode)
	}

	resp, data = env.doJSON(t, env.clientHTTP, http.MethodPost, "/api/account/addresses", env.clientCSRF, map[string]any{
		"label":          "HOME",
		"recipient_name": "TROY BHARESWARA",
		"phone":          "+628123456789",
		"province":       "DKI JAKARTA",
		"city":           "JAKARTA SELATAN",
		"district":       "KEBAYORAN BARU",
		"postal_code":    "12110",
		"street_address": "JL. SENOPATI NO. 10",
		"is_default":     true,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 address, got %d: %s", resp.StatusCode, data)
	}
	var addrResp struct {
		Address store.Address `json:"address"`
	}
	if err := json.Unmarshal(data, &addrResp); err != nil {
		t.Fatalf("unmarshal address: %v", err)
	}

	// Oversell check must return 409 Conflict.
	resp, _ = env.doJSON(t, env.clientHTTP, http.MethodPost, "/api/checkout", env.clientCSRF, map[string]any{
		"address_id":     addrResp.Address.ID,
		"payment_method": "MANUAL_TRANSFER",
		"items":          []map[string]any{{"variant_id": targetVariant.ID, "quantity": initialStock + 1}},
	})
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 on oversell, got %d", resp.StatusCode)
	}

	// Valid checkout #1 (to be rejected by Admin to test atomic stock restoration).
	resp, data = env.doJSON(t, env.clientHTTP, http.MethodPost, "/api/checkout", env.clientCSRF, map[string]any{
		"address_id":     addrResp.Address.ID,
		"payment_method": "MANUAL_TRANSFER",
		"items":          []map[string]any{{"variant_id": targetVariant.ID, "quantity": 2}},
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 checkout, got %d: %s", resp.StatusCode, data)
	}
	var order1Resp struct {
		Order store.Order `json:"order"`
	}
	if err := json.Unmarshal(data, &order1Resp); err != nil {
		t.Fatalf("unmarshal order 1: %v", err)
	}

	// Upload spoofed HTML disguised as JPG must be rejected by magic-byte check.
	resp, _ = env.uploadFile(t, env.clientHTTP, "/api/account/orders/"+order1Resp.Order.OrderNumber+"/payment-proof", env.clientCSRF, "proof", "fake.jpg", []byte("<html><script>alert(1)</script></html>"), nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for spoofed image upload, got %d", resp.StatusCode)
	}

	// Upload real PNG payment proof must succeed and move order to PAYMENT_REVIEW.
	validPNG := makeValidPNG(t)
	resp, data = env.uploadFile(t, env.clientHTTP, "/api/account/orders/"+order1Resp.Order.OrderNumber+"/payment-proof", env.clientCSRF, "proof", "receipt.png", validPNG, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), "PAYMENT_REVIEW") {
		t.Fatalf("expected 200 PAYMENT_REVIEW after proof upload, got %d: %s", resp.StatusCode, data)
	}

	// Admin login.
	resp, data = env.doJSON(t, env.adminHTTP, http.MethodPost, "/api/auth/login", "", map[string]string{
		"email":    env.adminEmail,
		"password": env.adminSecret,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 admin login, got %d: %s", resp.StatusCode, data)
	}
	var adminAuth struct {
		User      store.User `json:"user"`
		CSRFToken string     `json:"csrf_token"`
	}
	if err := json.Unmarshal(data, &adminAuth); err != nil || adminAuth.User.Role != "ADMIN" {
		t.Fatalf("invalid admin auth: %v", err)
	}
	env.adminCSRF = adminAuth.CSRFToken

	// Admin rejects order #1 and verifies stock_on_hand is restored to initialStock.
	resp, data = env.doJSON(t, env.adminHTTP, http.MethodPost, fmt.Sprintf("/api/admin/orders/%d/review-payment", order1Resp.Order.ID), env.adminCSRF, map[string]string{
		"action": "REJECT",
		"note":   "Transfer amount mismatch",
	})
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), "CANCELLED") {
		t.Fatalf("expected 200 CANCELLED after reject, got %d: %s", resp.StatusCode, data)
	}

	resp, data = env.doJSON(t, publicHTTP, http.MethodGet, "/api/products/"+seededProduct.Slug, "", nil)
	if err := json.Unmarshal(data, &pdp); err != nil {
		t.Fatalf("reload pdp: %v", err)
	}
	if pdp.Product.Variants[0].StockOnHand != initialStock {
		t.Fatalf("expected stock restored to %d, got %d", initialStock, pdp.Product.Variants[0].StockOnHand)
	}

	// Valid checkout #2 (approved + shipped by Admin).
	resp, data = env.doJSON(t, env.clientHTTP, http.MethodPost, "/api/checkout", env.clientCSRF, map[string]any{
		"address_id":     addrResp.Address.ID,
		"payment_method": "MANUAL_TRANSFER",
		"items":          []map[string]any{{"variant_id": targetVariant.ID, "quantity": 1}},
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 checkout #2, got %d: %s", resp.StatusCode, data)
	}
	var order2Resp struct {
		Order store.Order `json:"order"`
	}
	if err := json.Unmarshal(data, &order2Resp); err != nil {
		t.Fatalf("unmarshal order 2: %v", err)
	}

	resp, data = env.doJSON(t, env.adminHTTP, http.MethodPost, fmt.Sprintf("/api/admin/orders/%d/review-payment", order2Resp.Order.ID), env.adminCSRF, map[string]string{
		"action": "APPROVE",
		"note":   "Verified via bank statement",
	})
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), `"PAID"`) {
		t.Fatalf("expected 200 PAID, got %d: %s", resp.StatusCode, data)
	}

	resp, data = env.doJSON(t, env.adminHTTP, http.MethodPut, fmt.Sprintf("/api/admin/orders/%d/status", order2Resp.Order.ID), env.adminCSRF, map[string]string{
		"status":          "SHIPPED",
		"courier_name":    "JNE YES",
		"tracking_number": "AETJKT998877",
	})
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), "AETJKT998877") {
		t.Fatalf("expected 200 SHIPPED with tracking, got %d: %s", resp.StatusCode, data)
	}

	// Admin creates a new product, SKU variant, and uploads 4:5 PNG media.
	resp, data = env.doJSON(t, env.adminHTTP, http.MethodPost, "/api/admin/products", env.adminCSRF, map[string]any{
		"sku_base":            "AET-AW26-TEST01",
		"slug":                "atelier-silk-blouse-noir",
		"name":                "ATELIER SILK BLOUSE IN NOIR",
		"category_id":         seededProduct.CategoryID,
		"price_idr":           21500000,
		"availability_status": "AVAILABLE",
		"publish_status":      "PUBLISHED",
		"description":         "Fluid silk crepe blouse with concealed placket and French cuffs.",
		"material_details":    "100% MULBERRY SILK",
		"dimensions":          "BACK LENGTH 66 CM",
		"care_instructions":   "DRY CLEAN ONLY",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 admin create product, got %d: %s", resp.StatusCode, data)
	}
	var createdProd struct {
		Product store.Product `json:"product"`
	}
	if err := json.Unmarshal(data, &createdProd); err != nil {
		t.Fatalf("unmarshal created product: %v", err)
	}

	resp, _ = env.doJSON(t, env.adminHTTP, http.MethodPost, fmt.Sprintf("/api/admin/products/%d/variants", createdProd.Product.ID), env.adminCSRF, map[string]any{
		"sku":                 "AET-AW26-TEST01-NOIR-36",
		"size_label":          "FR 36",
		"color_label":         "NOIR",
		"material_label":      "MULBERRY SILK",
		"stock_on_hand":       4,
		"low_stock_threshold": 2,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 variant, got %d", resp.StatusCode)
	}

	resp, _ = env.uploadFile(t, env.adminHTTP, fmt.Sprintf("/api/admin/products/%d/media", createdProd.Product.ID), env.adminCSRF, "image", "studio.png", validPNG, map[string]string{
		"role":       "STUDIO_CUTOUT",
		"alt_text":   "Atelier silk blouse studio cutout",
		"sort_order": "0",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 media upload, got %d", resp.StatusCode)
	}

	// Admin dashboard metrics & audit logs verification.
	resp, data = env.doJSON(t, env.adminHTTP, http.MethodGet, "/api/admin/dashboard", env.adminCSRF, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 dashboard, got %d: %s", resp.StatusCode, data)
	}
	var dash struct {
		Metrics store.DashboardMetrics `json:"metrics"`
	}
	if err := json.Unmarshal(data, &dash); err != nil {
		t.Fatalf("unmarshal dashboard: %v", err)
	}
	if dash.Metrics.VerifiedRevenueIDR != order2Resp.Order.TotalIDR {
		t.Fatalf("expected verified revenue %d, got %d", order2Resp.Order.TotalIDR, dash.Metrics.VerifiedRevenueIDR)
	}

	resp, data = env.doJSON(t, env.adminHTTP, http.MethodGet, "/api/admin/audit-logs", env.adminCSRF, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(data), "ORDER_PAYMENT_APPROVE") {
		t.Fatalf("expected audit logs containing ORDER_PAYMENT_APPROVE, got %d: %s", resp.StatusCode, data)
	}
}
