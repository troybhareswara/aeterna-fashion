import {
  apiAddWishlist,
  apiGetMe,
  apiGetWishlist,
  apiLogout,
  apiRemoveWishlist,
  type Product,
  type User
} from './api';

export type OverlayType =
  | 'none'
  | 'mega-women'
  | 'mega-men'
  | 'mobile-menu'
  | 'search'
  | 'filter'
  | 'wishlist'
  | 'bag';

export interface BagItem {
  variantId: number;
  productId: number;
  slug: string;
  name: string;
  sku: string;
  size: string;
  color: string;
  priceIdr: number;
  imageUrl: string;
  maxStock: number;
  quantity: number;
}

const BAG_STORAGE_KEY = 'aeterna_bag_v1';
const WISHLIST_STORAGE_KEY = 'aeterna_wishlist_v1';

class UIStore {
  activeOverlay = $state<OverlayType>('none');

  open(next: OverlayType) {
    this.activeOverlay = this.activeOverlay === next ? 'none' : next;
  }

  set(next: OverlayType) {
    this.activeOverlay = next;
  }

  close() {
    this.activeOverlay = 'none';
  }
}

class AuthStore {
  initialized = $state(false);
  loading = $state(false);
  user = $state<User | null>(null);
  csrfToken = $state('');

  async refresh() {
    this.loading = true;
    try {
      const res = await apiGetMe();
      if (res.authenticated && res.user) {
        this.user = res.user;
        this.csrfToken = res.csrf_token ?? '';
        await wishlistState.syncFromServer();
      } else {
        this.user = null;
        this.csrfToken = '';
      }
    } catch {
      this.user = null;
      this.csrfToken = '';
    } finally {
      this.loading = false;
      this.initialized = true;
    }
  }

  setSession(user: User, csrfToken: string) {
    this.user = user;
    this.csrfToken = csrfToken;
    this.initialized = true;
    void wishlistState.syncFromServer();
  }

  updateUser(user: User) {
    this.user = user;
  }

  async signOut() {
    if (this.csrfToken) {
      try {
        await apiLogout(this.csrfToken);
      } catch {
        // Clear local session state even if cookie already expired.
      }
    }
    this.user = null;
    this.csrfToken = '';
    wishlistState.loadLocal();
  }
}

class BagStore {
  items = $state<BagItem[]>([]);
  hydrated = $state(false);

  hydrate() {
    if (this.hydrated || typeof window === 'undefined') return;
    try {
      const raw = window.localStorage.getItem(BAG_STORAGE_KEY);
      if (raw) {
        const parsed = JSON.parse(raw);
        if (Array.isArray(parsed)) {
          this.items = parsed;
        }
      }
    } catch {
      this.items = [];
    }
    this.hydrated = true;
  }

  private persist() {
    if (typeof window === 'undefined') return;
    try {
      window.localStorage.setItem(BAG_STORAGE_KEY, JSON.stringify(this.items));
    } catch {
      // Ignore quota errors in private browsing.
    }
  }

  addItem(item: Omit<BagItem, 'quantity'>, qty = 1) {
    this.hydrate();
    const existing = this.items.find((x) => x.variantId === item.variantId);
    if (existing) {
      const nextQty = Math.min(item.maxStock, existing.quantity + qty);
      existing.quantity = Math.max(1, nextQty);
      this.items = [...this.items];
    } else {
      this.items = [...this.items, { ...item, quantity: Math.max(1, Math.min(item.maxStock, qty)) }];
    }
    this.persist();
  }

  updateQuantity(variantId: number, delta: number) {
    this.items = this.items
      .map((item) => {
        if (item.variantId !== variantId) return item;
        const next = Math.min(item.maxStock, item.quantity + delta);
        return { ...item, quantity: next };
      })
      .filter((item) => item.quantity > 0);
    this.persist();
  }

  remove(variantId: number) {
    this.items = this.items.filter((item) => item.variantId !== variantId);
    this.persist();
  }

  clear() {
    this.items = [];
    this.persist();
  }

  get totalCount(): number {
    return this.items.reduce((acc, item) => acc + item.quantity, 0);
  }

  get subtotalIdr(): number {
    return this.items.reduce((acc, item) => acc + item.priceIdr * item.quantity, 0);
  }
}

class WishlistStore {
  items = $state<Product[]>([]);
  hydrated = $state(false);

  loadLocal() {
    if (typeof window === 'undefined') return;
    try {
      const raw = window.localStorage.getItem(WISHLIST_STORAGE_KEY);
      if (raw) {
        const parsed = JSON.parse(raw);
        if (Array.isArray(parsed)) {
          this.items = parsed;
        }
      }
    } catch {
      this.items = [];
    }
    this.hydrated = true;
  }

  private persistLocal() {
    if (typeof window === 'undefined') return;
    try {
      window.localStorage.setItem(WISHLIST_STORAGE_KEY, JSON.stringify(this.items));
    } catch {
      // Ignore quota errors in private browsing.
    }
  }

  async syncFromServer() {
    if (!authState.user) {
      this.loadLocal();
      return;
    }
    try {
      const res = await apiGetWishlist();
      this.items = res.items;
      this.hydrated = true;
    } catch {
      this.loadLocal();
    }
  }

  has(productId: number): boolean {
    return this.items.some((p) => p.id === productId);
  }

  async toggle(product: Product) {
    const exists = this.has(product.id);
    if (exists) {
      this.items = this.items.filter((p) => p.id !== product.id);
      if (authState.user && authState.csrfToken) {
        try {
          await apiRemoveWishlist(product.id, authState.csrfToken);
        } catch {
          // Keep optimistic removal and reconcile on next refresh.
        }
      } else {
        this.persistLocal();
      }
      return;
    }

    this.items = [product, ...this.items];
    if (authState.user && authState.csrfToken) {
      try {
        await apiAddWishlist(product.id, authState.csrfToken);
      } catch {
        // Keep optimistic state if offline.
      }
    } else {
      this.persistLocal();
    }
  }

  get count(): number {
    return this.items.length;
  }
}

export const uiState = new UIStore();
export const authState = new AuthStore();
export const bagState = new BagStore();
export const wishlistState = new WishlistStore();
