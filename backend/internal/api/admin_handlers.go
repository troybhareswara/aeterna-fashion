package api

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/troybhareswara/aeterna-fashion/backend/internal/security"
	"github.com/troybhareswara/aeterna-fashion/backend/internal/store"
)

func (s *Server) handleAdminDashboard(w http.ResponseWriter, r *http.Request) {
	metrics, err := s.store.AdminDashboardMetrics(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"metrics": metrics})
}

func (s *Server) handleAdminCustomers(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.AdminListCustomers(r.Context())
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleAdminAuditLogs(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.ParseInt(r.URL.Query().Get("limit"), 10, 64)
	items, err := s.store.AdminListAuditLogs(r.Context(), limit)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleAdminListCollections(w http.ResponseWriter, r *http.Request) {
	items, err := s.store.ListCollections(r.Context(), true)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleAdminCreateCollection(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	var body store.Collection
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}
	col, err := s.store.CreateCollection(r.Context(), body)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	_ = s.store.RecordAudit(r.Context(), sess.UserID, "COLLECTION_CREATE", "collection", fmt.Sprintf("%d", col.ID), map[string]string{"slug": col.Slug})
	writeJSON(w, http.StatusCreated, map[string]any{"collection": col})
}

func (s *Server) handleAdminUpdateCollection(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}
	var body store.Collection
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}
	col, err := s.store.UpdateCollection(r.Context(), id, body)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	_ = s.store.RecordAudit(r.Context(), sess.UserID, "COLLECTION_UPDATE", "collection", fmt.Sprintf("%d", col.ID), map[string]string{"slug": col.Slug})
	writeJSON(w, http.StatusOK, map[string]any{"collection": col})
}

func (s *Server) handleAdminDeleteCollection(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}
	if err := s.store.DeleteCollection(r.Context(), id); err != nil {
		writeStoreError(w, err)
		return
	}
	_ = s.store.RecordAudit(r.Context(), sess.UserID, "COLLECTION_DELETE", "collection", fmt.Sprintf("%d", id), nil)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleAdminListProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.ParseInt(q.Get("limit"), 10, 64)
	offset, _ := strconv.ParseInt(q.Get("offset"), 10, 64)
	items, total, err := s.store.ListProducts(r.Context(), store.ProductFilter{
		Gender:         q.Get("gender"),
		CategorySlug:   q.Get("category"),
		CollectionSlug: q.Get("collection"),
		Availability:   q.Get("status"),
		Query:          q.Get("q"),
		Sort:           q.Get("sort"),
		IncludeDrafts:  true,
		Limit:          limit,
		Offset:         offset,
	})
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items,
		"total": total,
	})
}

func (s *Server) handleAdminGetProduct(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}
	product, err := s.store.GetProductByID(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"product": product})
}

func (s *Server) handleAdminCreateProduct(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	var body store.Product
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}
	product, err := s.store.CreateProduct(r.Context(), body)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	_ = s.store.RecordAudit(r.Context(), sess.UserID, "PRODUCT_CREATE", "product", fmt.Sprintf("%d", product.ID), map[string]string{"sku_base": product.SKUBase})
	writeJSON(w, http.StatusCreated, map[string]any{"product": product})
}

func (s *Server) handleAdminUpdateProduct(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}
	var body store.Product
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}
	product, err := s.store.UpdateProduct(r.Context(), id, body)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	_ = s.store.RecordAudit(r.Context(), sess.UserID, "PRODUCT_UPDATE", "product", fmt.Sprintf("%d", product.ID), map[string]string{"sku_base": product.SKUBase})
	writeJSON(w, http.StatusOK, map[string]any{"product": product})
}

func (s *Server) handleAdminDeleteProduct(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}
	if err := s.store.DeleteProduct(r.Context(), id); err != nil {
		writeStoreError(w, err)
		return
	}
	_ = s.store.RecordAudit(r.Context(), sess.UserID, "PRODUCT_DELETE", "product", fmt.Sprintf("%d", id), nil)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleAdminCreateVariant(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	productID, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}
	var body store.ProductVariant
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}
	body.ProductID = productID
	variant, err := s.store.CreateVariant(r.Context(), body)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	_ = s.store.RecordAudit(r.Context(), sess.UserID, "VARIANT_CREATE", "product_variant", fmt.Sprintf("%d", variant.ID), map[string]string{"sku": variant.SKU})
	writeJSON(w, http.StatusCreated, map[string]any{"variant": variant})
}

func (s *Server) handleAdminUpdateVariant(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	variantID, err := parseIDParam(r, "variantID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}
	var body store.ProductVariant
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}
	variant, err := s.store.UpdateVariant(r.Context(), variantID, body)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	_ = s.store.RecordAudit(r.Context(), sess.UserID, "VARIANT_UPDATE", "product_variant", fmt.Sprintf("%d", variant.ID), map[string]any{
		"sku":           variant.SKU,
		"stock_on_hand": variant.StockOnHand,
	})
	writeJSON(w, http.StatusOK, map[string]any{"variant": variant})
}

func (s *Server) handleAdminDeleteVariant(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	variantID, err := parseIDParam(r, "variantID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}
	if err := s.store.DeleteVariant(r.Context(), variantID); err != nil {
		writeStoreError(w, err)
		return
	}
	_ = s.store.RecordAudit(r.Context(), sess.UserID, "VARIANT_DELETE", "product_variant", fmt.Sprintf("%d", variantID), nil)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleAdminUploadProductMedia(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	productID, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}
	if _, err := s.store.GetProductByID(r.Context(), productID); err != nil {
		writeStoreError(w, err)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, security.MaxUploadBytes+(1<<20))
	mr, err := r.MultipartReader()
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_MULTIPART", "multipart form required (max 5 MiB)")
		return
	}

	var filename, role, altText, sortOrderRaw string
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			if filename != "" {
				_ = s.mediaRoot.Remove(filename)
			}
			writeError(w, http.StatusBadRequest, "INVALID_MULTIPART", "failed to read multipart stream")
			return
		}
		switch part.FormName() {
		case "image":
			if filename == "" {
				saved, _, saveErr := security.SaveValidatedImage(s.mediaRoot, part, security.MaxUploadBytes)
				_ = part.Close()
				if saveErr != nil {
					if errors.Is(saveErr, security.ErrEmptyFile) || errors.Is(saveErr, security.ErrFileTooLarge) || errors.Is(saveErr, security.ErrUnsupportedType) {
						writeError(w, http.StatusBadRequest, "INVALID_IMAGE", saveErr.Error())
						return
					}
					writeError(w, http.StatusInternalServerError, "UPLOAD_FAILED", "failed to save media")
					return
				}
				filename = saved
				continue
			}
		case "role":
			b, _ := io.ReadAll(io.LimitReader(part, 64))
			role = strings.TrimSpace(string(b))
		case "alt_text":
			b, _ := io.ReadAll(io.LimitReader(part, 256))
			altText = strings.TrimSpace(string(b))
		case "sort_order":
			b, _ := io.ReadAll(io.LimitReader(part, 32))
			sortOrderRaw = strings.TrimSpace(string(b))
		}
		_ = part.Close()
	}
	if filename == "" {
		writeError(w, http.StatusBadRequest, "MISSING_FILE", "image file is required")
		return
	}

	if role == "" {
		role = "STUDIO_CUTOUT"
	}
	sortOrder, _ := strconv.ParseInt(sortOrderRaw, 10, 64)
	media, err := s.store.AddProductMedia(r.Context(), store.ProductMedia{
		ProductID: productID,
		Role:      role,
		FilePath:  "/api/media/" + filename,
		AltText:   altText,
		Width:     800,
		Height:    1000,
		SortOrder: sortOrder,
	})
	if err != nil {
		_ = s.mediaRoot.Remove(filename)
		writeStoreError(w, err)
		return
	}
	_ = s.store.RecordAudit(r.Context(), sess.UserID, "MEDIA_UPLOAD", "product_media", fmt.Sprintf("%d", media.ID), map[string]any{
		"product_id": productID,
		"role":       media.Role,
	})
	writeJSON(w, http.StatusCreated, map[string]any{"media": media})
}

func (s *Server) handleAdminUpdateProductMedia(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	mediaID, err := parseIDParam(r, "mediaID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}
	var body struct {
		Role      string `json:"role"`
		AltText   string `json:"alt_text"`
		SortOrder int64  `json:"sort_order"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}
	media, err := s.store.UpdateProductMedia(r.Context(), mediaID, body.Role, body.AltText, body.SortOrder)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	_ = s.store.RecordAudit(r.Context(), sess.UserID, "MEDIA_UPDATE", "product_media", fmt.Sprintf("%d", media.ID), map[string]any{"sort_order": media.SortOrder})
	writeJSON(w, http.StatusOK, map[string]any{"media": media})
}

func (s *Server) handleAdminDeleteProductMedia(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	mediaID, err := parseIDParam(r, "mediaID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}
	filePath, err := s.store.DeleteProductMedia(r.Context(), mediaID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if name := strings.TrimPrefix(filePath, "/api/media/"); security.IsSafeFilename(name) {
		_ = s.mediaRoot.Remove(name)
	}
	_ = s.store.RecordAudit(r.Context(), sess.UserID, "MEDIA_DELETE", "product_media", fmt.Sprintf("%d", mediaID), nil)
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleAdminListOrders(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	items, err := s.store.AdminListOrders(r.Context(), status)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleAdminGetOrder(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}
	order, err := s.store.AdminGetOrder(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"order": order})
}

func (s *Server) handleAdminReviewPayment(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}
	var body struct {
		Action string `json:"action"`
		Note   string `json:"note"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}
	order, err := s.store.AdminReviewPayment(r.Context(), sess.UserID, id, body.Action, body.Note)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"order": order})
}

func (s *Server) handleAdminUpdateOrderStatus(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}
	var body struct {
		Status         string `json:"status"`
		CourierName    string `json:"courier_name"`
		TrackingNumber string `json:"tracking_number"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}
	order, err := s.store.AdminUpdateOrderStatus(r.Context(), sess.UserID, id, body.Status, body.CourierName, body.TrackingNumber)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"order": order})
}

func (s *Server) handleAdminServePaymentProof(w http.ResponseWriter, r *http.Request) {
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}
	order, err := s.store.AdminGetOrder(r.Context(), id)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	if order.PaymentProofPath == "" {
		writeError(w, http.StatusNotFound, "NOT_FOUND", "no payment proof uploaded")
		return
	}
	serveRootFile(w, r, s.proofRoot, order.PaymentProofPath, true)
}
