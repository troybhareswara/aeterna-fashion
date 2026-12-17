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

export interface Collection {
  id: number;
  slug: string;
  title: string;
  season_code: string;
  hero_media_url: string;
  cta_label: string;
  is_active: boolean;
  sort_order: number;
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
  price_override_idr?: number;
  stock_on_hand: number;
  stock_reserved: number;
  low_stock_threshold: number;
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
  collection_id?: number;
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
