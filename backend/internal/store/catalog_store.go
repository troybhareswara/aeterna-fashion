package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

type ProductFilter struct {
	Gender         string
	CategorySlug   string
	CollectionSlug string
	Availability   string
	Query          string
	MinPriceIDR    int64
	MaxPriceIDR    int64
	Sort           string
	IncludeDrafts  bool
	Limit          int64
	Offset         int64
}

func (s *Store) ListCollections(ctx context.Context, includeInactive bool) ([]Collection, error) {
	activeFilter := int64(1)
	if includeInactive {
		activeFilter = 0
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, slug, title, season_code, hero_media_url, cta_label, is_active, sort_order, created_at
		 FROM collections
		 WHERE (? = 0 OR is_active = 1)
		 ORDER BY sort_order ASC, id ASC`,
		activeFilter,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]Collection, 0)
	for rows.Next() {
		var c Collection
		var active int64
		if err := rows.Scan(&c.ID, &c.Slug, &c.Title, &c.SeasonCode, &c.HeroMediaURL, &c.CTALabel, &active, &c.SortOrder, &c.CreatedAt); err != nil {
			return nil, err
		}
		c.IsActive = active == 1
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) CreateCollection(ctx context.Context, c Collection) (Collection, error) {
	if strings.TrimSpace(c.Slug) == "" || strings.TrimSpace(c.Title) == "" {
		return Collection{}, fmt.Errorf("%w: slug and title are required", ErrInvalidInput)
	}
	active := int64(0)
	if c.IsActive {
		active = 1
	}
	cta := strings.TrimSpace(c.CTALabel)
	if cta == "" {
		cta = "DISCOVER"
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO collections (slug, title, season_code, hero_media_url, cta_label, is_active, sort_order)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		strings.TrimSpace(c.Slug), strings.TrimSpace(c.Title), strings.TrimSpace(c.SeasonCode),
		strings.TrimSpace(c.HeroMediaURL), cta, active, c.SortOrder,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return Collection{}, fmt.Errorf("%w: collection slug already exists", ErrConflict)
		}
		return Collection{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Collection{}, err
	}
	return s.getCollectionByID(ctx, id)
}

func (s *Store) UpdateCollection(ctx context.Context, id int64, c Collection) (Collection, error) {
	if strings.TrimSpace(c.Slug) == "" || strings.TrimSpace(c.Title) == "" {
		return Collection{}, fmt.Errorf("%w: slug and title are required", ErrInvalidInput)
	}
	active := int64(0)
	if c.IsActive {
		active = 1
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE collections
		 SET slug = ?, title = ?, season_code = ?, hero_media_url = ?, cta_label = ?, is_active = ?, sort_order = ?
		 WHERE id = ?`,
		strings.TrimSpace(c.Slug), strings.TrimSpace(c.Title), strings.TrimSpace(c.SeasonCode),
		strings.TrimSpace(c.HeroMediaURL), strings.TrimSpace(c.CTALabel), active, c.SortOrder, id,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return Collection{}, fmt.Errorf("%w: collection slug already exists", ErrConflict)
		}
		return Collection{}, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return Collection{}, ErrNotFound
	}
	return s.getCollectionByID(ctx, id)
}

func (s *Store) DeleteCollection(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM collections WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) getCollectionByID(ctx context.Context, id int64) (Collection, error) {
	var c Collection
	var active int64
	err := s.db.QueryRowContext(ctx,
		`SELECT id, slug, title, season_code, hero_media_url, cta_label, is_active, sort_order, created_at
		 FROM collections WHERE id = ?`,
		id,
	).Scan(&c.ID, &c.Slug, &c.Title, &c.SeasonCode, &c.HeroMediaURL, &c.CTALabel, &active, &c.SortOrder, &c.CreatedAt)
	if err == sql.ErrNoRows {
		return Collection{}, ErrNotFound
	}
	c.IsActive = active == 1
	return c, err
}

func (s *Store) ListCategories(ctx context.Context, gender string) ([]Category, error) {
	gender = strings.ToUpper(strings.TrimSpace(gender))
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, slug, name, gender, parent_id, sort_order
		 FROM categories
		 WHERE (? = '' OR gender = ?)
		 ORDER BY gender DESC, sort_order ASC, id ASC`,
		gender, gender,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]Category, 0)
	for rows.Next() {
		var c Category
		var parentID sql.NullInt64
		if err := rows.Scan(&c.ID, &c.Slug, &c.Name, &c.Gender, &parentID, &c.SortOrder); err != nil {
			return nil, err
		}
		if parentID.Valid {
			v := parentID.Int64
			c.ParentID = &v
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) ListProducts(ctx context.Context, f ProductFilter) ([]Product, int64, error) {
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 48
	}
	if f.Offset < 0 {
		f.Offset = 0
	}

	publishOnly := int64(1)
	if f.IncludeDrafts {
		publishOnly = 0
	}
	gender := strings.ToUpper(strings.TrimSpace(f.Gender))
	catSlug := strings.TrimSpace(f.CategorySlug)
	colSlug := strings.TrimSpace(f.CollectionSlug)
	avail := strings.ToUpper(strings.TrimSpace(f.Availability))
	q := strings.TrimSpace(f.Query)
	likeQ := "%" + q + "%"

	var total int64
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*)
		 FROM products p
		 JOIN categories c ON c.id = p.category_id
		 LEFT JOIN collections col ON col.id = p.collection_id
		 WHERE (? = 0 OR (p.publish_status = 'PUBLISHED' AND p.availability_status != 'ARCHIVED'))
		   AND (? = '' OR c.gender = ?)
		   AND (? = '' OR c.slug = ?)
		   AND (? = '' OR col.slug = ?)
		   AND (? = '' OR p.availability_status = ?)
		   AND (? <= 0 OR p.price_idr >= ?)
		   AND (? <= 0 OR p.price_idr <= ?)
		   AND (? = '' OR p.name LIKE ? OR p.sku_base LIKE ? OR p.description LIKE ?)`,
		publishOnly,
		gender, gender,
		catSlug, catSlug,
		colSlug, colSlug,
		avail, avail,
		f.MinPriceIDR, f.MinPriceIDR,
		f.MaxPriceIDR, f.MaxPriceIDR,
		q, likeQ, likeQ, likeQ,
	).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Static ORDER BY clauses selected via switch to avoid any dynamic SQL interpolation.
	var rows *sql.Rows
	var err error
	const selectCols = `SELECT p.id, p.sku_base, p.slug, p.name, p.category_id, c.slug, c.name, c.gender,
		        p.collection_id, COALESCE(col.slug, ''), COALESCE(col.title, ''),
		        p.price_idr, p.availability_status, p.publish_status,
		        p.description, p.material_details, p.dimensions, p.care_instructions,
		        p.created_at, p.updated_at
		 FROM products p
		 JOIN categories c ON c.id = p.category_id
		 LEFT JOIN collections col ON col.id = p.collection_id
		 WHERE (? = 0 OR (p.publish_status = 'PUBLISHED' AND p.availability_status != 'ARCHIVED'))
		   AND (? = '' OR c.gender = ?)
		   AND (? = '' OR c.slug = ?)
		   AND (? = '' OR col.slug = ?)
		   AND (? = '' OR p.availability_status = ?)
		   AND (? <= 0 OR p.price_idr >= ?)
		   AND (? <= 0 OR p.price_idr <= ?)
		   AND (? = '' OR p.name LIKE ? OR p.sku_base LIKE ? OR p.description LIKE ?)`

	args := []any{
		publishOnly,
		gender, gender,
		catSlug, catSlug,
		colSlug, colSlug,
		avail, avail,
		f.MinPriceIDR, f.MinPriceIDR,
		f.MaxPriceIDR, f.MaxPriceIDR,
		q, likeQ, likeQ, likeQ,
		f.Limit, f.Offset,
	}

	switch strings.ToLower(strings.TrimSpace(f.Sort)) {
	case "price_asc":
		rows, err = s.db.QueryContext(ctx, selectCols+` ORDER BY p.price_idr ASC, p.id DESC LIMIT ? OFFSET ?`, args...)
	case "price_desc":
		rows, err = s.db.QueryContext(ctx, selectCols+` ORDER BY p.price_idr DESC, p.id DESC LIMIT ? OFFSET ?`, args...)
	case "newest":
		rows, err = s.db.QueryContext(ctx, selectCols+` ORDER BY p.created_at DESC, p.id DESC LIMIT ? OFFSET ?`, args...)
	default:
		rows, err = s.db.QueryContext(ctx, selectCols+` ORDER BY p.id ASC LIMIT ? OFFSET ?`, args...)
	}
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = rows.Close() }()

	items := make([]Product, 0)
	for rows.Next() {
		p, err := scanProductRow(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, p)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	for i := range items {
		media, err := s.listProductMedia(ctx, items[i].ID)
		if err != nil {
			return nil, 0, err
		}
		items[i].Media = media
		if f.IncludeDrafts {
			variants, err := s.listProductVariants(ctx, items[i].ID)
			if err != nil {
				return nil, 0, err
			}
			items[i].Variants = variants
		}
	}
	return items, total, nil
}

func (s *Store) GetProductBySlug(ctx context.Context, slug string) (Product, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT p.id, p.sku_base, p.slug, p.name, p.category_id, c.slug, c.name, c.gender,
		        p.collection_id, COALESCE(col.slug, ''), COALESCE(col.title, ''),
		        p.price_idr, p.availability_status, p.publish_status,
		        p.description, p.material_details, p.dimensions, p.care_instructions,
		        p.created_at, p.updated_at
		 FROM products p
		 JOIN categories c ON c.id = p.category_id
		 LEFT JOIN collections col ON col.id = p.collection_id
		 WHERE p.slug = ? AND p.publish_status = 'PUBLISHED'`,
		strings.TrimSpace(slug),
	)
	p, err := scanProductRow(row)
	if err == sql.ErrNoRows {
		return Product{}, ErrNotFound
	}
	if err != nil {
		return Product{}, err
	}
	return s.hydrateProduct(ctx, p)
}

func (s *Store) GetProductByID(ctx context.Context, id int64) (Product, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT p.id, p.sku_base, p.slug, p.name, p.category_id, c.slug, c.name, c.gender,
		        p.collection_id, COALESCE(col.slug, ''), COALESCE(col.title, ''),
		        p.price_idr, p.availability_status, p.publish_status,
		        p.description, p.material_details, p.dimensions, p.care_instructions,
		        p.created_at, p.updated_at
		 FROM products p
		 JOIN categories c ON c.id = p.category_id
		 LEFT JOIN collections col ON col.id = p.collection_id
		 WHERE p.id = ?`,
		id,
	)
	p, err := scanProductRow(row)
	if err == sql.ErrNoRows {
		return Product{}, ErrNotFound
	}
	if err != nil {
		return Product{}, err
	}
	return s.hydrateProduct(ctx, p)
}

func (s *Store) hydrateProduct(ctx context.Context, p Product) (Product, error) {
	media, err := s.listProductMedia(ctx, p.ID)
	if err != nil {
		return Product{}, err
	}
	variants, err := s.listProductVariants(ctx, p.ID)
	if err != nil {
		return Product{}, err
	}
	p.Media = media
	p.Variants = variants
	return p, nil
}

func (s *Store) CreateProduct(ctx context.Context, p Product) (Product, error) {
	if strings.TrimSpace(p.SKUBase) == "" || strings.TrimSpace(p.Slug) == "" || strings.TrimSpace(p.Name) == "" || p.CategoryID <= 0 || p.PriceIDR < 0 {
		return Product{}, fmt.Errorf("%w: sku_base, slug, name, category_id, and non-negative price_idr are required", ErrInvalidInput)
	}
	if p.AvailabilityStatus == "" {
		p.AvailabilityStatus = "AVAILABLE"
	}
	if p.PublishStatus == "" {
		p.PublishStatus = "DRAFT"
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO products (
			sku_base, slug, name, category_id, collection_id, price_idr,
			availability_status, publish_status, description, material_details,
			dimensions, care_instructions
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		strings.TrimSpace(p.SKUBase), strings.TrimSpace(p.Slug), strings.TrimSpace(p.Name),
		p.CategoryID, p.CollectionID, p.PriceIDR,
		strings.ToUpper(strings.TrimSpace(p.AvailabilityStatus)),
		strings.ToUpper(strings.TrimSpace(p.PublishStatus)),
		strings.TrimSpace(p.Description), strings.TrimSpace(p.MaterialDetails),
		strings.TrimSpace(p.Dimensions), strings.TrimSpace(p.CareInstructions),
	)
	if err != nil {
		if isUniqueViolation(err) {
			return Product{}, fmt.Errorf("%w: product sku_base or slug already exists", ErrConflict)
		}
		return Product{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return Product{}, err
	}
	return s.GetProductByID(ctx, id)
}

func (s *Store) UpdateProduct(ctx context.Context, id int64, p Product) (Product, error) {
	if strings.TrimSpace(p.SKUBase) == "" || strings.TrimSpace(p.Slug) == "" || strings.TrimSpace(p.Name) == "" || p.CategoryID <= 0 || p.PriceIDR < 0 {
		return Product{}, fmt.Errorf("%w: sku_base, slug, name, category_id, and non-negative price_idr are required", ErrInvalidInput)
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE products
		 SET sku_base = ?, slug = ?, name = ?, category_id = ?, collection_id = ?, price_idr = ?,
		     availability_status = ?, publish_status = ?, description = ?, material_details = ?,
		     dimensions = ?, care_instructions = ?, updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now')
		 WHERE id = ?`,
		strings.TrimSpace(p.SKUBase), strings.TrimSpace(p.Slug), strings.TrimSpace(p.Name),
		p.CategoryID, p.CollectionID, p.PriceIDR,
		strings.ToUpper(strings.TrimSpace(p.AvailabilityStatus)),
		strings.ToUpper(strings.TrimSpace(p.PublishStatus)),
		strings.TrimSpace(p.Description), strings.TrimSpace(p.MaterialDetails),
		strings.TrimSpace(p.Dimensions), strings.TrimSpace(p.CareInstructions), id,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return Product{}, fmt.Errorf("%w: product sku_base or slug already exists", ErrConflict)
		}
		return Product{}, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return Product{}, ErrNotFound
	}
	return s.GetProductByID(ctx, id)
}

func (s *Store) DeleteProduct(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM products WHERE id = ?`, id)
	if err != nil {
		// Fall back to archiving when referenced by historical order items.
		if strings.Contains(err.Error(), "FOREIGN KEY constraint failed") {
			r2, err2 := s.db.ExecContext(ctx,
				`UPDATE products SET availability_status = 'ARCHIVED', publish_status = 'DRAFT',
				 updated_at = strftime('%Y-%m-%dT%H:%M:%SZ', 'now') WHERE id = ?`,
				id,
			)
			if err2 != nil {
				return err2
			}
			n, _ := r2.RowsAffected()
			if n == 0 {
				return ErrNotFound
			}
			return nil
		}
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) CreateVariant(ctx context.Context, v ProductVariant) (ProductVariant, error) {
	if v.ProductID <= 0 || strings.TrimSpace(v.SKU) == "" || strings.TrimSpace(v.SizeLabel) == "" || strings.TrimSpace(v.ColorLabel) == "" || v.StockOnHand < 0 {
		return ProductVariant{}, fmt.Errorf("%w: product_id, sku, size_label, color_label, and non-negative stock_on_hand are required", ErrInvalidInput)
	}
	if v.LowStockThreshold < 0 {
		v.LowStockThreshold = 2
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO product_variants (
			product_id, sku, size_label, color_label, material_label,
			price_override_idr, stock_on_hand, stock_reserved, low_stock_threshold
		) VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?)`,
		v.ProductID, strings.TrimSpace(v.SKU), strings.TrimSpace(v.SizeLabel),
		strings.TrimSpace(v.ColorLabel), strings.TrimSpace(v.MaterialLabel),
		v.PriceOverrideIDR, v.StockOnHand, v.LowStockThreshold,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return ProductVariant{}, fmt.Errorf("%w: variant sku already exists", ErrConflict)
		}
		return ProductVariant{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return ProductVariant{}, err
	}
	return s.getVariantByID(ctx, id)
}

func (s *Store) UpdateVariant(ctx context.Context, variantID int64, v ProductVariant) (ProductVariant, error) {
	if strings.TrimSpace(v.SKU) == "" || strings.TrimSpace(v.SizeLabel) == "" || strings.TrimSpace(v.ColorLabel) == "" || v.StockOnHand < 0 {
		return ProductVariant{}, fmt.Errorf("%w: sku, size_label, color_label, and non-negative stock_on_hand are required", ErrInvalidInput)
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE product_variants
		 SET sku = ?, size_label = ?, color_label = ?, material_label = ?,
		     price_override_idr = ?, stock_on_hand = ?, low_stock_threshold = ?
		 WHERE id = ?`,
		strings.TrimSpace(v.SKU), strings.TrimSpace(v.SizeLabel), strings.TrimSpace(v.ColorLabel),
		strings.TrimSpace(v.MaterialLabel), v.PriceOverrideIDR, v.StockOnHand, v.LowStockThreshold, variantID,
	)
	if err != nil {
		if isUniqueViolation(err) {
			return ProductVariant{}, fmt.Errorf("%w: variant sku already exists", ErrConflict)
		}
		return ProductVariant{}, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ProductVariant{}, ErrNotFound
	}
	return s.getVariantByID(ctx, variantID)
}

func (s *Store) DeleteVariant(ctx context.Context, variantID int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM product_variants WHERE id = ?`, variantID)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) AddProductMedia(ctx context.Context, m ProductMedia) (ProductMedia, error) {
	role := strings.ToUpper(strings.TrimSpace(m.Role))
	if role != "STUDIO_CUTOUT" && role != "EDITORIAL_MODEL" {
		return ProductMedia{}, fmt.Errorf("%w: role must be STUDIO_CUTOUT or EDITORIAL_MODEL", ErrInvalidInput)
	}
	if m.Width <= 0 {
		m.Width = 800
	}
	if m.Height <= 0 {
		m.Height = 1000
	}
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO product_media (product_id, role, file_path, alt_text, width, height, sort_order)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		m.ProductID, role, m.FilePath, strings.TrimSpace(m.AltText), m.Width, m.Height, m.SortOrder,
	)
	if err != nil {
		return ProductMedia{}, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return ProductMedia{}, err
	}
	m.ID = id
	m.Role = role
	return m, nil
}

func (s *Store) UpdateProductMedia(ctx context.Context, mediaID int64, role, altText string, sortOrder int64) (ProductMedia, error) {
	role = strings.ToUpper(strings.TrimSpace(role))
	if role != "STUDIO_CUTOUT" && role != "EDITORIAL_MODEL" {
		return ProductMedia{}, fmt.Errorf("%w: role must be STUDIO_CUTOUT or EDITORIAL_MODEL", ErrInvalidInput)
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE product_media SET role = ?, alt_text = ?, sort_order = ? WHERE id = ?`,
		role, strings.TrimSpace(altText), sortOrder, mediaID,
	)
	if err != nil {
		return ProductMedia{}, err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return ProductMedia{}, ErrNotFound
	}
	var m ProductMedia
	err = s.db.QueryRowContext(ctx,
		`SELECT id, product_id, role, file_path, alt_text, width, height, sort_order FROM product_media WHERE id = ?`,
		mediaID,
	).Scan(&m.ID, &m.ProductID, &m.Role, &m.FilePath, &m.AltText, &m.Width, &m.Height, &m.SortOrder)
	return m, err
}

func (s *Store) DeleteProductMedia(ctx context.Context, mediaID int64) (string, error) {
	var filePath string
	err := s.db.QueryRowContext(ctx, `SELECT file_path FROM product_media WHERE id = ?`, mediaID).Scan(&filePath)
	if err == sql.ErrNoRows {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM product_media WHERE id = ?`, mediaID); err != nil {
		return "", err
	}
	return filePath, nil
}

func (s *Store) listProductMedia(ctx context.Context, productID int64) ([]ProductMedia, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, product_id, role, file_path, alt_text, width, height, sort_order
		 FROM product_media WHERE product_id = ? ORDER BY sort_order ASC, id ASC`,
		productID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]ProductMedia, 0)
	for rows.Next() {
		var m ProductMedia
		if err := rows.Scan(&m.ID, &m.ProductID, &m.Role, &m.FilePath, &m.AltText, &m.Width, &m.Height, &m.SortOrder); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) listProductVariants(ctx context.Context, productID int64) ([]ProductVariant, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, product_id, sku, size_label, color_label, material_label,
		        price_override_idr, stock_on_hand, stock_reserved, low_stock_threshold, created_at
		 FROM product_variants WHERE product_id = ? ORDER BY id ASC`,
		productID,
	)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := make([]ProductVariant, 0)
	for rows.Next() {
		var v ProductVariant
		var override sql.NullInt64
		if err := rows.Scan(
			&v.ID, &v.ProductID, &v.SKU, &v.SizeLabel, &v.ColorLabel, &v.MaterialLabel,
			&override, &v.StockOnHand, &v.StockReserved, &v.LowStockThreshold, &v.CreatedAt,
		); err != nil {
			return nil, err
		}
		if override.Valid {
			val := override.Int64
			v.PriceOverrideIDR = &val
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *Store) getVariantByID(ctx context.Context, id int64) (ProductVariant, error) {
	var v ProductVariant
	var override sql.NullInt64
	err := s.db.QueryRowContext(ctx,
		`SELECT id, product_id, sku, size_label, color_label, material_label,
		        price_override_idr, stock_on_hand, stock_reserved, low_stock_threshold, created_at
		 FROM product_variants WHERE id = ?`,
		id,
	).Scan(
		&v.ID, &v.ProductID, &v.SKU, &v.SizeLabel, &v.ColorLabel, &v.MaterialLabel,
		&override, &v.StockOnHand, &v.StockReserved, &v.LowStockThreshold, &v.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return ProductVariant{}, ErrNotFound
	}
	if override.Valid {
		val := override.Int64
		v.PriceOverrideIDR = &val
	}
	return v, err
}

type productScanner interface {
	Scan(dest ...any) error
}

func scanProductRow(sc productScanner) (Product, error) {
	var p Product
	var colID sql.NullInt64
	err := sc.Scan(
		&p.ID, &p.SKUBase, &p.Slug, &p.Name, &p.CategoryID, &p.CategorySlug, &p.CategoryName, &p.Gender,
		&colID, &p.CollectionSlug, &p.CollectionTitle,
		&p.PriceIDR, &p.AvailabilityStatus, &p.PublishStatus,
		&p.Description, &p.MaterialDetails, &p.Dimensions, &p.CareInstructions,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return Product{}, err
	}
	if colID.Valid {
		v := colID.Int64
		p.CollectionID = &v
	}
	p.Media = make([]ProductMedia, 0)
	return p, nil
}
