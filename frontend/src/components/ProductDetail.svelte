<script lang="ts">
  import { onMount } from 'svelte';
  import { apiGetProductBySlug, formatIDR, type Product, type ProductVariant } from '../lib/api';
  import { bagState, uiState, wishlistState } from '../lib/stores.svelte';

  let product = $state<Product | null>(null);
  let loading = $state(true);
  let errorMsg = $state('');
  let notFound = $state(false);
  let selectedVariantId = $state<number>(0);
  let addedMessage = $state('');

  const variants = $derived(product?.variants ?? []);
  const selectedVariant = $derived<ProductVariant | null>(
    variants.find((v) => v.id === selectedVariantId) ?? variants[0] ?? null
  );
  const effectivePrice = $derived(
    selectedVariant?.price_override_idr ?? product?.price_idr ?? 0
  );
  const saved = $derived(product ? wishlistState.has(product.id) : false);

  async function loadProduct() {
    if (typeof window === 'undefined') return;
    const sp = new URLSearchParams(window.location.search);
    const slug = (sp.get('slug') ?? '').trim();
    if (!slug) {
      loading = false;
      notFound = true;
      return;
    }

    loading = true;
    errorMsg = '';
    notFound = false;
    try {
      const res = await apiGetProductBySlug(slug);
      product = res.product;
      const firstInStock = (res.product.variants ?? []).find((v) => v.stock_on_hand > 0);
      selectedVariantId = firstInStock?.id ?? res.product.variants?.[0]?.id ?? 0;
    } catch (err) {
      const msg = err instanceof Error ? err.message : 'Unable to load product';
      if (msg.toLowerCase().includes('not found')) {
        notFound = true;
      } else {
        errorMsg = msg;
      }
      product = null;
    } finally {
      loading = false;
    }
  }

  function handleAddToBag() {
    if (!product || !selectedVariant || selectedVariant.stock_on_hand <= 0) return;
    bagState.addItem(
      {
        variantId: selectedVariant.id,
        productId: product.id,
        slug: product.slug,
        name: product.name,
        sku: selectedVariant.sku,
        size: selectedVariant.size_label,
        color: selectedVariant.color_label,
        priceIdr: effectivePrice,
        imageUrl: product.media[0]?.file_path ?? '',
        maxStock: selectedVariant.stock_on_hand
      },
      1
    );
    addedMessage = `ADDED ${selectedVariant.size_label} TO SHOPPING BAG.`;
    uiState.set('bag');
  }

  onMount(() => {
    void loadProduct();
  });
</script>

{#if loading}
  <div class="ysl-state-box">
    <h1 class="ysl-state-title">LOADING PIECE...</h1>
  </div>
{:else if notFound}
  <div class="ysl-state-box">
    <h1 class="ysl-state-title">PIECE NOT FOUND</h1>
    <p class="ysl-state-copy">THE REQUESTED ITEM IS NOT AVAILABLE IN THE ACTIVE CATALOG.</p>
    <a href="/shop" class="ysl-btn-primary">RETURN TO CATALOG</a>
  </div>
{:else if errorMsg}
  <div class="ysl-state-box">
    <h1 class="ysl-state-title">UNABLE TO LOAD PIECE</h1>
    <p class="ysl-state-copy">{errorMsg}</p>
    <button type="button" class="ysl-btn-secondary" onclick={() => void loadProduct()}>RETRY</button>
  </div>
{:else if product}
  <section class="pdp-layout">
    <div class="pdp-gallery">
      {#each product.media as m, idx (m.id)}
        <div class="pdp-frame">
          <img
            src={m.file_path}
            alt={m.alt_text || `${product.name} view ${idx + 1}`}
            width={m.width || 800}
            height={m.height || 1000}
            loading={idx === 0 ? 'eager' : 'lazy'}
            fetchpriority={idx === 0 ? 'high' : 'auto'}
          />
        </div>
      {/each}
    </div>

    <div class="pdp-info-wrap">
      <div class="pdp-info">
        <nav class="breadcrumb" aria-label="Breadcrumb">
          <a href="/shop">CATALOG</a>
          <span>/</span>
          {#if product.category_slug}
            <a href={`/shop?category=${encodeURIComponent(product.category_slug)}`}>{product.category_name}</a>
          {/if}
        </nav>

        <h1 class="pdp-title">{product.name}</h1>
        <p class="pdp-price ysl-price">{formatIDR(effectivePrice)}</p>
        {#if product.availability_status && product.availability_status !== 'AVAILABLE'}
          <p class="pdp-status">{product.availability_status}</p>
        {/if}
        <p class="pdp-sku">STYLE {product.sku_base}</p>

        {#if variants.length > 0}
          <div class="variant-block">
            <p class="ysl-label">SELECT SIZE &amp; EDITION</p>
            <div class="variant-grid" role="radiogroup" aria-label="Available sizes">
              {#each variants as v (v.id)}
                <button
                  type="button"
                  class="variant-btn"
                  class:selected={selectedVariant?.id === v.id}
                  disabled={v.stock_on_hand <= 0}
                  aria-pressed={selectedVariant?.id === v.id}
                  onclick={() => {
                    selectedVariantId = v.id;
                    addedMessage = '';
                  }}
                >
                  <span>{v.size_label}</span>
                  <span class="variant-color">{v.color_label}</span>
                </button>
              {/each}
            </div>
            {#if selectedVariant}
              <p class="stock-note">
                {#if selectedVariant.stock_on_hand <= 0}
                  OUT OF STOCK
                {:else if selectedVariant.stock_on_hand <= selectedVariant.low_stock_threshold}
                  {selectedVariant.stock_on_hand} PIECES REMAINING ({selectedVariant.sku})
                {:else}
                  IN STOCK ({selectedVariant.sku})
                {/if}
              </p>
            {/if}
          </div>
        {/if}

        <div class="pdp-actions">
          <button
            type="button"
            class="ysl-btn-primary full-width"
            disabled={!selectedVariant || selectedVariant.stock_on_hand <= 0}
            onclick={handleAddToBag}
          >
            {selectedVariant && selectedVariant.stock_on_hand > 0 ? 'ADD TO SHOPPING BAG' : 'UNAVAILABLE'}
          </button>

          <button
            type="button"
            class="ysl-btn-secondary full-width"
            aria-pressed={saved}
            onclick={() => product && void wishlistState.toggle(product)}
          >
            {saved ? 'SAVED IN WISHLIST' : 'SAVE TO WISHLIST'}
          </button>

          {#if addedMessage}
            <p class="added-note" role="status">{addedMessage}</p>
          {/if}
        </div>

        <div class="spec-accordions">
          <details open>
            <summary>DESCRIPTION</summary>
            <p>{product.description}</p>
          </details>
          <details>
            <summary>MATERIAL &amp; COMPOSITION</summary>
            <p>{product.material_details || 'ATELIER SPECIFICATION UPON REQUEST.'}</p>
          </details>
          <details>
            <summary>DIMENSIONS</summary>
            <p>{product.dimensions || 'STANDARD MAISON PROPORTIONS.'}</p>
          </details>
          <details>
            <summary>CARE &amp; DELIVERY</summary>
            <p>{product.care_instructions || 'SPECIALIST CARE RECOMMENDED.'}</p>
            <p>COMPLIMENTARY INDONESIA COURIER DELIVERY ON ORDERS ABOVE Rp 10.000.000.</p>
          </details>
        </div>
      </div>
    </div>
  </section>
{/if}

<style>
  .pdp-layout {
    display: grid;
    grid-template-columns: 1fr;
    background: var(--ysl-canvas);
  }

  .pdp-gallery {
    display: grid;
    grid-template-columns: 1fr;
    gap: var(--ysl-gutter-plp);
    background: var(--ysl-grid-hairline);
  }

  .pdp-frame {
    aspect-ratio: 4 / 5;
    background: var(--ysl-surface-product);
    overflow: hidden;
  }

  .pdp-frame img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .pdp-info-wrap {
    padding: 32px 20px 64px;
  }

  .pdp-info {
    max-width: 440px;
    margin: 0 auto;
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .breadcrumb {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 10px;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    color: var(--ysl-ink-secondary);
  }

  .breadcrumb a {
    min-height: 36px;
    display: inline-flex;
    align-items: center;
  }

  .pdp-title {
    margin: 0;
    font-size: 14px;
    font-weight: 700;
    line-height: 1.4;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  .pdp-price {
    margin: 0;
    font-size: 12px;
    font-weight: 400;
    letter-spacing: 0.05em;
  }

  .pdp-status,
  .pdp-sku {
    margin: 0;
    font-size: 10px;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }

  .pdp-sku {
    color: var(--ysl-ink-secondary);
  }

  .variant-block {
    margin-top: 8px;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .variant-grid {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 8px;
  }

  .variant-btn {
    min-height: 44px;
    padding: 8px 10px;
    border: 1px solid var(--ysl-border-subtle);
    background: var(--ysl-canvas);
    border-radius: var(--ysl-radius-none);
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 2px;
    font-size: 11px;
    font-weight: 500;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }

  .variant-btn.selected {
    border-color: var(--ysl-border-strong);
    background: var(--ysl-ink-primary);
    color: var(--ysl-ink-inverse);
  }

  .variant-btn:disabled {
    background: var(--ysl-surface-disabled);
    color: var(--ysl-ink-disabled);
    border-color: var(--ysl-border-muted);
    text-decoration: line-through;
  }

  .variant-color {
    font-size: 9px;
    letter-spacing: 0.05em;
    opacity: 0.85;
  }

  .stock-note,
  .added-note {
    margin: 0;
    font-size: 10px;
    font-weight: 700;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }

  .pdp-actions {
    margin-top: 8px;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .full-width {
    width: 100%;
  }

  .spec-accordions {
    margin-top: 16px;
    border-top: 1px solid var(--ysl-border-subtle);
  }

  .spec-accordions details {
    border-bottom: 1px solid var(--ysl-border-subtle);
  }

  .spec-accordions summary {
    min-height: 44px;
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    list-style: none;
  }

  .spec-accordions summary::-webkit-details-marker {
    display: none;
  }

  .spec-accordions p {
    margin: 0 0 16px;
    font-size: 11px;
    line-height: 1.65;
    letter-spacing: 0.03em;
    color: var(--ysl-ink-primary);
  }

  @media (min-width: 900px) {
    .pdp-layout {
      grid-template-columns: minmax(0, 1.25fr) minmax(360px, 0.75fr);
    }

    .pdp-info-wrap {
      padding: 48px 36px;
    }

    .pdp-info {
      position: sticky;
      top: calc(var(--ysl-header-height-desktop) + 32px);
    }
  }
</style>
