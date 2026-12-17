<script lang="ts">
  import { formatIDR, type Product } from '../lib/api';
  import { wishlistState } from '../lib/stores.svelte';

  let { product }: { product: Product } = $props();

  let slideIndex = $state(0);
  let hovering = $state(false);

  const mediaList = $derived(product.media && product.media.length > 0 ? product.media : []);
  const activeIndex = $derived(
    hovering && mediaList.length > 1 && slideIndex === 0 ? 1 : Math.min(slideIndex, Math.max(0, mediaList.length - 1))
  );
  const activeMedia = $derived(mediaList[activeIndex]);
  const saved = $derived(wishlistState.has(product.id));

  function prevSlide(e: MouseEvent) {
    e.preventDefault();
    e.stopPropagation();
    if (mediaList.length < 2) return;
    slideIndex = (activeIndex - 1 + mediaList.length) % mediaList.length;
  }

  function nextSlide(e: MouseEvent) {
    e.preventDefault();
    e.stopPropagation();
    if (mediaList.length < 2) return;
    slideIndex = (activeIndex + 1) % mediaList.length;
  }

  function handleWishlist(e: MouseEvent) {
    e.preventDefault();
    e.stopPropagation();
    void wishlistState.toggle(product);
  }
</script>

<article
  class="plp-card"
  onmouseenter={() => (hovering = true)}
  onmouseleave={() => {
    hovering = false;
    slideIndex = 0;
  }}
>
  <div class="tile-wrap">
    <a href={`/product?slug=${encodeURIComponent(product.slug)}`} class="tile-link" aria-label={product.name}>
      {#if activeMedia}
        <img
          src={activeMedia.file_path}
          alt={activeMedia.alt_text || product.name}
          width={activeMedia.width || 800}
          height={activeMedia.height || 1000}
          loading="lazy"
          decoding="async"
          class="tile-img"
        />
      {:else}
        <div class="tile-fallback">AETERNA</div>
      {/if}
    </a>

    <button
      type="button"
      class="wishlist-btn"
      aria-label={saved ? `Remove ${product.name} from wishlist` : `Save ${product.name} to wishlist`}
      aria-pressed={saved}
      onclick={handleWishlist}
    >
      <svg width="16" height="16" viewBox="0 0 24 24" fill={saved ? 'currentColor' : 'none'} stroke="currentColor" stroke-width="1.25" aria-hidden="true">
        <path d="M12 20.6l-1.45-1.32C5.4 14.66 2 11.58 2 7.8 2 4.72 4.42 2.3 7.5 2.3c1.74 0 3.41.81 4.5 2.09A5.99 5.99 0 0 1 16.5 2.3C19.58 2.3 22 4.72 22 7.8c0 3.78-3.4 6.86-8.55 11.48L12 20.6z" />
      </svg>
    </button>

    {#if mediaList.length > 1}
      <button
        type="button"
        class="slide-arrow slide-prev"
        aria-label={`Previous image of ${product.name}`}
        onclick={prevSlide}
      >
        <svg width="12" height="12" viewBox="0 0 12 12" fill="none" stroke="currentColor" stroke-width="1.2" aria-hidden="true">
          <path d="M7.5 2L3.5 6l4 4" />
        </svg>
      </button>
      <button
        type="button"
        class="slide-arrow slide-next"
        aria-label={`Next image of ${product.name}`}
        onclick={nextSlide}
      >
        <svg width="12" height="12" viewBox="0 0 12 12" fill="none" stroke="currentColor" stroke-width="1.2" aria-hidden="true">
          <path d="M4.5 2l4 4-4 4" />
        </svg>
      </button>
      <div class="slide-dashes" aria-hidden="true">
        {#each mediaList as _, idx}
          <span class="dash" class:active={idx === activeIndex}></span>
        {/each}
      </div>
    {/if}
  </div>

  <div class="meta-block">
    <a href={`/product?slug=${encodeURIComponent(product.slug)}`} class="meta-link">
      <h2 class="product-title">{product.name}</h2>
      <p class="product-price ysl-price">{formatIDR(product.price_idr)}</p>
      {#if product.availability_status && product.availability_status !== 'AVAILABLE'}
        <p class="product-status">{product.availability_status}</p>
      {/if}
    </a>
  </div>
</article>

<style>
  .plp-card {
    display: flex;
    flex-direction: column;
    background: var(--ysl-canvas);
    border-radius: var(--ysl-radius-none);
    box-shadow: var(--ysl-shadow-none);
    min-width: 0;
  }

  .tile-wrap {
    position: relative;
    aspect-ratio: 4 / 5;
    background: var(--ysl-surface-product);
    overflow: hidden;
  }

  .tile-link {
    display: block;
    width: 100%;
    height: 100%;
  }

  .tile-img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    transition: opacity var(--ysl-duration) var(--ysl-ease);
  }

  .tile-fallback {
    width: 100%;
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 11px;
    letter-spacing: 0.08em;
    color: var(--ysl-ink-primary);
  }

  .wishlist-btn {
    position: absolute;
    top: 4px;
    right: 4px;
    width: 44px;
    height: 44px;
    padding: 0;
    border: none;
    background: transparent;
    color: var(--ysl-ink-primary);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    z-index: 2;
  }

  .slide-arrow {
    position: absolute;
    top: 50%;
    transform: translateY(-50%);
    width: 44px;
    height: 44px;
    padding: 0;
    border: none;
    background: transparent;
    color: var(--ysl-ink-primary);
    display: inline-flex;
    align-items: center;
    justify-content: center;
    opacity: 0;
    transition: opacity var(--ysl-duration) var(--ysl-ease);
    z-index: 2;
  }

  .slide-prev {
    left: 4px;
  }

  .slide-next {
    right: 4px;
  }

  .plp-card:hover .slide-arrow,
  .plp-card:focus-within .slide-arrow {
    opacity: 1;
  }

  .slide-dashes {
    position: absolute;
    left: 50%;
    bottom: 12px;
    transform: translateX(-50%);
    display: flex;
    gap: 6px;
    opacity: 0;
    transition: opacity var(--ysl-duration) var(--ysl-ease);
    pointer-events: none;
  }

  .plp-card:hover .slide-dashes,
  .plp-card:focus-within .slide-dashes {
    opacity: 1;
  }

  @media (hover: none) {
    .slide-arrow,
    .slide-dashes {
      opacity: 1;
    }
  }

  .dash {
    width: 18px;
    height: 1px;
    background: rgba(0, 0, 0, 0.25);
  }

  .dash.active {
    background: var(--ysl-ink-primary);
  }

  .meta-block {
    min-height: 84px;
    padding: 14px 12px 18px;
    background: var(--ysl-canvas);
    text-align: center;
  }

  .meta-link {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 4px;
  }

  .product-title,
  .product-price {
    margin: 0;
    font-size: 11px;
    font-weight: 400;
    line-height: 1.45;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    color: var(--ysl-ink-primary);
    transition: color var(--ysl-duration) var(--ysl-ease);
  }

  /* #767676 on #FFFFFF passes WCAG AA (4.54:1) per DESIGN.md hover spec. */
  .plp-card:hover .product-title,
  .plp-card:hover .product-price {
    color: var(--ysl-ink-secondary);
  }

  .product-status {
    margin: 2px 0 0;
    font-size: 10px;
    font-weight: 400;
    line-height: 1.4;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    color: var(--ysl-ink-primary);
  }
</style>
