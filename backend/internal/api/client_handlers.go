package api

import (
	"errors"
	"io"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/troybhareswara/aeterna-fashion/backend/internal/security"
	"github.com/troybhareswara/aeterna-fashion/backend/internal/store"
)

func (s *Server) handleListAddresses(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	items, err := s.store.ListAddresses(r.Context(), sess.UserID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleCreateAddress(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	var body store.Address
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}
	addr, err := s.store.CreateAddress(r.Context(), sess.UserID, body)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"address": addr})
}

func (s *Server) handleUpdateAddress(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}
	var body store.Address
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}
	addr, err := s.store.UpdateAddress(r.Context(), sess.UserID, id, body)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"address": addr})
}

func (s *Server) handleDeleteAddress(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	id, err := parseIDParam(r, "id")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}
	if err := s.store.DeleteAddress(r.Context(), sess.UserID, id); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleListWishlist(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	items, err := s.store.ListWishlist(r.Context(), sess.UserID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleAddWishlist(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	productID, err := parseIDParam(r, "productID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}
	if err := s.store.AddWishlist(r.Context(), sess.UserID, productID); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]bool{"ok": true})
}

func (s *Server) handleRemoveWishlist(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	productID, err := parseIDParam(r, "productID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_ID", err.Error())
		return
	}
	if err := s.store.RemoveWishlist(r.Context(), sess.UserID, productID); err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleCheckout(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	var body store.CheckoutInput
	if err := decodeJSON(w, r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", err.Error())
		return
	}
	order, err := s.store.CreateCheckoutOrder(r.Context(), sess.UserID, body)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"order": order})
}

func (s *Server) handleListClientOrders(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	items, err := s.store.ListUserOrders(r.Context(), sess.UserID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) handleGetClientOrder(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	orderNumber := chi.URLParam(r, "orderNumber")
	order, err := s.store.GetUserOrder(r.Context(), sess.UserID, orderNumber)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"order": order})
}

func (s *Server) handleUploadPaymentProof(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	orderNumber := chi.URLParam(r, "orderNumber")

	if _, err := s.store.GetUserOrder(r.Context(), sess.UserID, orderNumber); err != nil {
		writeStoreError(w, err)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, security.MaxUploadBytes+(1<<20))
	mr, err := r.MultipartReader()
	if err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_MULTIPART", "multipart form required (max 5 MiB)")
		return
	}

	var filename string
	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			writeError(w, http.StatusBadRequest, "INVALID_MULTIPART", "failed to read multipart stream")
			return
		}
		if part.FormName() == "proof" && filename == "" {
			saved, _, saveErr := security.SaveValidatedImage(s.proofRoot, part, security.MaxUploadBytes)
			_ = part.Close()
			if saveErr != nil {
				if errors.Is(saveErr, security.ErrEmptyFile) || errors.Is(saveErr, security.ErrFileTooLarge) || errors.Is(saveErr, security.ErrUnsupportedType) {
					writeError(w, http.StatusBadRequest, "INVALID_IMAGE", saveErr.Error())
					return
				}
				writeError(w, http.StatusInternalServerError, "UPLOAD_FAILED", "failed to save payment proof")
				return
			}
			filename = saved
			continue
		}
		_ = part.Close()
	}
	if filename == "" {
		writeError(w, http.StatusBadRequest, "MISSING_FILE", "proof image file is required")
		return
	}

	order, err := s.store.AttachPaymentProof(r.Context(), sess.UserID, orderNumber, filename)
	if err != nil {
		_ = s.proofRoot.Remove(filename)
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"order": order})
}

func (s *Server) handleServeClientPaymentProof(w http.ResponseWriter, r *http.Request) {
	sess, _ := sessionFromContext(r.Context())
	orderNumber := chi.URLParam(r, "orderNumber")
	order, err := s.store.GetUserOrder(r.Context(), sess.UserID, orderNumber)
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
