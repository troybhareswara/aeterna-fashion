<script lang="ts">
  import { onMount } from 'svelte';
  import ProductCard from './ProductCard.svelte';
  import { apiGetProducts, type Product } from '../lib/api';

  let items = $state<Product[]>([]);
  let loading = $state(true);
  let errorMsg = $state('');

  async function loadCurated() {
    loading = true;
    errorMsg = '';
    try {
      const res = await apiGetProducts({ limit: 3 });
      items = res.items;
    } catch (err) {
      errorMsg = err instanceof Error ? err.message : 'Unable to load curated selection';
    } finally {
      loading = false;
    }
  }

  onMount(() => {
    void loadCurated();
  });
</script>

<section class="curated-section" aria-labelledby="curated-heading">
  <div class="curated-header">
    <h2 id="curated-heading" class="curated-title">CURATED SELECTION</h2>
    <a href="/shop" class="curated-all">VIEW FULL CATALOG &gt;</a>
  </div>

  {#if loading}
    <div class="ysl-state-box">
      <p class="ysl-state-title">LOADING CURATED PIECES...</p>
    </div>
  {:else if errorMsg}
    <div class="ysl-state-box">
      <p class="ysl-state-title">CATALOG UNAVAILABLE</p>
      <p class="ysl-state-copy">{errorMsg}</p>
      <button type="button" class="ysl-btn-secondary" onclick={() => void loadCurated()}>RETRY</button>
    </div>
  {:else if items.length === 0}
    <div class="ysl-state-box">
      <p class="ysl-state-title">NO PUBLISHED PIECES YET</p>
      <p class="ysl-state-copy">THE SEASONAL SELECTION WILL APPEAR ONCE ITEMS ARE PUBLISHED.</p>
    </div>
  {:else}
    <div class="curated-grid">
      {#each items as product (product.id)}
        <ProductCard {product} />
      {/each}
    </div>
  {/if}
</section>

<style>
  .curated-section {
    background: var(--ysl-canvas);
    padding: 72px 20px 88px;
  }

  .curated-header {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    margin-bottom: 40px;
    text-align: center;
  }

  .curated-title {
    margin: 0;
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  .curated-all {
    min-height: 44px;
    display: inline-flex;
    align-items: center;
    font-size: 11px;
    font-weight: 400;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  .curated-all:hover {
    color: var(--ysl-ink-secondary);
  }

  .curated-grid {
    display: grid;
    grid-template-columns: 1fr;
    gap: 32px;
  }

  @media (min-width: 720px) {
    .curated-section {
      padding: 96px 48px 112px;
    }

    .curated-grid {
      grid-template-columns: repeat(3, 1fr);
      gap: 32px;
    }
  }

  @media (min-width: 1200px) {
    .curated-section {
      padding: 120px 14vw 140px;
    }

    .curated-grid {
      gap: var(--ysl-gutter-editorial);
    }
  }
</style>
