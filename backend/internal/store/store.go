package store

import (
	"database/sql"
	"errors"
	"strings"
)

var (
	ErrNotFound          = errors.New("resource not found")
	ErrConflict          = errors.New("resource already exists")
	ErrInvalidInput      = errors.New("invalid input")
	ErrUnauthorized      = errors.New("invalid credentials")
	ErrInsufficientStock = errors.New("insufficient variant stock")
)

type Store struct {
	db *sql.DB
}

func New(sqlDB *sql.DB) *Store {
	return &Store{db: sqlDB}
}

func (s *Store) DB() *sql.DB {
	return s.db
}

type User struct {
	ID         int64  `json:"id"`
	Email      string `json:"email"`
	Role       string `json:"role"`
	Salutation string `json:"salutation"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	Phone      string `json:"phone"`
	CreatedAt  string `json:"created_at"`
}

type Session struct {
	IDHash    string
	UserID    int64
	CSRFToken string
	ExpiresAt string
	User      User
}

type Address struct {
	ID            int64  `json:"id"`
	UserID        int64  `json:"user_id"`
	Label         string `json:"label"`
	RecipientName string `json:"recipient_name"`
	Phone         string `json:"phone"`
	Province      string `json:"province"`
	City          string `json:"city"`
	District      string `json:"district"`
	PostalCode    string `json:"postal_code"`
	StreetAddress string `json:"street_address"`
	IsDefault     bool   `json:"is_default"`
	CreatedAt     string `json:"created_at"`
}

type Collection struct {
	ID           int64  `json:"id"`
	Slug         string `json:"slug"`
	Title        string `json:"title"`
	SeasonCode   string `json:"season_code"`
	HeroMediaURL string `json:"hero_media_url"`
	CTALabel     string `json:"cta_label"`
	IsActive     bool   `json:"is_active"`
	SortOrder    int64  `json:"sort_order"`
	CreatedAt    string `json:"created_at"`
}

type Category struct {
	ID        int64  `json:"id"`
	Slug      string `json:"slug"`
	Name      string `json:"name"`
	Gender    string `json:"gender"`
	ParentID  *int64 `json:"parent_id,omitempty"`
	SortOrder int64  `json:"sort_order"`
}

type ProductMedia struct {
	ID        int64  `json:"id"`
	ProductID int64  `json:"product_id"`
	Role      string `json:"role"`
	FilePath  string `json:"file_path"`
	AltText   string `json:"alt_text"`
	Width     int64  `json:"width"`
	Height    int64  `json:"height"`
	SortOrder int64  `json:"sort_order"`
}

type ProductVariant struct {
	ID                int64  `json:"id"`
	ProductID         int64  `json:"product_id"`
	SKU               string `json:"sku"`
	SizeLabel         string `json:"size_label"`
	ColorLabel        string `json:"color_label"`
	MaterialLabel     string `json:"material_label"`
	PriceOverrideIDR  *int64 `json:"price_override_idr,omitempty"`
	StockOnHand       int64  `json:"stock_on_hand"`
	StockReserved     int64  `json:"stock_reserved"`
	LowStockThreshold int64  `json:"low_stock_threshold"`
	CreatedAt         string `json:"created_at"`
}

type Product struct {
	ID                 int64            `json:"id"`
	SKUBase            string           `json:"sku_base"`
	Slug               string           `json:"slug"`
	Name               string           `json:"name"`
	CategoryID         int64            `json:"category_id"`
	CategorySlug       string           `json:"category_slug,omitempty"`
	CategoryName       string           `json:"category_name,omitempty"`
	Gender             string           `json:"gender,omitempty"`
	CollectionID       *int64           `json:"collection_id,omitempty"`
	CollectionSlug     string           `json:"collection_slug,omitempty"`
	CollectionTitle    string           `json:"collection_title,omitempty"`
	PriceIDR           int64            `json:"price_idr"`
	AvailabilityStatus string           `json:"availability_status"`
	PublishStatus      string           `json:"publish_status"`
	Description        string           `json:"description"`
	MaterialDetails    string           `json:"material_details"`
	Dimensions         string           `json:"dimensions"`
	CareInstructions   string           `json:"care_instructions"`
	CreatedAt          string           `json:"created_at"`
	UpdatedAt          string           `json:"updated_at"`
	Media              []ProductMedia   `json:"media"`
	Variants           []ProductVariant `json:"variants,omitempty"`
}

type OrderItem struct {
	ID                  int64  `json:"id"`
	OrderID             int64  `json:"order_id"`
	ProductVariantID    int64  `json:"product_variant_id"`
	ProductNameSnapshot string `json:"product_name_snapshot"`
	SKUSnapshot         string `json:"sku_snapshot"`
	SizeSnapshot        string `json:"size_snapshot"`
	ColorSnapshot       string `json:"color_snapshot"`
	UnitPriceIDR        int64  `json:"unit_price_idr"`
	Quantity            int64  `json:"quantity"`
}

type Order struct {
	ID               int64       `json:"id"`
	OrderNumber      string      `json:"order_number"`
	UserID           int64       `json:"user_id"`
	CustomerEmail    string      `json:"customer_email,omitempty"`
	CustomerName     string      `json:"customer_name,omitempty"`
	Status           string      `json:"status"`
	SubtotalIDR      int64       `json:"subtotal_idr"`
	ShippingFeeIDR   int64       `json:"shipping_fee_idr"`
	TotalIDR         int64       `json:"total_idr"`
	ShippingSnapshot Address     `json:"shipping_snapshot"`
	PaymentMethod    string      `json:"payment_method"`
	HasPaymentProof  bool        `json:"has_payment_proof"`
	PaymentProofPath string      `json:"-"`
	ReviewNote       string      `json:"review_note"`
	CourierName      string      `json:"courier_name"`
	TrackingNumber   string      `json:"tracking_number"`
	CreatedAt        string      `json:"created_at"`
	UpdatedAt        string      `json:"updated_at"`
	Items            []OrderItem `json:"items"`
}

type LowStockItem struct {
	VariantID         int64  `json:"variant_id"`
	ProductID         int64  `json:"product_id"`
	ProductName       string `json:"product_name"`
	SKU               string `json:"sku"`
	SizeLabel         string `json:"size_label"`
	ColorLabel        string `json:"color_label"`
	StockOnHand       int64  `json:"stock_on_hand"`
	LowStockThreshold int64  `json:"low_stock_threshold"`
}

type DashboardMetrics struct {
	PendingPaymentReviewCount int64          `json:"pending_payment_review_count"`
	ActiveOrdersCount         int64          `json:"active_orders_count"`
	VerifiedRevenueIDR        int64          `json:"verified_revenue_idr"`
	TotalProducts             int64          `json:"total_products"`
	TotalClients              int64          `json:"total_clients"`
	LowStockVariants          []LowStockItem `json:"low_stock_variants"`
}

type CustomerSummary struct {
	ID               int64  `json:"id"`
	Email            string `json:"email"`
	Salutation       string `json:"salutation"`
	FirstName        string `json:"first_name"`
	LastName         string `json:"last_name"`
	Phone            string `json:"phone"`
	OrderCount       int64  `json:"order_count"`
	VerifiedSpendIDR int64  `json:"verified_spend_idr"`
	CreatedAt        string `json:"created_at"`
}

type AuditLog struct {
	ID           int64  `json:"id"`
	ActorUserID  *int64 `json:"actor_user_id,omitempty"`
	ActorEmail   string `json:"actor_email,omitempty"`
	Action       string `json:"action"`
	EntityType   string `json:"entity_type"`
	EntityID     string `json:"entity_id"`
	MetadataJSON string `json:"metadata_json"`
	CreatedAt    string `json:"created_at"`
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	msg := err.Error()
	return strings.Contains(msg, "UNIQUE constraint failed")
}
