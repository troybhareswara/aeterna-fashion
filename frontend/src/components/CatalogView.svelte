<script lang="ts">
  import { onMount } from 'svelte';
  import ProductCard from './ProductCard.svelte';
  import { apiGetProducts, type Product } from '../lib/api';
  import { uiState } from '../lib/stores.svelte';

  let gender = $state('');
  let category = $state('');
  let collection = $state('');
  let status = $state('');
  let queryText = $state('');
  let sortBy = $state('default');
  let maxPrice = $state(0);

  // Draft values edited inside the Filter Drawer before pressing APPLY.
  let draftGender = $state('');
  let draftStatus = $state('');
  let draftSort = $state('default');
  let draftMaxPrice = $state(0);

  let denseGrid = $state(false);
  let items = $state<Product[]>([]);
  let total = $state(0);
  let loading = $state(true);
  let errorMsg = $state('');

  const pageTitle = $derived.by(() => {
    if (collection === 'womens-autumn-26') return "WOMEN'S AUTUMN 26";
    if (collection === 'mens-winter-26') return "MEN'S WINTER 26";
    if (collection === 'la-maison-archive') return 'LA MAISON ARCHIVE';
    if (category) return category.replace(/-/g, ' ').toUpperCase();
    if (gender === 'WOMEN') return 'WOMEN COLLECTION';
    if (gender === 'MEN') return 'MEN COLLECTION';
    return 'ALL COLLECTIONS';
  });

  const hasActiveFilters = $derived(
    Boolean(gender || category || collection || status || queryText || sortBy !== 'default' || maxPrice > 0)
  );

  const quickTabs = [
    { label: 'ALL', gender: '', category: '' },
    { label: 'WOMEN', gender: 'WOMEN', category: '' },
    { label: 'MEN', gender: 'MEN', category: '' },
    { label: 'HANDBAGS', gender: 'WOMEN', category: 'women-handbags' },
    { label: 'READY TO WEAR', gender: 'WOMEN', category: 'women-ready-to-wear' },
    { label: 'SHOES', gender: '', category: 'women-shoes' },
    { label: 'SMALL LEATHER', gender: 'WOMEN', category: 'women-small-leather-goods' }
  ];

  function readParamsFromURL() {
    if (typeof window === 'undefined') return;
    const sp = new URLSearchParams(window.location.search);
    gender = sp.get('gender') ?? '';
    category = sp.get('category') ?? '';
    collection = sp.get('collection') ?? '';
    status = sp.get('status') ?? '';
    queryText = sp.get('q') ?? '';
    sortBy = sp.get('sort') ?? 'default';
    maxPrice = Number(sp.get('max_price') ?? 0) || 0;
  }

  function syncURL() {
    if (typeof window === 'undefined') return;
    const sp = new URLSearchParams();
    if (gender) sp.set('gender', gender);
    if (category) sp.set('category', category);
    if (collection) sp.set('collection', collection);
    if (status) sp.set('status', status);
    if (queryText) sp.set('q', queryText);
    if (sortBy && sortBy !== 'default') sp.set('sort', sortBy);
    if (maxPrice > 0) sp.set('max_price', String(maxPrice));
    const qs = sp.toString();
    const nextUrl = qs ? `/shop?${qs}` : '/shop';
    window.history.replaceState({}, '', nextUrl);
  }

  async function loadProducts() {
    loading = true;
    errorMsg = '';
    try {
      const res = await apiGetProducts({
        gender,
        category,
        collection,
        status,
        q: queryText,
        sort: sortBy,
        max_price: maxPrice,
        limit: 48
      });
      items = res.items;
      total = res.total;
    } catch (err) {
      errorMsg = err instanceof Error ? err.message : 'Unable to reach catalog service';
      items = [];
      total = 0;
    } finally {
      loading = false;
    }
  }

  function selectQuickTab(tabGender: string, tabCategory: string) {
    gender = tabGender;
    category = tabCategory;
    collection = '';
    syncURL();
    void loadProducts();
  }

  function openFilterDrawer() {
    draftGender = gender;
    draftStatus = status;
    draftSort = sortBy;
    draftMaxPrice = maxPrice;
    uiState.set('filter');
  }

  function applyFilters() {
    gender = draftGender;
    status = draftStatus;
    sortBy = draftSort;
    maxPrice = draftMaxPrice;
    uiState.close();
    syncURL();
    void loadProducts();
  }

  function resetAllFilters() {
    gender = '';
    category = '';
    collection = '';
    status = '';
    queryText = '';
    sortBy = 'default';
    maxPrice = 0;
    draftGender = '';
    draftStatus = '';
    draftSort = 'default';
    draftMaxPrice = 0;
    uiState.close();
    syncURL();
    void loadProducts();
  }

  onMount(() => {
    readParamsFromURL();
    void loadProducts();
  });
</script>

<section class="catalog-head">
  <h1 class="catalog-title">{pageTitle}</h1>
  <div class="quick-strip" role="navigation" aria-label="Quick categories">
    {#each quickTabs as tab}
      <button
        type="button"
        class="quick-tab"
        class:active={gender === tab.gender && category === tab.category && !collection}
        onclick={() => selectQuickTab(tab.gender, tab.category)}
      >
        {tab.label}
      </button>
    {/each}
  </div>
</section>

<div class="utility-bar ysl-glass-panel">
  <span class="piece-count ysl-price">{loading ? 'LOADING...' : `${total} PIECES`}</span>
  <div class="utility-controls">
    <button
      type="button"
      class="utility-btn"
      aria-pressed={denseGrid}
      onclick={() => (denseGrid = !denseGrid)}
    >
      {denseGrid ? 'VIEW BY 3' : 'VIEW BY 6'}
    </button>
    <button
      type="button"
      class="utility-btn"
      aria-expanded={uiState.activeOverlay === 'filter'}
      onclick={openFilterDrawer}
    >
      FILTER
      <svg width="10" height="6" viewBox="0 0 10 6" fill="none" stroke="currentColor" stroke-width="1" aria-hidden="true">
        <path d="M1 1l4 4 4-4" />
      </svg>
    </button>
  </div>
</div>

{#if loading}
  <div class="ysl-state-box">
    <p class="ysl-state-title">LOADING COLLECTION...</p>
  </div>
{:else if errorMsg}
  <div class="ysl-state-box">
    <p class="ysl-state-title">UNABLE TO LOAD CATALOG</p>
    <p class="ysl-state-copy">{errorMsg}</p>
    <button type="button" class="ysl-btn-secondary" onclick={() => void loadProducts()}>RETRY</button>
  </div>
{:else if items.length === 0}
  <div class="ysl-state-box">
    <p class="ysl-state-title">NO PIECES MATCH YOUR SELECTION</p>
    <p class="ysl-state-copy">CLEAR ACTIVE FILTERS TO VIEW ALL PUBLISHED AETERNA PIECES.</p>
    <button type="button" class="ysl-btn-primary" onclick={resetAllFilters}>RESET FILTERS</button>
  </div>
{:else}
  <div class="plp-grid" class:dense={denseGrid}>
    {#each items as product (product.id)}
      <ProductCard {product} />
    {/each}
  </div>
{/if}

{#if uiState.activeOverlay === 'filter'}
  <div class="filter-drawer ysl-glass-panel" role="dialog" aria-modal="true" aria-label="Filter catalog">
    <div class="filter-header">
      <span class="filter-title">FILTERS</span>
      <button type="button" class="filter-close" aria-label="Close filter drawer" onclick={() => uiState.close()}>
        <svg width="14" height="14" viewBox="0 0 14 14" stroke="currentColor" stroke-width="1.2" aria-hidden="true">
          <line x1="1" y1="1" x2="13" y2="13" />
          <line x1="13" y1="1" x2="1" y2="13" />
        </svg>
      </button>
    </div>

    <div class="filter-body">
      <fieldset class="filter-group">
        <legend class="filter-legend">SORT BY</legend>
        <label class="ysl-radio-row">
          <input type="radio" class="ysl-radio" name="sort" value="default" bind:group={draftSort} />
          SORT BY DEFAULT
        </label>
        <label class="ysl-radio-row">
          <input type="radio" class="ysl-radio" name="sort" value="price_asc" bind:group={draftSort} />
          PRICE LOW TO HIGH
        </label>
        <label class="ysl-radio-row">
          <input type="radio" class="ysl-radio" name="sort" value="price_desc" bind:group={draftSort} />
          PRICE HIGH TO LOW
        </label>
        <label class="ysl-radio-row">
          <input type="radio" class="ysl-radio" name="sort" value="newest" bind:group={draftSort} />
          NEWEST ARRIVALS
        </label>
      </fieldset>

      <fieldset class="filter-group">
        <legend class="filter-legend">GENDER</legend>
        <label class="ysl-radio-row">
          <input type="radio" class="ysl-radio" name="gender" value="" bind:group={draftGender} />
          ALL
        </label>
        <label class="ysl-radio-row">
          <input type="radio" class="ysl-radio" name="gender" value="WOMEN" bind:group={draftGender} />
          WOMEN
        </label>
        <label class="ysl-radio-row">
          <input type="radio" class="ysl-radio" name="gender" value="MEN" bind:group={draftGender} />
          MEN
        </label>
      </fieldset>

      <fieldset class="filter-group">
        <legend class="filter-legend">AVAILABILITY</legend>
        <label class="ysl-radio-row">
          <input type="radio" class="ysl-radio" name="status" value="" bind:group={draftStatus} />
          ALL EDITIONS
        </label>
        <label class="ysl-radio-row">
          <input type="radio" class="ysl-radio" name="status" value="AVAILABLE" bind:group={draftStatus} />
          AVAILABLE NOW
        </label>
        <label class="ysl-radio-row">
          <input type="radio" class="ysl-radio" name="status" value="PRE-ORDER" bind:group={draftStatus} />
          PRE-ORDER
        </label>
        <label class="ysl-radio-row">
          <input type="radio" class="ysl-radio" name="status" value="ONLINE EXCLUSIVE" bind:group={draftStatus} />
          ONLINE EXCLUSIVE
        </label>
      </fieldset>

      <fieldset class="filter-group">
        <legend class="filter-legend">PRICE CEILING (IDR)</legend>
        <label class="ysl-radio-row">
          <input type="radio" class="ysl-radio" name="price" value={0} bind:group={draftMaxPrice} />
          ANY PRICE
        </label>
        <label class="ysl-radio-row">
          <input type="radio" class="ysl-radio" name="price" value={20000000} bind:group={draftMaxPrice} />
          UP TO Rp 20.000.000
        </label>
        <label class="ysl-radio-row">
          <input type="radio" class="ysl-radio" name="price" value={40000000} bind:group={draftMaxPrice} />
          UP TO Rp 40.000.000
        </label>
      </fieldset>
    </div>

    <div class="filter-footer">
      <button
        type="button"
        class="ysl-btn-secondary"
        disabled={!hasActiveFilters && !draftGender && !draftStatus && draftSort === 'default' && draftMaxPrice === 0}
        onclick={resetAllFilters}
      >
        CLEAR
      </button>
      <button type="button" class="ysl-btn-primary" onclick={applyFilters}>
        APPLY ({total})
      </button>
    </div>
  </div>
{/if}

<style>
  .catalog-head {
    padding: 32px 16px 20px;
    text-align: center;
    background: var(--ysl-canvas);
  }

  .catalog-title {
    margin: 0 0 20px;
    font-size: 14px;
    font-weight: 700;
    line-height: 1.4;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  .quick-strip {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    gap: 8px;
  }

  .quick-tab {
    min-height: 44px;
    padding: 0 14px;
    border: 1px solid var(--ysl-border-subtle);
    background: var(--ysl-canvas);
    font-size: 10px;
    font-weight: 500;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    border-radius: var(--ysl-radius-none);
  }

  .quick-tab.active {
    background: var(--ysl-ink-primary);
    color: var(--ysl-ink-inverse);
    border-color: var(--ysl-border-strong);
  }

  .utility-bar {
    position: sticky;
    top: var(--ysl-header-height-mobile);
    z-index: 100;
    padding: 8px 16px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-top: 1px solid var(--ysl-border-subtle);
    border-bottom: 1px solid var(--ysl-border-subtle);
  }

  .piece-count {
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  .utility-controls {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .utility-btn {
    min-height: 44px;
    padding: 0 10px;
    border: none;
    background: transparent;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: 11px;
    font-weight: 500;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  .plp-grid {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: var(--ysl-gutter-plp);
    background: var(--ysl-grid-hairline);
    padding-bottom: 48px;
  }

  .plp-grid.dense {
    grid-template-columns: 1fr;
  }

  .filter-drawer {
    position: fixed;
    top: 0;
    right: 0;
    bottom: 0;
    z-index: 1000;
    width: 100vw;
    display: flex;
    flex-direction: column;
  }

  .filter-header {
    height: var(--ysl-header-height-mobile);
    padding: 0 16px 0 24px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    border-bottom: 1px solid var(--ysl-border-subtle);
  }

  .filter-title {
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  .filter-close {
    width: 44px;
    height: 44px;
    border: none;
    background: transparent;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }

  .filter-body {
    flex: 1;
    overflow-y: auto;
    padding: 24px;
    display: flex;
    flex-direction: column;
    gap: 28px;
  }

  .filter-group {
    border: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .filter-legend {
    margin-bottom: 8px;
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  .filter-footer {
    padding: 24px;
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
    background: var(--ysl-canvas);
    border-top: 1px solid var(--ysl-border-subtle);
  }

  @media (min-width: 720px) {
    .utility-bar {
      top: var(--ysl-header-height-tablet);
      padding: 8px 24px;
    }

    .plp-grid {
      grid-template-columns: repeat(3, 1fr);
    }

    .plp-grid.dense {
      grid-template-columns: repeat(4, 1fr);
    }

    .filter-drawer {
      width: min(65vw, 480px);
    }
  }

  @media (min-width: 1200px) {
    .catalog-head {
      padding: 40px 32px 24px;
    }

    .utility-bar {
      top: var(--ysl-header-height-desktop);
      padding: 10px 32px;
    }

    .plp-grid {
      grid-template-columns: repeat(3, 1fr);
    }

    .plp-grid.dense {
      grid-template-columns: repeat(6, 1fr);
    }

    .filter-drawer {
      width: 33.333vw;
      max-width: 480px;
    }

    .filter-header {
      height: var(--ysl-header-height-desktop);
    }
  }
</style>
