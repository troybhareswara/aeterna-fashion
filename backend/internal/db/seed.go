package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"

	"github.com/troybhareswara/aeterna-fashion/backend/internal/security"
)

type seedVariant struct {
	SKU               string
	Size              string
	Color             string
	Material          string
	Stock             int64
	LowStockThreshold int64
}

type seedProduct struct {
	SKUBase        string
	Slug           string
	Name           string
	CategorySlug   string
	CollectionSlug string
	PriceIDR       int64
	Availability   string
	Description    string
	Materials      string
	Dimensions     string
	Care           string
	PlateCode      string
	Variants       []seedVariant
}

func Seed(ctx context.Context, sqlDB *sql.DB, mediaRoot *os.Root, adminEmail, adminPassword string) error {
	if err := ensureBootstrapAdmin(ctx, sqlDB, adminEmail, adminPassword); err != nil {
		return err
	}

	var count int64
	if err := sqlDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM collections`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	tx, err := sqlDB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	collections := []struct {
		slug, title, season, heroFile, cta string
		order                              int64
	}{
		{"womens-autumn-26", "WOMEN'S AUTUMN 26", "AW26", "seed-hero-womens-autumn-26.svg", "DISCOVER", 1},
		{"mens-winter-26", "MEN'S WINTER 26", "FW26", "seed-hero-mens-winter-26.svg", "EXPLORE", 2},
		{"la-maison-archive", "LA MAISON ARCHIVE", "ARC26", "seed-hero-archive-26.svg", "VIEW", 3},
	}

	collectionIDs := make(map[string]int64, len(collections))
	for _, c := range collections {
		if err := writeDummyPlate(mediaRoot, c.heroFile, c.title, c.season, true); err != nil {
			return err
		}
		res, err := tx.ExecContext(ctx,
			`INSERT INTO collections (slug, title, season_code, hero_media_url, cta_label, is_active, sort_order)
			 VALUES (?, ?, ?, ?, ?, 1, ?)`,
			c.slug, c.title, c.season, "/api/media/"+c.heroFile, c.cta, c.order,
		)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		collectionIDs[c.slug] = id
	}

	categories := []struct {
		slug, name, gender string
		order              int64
	}{
		{"women-ready-to-wear", "READY TO WEAR", "WOMEN", 1},
		{"women-shoes", "SHOES", "WOMEN", 2},
		{"women-handbags", "HANDBAGS", "WOMEN", 3},
		{"women-small-leather-goods", "SMALL LEATHER GOODS", "WOMEN", 4},
		{"women-accessories", "ACCESSORIES", "WOMEN", 5},
		{"women-jewelry", "JEWELRY", "WOMEN", 6},
		{"men-ready-to-wear", "READY TO WEAR", "MEN", 1},
		{"men-shoes", "SHOES", "MEN", 2},
		{"men-handbags", "BAGS", "MEN", 3},
		{"men-small-leather-goods", "SMALL LEATHER GOODS", "MEN", 4},
		{"men-accessories", "ACCESSORIES", "MEN", 5},
		{"men-jewelry", "JEWELRY", "MEN", 6},
	}

	categoryIDs := make(map[string]int64, len(categories))
	for _, cat := range categories {
		res, err := tx.ExecContext(ctx,
			`INSERT INTO categories (slug, name, gender, sort_order) VALUES (?, ?, ?, ?)`,
			cat.slug, cat.name, cat.gender, cat.order,
		)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		categoryIDs[cat.slug] = id
	}

	products := []seedProduct{
		{
			SKUBase:        "AET-AW26-BAG01",
			Slug:           "nocturne-medium-in-smooth-calfskin",
			Name:           "NOCTURNE MEDIUM IN SMOOTH CALFSKIN",
			CategorySlug:   "women-handbags",
			CollectionSlug: "womens-autumn-26",
			PriceIDR:       42500000,
			Availability:   "AVAILABLE",
			Description:    "Structured medium shoulder bag with concealed magnetic clasp, tonal suede lining, and brushed brass hardware.",
			Materials:      "100% CALFSKIN LEATHER, BRASS HARDWARE",
			Dimensions:     "24 X 16 X 7.5 CM",
			Care:           "WIPE WITH DRY SOFT CLOTH. STORE IN DUST BAG AWAY FROM DIRECT LIGHT.",
			PlateCode:      "BAG-01",
			Variants: []seedVariant{
				{SKU: "AET-AW26-BAG01-NOIR-OS", Size: "ONE SIZE", Color: "NOIR", Material: "SMOOTH CALFSKIN", Stock: 6, LowStockThreshold: 2},
				{SKU: "AET-AW26-BAG01-ESPR-OS", Size: "ONE SIZE", Color: "ESPRESSO", Material: "SMOOTH CALFSKIN", Stock: 3, LowStockThreshold: 2},
			},
		},
		{
			SKUBase:        "AET-AW26-BAG02",
			Slug:           "solstice-large-tote-in-grained-leather",
			Name:           "SOLSTICE LARGE TOTE IN GRAINED LEATHER",
			CategorySlug:   "women-handbags",
			CollectionSlug: "womens-autumn-26",
			PriceIDR:       48500000,
			Availability:   "PRE-ORDER",
			Description:    "Architectural east-west tote cut from supple grained leather with removable zipped pouch and twin flat handles.",
			Materials:      "100% GRAINED CALFSKIN, COTTON GROSGRAIN LINING",
			Dimensions:     "38 X 28 X 14 CM",
			Care:           "PROFESSIONAL LEATHER SPECIALIST CLEANING ONLY.",
			PlateCode:      "BAG-02",
			Variants: []seedVariant{
				{SKU: "AET-AW26-BAG02-NOIR-OS", Size: "ONE SIZE", Color: "NOIR", Material: "GRAINED CALFSKIN", Stock: 4, LowStockThreshold: 2},
			},
		},
		{
			SKUBase:        "AET-AW26-RTW01",
			Slug:           "le-smoking-grain-de-poudre-jacket",
			Name:           "LE SMOKING GRAIN DE POUDRE JACKET",
			CategorySlug:   "women-ready-to-wear",
			CollectionSlug: "womens-autumn-26",
			PriceIDR:       39800000,
			Availability:   "AVAILABLE",
			Description:    "Single-breasted tailored smoking jacket with sharp padded shoulders, satin peak lapels, and covered front button.",
			Materials:      "100% VIRGIN WOOL, 100% SILK LINING",
			Dimensions:     "BACK LENGTH 72 CM (SIZE 36)",
			Care:           "DRY CLEAN ONLY. DO NOT BLEACH OR TUMBLE DRY.",
			PlateCode:      "RTW-01",
			Variants: []seedVariant{
				{SKU: "AET-AW26-RTW01-NOIR-34", Size: "FR 34", Color: "NOIR", Material: "VIRGIN WOOL", Stock: 2, LowStockThreshold: 2},
				{SKU: "AET-AW26-RTW01-NOIR-36", Size: "FR 36", Color: "NOIR", Material: "VIRGIN WOOL", Stock: 5, LowStockThreshold: 2},
				{SKU: "AET-AW26-RTW01-NOIR-38", Size: "FR 38", Color: "NOIR", Material: "VIRGIN WOOL", Stock: 4, LowStockThreshold: 2},
			},
		},
		{
			SKUBase:        "AET-AW26-SHO01",
			Slug:           "vesper-slingback-pump-in-patent-leather",
			Name:           "VESPER SLINGBACK PUMP IN PATENT LEATHER",
			CategorySlug:   "women-shoes",
			CollectionSlug: "womens-autumn-26",
			PriceIDR:       16900000,
			Availability:   "ONLINE EXCLUSIVE",
			Description:    "Elongated pointed-toe slingback pump set on a 95 mm stiletto heel with buckled ankle strap.",
			Materials:      "100% PATENT CALFSKIN, LEATHER SOLE",
			Dimensions:     "HEEL HEIGHT 9.5 CM",
			Care:           "CLEAN WITH DAMP LINT-FREE CLOTH.",
			PlateCode:      "SHO-01",
			Variants: []seedVariant{
				{SKU: "AET-AW26-SHO01-NOIR-37", Size: "EU 37", Color: "NOIR", Material: "PATENT CALFSKIN", Stock: 3, LowStockThreshold: 2},
				{SKU: "AET-AW26-SHO01-NOIR-38", Size: "EU 38", Color: "NOIR", Material: "PATENT CALFSKIN", Stock: 5, LowStockThreshold: 2},
				{SKU: "AET-AW26-SHO01-NOIR-39", Size: "EU 39", Color: "NOIR", Material: "PATENT CALFSKIN", Stock: 2, LowStockThreshold: 2},
			},
		},
		{
			SKUBase:        "AET-FW26-RTW02",
			Slug:           "obsidian-double-breasted-wool-coat",
			Name:           "OBSIDIAN DOUBLE-BREASTED WOOL COAT",
			CategorySlug:   "men-ready-to-wear",
			CollectionSlug: "mens-winter-26",
			PriceIDR:       46200000,
			Availability:   "AVAILABLE",
			Description:    "Longline six-button overcoat tailored in heavy brushed wool with structured shoulders and rear walking vent.",
			Materials:      "90% VIRGIN WOOL, 10% CASHMERE, CUPRO LINING",
			Dimensions:     "BACK LENGTH 118 CM (SIZE 48)",
			Care:           "SPECIALIST DRY CLEAN ONLY.",
			PlateCode:      "RTW-02",
			Variants: []seedVariant{
				{SKU: "AET-FW26-RTW02-NOIR-46", Size: "IT 46", Color: "NOIR", Material: "WOOL CASHMERE", Stock: 3, LowStockThreshold: 2},
				{SKU: "AET-FW26-RTW02-NOIR-48", Size: "IT 48", Color: "NOIR", Material: "WOOL CASHMERE", Stock: 4, LowStockThreshold: 2},
				{SKU: "AET-FW26-RTW02-NOIR-50", Size: "IT 50", Color: "NOIR", Material: "WOOL CASHMERE", Stock: 2, LowStockThreshold: 2},
			},
		},
		{
			SKUBase:        "AET-FW26-SHO02",
			Slug:           "bastille-chelsea-boot-in-glazed-leather",
			Name:           "BASTILLE CHELSEA BOOT IN GLAZED LEATHER",
			CategorySlug:   "men-shoes",
			CollectionSlug: "mens-winter-26",
			PriceIDR:       19500000,
			Availability:   "AVAILABLE",
			Description:    "Almond-toe ankle boot with concealed elastic gussets, stacked 40 mm Cuban heel, and Blake-stitched leather sole.",
			Materials:      "100% GLAZED CALFSKIN, LEATHER SOLE",
			Dimensions:     "HEEL HEIGHT 4.0 CM",
			Care:           "CONDITION OCCASIONALLY WITH NEUTRAL LEATHER CREAM.",
			PlateCode:      "SHO-02",
			Variants: []seedVariant{
				{SKU: "AET-FW26-SHO02-NOIR-41", Size: "EU 41", Color: "NOIR", Material: "GLAZED CALFSKIN", Stock: 4, LowStockThreshold: 2},
				{SKU: "AET-FW26-SHO02-NOIR-42", Size: "EU 42", Color: "NOIR", Material: "GLAZED CALFSKIN", Stock: 5, LowStockThreshold: 2},
				{SKU: "AET-FW26-SHO02-NOIR-43", Size: "EU 43", Color: "NOIR", Material: "GLAZED CALFSKIN", Stock: 2, LowStockThreshold: 2},
			},
		},
		{
			SKUBase:        "AET-ARC26-SLG01",
			Slug:           "monolith-card-case-in-grained-calfskin",
			Name:           "MONOLITH CARD CASE IN GRAINED CALFSKIN",
			CategorySlug:   "women-small-leather-goods",
			CollectionSlug: "la-maison-archive",
			PriceIDR:       6800000,
			Availability:   "AVAILABLE",
			Description:    "Slim five-slot card holder stamped with matte Aeterna wordmark and hand-painted edges.",
			Materials:      "100% GRAINED CALFSKIN",
			Dimensions:     "10.5 X 7.5 X 0.5 CM",
			Care:           "KEEP DRY. AVOID PROLONGED FRICTION.",
			PlateCode:      "SLG-01",
			Variants: []seedVariant{
				{SKU: "AET-ARC26-SLG01-NOIR-OS", Size: "ONE SIZE", Color: "NOIR", Material: "GRAINED CALFSKIN", Stock: 12, LowStockThreshold: 3},
				{SKU: "AET-ARC26-SLG01-ALAB-OS", Size: "ONE SIZE", Color: "ALABASTER", Material: "GRAINED CALFSKIN", Stock: 7, LowStockThreshold: 3},
			},
		},
		{
			SKUBase:        "AET-ARC26-ACC01",
			Slug:           "rive-narrow-acetate-sunglasses",
			Name:           "RIVE NARROW ACETATE SUNGLASSES",
			CategorySlug:   "men-accessories",
			CollectionSlug: "la-maison-archive",
			PriceIDR:       7400000,
			Availability:   "JOIN THE WAITLIST",
			Description:    "Low-profile rectangular acetate frame fitted with dark smoke nylon lenses offering 100% UVA and UVB protection.",
			Materials:      "100% ACETATE FRAME, NYLON LENSES",
			Dimensions:     "LENS 53 MM, BRIDGE 19 MM, TEMPLE 145 MM",
			Care:           "CLEAN WITH MICROFIBER CLOTH PROVIDED.",
			PlateCode:      "ACC-01",
			Variants: []seedVariant{
				{SKU: "AET-ARC26-ACC01-NOIR-OS", Size: "ONE SIZE", Color: "NOIR", Material: "ACETATE", Stock: 5, LowStockThreshold: 2},
			},
		},
	}

	for _, p := range products {
		catID := categoryIDs[p.CategorySlug]
		colID := collectionIDs[p.CollectionSlug]

		res, err := tx.ExecContext(ctx,
			`INSERT INTO products (
				sku_base, slug, name, category_id, collection_id, price_idr,
				availability_status, publish_status, description, material_details,
				dimensions, care_instructions
			) VALUES (?, ?, ?, ?, ?, ?, ?, 'PUBLISHED', ?, ?, ?, ?)`,
			p.SKUBase, p.Slug, p.Name, catID, colID, p.PriceIDR,
			p.Availability, p.Description, p.Materials, p.Dimensions, p.Care,
		)
		if err != nil {
			return err
		}
		productID, err := res.LastInsertId()
		if err != nil {
			return err
		}

		for _, v := range p.Variants {
			if _, err := tx.ExecContext(ctx,
				`INSERT INTO product_variants (
					product_id, sku, size_label, color_label, material_label,
					stock_on_hand, stock_reserved, low_stock_threshold
				) VALUES (?, ?, ?, ?, ?, ?, 0, ?)`,
				productID, v.SKU, v.Size, v.Color, v.Material, v.Stock, v.LowStockThreshold,
			); err != nil {
				return err
			}
		}

		studioFile := fmt.Sprintf("seed-%s-studio.svg", p.Slug)
		editorialFile := fmt.Sprintf("seed-%s-editorial.svg", p.Slug)

		if err := writeDummyPlate(mediaRoot, studioFile, p.Name, p.PlateCode+" STUDIO", false); err != nil {
			return err
		}
		if err := writeDummyPlate(mediaRoot, editorialFile, p.Name, p.PlateCode+" EDITORIAL", true); err != nil {
			return err
		}

		if _, err := tx.ExecContext(ctx,
			`INSERT INTO product_media (product_id, role, file_path, alt_text, width, height, sort_order)
			 VALUES (?, 'STUDIO_CUTOUT', ?, ?, 800, 1000, 0)`,
			productID, "/api/media/"+studioFile, p.Name+" studio view",
		); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO product_media (product_id, role, file_path, alt_text, width, height, sort_order)
			 VALUES (?, 'EDITORIAL_MODEL', ?, ?, 800, 1000, 1)`,
			productID, "/api/media/"+editorialFile, p.Name+" editorial view",
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func ensureBootstrapAdmin(ctx context.Context, sqlDB *sql.DB, email, rawPassword string) error {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" || len(rawPassword) < 8 || strings.HasPrefix(rawPassword, "<") {
		return nil
	}

	var existingID int64
	err := sqlDB.QueryRowContext(ctx, `SELECT id FROM users WHERE email = ?`, email).Scan(&existingID)
	if err == nil {
		return nil
	}
	if err != sql.ErrNoRows {
		return err
	}

	hash, err := security.HashPassword(rawPassword)
	if err != nil {
		return err
	}
	_, err = sqlDB.ExecContext(ctx,
		`INSERT INTO users (email, password_hash, role, salutation, first_name, last_name)
		 VALUES (?, ?, 'ADMIN', 'MX', 'AETERNA', 'ADMIN')`,
		email, hash,
	)
	return err
}

func writeDummyPlate(root *os.Root, filename, title, code string, dark bool) error {
	if root == nil {
		return nil
	}
	if _, err := root.Stat(filename); err == nil {
		return nil
	}

	bg := "#F6F5F3"
	fg := "#000000"
	frame := "#D8D6D1"
	if dark {
		bg = "#151B17"
		fg = "#FFFFFF"
		frame = "#3A423C"
	}

	escapedTitle := escapeXML(title)
	escapedCode := escapeXML(code)
	svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="800" height="1000" viewBox="0 0 800 1000">
<rect width="800" height="1000" fill="%s"/>
<rect x="64" y="64" width="672" height="872" fill="none" stroke="%s" stroke-width="1"/>
<line x1="64" y1="500" x2="736" y2="500" stroke="%s" stroke-width="1"/>
<line x1="400" y1="64" x2="400" y2="936" stroke="%s" stroke-width="1"/>
<text x="400" y="455" text-anchor="middle" fill="%s" font-family="Helvetica Neue, Helvetica, Arial, sans-serif" font-size="14" font-weight="700" letter-spacing="4">AETERNA</text>
<text x="400" y="486" text-anchor="middle" fill="%s" font-family="Helvetica Neue, Helvetica, Arial, sans-serif" font-size="11" letter-spacing="2">%s</text>
<text x="400" y="542" text-anchor="middle" fill="%s" font-family="Helvetica Neue, Helvetica, Arial, sans-serif" font-size="11" letter-spacing="1.5">%s</text>
</svg>`, bg, frame, frame, frame, fg, fg, escapedCode, fg, escapedTitle)

	f, err := root.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(svg); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

func escapeXML(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		`"`, "&quot;",
		"'", "&apos;",
	)
	return r.Replace(s)
}
