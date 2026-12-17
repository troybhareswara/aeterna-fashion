<script lang="ts">
  import { onMount } from 'svelte';
  import AeternaWordmark from './AeternaWordmark.svelte';
  import { apiGetProducts, formatIDR, type Product } from '../lib/api';
  import { authState, bagState, uiState, wishlistState } from '../lib/stores.svelte';

  let { heroDark = false }: { heroDark?: boolean } = $props();

  let scrollY = $state(0);
  let headerHidden = $state(false);
  let lastScrollY = 0;

  let searchQuery = $state('');
  let searchLoading = $state(false);
  let searchError = $state('');
  let searchResults = $state<Product[]>([]);
  let searchTimer: ReturnType<typeof setTimeout> | null = null;

  const isOverlayOpen = $derived(uiState.activeOverlay !== 'none');
  const isMegaOpen = $derived(uiState.activeOverlay === 'mega-women' || uiState.activeOverlay === 'mega-men');
  const isDarkHeader = $derived(heroDark && scrollY <= 24 && !isOverlayOpen);

  const womenColumns = [
    {
      title: 'READY TO WEAR',
      links: [
        { label: "WOMEN'S AUTUMN 26", href: '/shop?collection=womens-autumn-26' },
        { label: 'JACKETS & TAILORING', href: '/shop?gender=WOMEN&category=women-ready-to-wear' },
        { label: 'VIEW ALL', href: '/shop?gender=WOMEN&category=women-ready-to-wear' }
      ]
    },
    {
      title: 'SHOES',
      links: [
        { label: 'PUMPS & SLINGBACKS', href: '/shop?gender=WOMEN&category=women-shoes' },
        { label: 'ONLINE EXCLUSIVE', href: '/shop?gender=WOMEN&status=ONLINE%20EXCLUSIVE' },
        { label: 'VIEW ALL', href: '/shop?gender=WOMEN&category=women-shoes' }
      ]
    },
    {
      title: 'HANDBAGS',
      links: [
        { label: 'NOCTURNE', href: '/shop?gender=WOMEN&q=NOCTURNE' },
        { label: 'SOLSTICE TOTE', href: '/shop?gender=WOMEN&q=SOLSTICE' },
        { label: 'VIEW ALL', href: '/shop?gender=WOMEN&category=women-handbags' }
      ]
    },
    {
      title: 'SMALL LEATHER GOODS',
      links: [
        { label: 'CARD CASES', href: '/shop?gender=WOMEN&category=women-small-leather-goods' },
        { label: 'LA MAISON ARCHIVE', href: '/shop?collection=la-maison-archive' },
        { label: 'VIEW ALL', href: '/shop?gender=WOMEN&category=women-small-leather-goods' }
      ]
    },
    {
      title: 'ACCESSORIES',
      links: [
        { label: 'ALL ACCESSORIES', href: '/shop?gender=WOMEN&category=women-accessories' },
        { label: 'PRE-ORDER PIECES', href: '/shop?gender=WOMEN&status=PRE-ORDER' }
      ]
    },
    {
      title: 'JEWELRY',
      links: [
        { label: 'ALL JEWELRY', href: '/shop?gender=WOMEN&category=women-jewelry' },
        { label: 'ALL WOMEN', href: '/shop?gender=WOMEN' }
      ]
    }
  ];

  const menColumns = [
    {
      title: 'READY TO WEAR',
      links: [
        { label: "MEN'S WINTER 26", href: '/shop?collection=mens-winter-26' },
        { label: 'COATS & OUTERWEAR', href: '/shop?gender=MEN&category=men-ready-to-wear' },
        { label: 'VIEW ALL', href: '/shop?gender=MEN&category=men-ready-to-wear' }
      ]
    },
    {
      title: 'SHOES',
      links: [
        { label: 'CHELSEA BOOTS', href: '/shop?gender=MEN&category=men-shoes' },
        { label: 'VIEW ALL', href: '/shop?gender=MEN&category=men-shoes' }
      ]
    },
    {
      title: 'BAGS',
      links: [
        { label: 'ALL MEN BAGS', href: '/shop?gender=MEN&category=men-handbags' }
      ]
    },
    {
      title: 'SMALL LEATHER GOODS',
      links: [
        { label: 'LEATHER ESSENTIALS', href: '/shop?gender=MEN&category=men-small-leather-goods' },
        { label: 'LA MAISON ARCHIVE', href: '/shop?collection=la-maison-archive' }
      ]
    },
    {
      title: 'ACCESSORIES',
      links: [
        { label: 'EYEWEAR', href: '/shop?gender=MEN&category=men-accessories' },
        { label: 'WAITLIST EDITIONS', href: '/shop?gender=MEN&status=JOIN%20THE%20WAITLIST' }
      ]
    },
    {
      title: 'JEWELRY',
      links: [
        { label: 'ALL JEWELRY', href: '/shop?gender=MEN&category=men-jewelry' },
        { label: 'ALL MEN', href: '/shop?gender=MEN' }
      ]
    }
  ];

  const activeMegaColumns = $derived(uiState.activeOverlay === 'mega-men' ? menColumns : womenColumns);

  onMount(() => {
    bagState.hydrate();
    wishlistState.loadLocal();
    void authState.refresh();

    const onScroll = () => {
      const y = window.scrollY;
      scrollY = y;
      if (uiState.activeOverlay !== 'none') {
        headerHidden = false;
      } else if (y > 120 && y > lastScrollY) {
        headerHidden = true;
      } else if (y < lastScrollY || y <= 40) {
        headerHidden = false;
      }
      lastScrollY = y;
    };

    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape' && uiState.activeOverlay !== 'none') {
        uiState.close();
      }
    };

    window.addEventListener('scroll', onScroll, { passive: true });
    window.addEventListener('keydown', onKeyDown);
    return () => {
      window.removeEventListener('scroll', onScroll);
      window.removeEventListener('keydown', onKeyDown);
    };
  });

  $effect(() => {
    if (typeof document === 'undefined') return;
    document.body.style.overflow = isOverlayOpen ? 'hidden' : '';
  });

  async function executeSearch(query: string) {
    const trimmed = query.trim();
    if (!trimmed) {
      searchResults = [];
      searchError = '';
      searchLoading = false;
      return;
    }
    searchLoading = true;
    searchError = '';
    try {
      const res = await apiGetProducts({ q: trimmed, limit: 12 });
      searchResults = res.items;
    } catch (err) {
      searchError = err instanceof Error ? err.message : 'Unable to reach catalog service';
      searchResults = [];
    } finally {
      searchLoading = false;
    }
  }

  function onSearchInput() {
    if (searchTimer) clearTimeout(searchTimer);
    searchTimer = setTimeout(() => {
      void executeSearch(searchQuery);
    }, 200);
  }
</script>

<header
  class="site-header"
  class:on-dark={isDarkHeader}
  class:solid={!isDarkHeader}
  class:hidden={headerHidden}
>
  <div class="header-inner">
    <div class="zone-left">
      <button
        type="button"
        class="mobile-menu-trigger"
        aria-label="Open navigation menu"
        aria-expanded={uiState.activeOverlay === 'mobile-menu'}
        onclick={() => uiState.open('mobile-menu')}
      >
        <svg width="16" height="12" viewBox="0 0 16 12" fill="none" stroke="currentColor" stroke-width="1.2" aria-hidden="true">
          <line x1="0" y1="2" x2="16" y2="2" />
          <line x1="0" y1="10" x2="16" y2="10" />
        </svg>
        <span>MENU</span>
      </button>

      <nav class="desktop-nav" aria-label="Primary navigation">
        <button
          type="button"
          class="nav-item"
          class:dimmed={uiState.activeOverlay === 'mega-women'}
          aria-expanded={uiState.activeOverlay === 'mega-women'}
          onclick={() => uiState.open('mega-women')}
        >
          WOMEN
        </button>
        <button
          type="button"
          class="nav-item"
          class:dimmed={uiState.activeOverlay === 'mega-men'}
          aria-expanded={uiState.activeOverlay === 'mega-men'}
          onclick={() => uiState.open('mega-men')}
        >
          MEN
        </button>
        <a href="/shop?collection=womens-autumn-26" class="nav-item">AUTUMN 26</a>
        <a href="/shop?collection=la-maison-archive" class="nav-item archive-link">
          <span class="square-glyph" aria-hidden="true"></span>
          ARCHIVE
        </a>
      </nav>
    </div>

    <div class="zone-center">
      <a href="/" class="brand-link" aria-label="AETERNA Home">
        <AeternaWordmark height={16} />
      </a>
    </div>

    <div class="zone-right">
      <nav class="secondary-nav" aria-label="Client links">
        <a href="/shop" class="nav-item">CATALOG</a>
        <a href="/maison" class="nav-item">LA MAISON</a>
        {#if authState.user?.role === 'ADMIN'}
          <a href="/admin" class="nav-item">ADMIN</a>
        {/if}
        <a href="/account" class="nav-item">{authState.user ? 'ACCOUNT' : 'LOGIN'}</a>
      </nav>

      <div class="utility-actions">
        <button
          type="button"
          class="icon-btn"
          aria-label="Open catalog search"
          aria-expanded={uiState.activeOverlay === 'search'}
          onclick={() => uiState.open('search')}
        >
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.3" aria-hidden="true">
            <circle cx="11" cy="11" r="7.5" />
            <line x1="16.8" y1="16.8" x2="21.5" y2="21.5" />
          </svg>
        </button>

        <button
          type="button"
          class="icon-btn"
          aria-label={`Open wishlist (${wishlistState.count} items)`}
          aria-expanded={uiState.activeOverlay === 'wishlist'}
          onclick={() => uiState.open('wishlist')}
        >
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.3" aria-hidden="true">
            <path d="M12 20.6l-1.45-1.32C5.4 14.66 2 11.58 2 7.8 2 4.72 4.42 2.3 7.5 2.3c1.74 0 3.41.81 4.5 2.09A5.99 5.99 0 0 1 16.5 2.3C19.58 2.3 22 4.72 22 7.8c0 3.78-3.4 6.86-8.55 11.48L12 20.6z" />
          </svg>
          {#if wishlistState.count > 0}
            <span class="count-num">{wishlistState.count}</span>
          {/if}
        </button>

        <button
          type="button"
          class="icon-btn"
          aria-label={`Open shopping bag (${bagState.totalCount} items)`}
          aria-expanded={uiState.activeOverlay === 'bag'}
          onclick={() => uiState.open('bag')}
        >
          <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.3" aria-hidden="true">
            <rect x="4" y="7.5" width="16" height="14" />
            <path d="M8.5 7.5V6a3.5 3.5 0 0 1 7 0v1.5" />
          </svg>
          {#if bagState.totalCount > 0}
            <span class="count-num">{bagState.totalCount}</span>
          {/if}
        </button>
      </div>
    </div>
  </div>
</header>

{#if isOverlayOpen}
  <button
    type="button"
    class="viewport-scrim"
    class:scrim-light={uiState.activeOverlay === 'wishlist' || uiState.activeOverlay === 'bag'}
    aria-label="Close active panel"
    onclick={() => uiState.close()}
  ></button>
{/if}

{#if isMegaOpen}
  <div
    class="mega-menu ysl-glass-panel"
    role="dialog"
    aria-label={uiState.activeOverlay === 'mega-men' ? 'Men catalog navigation' : 'Women catalog navigation'}
  >
    <div class="mega-grid">
      {#each activeMegaColumns as col}
        <div class="mega-col">
          <p class="mega-heading">{col.title}</p>
          <ul class="mega-list">
            {#each col.links as link}
              <li>
                <a href={link.href} class="mega-link" onclick={() => uiState.close()}>
                  {link.label}
                </a>
              </li>
            {/each}
          </ul>
        </div>
      {/each}
    </div>
  </div>
{/if}

{#if uiState.activeOverlay === 'mobile-menu'}
  <div class="drawer drawer-full ysl-glass-panel" role="dialog" aria-modal="true" aria-label="Mobile navigation">
    <div class="drawer-header">
      <span class="drawer-title">NAVIGATION</span>
      <button type="button" class="drawer-close" aria-label="Close navigation menu" onclick={() => uiState.close()}>
        <svg width="14" height="14" viewBox="0 0 14 14" stroke="currentColor" stroke-width="1.2" aria-hidden="true">
          <line x1="1" y1="1" x2="13" y2="13" />
          <line x1="13" y1="1" x2="1" y2="13" />
        </svg>
      </button>
    </div>
    <nav class="mobile-sheet-nav" aria-label="Mobile menu links">
      <a href="/shop?gender=WOMEN" class="sheet-link" onclick={() => uiState.close()}>WOMEN</a>
      <a href="/shop?gender=MEN" class="sheet-link" onclick={() => uiState.close()}>MEN</a>
      <a href="/shop?collection=womens-autumn-26" class="sheet-link" onclick={() => uiState.close()}>WOMEN'S AUTUMN 26</a>
      <a href="/shop?collection=mens-winter-26" class="sheet-link" onclick={() => uiState.close()}>MEN'S WINTER 26</a>
      <a href="/shop?collection=la-maison-archive" class="sheet-link" onclick={() => uiState.close()}>LA MAISON ARCHIVE</a>
      <a href="/shop" class="sheet-link" onclick={() => uiState.close()}>ALL CATALOG</a>
      <a href="/maison" class="sheet-link" onclick={() => uiState.close()}>LA MAISON</a>
      {#if authState.user?.role === 'ADMIN'}
        <a href="/admin" class="sheet-link" onclick={() => uiState.close()}>ADMIN WORKSPACE</a>
      {/if}
      <a href="/account" class="sheet-link" onclick={() => uiState.close()}>{authState.user ? 'CLIENT ACCOUNT' : 'LOGIN / REGISTER'}</a>
    </nav>
  </div>
{/if}

{#if uiState.activeOverlay === 'search'}
  <div class="drawer drawer-half ysl-glass-panel" role="dialog" aria-modal="true" aria-label="Search catalog">
    <div class="drawer-header">
      <span class="drawer-title">SEARCH</span>
      <button type="button" class="drawer-close" aria-label="Close search drawer" onclick={() => uiState.close()}>
        <svg width="14" height="14" viewBox="0 0 14 14" stroke="currentColor" stroke-width="1.2" aria-hidden="true">
          <line x1="1" y1="1" x2="13" y2="13" />
          <line x1="13" y1="1" x2="1" y2="13" />
        </svg>
      </button>
    </div>

    <div class="drawer-body">
      <div class="ysl-field search-field">
        <label for="aeterna-search-input" class="ysl-label">SEARCH CATALOG</label>
        <div class="search-input-row">
          <input
            id="aeterna-search-input"
            type="search"
            class="ysl-input-underline"
            placeholder="SEARCH BY PIECE, MATERIAL, OR SKU"
            bind:value={searchQuery}
            oninput={onSearchInput}
          />
          {#if searchQuery}
            <button
              type="button"
              class="text-action"
              onclick={() => {
                searchQuery = '';
                searchResults = [];
                searchError = '';
              }}
            >
              CLEAR
            </button>
          {/if}
        </div>
      </div>

      {#if searchLoading}
        <div class="ysl-state-box">
          <p class="ysl-state-title">SEARCHING CATALOG...</p>
        </div>
      {:else if searchError}
        <div class="ysl-state-box">
          <p class="ysl-state-title">SEARCH UNAVAILABLE</p>
          <p class="ysl-state-copy">{searchError}</p>
          <button type="button" class="ysl-btn-secondary" onclick={() => void executeSearch(searchQuery)}>RETRY</button>
        </div>
      {:else if searchQuery.trim() && searchResults.length === 0}
        <div class="ysl-state-box">
          <p class="ysl-state-title">NO PIECES FOUND</p>
          <p class="ysl-state-copy">NO CATALOG ITEMS MATCH "{searchQuery.trim().toUpperCase()}".</p>
          <a href="/shop" class="ysl-btn-primary" onclick={() => uiState.close()}>VIEW FULL CATALOG</a>
        </div>
      {:else if searchResults.length > 0}
        <div class="search-results-grid">
          {#each searchResults as item}
            <a href={`/product?slug=${encodeURIComponent(item.slug)}`} class="search-card" onclick={() => uiState.close()}>
              <div class="search-thumb">
                {#if item.media[0]}
                  <img
                    src={item.media[0].file_path}
                    alt={item.media[0].alt_text || item.name}
                    width="800"
                    height="1000"
                    loading="lazy"
                  />
                {/if}
              </div>
              <span class="search-name">{item.name}</span>
              <span class="search-price ysl-price">{formatIDR(item.price_idr)}</span>
            </a>
          {/each}
        </div>
      {:else}
        <div class="quick-links">
          <p class="ysl-label">CURATED COLLECTIONS</p>
          <a href="/shop?collection=womens-autumn-26" class="quick-link" onclick={() => uiState.close()}>WOMEN'S AUTUMN 26 &gt;</a>
          <a href="/shop?collection=mens-winter-26" class="quick-link" onclick={() => uiState.close()}>MEN'S WINTER 26 &gt;</a>
          <a href="/shop?gender=WOMEN&category=women-handbags" class="quick-link" onclick={() => uiState.close()}>WOMEN HANDBAGS &gt;</a>
          <a href="/shop?collection=la-maison-archive" class="quick-link" onclick={() => uiState.close()}>LA MAISON ARCHIVE &gt;</a>
        </div>
      {/if}
    </div>
  </div>
{/if}

{#if uiState.activeOverlay === 'wishlist'}
  <div class="drawer drawer-third ysl-glass-panel" role="dialog" aria-modal="true" aria-label="Saved wishlist">
    <div class="drawer-header">
      <span class="drawer-title">WISHLIST ({wishlistState.count})</span>
      <button type="button" class="drawer-close" aria-label="Close wishlist drawer" onclick={() => uiState.close()}>
        <svg width="14" height="14" viewBox="0 0 14 14" stroke="currentColor" stroke-width="1.2" aria-hidden="true">
          <line x1="1" y1="1" x2="13" y2="13" />
          <line x1="13" y1="1" x2="1" y2="13" />
        </svg>
      </button>
    </div>

    <div class="drawer-body">
      {#if wishlistState.items.length === 0}
        <div class="ysl-state-box">
          <p class="ysl-state-title">YOUR WISHLIST IS EMPTY</p>
          <p class="ysl-state-copy">SAVE PIECES FROM THE CATALOG TO ACCESS THEM ACROSS VISITS.</p>
          <a href="/shop" class="ysl-btn-primary" onclick={() => uiState.close()}>BROWSE CATALOG</a>
        </div>
      {:else}
        <ul class="line-items">
          {#each wishlistState.items as item}
            <li class="line-item">
              <a href={`/product?slug=${encodeURIComponent(item.slug)}`} class="line-thumb" onclick={() => uiState.close()}>
                {#if item.media[0]}
                  <img src={item.media[0].file_path} alt={item.name} width="800" height="1000" loading="lazy" />
                {/if}
              </a>
              <div class="line-info">
                <a href={`/product?slug=${encodeURIComponent(item.slug)}`} class="line-name" onclick={() => uiState.close()}>{item.name}</a>
                <p class="line-price ysl-price">{formatIDR(item.price_idr)}</p>
                <div class="line-actions">
                  <a href={`/product?slug=${encodeURIComponent(item.slug)}`} class="text-action" onclick={() => uiState.close()}>VIEW</a>
                  <button type="button" class="text-action" onclick={() => void wishlistState.toggle(item)}>REMOVE</button>
                </div>
              </div>
            </li>
          {/each}
        </ul>
      {/if}
    </div>
  </div>
{/if}

{#if uiState.activeOverlay === 'bag'}
  <div class="drawer drawer-third ysl-glass-panel" role="dialog" aria-modal="true" aria-label="Shopping bag">
    <div class="drawer-header">
      <span class="drawer-title">SHOPPING BAG ({bagState.totalCount})</span>
      <button type="button" class="drawer-close" aria-label="Close shopping bag" onclick={() => uiState.close()}>
        <svg width="14" height="14" viewBox="0 0 14 14" stroke="currentColor" stroke-width="1.2" aria-hidden="true">
          <line x1="1" y1="1" x2="13" y2="13" />
          <line x1="13" y1="1" x2="1" y2="13" />
        </svg>
      </button>
    </div>

    <div class="drawer-body">
      {#if bagState.items.length === 0}
        <div class="ysl-state-box">
          <p class="ysl-state-title">YOUR SHOPPING BAG IS EMPTY</p>
          <p class="ysl-state-copy">SELECT A SIZE AND ADD PIECES FROM THE CATALOG TO BEGIN AN ORDER.</p>
          <a href="/shop" class="ysl-btn-primary" onclick={() => uiState.close()}>BROWSE CATALOG</a>
        </div>
      {:else}
        <ul class="line-items">
          {#each bagState.items as item}
            <li class="line-item">
              <a href={`/product?slug=${encodeURIComponent(item.slug)}`} class="line-thumb" onclick={() => uiState.close()}>
                <img src={item.imageUrl} alt={item.name} width="800" height="1000" loading="lazy" />
              </a>
              <div class="line-info">
                <a href={`/product?slug=${encodeURIComponent(item.slug)}`} class="line-name" onclick={() => uiState.close()}>{item.name}</a>
                <p class="line-meta">{item.color} / {item.size}</p>
                <p class="line-price ysl-price">{formatIDR(item.priceIdr)}</p>
                <div class="qty-row">
                  <button
                    type="button"
                    class="qty-btn"
                    aria-label={`Decrease quantity of ${item.name}`}
                    onclick={() => bagState.updateQuantity(item.variantId, -1)}
                  >
                    -
                  </button>
                  <span class="qty-val ysl-price">{item.quantity}</span>
                  <button
                    type="button"
                    class="qty-btn"
                    aria-label={`Increase quantity of ${item.name}`}
                    disabled={item.quantity >= item.maxStock}
                    onclick={() => bagState.updateQuantity(item.variantId, 1)}
                  >
                    +
                  </button>
                  <button type="button" class="text-action" onclick={() => bagState.remove(item.variantId)}>REMOVE</button>
                </div>
              </div>
            </li>
          {/each}
        </ul>
      {/if}
    </div>

    {#if bagState.items.length > 0}
      <div class="drawer-footer">
        <div class="summary-row">
          <span>SUBTOTAL</span>
          <span class="ysl-price">{formatIDR(bagState.subtotalIdr)}</span>
        </div>
        <p class="shipping-note">
          {bagState.subtotalIdr >= 10000000
            ? 'COMPLIMENTARY INDONESIA COURIER DELIVERY APPLIED.'
            : 'STANDARD DELIVERY Rp 150.000 (COMPLIMENTARY ABOVE Rp 10.000.000).'}
        </p>
        <a href="/checkout" class="ysl-btn-primary full-width" onclick={() => uiState.close()}>
          PROCEED TO CHECKOUT
        </a>
      </div>
    {/if}
  </div>
{/if}

<style>
  .site-header {
    position: fixed;
    top: 0;
    left: 0;
    width: 100%;
    height: var(--ysl-header-height-mobile);
    z-index: 500;
    transition: transform var(--ysl-duration) var(--ysl-ease), background var(--ysl-duration) var(--ysl-ease), color var(--ysl-duration) var(--ysl-ease);
  }

  .site-header.on-dark {
    background: transparent;
    color: var(--ysl-ink-inverse);
  }

  .site-header.solid {
    background: var(--ysl-canvas);
    color: var(--ysl-ink-primary);
    border-bottom: 1px solid var(--ysl-border-subtle);
  }

  .site-header.hidden {
    transform: translateY(-100%);
  }

  .header-inner {
    height: 100%;
    padding: 0 8px;
    display: grid;
    grid-template-columns: auto 1fr auto;
    align-items: center;
    gap: 4px;
  }

  .zone-left,
  .zone-right {
    display: flex;
    align-items: center;
    min-width: 0;
  }

  .zone-right {
    justify-content: flex-end;
    gap: 4px;
  }

  .zone-center {
    display: flex;
    justify-content: center;
  }

  .brand-link {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    min-height: 44px;
    padding: 0 4px;
  }

  .brand-link :global(.aeterna-wordmark) {
    height: 11px;
    width: auto;
  }

  .mobile-menu-trigger {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    min-height: 44px;
    padding: 0 8px;
    background: transparent;
    border: none;
    font-size: 11px;
    font-weight: 500;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  .desktop-nav,
  .secondary-nav {
    display: none;
    align-items: center;
    gap: 20px;
  }

  .nav-item {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    min-height: 44px;
    padding: 0 2px;
    background: transparent;
    border: none;
    font-size: 11px;
    font-weight: 400;
    line-height: 1.5;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    white-space: nowrap;
  }

  .nav-item.dimmed {
    color: var(--ysl-ink-secondary);
  }

  .square-glyph {
    width: 6px;
    height: 6px;
    background: currentColor;
    display: inline-block;
  }

  .utility-actions {
    display: inline-flex;
    align-items: center;
    gap: 2px;
  }

  .icon-btn {
    position: relative;
    min-width: 44px;
    height: 44px;
    padding: 0 6px;
    background: transparent;
    border: none;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 4px;
  }

  .count-num {
    font-size: 10px;
    font-weight: 700;
    letter-spacing: 0.04em;
    font-variant-numeric: tabular-nums;
  }

  .viewport-scrim {
    position: fixed;
    inset: 0;
    z-index: 900;
    border: none;
    padding: 0;
    background: var(--ysl-scrim-dark);
  }

  .viewport-scrim.scrim-light {
    background: var(--ysl-scrim-light);
  }

  .mega-menu {
    position: fixed;
    top: var(--ysl-header-height-desktop);
    left: 0;
    width: 100vw;
    z-index: 1000;
    padding: 40px 32px 56px;
    border-top: 1px solid var(--ysl-border-subtle);
  }

  .mega-grid {
    max-width: 1376px;
    margin: 0 auto;
    display: grid;
    grid-template-columns: repeat(6, 1fr);
    gap: 24px;
  }

  .mega-heading {
    margin: 0 0 16px;
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: var(--ysl-ink-primary);
  }

  .mega-list {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .mega-link {
    display: inline-flex;
    align-items: center;
    min-height: 36px;
    font-size: 11px;
    font-weight: 400;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    color: var(--ysl-ink-primary);
  }

  .mega-link:hover {
    color: var(--ysl-ink-secondary-on-stone);
  }

  .drawer {
    position: fixed;
    top: 0;
    right: 0;
    bottom: 0;
    z-index: 1000;
    width: 100vw;
    display: flex;
    flex-direction: column;
    color: var(--ysl-ink-primary);
  }

  .drawer-header {
    height: var(--ysl-header-height-mobile);
    padding: 0 16px 0 24px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-bottom: 1px solid var(--ysl-border-subtle);
    flex-shrink: 0;
  }

  .drawer-title {
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  .drawer-close {
    width: 44px;
    height: 44px;
    border: none;
    background: transparent;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }

  .drawer-body {
    flex: 1;
    overflow-y: auto;
    padding: 24px;
  }

  .drawer-footer {
    padding: 24px;
    border-top: 1px solid var(--ysl-border-subtle);
    display: flex;
    flex-direction: column;
    gap: 12px;
    background: var(--ysl-canvas);
  }

  .mobile-sheet-nav {
    padding: 16px 24px;
    display: flex;
    flex-direction: column;
  }

  .sheet-link {
    min-height: 48px;
    display: flex;
    align-items: center;
    font-size: 12px;
    font-weight: 500;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    border-bottom: 1px solid var(--ysl-border-subtle);
  }

  .search-input-row {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .text-action {
    min-height: 44px;
    padding: 0 8px;
    border: none;
    background: transparent;
    font-size: 10px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    display: inline-flex;
    align-items: center;
  }

  .quick-links {
    margin-top: 32px;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .quick-link {
    min-height: 44px;
    display: inline-flex;
    align-items: center;
    font-size: 11px;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }

  .search-results-grid {
    margin-top: 24px;
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 16px 4px;
  }

  .search-card {
    display: flex;
    flex-direction: column;
    gap: 6px;
    min-width: 0;
  }

  .search-thumb {
    aspect-ratio: 4 / 5;
    background: var(--ysl-surface-product);
  }

  .search-thumb img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .search-name,
  .search-price {
    font-size: 10px;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }

  .line-items {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 20px;
  }

  .line-item {
    display: grid;
    grid-template-columns: 80px 1fr;
    gap: 16px;
    align-items: start;
  }

  .line-thumb {
    aspect-ratio: 4 / 5;
    background: var(--ysl-surface-product);
    display: block;
  }

  .line-thumb img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .line-info {
    display: flex;
    flex-direction: column;
    gap: 4px;
    min-width: 0;
  }

  .line-name {
    font-size: 11px;
    font-weight: 500;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }

  .line-meta {
    margin: 0;
    font-size: 10px;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    color: var(--ysl-ink-secondary-on-stone);
  }

  .line-price {
    margin: 2px 0 0;
    font-size: 11px;
    letter-spacing: 0.04em;
  }

  .line-actions,
  .qty-row {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-top: 6px;
  }

  .qty-btn {
    width: 44px;
    height: 44px;
    border: 1px solid var(--ysl-border-strong);
    background: var(--ysl-canvas);
    font-size: 13px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }

  .qty-val {
    min-width: 24px;
    text-align: center;
    font-size: 11px;
  }

  .summary-row {
    display: flex;
    justify-content: space-between;
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  .shipping-note {
    margin: 0;
    font-size: 10px;
    line-height: 1.5;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    color: var(--ysl-ink-secondary);
  }

  .full-width {
    width: 100%;
  }

  @media (min-width: 720px) {
    .site-header {
      height: var(--ysl-header-height-tablet);
    }

    .header-inner {
      padding: 0 24px;
      grid-template-columns: 1fr auto 1fr;
    }

    .brand-link :global(.aeterna-wordmark) {
      height: 16px;
    }

    .drawer-half {
      width: min(75vw, 720px);
    }

    .drawer-third {
      width: min(65vw, 480px);
    }

    .search-results-grid {
      grid-template-columns: repeat(3, 1fr);
    }
  }

  @media (min-width: 1200px) {
    .site-header {
      height: var(--ysl-header-height-desktop);
    }

    .header-inner {
      padding: 0 32px;
    }

    .mobile-menu-trigger {
      display: none;
    }

    .desktop-nav,
    .secondary-nav {
      display: flex;
    }

    .zone-right {
      gap: 20px;
    }

    .drawer-header {
      height: var(--ysl-header-height-desktop);
    }

    .drawer-half {
      width: 50vw;
      max-width: 720px;
    }

    .drawer-third {
      width: 33.333vw;
      max-width: 480px;
    }
  }
</style>
