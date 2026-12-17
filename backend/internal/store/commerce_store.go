package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/troybhareswara/aeterna-fashion/backend/internal/security"
)

type CheckoutItemInput struct {
	VariantID int64 `json:"variant_id"`
	Quantity  int64 `json:"quantity"`
}

type CheckoutInput struct {
	AddressID     int64               `json:"address_id"`
	CourierName   string              `json:"courier_name"`
	PaymentMethod string              `json:"payment_method"`
	Items         []CheckoutItemInput `json:"items"`
}

func (s *Store) ListAddresses(ctx context.Context, userID int64) ([]Address, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, user_id, label, recipient_name, phone, province, city, district, postal_code, street_address, is_default, created_at
		 FROM addresses WHERE user_id = ? ORDER BY is_default DESC, id DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]Address, 0)
	for rows.Next() {
		var a Address
		var def int64
		if err := rows.Scan(&a.ID, &a.UserID, &a.Label, &a.RecipientName, &a.Phone, &a.Province, &a.City, &a.District, &a.PostalCode, &a.StreetAddress, &def, &a.CreatedAt); err != nil {
			return nil, err
		}
		a.IsDefault = def == 1
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *Store) CreateAddress(ctx context.Context, userID int64, a Address) (Address, error) {
	if strings.TrimSpace(a.RecipientName) == "" || strings.TrimSpace(a.Phone) == "" || strings.TrimSpace(a.StreetAddress) == "" || strings.TrimSpace(a.City) == "" {
		return Address{}, fmt.Errorf("%w: recipient_name, phone, city, and street_address are required", ErrInvalidInput)
	}
	label := strings.TrimSpace(a.Label)
	if label == "" {
		label = "PRIMARY"
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Address{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if a.IsDefault {
		if _, err := tx.ExecContext(ctx, `UPDATE addresses SET is_default = 0 WHERE user_id = ?`, userID); err != nil {
			return Address{}, err
		}
	}
	def := int64(0)
	if a.IsDefault {
		def = 1
	}

	res, err := tx.ExecContext(ctx,
		`INSERT INTO addresses (user_id, label, recipient_name, phone, province, city, district, postal_code, street_address, is_default)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		userID, label, strings.TrimSpace(a.RecipientName), strings.TrimSpace(a.Phone),
		strings.TrimSpace(a.Province), strings.TrimSpace(a.City), strings.TrimSpace(a.District),
		strings.TrimSpace(a.PostalCode), strings.TrimSpace(a.StreetAddress), def,
	)
	if err != nil {
		return Address{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Address{}, err
	}
	if err := tx.Commit(); err != nil {
		return Address{}, err
	}
	return s.getUserAddressByID(ctx, userID, id)
}

func (s *Store) UpdateAddress(ctx context.Context, userID, addressID int64, a Address) (Address, error) {
	if strings.TrimSpace(a.RecipientName) == "" || strings.TrimSpace(a.Phone) == "" || strings.TrimSpace(a.StreetAddress) == "" || strings.TrimSpace(a.City) == "" {
		return Address{}, fmt.Errorf("%w: recipient_name, phone, city, and street_address are required", ErrInvalidInput)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Address{}, err
	}
	defer func() { _ = tx.Rollback() }()

	if a.IsDefault {
		if _, err := tx.ExecContext(ctx, `UPDATE addresses SET is_default = 0 WHERE user_id = ?`, userID); err != nil {
			return Address{}, err
		}
	}
	def := int64(0)
	if a.IsDefault {
		def = 1
	}

	res, err := tx.ExecContext(ctx,
		`UPDATE addresses
		 SET label = ?, recipient_name = ?, phone = ?, province = ?, city = ?, district = ?, postal_code = ?, street_address = ?, is_default = ?
		 WHERE id = ? AND user_id = ?`,
		strings.TrimSpace(a.Label), strings.TrimSpace(a.RecipientName), strings.TrimSpace(a.Phone),
		strings.TrimSpace(a.Province), strings.TrimSpace(a.City), strings.TrimSpace(a.District),
		strings.TrimSpace(a.PostalCode), strings.TrimSpace(a.StreetAddress), def, addressID, userID,
	)
	if err != nil {
		return Address{}, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return Address{}, ErrNotFound
	}
	if err := tx.Commit(); err != nil {
		return Address{}, err
	}
	return s.getUserAddressByID(ctx, userID, addressID)
}

func (s *Store) DeleteAddress(ctx context.Context, userID, addressID int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM addresses WHERE id = ? AND user_id = ?`, addressID, userID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) getUserAddressByID(ctx context.Context, userID, addressID int64) (Address, error) {
	var a Address
	var def int64
	err := s.db.QueryRowContext(ctx,
		`SELECT id, user_id, label, recipient_name, phone, province, city, district, postal_code, street_address, is_default, created_at
		 FROM addresses WHERE id = ? AND user_id = ?`,
		addressID, userID,
	).Scan(&a.ID, &a.UserID, &a.Label, &a.RecipientName, &a.Phone, &a.Province, &a.City, &a.District, &a.PostalCode, &a.StreetAddress, &def, &a.CreatedAt)
	if err == sql.ErrNoRows {
		return Address{}, ErrNotFound
	}
	a.IsDefault = def == 1
	return a, err
}

func (s *Store) ListWishlist(ctx context.Context, userID int64) ([]Product, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT p.id, p.sku_base, p.slug, p.name, p.category_id, c.slug, c.name, c.gender,
		        p.collection_id, COALESCE(col.slug, ''), COALESCE(col.title, ''),
		        p.price_idr, p.availability_status, p.publish_status,
		        p.description, p.material_details, p.dimensions, p.care_instructions,
		        p.created_at, p.updated_at
		 FROM wishlists w
		 JOIN products p ON p.id = w.product_id
		 JOIN categories c ON c.id = p.category_id
		 LEFT JOIN collections col ON col.id = p.collection_id
		 WHERE w.user_id = ? AND p.publish_status = 'PUBLISHED'
		 ORDER BY w.created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]Product, 0)
	for rows.Next() {
		p, err := scanProductRow(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range items {
		media, err := s.listProductMedia(ctx, items[i].ID)
		if err != nil {
			return nil, err
		}
		items[i].Media = media
	}
	return items, nil
}

func (s *Store) AddWishlist(ctx context.Context, userID, productID int64) error {
	var exists int64
	if err := s.db.QueryRowContext(ctx, `SELECT id FROM products WHERE id = ? AND publish_status = 'PUBLISHED'`, productID).Scan(&exists); err != nil {
		if err == sql.ErrNoRows {
			return ErrNotFound
		}
		return err
	}
	_, err := s.db.ExecContext(ctx, `INSERT OR IGNORE INTO wishlists (user_id, product_id) VALUES (?, ?)`, userID, productID)
	return err
}

func (s *Store) RemoveWishlist(ctx context.Context, userID, productID int64) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM wishlists WHERE user_id = ? AND product_id = ?`, userID, productID)
	return err
}

func (s *Store) CreateCheckoutOrder(ctx context.Context, userID int64, in CheckoutInput) (Order, error) {
	if in.AddressID <= 0 || len(in.Items) == 0 || len(in.Items) > 25 {
		return Order{}, fmt.Errorf("%w: valid address_id and 1 to 25 items are required", ErrInvalidInput)
	}
	paymentMethod := strings.ToUpper(strings.TrimSpace(in.PaymentMethod))
	if paymentMethod == "" {
		paymentMethod = "MANUAL_TRANSFER"
	}
	courier := strings.TrimSpace(in.CourierName)
	if courier == "" {
		courier = "AETERNA COURIER"
	}

	addr, err := s.getUserAddressByID(ctx, userID, in.AddressID)
	if err != nil {
		return Order{}, err
	}
	addrBytes, err := json.Marshal(addr)
	if err != nil {
		return Order{}, err
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Order{}, err
	}
	defer func() { _ = tx.Rollback() }()

	type resolvedItem struct {
		variantID int64
		name      string
		sku       string
		size      string
		color     string
		unitPrice int64
		qty       int64
	}
	resolved := make([]resolvedItem, 0, len(in.Items))
	var subtotal int64

	for _, req := range in.Items {
		if req.VariantID <= 0 || req.Quantity < 1 || req.Quantity > 50 {
			return Order{}, fmt.Errorf("%w: quantity must be between 1 and 50", ErrInvalidInput)
		}

		var item resolvedItem
		var override sql.NullInt64
		var basePrice int64
		var pubStatus, availStatus string
		err := tx.QueryRowContext(ctx,
			`SELECT v.id, p.name, v.sku, v.size_label, v.color_label, v.price_override_idr,
			        p.price_idr, p.publish_status, p.availability_status
			 FROM product_variants v
			 JOIN products p ON p.id = v.product_id
			 WHERE v.id = ?`,
			req.VariantID,
		).Scan(&item.variantID, &item.name, &item.sku, &item.size, &item.color, &override, &basePrice, &pubStatus, &availStatus)
		if err == sql.ErrNoRows {
			return Order{}, fmt.Errorf("%w: variant %d not found", ErrNotFound, req.VariantID)
		}
		if err != nil {
			return Order{}, err
		}
		if pubStatus != "PUBLISHED" || availStatus == "ARCHIVED" {
			return Order{}, fmt.Errorf("%w: product for sku %s is unavailable", ErrInvalidInput, item.sku)
		}

		// Atomic conditional deduction prevents overselling across concurrent checkouts.
		res, err := tx.ExecContext(ctx,
			`UPDATE product_variants
			 SET stock_on_hand = stock_on_hand - ?, stock_reserved = stock_reserved + ?
			 WHERE id = ? AND stock_on_hand >= ?`,
			req.Quantity, req.Quantity, req.VariantID, req.Quantity,
		)
		if err != nil {
			return Order{}, err
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return Order{}, fmt.Errorf("%w: sku %s", ErrInsufficientStock, item.sku)
		}

		item.unitPrice = basePrice
		if override.Valid {
			item.unitPrice = override.Int64
		}
		item.qty = req.Quantity
		subtotal += item.unitPrice * item.qty
		resolved = append(resolved, item)
	}

	shippingFee := int64(0)
	if subtotal < 10000000 {
		shippingFee = 150000
	}
	total := subtotal + shippingFee

	suffix, err := security.RandomHex(3)
	if err != nil {
		return Order{}, err
	}
	orderNumber := fmt.Sprintf("AET-%s-%s", time.Now().UTC().Format("20060102"), strings.ToUpper(suffix))

	res, err := tx.ExecContext(ctx,
		`INSERT INTO orders (
			order_number, user_id, status, subtotal_idr, shipping_fee_idr, total_idr,
			shipping_snapshot_json, payment_method, courier_name
		) VALUES (?, ?, 'PENDING_PAYMENT', ?, ?, ?, ?, ?, ?)`,
		orderNumber, userID, subtotal, shippingFee, total, string(addrBytes), paymentMethod, courier,
	)
	if err != nil {
		return Order{}, err
	}
	orderID, err := res.LastInsertId()
	if err != nil {
		return Order{}, err
	}

	for _, it := range resolved {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO order_items (
				order_id, product_variant_id, product_name_snapshot, sku_snapshot,
				size_snapshot, color_snapshot, unit_price_idr, quantity
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			orderID, it.variantID, it.name, it.sku, it.size, it.color, it.unitPrice, it.qty,
		); err != nil {
			return Order{}, err
		}
	}

	if err := tx.Commit(); err != nil {
		return Order{}, err
	}
	return s.GetUserOrder(ctx, userID, orderNumber)
}

func (s *Store) ListUserOrders(ctx context.Context, userID int64) ([]Order, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT o.id, o.order_number, o.user_id, u.email, TRIM(u.first_name || ' ' || u.last_name),
		        o.status, o.subtotal_idr, o.shipping_fee_idr, o.total_idr,
		        o.shipping_snapshot_json, o.payment_method, o.payment_proof_path,
		        o.review_note, o.courier_name, o.tracking_number, o.created_at, o.updated_at
		 FROM orders o
		 JOIN users u ON u.id = o.user_id
		 WHERE o.user_id = ?
		 ORDER BY o.id DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	return s.scanAndHydrateOrders(ctx, rows)
}

func (s *Store) GetUserOrder(ctx context.Context, userID int64, orderNumber string) (Order, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT o.id, o.order_number, o.user_id, u.email, TRIM(u.first_name || ' ' || u.last_name),
		        o.status, o.subtotal_idr, o.shipping_fee_idr, o.total_idr,
		        o.shipping_snapshot_json, o.payment_method, o.payment_proof_path,
		        o.review_note, o.courier_name, o.tracking_number, o.created_at, o.updated_at
		 FROM orders o
		 JOIN users u ON u.id = o.user_id
		 WHERE o.user_id = ? AND o.order_number = ?`,
		userID, strings.TrimSpace(orderNumber),
	)
	ord, err := scanOrderRow(row)
	if err == sql.ErrNoRows {
		return Order{}, ErrNotFound
	}
	if err != nil {
		return Order{}, err
	}
	items, err := s.listOrderItems(ctx, ord.ID)
	if err != nil {
		return Order{}, err
	}
	ord.Items = items
	return ord, nil
}

func (s *Store) AttachPaymentProof(ctx context.Context, userID int64, orderNumber, filename string) (Order, error) {
	res, err := s.db.ExecContext(ctx,
		`UPDATE orders
		 SET payment_proof_path = ?, status = 'PAYMENT_REVIEW',
		     updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		 WHERE user_id = ? AND order_number = ? AND status IN ('PENDING_PAYMENT', 'PAYMENT_REVIEW')`,
		filename, userID, strings.TrimSpace(orderNumber),
	)
	if err != nil {
		return Order{}, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return Order{}, ErrNotFound
	}
	return s.GetUserOrder(ctx, userID, orderNumber)
}

func (s *Store) AdminListOrders(ctx context.Context, status string) ([]Order, error) {
	status = strings.ToUpper(strings.TrimSpace(status))
	rows, err := s.db.QueryContext(ctx,
		`SELECT o.id, o.order_number, o.user_id, u.email, TRIM(u.first_name || ' ' || u.last_name),
		        o.status, o.subtotal_idr, o.shipping_fee_idr, o.total_idr,
		        o.shipping_snapshot_json, o.payment_method, o.payment_proof_path,
		        o.review_note, o.courier_name, o.tracking_number, o.created_at, o.updated_at
		 FROM orders o
		 JOIN users u ON u.id = o.user_id
		 WHERE (? = '' OR o.status = ?)
		 ORDER BY o.id DESC`,
		status, status,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	return s.scanAndHydrateOrders(ctx, rows)
}

func (s *Store) AdminGetOrder(ctx context.Context, orderID int64) (Order, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT o.id, o.order_number, o.user_id, u.email, TRIM(u.first_name || ' ' || u.last_name),
		        o.status, o.subtotal_idr, o.shipping_fee_idr, o.total_idr,
		        o.shipping_snapshot_json, o.payment_method, o.payment_proof_path,
		        o.review_note, o.courier_name, o.tracking_number, o.created_at, o.updated_at
		 FROM orders o
		 JOIN users u ON u.id = o.user_id
		 WHERE o.id = ?`,
		orderID,
	)
	ord, err := scanOrderRow(row)
	if err == sql.ErrNoRows {
		return Order{}, ErrNotFound
	}
	if err != nil {
		return Order{}, err
	}
	items, err := s.listOrderItems(ctx, ord.ID)
	if err != nil {
		return Order{}, err
	}
	ord.Items = items
	return ord, nil
}

func (s *Store) AdminReviewPayment(ctx context.Context, adminUserID, orderID int64, action, note string) (Order, error) {
	action = strings.ToUpper(strings.TrimSpace(action))
	if action != "APPROVE" && action != "REJECT" {
		return Order{}, fmt.Errorf("%w: action must be APPROVE or REJECT", ErrInvalidInput)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Order{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var currentStatus string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM orders WHERE id = ?`, orderID).Scan(&currentStatus); err != nil {
		if err == sql.ErrNoRows {
			return Order{}, ErrNotFound
		}
		return Order{}, err
	}
	if currentStatus != "PENDING_PAYMENT" && currentStatus != "PAYMENT_REVIEW" {
		return Order{}, fmt.Errorf("%w: order in status %s cannot be payment-reviewed", ErrInvalidInput, currentStatus)
	}

	items, err := listOrderItemsTx(ctx, tx, orderID)
	if err != nil {
		return Order{}, err
	}

	nextStatus := "PAID"
	if action == "REJECT" {
		nextStatus = "CANCELLED"
		for _, it := range items {
			if _, err := tx.ExecContext(ctx,
				`UPDATE product_variants
				 SET stock_on_hand = stock_on_hand + ?, stock_reserved = MAX(0, stock_reserved - ?)
				 WHERE id = ?`,
				it.Quantity, it.Quantity, it.ProductVariantID,
			); err != nil {
				return Order{}, err
			}
		}
	} else {
		for _, it := range items {
			if _, err := tx.ExecContext(ctx,
				`UPDATE product_variants
				 SET stock_reserved = MAX(0, stock_reserved - ?)
				 WHERE id = ?`,
				it.Quantity, it.ProductVariantID,
			); err != nil {
				return Order{}, err
			}
		}
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE orders
		 SET status = ?, review_note = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		 WHERE id = ?`,
		nextStatus, strings.TrimSpace(note), orderID,
	); err != nil {
		return Order{}, err
	}

	if err := tx.Commit(); err != nil {
		return Order{}, err
	}
	_ = s.RecordAudit(ctx, adminUserID, "ORDER_PAYMENT_"+action, "order", fmt.Sprintf("%d", orderID), map[string]string{
		"next_status": nextStatus,
		"note":        strings.TrimSpace(note),
	})
	return s.AdminGetOrder(ctx, orderID)
}

func (s *Store) AdminUpdateOrderStatus(ctx context.Context, adminUserID, orderID int64, nextStatus, courierName, trackingNumber string) (Order, error) {
	nextStatus = strings.ToUpper(strings.TrimSpace(nextStatus))
	switch nextStatus {
	case "PROCESSING", "SHIPPED", "COMPLETED", "CANCELLED":
	default:
		return Order{}, fmt.Errorf("%w: unsupported status transition", ErrInvalidInput)
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Order{}, err
	}
	defer func() { _ = tx.Rollback() }()

	var currentStatus string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM orders WHERE id = ?`, orderID).Scan(&currentStatus); err != nil {
		if err == sql.ErrNoRows {
			return Order{}, ErrNotFound
		}
		return Order{}, err
	}

	if nextStatus == "CANCELLED" && (currentStatus == "PENDING_PAYMENT" || currentStatus == "PAYMENT_REVIEW") {
		items, err := listOrderItemsTx(ctx, tx, orderID)
		if err != nil {
			return Order{}, err
		}
		for _, it := range items {
			if _, err := tx.ExecContext(ctx,
				`UPDATE product_variants
				 SET stock_on_hand = stock_on_hand + ?, stock_reserved = MAX(0, stock_reserved - ?)
				 WHERE id = ?`,
				it.Quantity, it.Quantity, it.ProductVariantID,
			); err != nil {
				return Order{}, err
			}
		}
	}

	if _, err := tx.ExecContext(ctx,
		`UPDATE orders
		 SET status = ?,
		     courier_name = CASE WHEN ? != '' THEN ? ELSE courier_name END,
		     tracking_number = CASE WHEN ? != '' THEN ? ELSE tracking_number END,
		     updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		 WHERE id = ?`,
		nextStatus,
		strings.TrimSpace(courierName), strings.TrimSpace(courierName),
		strings.TrimSpace(trackingNumber), strings.TrimSpace(trackingNumber),
		orderID,
	); err != nil {
		return Order{}, err
	}

	if err := tx.Commit(); err != nil {
		return Order{}, err
	}
	_ = s.RecordAudit(ctx, adminUserID, "ORDER_STATUS_UPDATE", "order", fmt.Sprintf("%d", orderID), map[string]string{
		"from":            currentStatus,
		"to":              nextStatus,
		"courier_name":    strings.TrimSpace(courierName),
		"tracking_number": strings.TrimSpace(trackingNumber),
	})
	return s.AdminGetOrder(ctx, orderID)
}

func (s *Store) AdminDashboardMetrics(ctx context.Context) (DashboardMetrics, error) {
	var m DashboardMetrics
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM orders WHERE status = 'PAYMENT_REVIEW'`).Scan(&m.PendingPaymentReviewCount); err != nil {
		return m, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM orders WHERE status IN ('PENDING_PAYMENT', 'PAYMENT_REVIEW', 'PAID', 'PROCESSING', 'SHIPPED')`).Scan(&m.ActiveOrdersCount); err != nil {
		return m, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(total_idr), 0) FROM orders WHERE status IN ('PAID', 'PROCESSING', 'SHIPPED', 'COMPLETED')`).Scan(&m.VerifiedRevenueIDR); err != nil {
		return m, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM products WHERE availability_status != 'ARCHIVED'`).Scan(&m.TotalProducts); err != nil {
		return m, err
	}
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE role = 'CLIENT'`).Scan(&m.TotalClients); err != nil {
		return m, err
	}

	rows, err := s.db.QueryContext(ctx,
		`SELECT v.id, v.product_id, p.name, v.sku, v.size_label, v.color_label, v.stock_on_hand, v.low_stock_threshold
		 FROM product_variants v
		 JOIN products p ON p.id = v.product_id
		 WHERE p.availability_status != 'ARCHIVED' AND v.stock_on_hand <= v.low_stock_threshold
		 ORDER BY v.stock_on_hand ASC, v.id ASC
		 LIMIT 25`,
	)
	if err != nil {
		return m, err
	}
	defer func() { _ = rows.Close() }()

	m.LowStockVariants = make([]LowStockItem, 0)
	for rows.Next() {
		var item LowStockItem
		if err := rows.Scan(&item.VariantID, &item.ProductID, &item.ProductName, &item.SKU, &item.SizeLabel, &item.ColorLabel, &item.StockOnHand, &item.LowStockThreshold); err != nil {
			return m, err
		}
		m.LowStockVariants = append(m.LowStockVariants, item)
	}
	return m, rows.Err()
}

func (s *Store) AdminListCustomers(ctx context.Context) ([]CustomerSummary, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT u.id, u.email, u.salutation, u.first_name, u.last_name, u.phone,
		        COUNT(o.id),
		        COALESCE(SUM(CASE WHEN o.status IN ('PAID', 'PROCESSING', 'SHIPPED', 'COMPLETED') THEN o.total_idr ELSE 0 END), 0),
		        u.created_at
		 FROM users u
		 LEFT JOIN orders o ON o.user_id = u.id
		 WHERE u.role = 'CLIENT'
		 GROUP BY u.id
		 ORDER BY u.id DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]CustomerSummary, 0)
	for rows.Next() {
		var c CustomerSummary
		if err := rows.Scan(&c.ID, &c.Email, &c.Salutation, &c.FirstName, &c.LastName, &c.Phone, &c.OrderCount, &c.VerifiedSpendIDR, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) scanAndHydrateOrders(ctx context.Context, rows *sql.Rows) ([]Order, error) {
	out := make([]Order, 0)
	for rows.Next() {
		ord, err := scanOrderRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, ord)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		items, err := s.listOrderItems(ctx, out[i].ID)
		if err != nil {
			return nil, err
		}
		out[i].Items = items
	}
	return out, nil
}

func (s *Store) listOrderItems(ctx context.Context, orderID int64) ([]OrderItem, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, order_id, product_variant_id, product_name_snapshot, sku_snapshot, size_snapshot, color_snapshot, unit_price_idr, quantity
		 FROM order_items WHERE order_id = ? ORDER BY id ASC`,
		orderID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return scanOrderItems(rows)
}

func listOrderItemsTx(ctx context.Context, tx *sql.Tx, orderID int64) ([]OrderItem, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT id, order_id, product_variant_id, product_name_snapshot, sku_snapshot, size_snapshot, color_snapshot, unit_price_idr, quantity
		 FROM order_items WHERE order_id = ? ORDER BY id ASC`,
		orderID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	return scanOrderItems(rows)
}

func scanOrderItems(rows *sql.Rows) ([]OrderItem, error) {
	items := make([]OrderItem, 0)
	for rows.Next() {
		var it OrderItem
		if err := rows.Scan(&it.ID, &it.OrderID, &it.ProductVariantID, &it.ProductNameSnapshot, &it.SKUSnapshot, &it.SizeSnapshot, &it.ColorSnapshot, &it.UnitPriceIDR, &it.Quantity); err != nil {
			return nil, err
		}
		items = append(items, it)
	}
	return items, rows.Err()
}

func scanOrderRow(sc productScanner) (Order, error) {
	var o Order
	var snapJSON string
	if err := sc.Scan(
		&o.ID, &o.OrderNumber, &o.UserID, &o.CustomerEmail, &o.CustomerName,
		&o.Status, &o.SubtotalIDR, &o.ShippingFeeIDR, &o.TotalIDR,
		&snapJSON, &o.PaymentMethod, &o.PaymentProofPath,
		&o.ReviewNote, &o.CourierName, &o.TrackingNumber, &o.CreatedAt, &o.UpdatedAt,
	); err != nil {
		return Order{}, err
	}
	_ = json.Unmarshal([]byte(snapJSON), &o.ShippingSnapshot)
	o.HasPaymentProof = o.PaymentProofPath != ""
	o.Items = make([]OrderItem, 0)
	return o, nil
}
