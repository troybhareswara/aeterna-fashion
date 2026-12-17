export interface User {
  id: number;
  email: string;
  role: 'CLIENT' | 'ADMIN';
  salutation: string;
  first_name: string;
  last_name: string;
  phone: string;
  created_at: string;
}

export interface Address {
  id: number;
  user_id?: number;
  label: string;
  recipient_name: string;
  phone: string;
  province: string;
  city: string;
  district: string;
  postal_code: string;
  street_address: string;
  is_default: boolean;
  created_at?: string;
}

export interface Collection {
  id: number;
  slug: string;
  title: string;
  season_code: string;
  hero_media_url: string;
  cta_label: string;
  is_active: boolean;
  sort_order: number;
  created_at?: string;
}

export interface Category {
  id: number;
  slug: string;
  name: string;
  gender: 'WOMEN' | 'MEN' | 'UNISEX';
  parent_id?: number;
  sort_order: number;
}

export interface ProductMedia {
  id: number;
  product_id: number;
  role: 'STUDIO_CUTOUT' | 'EDITORIAL_MODEL';
  file_path: string;
  alt_text: string;
  width: number;
  height: number;
  sort_order: number;
}

export interface ProductVariant {
  id: number;
  product_id: number;
  sku: string;
  size_label: string;
  color_label: string;
  material_label: string;
  price_override_idr?: number | null;
  stock_on_hand: number;
  stock_reserved: number;
  low_stock_threshold: number;
  created_at?: string;
}

export interface Product {
  id: number;
  sku_base: string;
  slug: string;
  name: string;
  category_id: number;
  category_slug?: string;
  category_name?: string;
  gender?: string;
  collection_id?: number | null;
  collection_slug?: string;
  collection_title?: string;
  price_idr: number;
  availability_status: string;
  publish_status: string;
  description: string;
  material_details: string;
  dimensions: string;
  care_instructions: string;
  media: ProductMedia[];
  variants?: ProductVariant[];
}

export interface OrderItem {
  id: number;
  order_id: number;
  product_variant_id: number;
  product_name_snapshot: string;
  sku_snapshot: string;
  size_snapshot: string;
  color_snapshot: string;
  unit_price_idr: number;
  quantity: number;
}

export interface Order {
  id: number;
  order_number: string;
  user_id: number;
  customer_email?: string;
  customer_name?: string;
  status: string;
  subtotal_idr: number;
  shipping_fee_idr: number;
  total_idr: number;
  shipping_snapshot: Address;
  payment_method: string;
  has_payment_proof: boolean;
  review_note: string;
  courier_name: string;
  tracking_number: string;
  created_at: string;
  updated_at: string;
  items: OrderItem[];
}

export interface LowStockItem {
  variant_id: number;
  product_id: number;
  product_name: string;
  sku: string;
  size_label: string;
  color_label: string;
  stock_on_hand: number;
  low_stock_threshold: number;
}

export interface DashboardMetrics {
  pending_payment_review_count: number;
  active_orders_count: number;
  verified_revenue_idr: number;
  total_products: number;
  total_clients: number;
  low_stock_variants: LowStockItem[];
}

export interface CustomerSummary {
  id: number;
  email: string;
  salutation: string;
  first_name: string;
  last_name: string;
  phone: string;
  order_count: number;
  verified_spend_idr: number;
  created_at: string;
}

export interface AuditLog {
  id: number;
  actor_user_id?: number;
  actor_email?: string;
  action: string;
  entity_type: string;
  entity_id: string;
  metadata_json: string;
  created_at: string;
}

export interface CheckoutPayload {
  address_id: number;
  courier_name: string;
  payment_method: string;
  items: { variant_id: number; quantity: number }[];
}

export function formatIDR(amount: number): string {
  const safe = Number.isFinite(amount) ? Math.round(amount) : 0;
  return 'Rp ' + safe.toString().replace(/\B(?=(\d{3})+(?!\d))/g, '.');
}

export class APIError extends Error {
  status: number;
  code: string;

  constructor(status: number, code: string, message: string) {
    super(message);
    this.status = status;
    this.code = code;
  }
}

async function fetchJSON<T>(url: string, init: RequestInit = {}): Promise<T> {
  const res = await fetch(url, {
    credentials: 'include',
    ...init
  });
  const text = await res.text();
  let parsed: Record<string, unknown> = {};
  if (text) {
    try {
      parsed = JSON.parse(text) as Record<string, unknown>;
    } catch {
      parsed = {};
    }
  }
  if (!res.ok) {
    throw new APIError(
      res.status,
      typeof parsed.code === 'string' ? parsed.code : 'REQUEST_FAILED',
      typeof parsed.error === 'string' ? parsed.error : `Request failed (${res.status})`
    );
  }
  return parsed as T;
}

export function apiGetCollections(): Promise<{ items: Collection[] }> {
  return fetchJSON('/api/collections');
}

export function apiGetCategories(gender = ''): Promise<{ items: Category[] }> {
  const params = gender ? `?gender=${encodeURIComponent(gender)}` : '';
  return fetchJSON(`/api/categories${params}`);
}

export interface ProductQuery {
  gender?: string;
  category?: string;
  collection?: string;
  status?: string;
  q?: string;
  min_price?: number;
  max_price?: number;
  sort?: string;
  limit?: number;
  offset?: number;
}

export function apiGetProducts(query: ProductQuery = {}): Promise<{ items: Product[]; total: number }> {
  const sp = new URLSearchParams();
  if (query.gender) sp.set('gender', query.gender);
  if (query.category) sp.set('category', query.category);
  if (query.collection) sp.set('collection', query.collection);
  if (query.status) sp.set('status', query.status);
  if (query.q) sp.set('q', query.q);
  if (query.min_price && query.min_price > 0) sp.set('min_price', String(query.min_price));
  if (query.max_price && query.max_price > 0) sp.set('max_price', String(query.max_price));
  if (query.sort && query.sort !== 'default') sp.set('sort', query.sort);
  if (query.limit) sp.set('limit', String(query.limit));
  if (query.offset) sp.set('offset', String(query.offset));
  const qs = sp.toString();
  return fetchJSON(`/api/products${qs ? `?${qs}` : ''}`);
}

export function apiGetProductBySlug(slug: string): Promise<{ product: Product }> {
  return fetchJSON(`/api/products/${encodeURIComponent(slug)}`);
}

export function apiGetMe(): Promise<{ authenticated: boolean; user?: User; csrf_token?: string }> {
  return fetchJSON('/api/auth/me');
}

export function apiLogin(email: string, password: string): Promise<{ user: User; csrf_token: string }> {
  return fetchJSON('/api/auth/login', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ email, password })
  });
}

export function apiRegister(payload: {
  email: string;
  password: string;
  salutation: string;
  first_name: string;
  last_name: string;
  phone: string;
}): Promise<{ user: User; csrf_token: string }> {
  return fetchJSON('/api/auth/register', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload)
  });
}

export function apiLogout(csrfToken: string): Promise<{ ok: boolean }> {
  return fetchJSON('/api/auth/logout', {
    method: 'POST',
    headers: { 'X-CSRF-Token': csrfToken }
  });
}

export function apiUpdateProfile(
  payload: { salutation: string; first_name: string; last_name: string; phone: string },
  csrfToken: string
): Promise<{ user: User }> {
  return fetchJSON('/api/account/profile', {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken },
    body: JSON.stringify(payload)
  });
}

export function apiUpdatePassword(
  currentPassword: string,
  newPassword: string,
  csrfToken: string
): Promise<{ ok: boolean }> {
  return fetchJSON('/api/account/password', {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken },
    body: JSON.stringify({ current_password: currentPassword, new_password: newPassword })
  });
}

export function apiListAddresses(): Promise<{ items: Address[] }> {
  return fetchJSON('/api/account/addresses');
}

export function apiCreateAddress(
  payload: Omit<Address, 'id' | 'user_id' | 'created_at'>,
  csrfToken: string
): Promise<{ address: Address }> {
  return fetchJSON('/api/account/addresses', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken },
    body: JSON.stringify(payload)
  });
}

export function apiUpdateAddress(
  id: number,
  payload: Omit<Address, 'id' | 'user_id' | 'created_at'>,
  csrfToken: string
): Promise<{ address: Address }> {
  return fetchJSON(`/api/account/addresses/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken },
    body: JSON.stringify(payload)
  });
}

export function apiDeleteAddress(id: number, csrfToken: string): Promise<{ ok: boolean }> {
  return fetchJSON(`/api/account/addresses/${id}`, {
    method: 'DELETE',
    headers: { 'X-CSRF-Token': csrfToken }
  });
}

export function apiGetWishlist(): Promise<{ items: Product[] }> {
  return fetchJSON('/api/account/wishlist');
}

export function apiAddWishlist(productId: number, csrfToken: string): Promise<{ ok: boolean }> {
  return fetchJSON(`/api/account/wishlist/${productId}`, {
    method: 'POST',
    headers: { 'X-CSRF-Token': csrfToken }
  });
}

export function apiRemoveWishlist(productId: number, csrfToken: string): Promise<{ ok: boolean }> {
  return fetchJSON(`/api/account/wishlist/${productId}`, {
    method: 'DELETE',
    headers: { 'X-CSRF-Token': csrfToken }
  });
}

export function apiCreateCheckout(payload: CheckoutPayload, csrfToken: string): Promise<{ order: Order }> {
  return fetchJSON('/api/checkout', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken },
    body: JSON.stringify(payload)
  });
}

export function apiListClientOrders(): Promise<{ items: Order[] }> {
  return fetchJSON('/api/account/orders');
}

export function apiGetClientOrder(orderNumber: string): Promise<{ order: Order }> {
  return fetchJSON(`/api/account/orders/${encodeURIComponent(orderNumber)}`);
}

export function apiUploadPaymentProof(
  orderNumber: string,
  file: File,
  csrfToken: string
): Promise<{ order: Order }> {
  const form = new FormData();
  form.append('proof', file);
  return fetchJSON(`/api/account/orders/${encodeURIComponent(orderNumber)}/payment-proof`, {
    method: 'POST',
    headers: { 'X-CSRF-Token': csrfToken },
    body: form
  });
}

export function apiAdminDashboard(): Promise<{ metrics: DashboardMetrics }> {
  return fetchJSON('/api/admin/dashboard');
}

export function apiAdminListOrders(status = ''): Promise<{ items: Order[] }> {
  const qs = status ? `?status=${encodeURIComponent(status)}` : '';
  return fetchJSON(`/api/admin/orders${qs}`);
}

export function apiAdminGetOrder(id: number): Promise<{ order: Order }> {
  return fetchJSON(`/api/admin/orders/${id}`);
}

export function apiAdminReviewPayment(
  id: number,
  action: 'APPROVE' | 'REJECT',
  note: string,
  csrfToken: string
): Promise<{ order: Order }> {
  return fetchJSON(`/api/admin/orders/${id}/review-payment`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken },
    body: JSON.stringify({ action, note })
  });
}

export function apiAdminUpdateOrderStatus(
  id: number,
  payload: { status: string; courier_name: string; tracking_number: string },
  csrfToken: string
): Promise<{ order: Order }> {
  return fetchJSON(`/api/admin/orders/${id}/status`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken },
    body: JSON.stringify(payload)
  });
}

export function apiAdminListProducts(query: { q?: string; status?: string } = {}): Promise<{ items: Product[]; total: number }> {
  const sp = new URLSearchParams();
  if (query.q) sp.set('q', query.q);
  if (query.status) sp.set('status', query.status);
  sp.set('limit', '100');
  return fetchJSON(`/api/admin/products?${sp.toString()}`);
}

export function apiAdminGetProduct(id: number): Promise<{ product: Product }> {
  return fetchJSON(`/api/admin/products/${id}`);
}

export function apiAdminCreateProduct(
  payload: {
    sku_base: string;
    slug: string;
    name: string;
    category_id: number;
    collection_id?: number | null;
    price_idr: number;
    availability_status: string;
    publish_status: string;
    description: string;
    material_details: string;
    dimensions: string;
    care_instructions: string;
  },
  csrfToken: string
): Promise<{ product: Product }> {
  return fetchJSON('/api/admin/products', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken },
    body: JSON.stringify(payload)
  });
}

export function apiAdminUpdateProduct(
  id: number,
  payload: {
    sku_base: string;
    slug: string;
    name: string;
    category_id: number;
    collection_id?: number | null;
    price_idr: number;
    availability_status: string;
    publish_status: string;
    description: string;
    material_details: string;
    dimensions: string;
    care_instructions: string;
  },
  csrfToken: string
): Promise<{ product: Product }> {
  return fetchJSON(`/api/admin/products/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken },
    body: JSON.stringify(payload)
  });
}

export function apiAdminDeleteProduct(id: number, csrfToken: string): Promise<{ ok: boolean }> {
  return fetchJSON(`/api/admin/products/${id}`, {
    method: 'DELETE',
    headers: { 'X-CSRF-Token': csrfToken }
  });
}

export function apiAdminCreateVariant(
  productId: number,
  payload: {
    sku: string;
    size_label: string;
    color_label: string;
    material_label: string;
    price_override_idr?: number | null;
    stock_on_hand: number;
    low_stock_threshold: number;
  },
  csrfToken: string
): Promise<{ variant: ProductVariant }> {
  return fetchJSON(`/api/admin/products/${productId}/variants`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken },
    body: JSON.stringify(payload)
  });
}

export function apiAdminUpdateVariant(
  variantId: number,
  payload: {
    sku: string;
    size_label: string;
    color_label: string;
    material_label: string;
    price_override_idr?: number | null;
    stock_on_hand: number;
    low_stock_threshold: number;
  },
  csrfToken: string
): Promise<{ variant: ProductVariant }> {
  return fetchJSON(`/api/admin/variants/${variantId}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken },
    body: JSON.stringify(payload)
  });
}

export function apiAdminDeleteVariant(variantId: number, csrfToken: string): Promise<{ ok: boolean }> {
  return fetchJSON(`/api/admin/variants/${variantId}`, {
    method: 'DELETE',
    headers: { 'X-CSRF-Token': csrfToken }
  });
}

export function apiAdminUploadProductMedia(
  productId: number,
  formData: FormData,
  csrfToken: string
): Promise<{ media: ProductMedia }> {
  return fetchJSON(`/api/admin/products/${productId}/media`, {
    method: 'POST',
    headers: { 'X-CSRF-Token': csrfToken },
    body: formData
  });
}

export function apiAdminUpdateProductMedia(
  mediaId: number,
  payload: { role: string; alt_text: string; sort_order: number },
  csrfToken: string
): Promise<{ media: ProductMedia }> {
  return fetchJSON(`/api/admin/media/${mediaId}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken },
    body: JSON.stringify(payload)
  });
}

export function apiAdminDeleteProductMedia(mediaId: number, csrfToken: string): Promise<{ ok: boolean }> {
  return fetchJSON(`/api/admin/media/${mediaId}`, {
    method: 'DELETE',
    headers: { 'X-CSRF-Token': csrfToken }
  });
}

export function apiAdminListCollections(): Promise<{ items: Collection[] }> {
  return fetchJSON('/api/admin/collections');
}

export function apiAdminCreateCollection(
  payload: Omit<Collection, 'id' | 'created_at'>,
  csrfToken: string
): Promise<{ collection: Collection }> {
  return fetchJSON('/api/admin/collections', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken },
    body: JSON.stringify(payload)
  });
}

export function apiAdminUpdateCollection(
  id: number,
  payload: Omit<Collection, 'id' | 'created_at'>,
  csrfToken: string
): Promise<{ collection: Collection }> {
  return fetchJSON(`/api/admin/collections/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken },
    body: JSON.stringify(payload)
  });
}

export function apiAdminDeleteCollection(id: number, csrfToken: string): Promise<{ ok: boolean }> {
  return fetchJSON(`/api/admin/collections/${id}`, {
    method: 'DELETE',
    headers: { 'X-CSRF-Token': csrfToken }
  });
}

export function apiAdminListCustomers(): Promise<{ items: CustomerSummary[] }> {
  return fetchJSON('/api/admin/customers');
}

export function apiAdminListAuditLogs(limit = 50): Promise<{ items: AuditLog[] }> {
  return fetchJSON(`/api/admin/audit-logs?limit=${limit}`);
}
