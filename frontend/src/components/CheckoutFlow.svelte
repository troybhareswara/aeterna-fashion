<script lang="ts">
  import {
    apiCreateAddress,
    apiCreateCheckout,
    apiListAddresses,
    apiLogin,
    apiRegister,
    apiUploadPaymentProof,
    formatIDR,
    type Address,
    type Order
  } from '../lib/api';
  import { authState, bagState } from '../lib/stores.svelte';

  let authMode = $state<'login' | 'register'>('login');
  let email = $state('');
  let password = $state('');
  let salutation = $state('MR');
  let firstName = $state('');
  let lastName = $state('');
  let phone = $state('');
  let authSubmitting = $state(false);
  let authError = $state('');

  let addresses = $state<Address[]>([]);
  let addrLoading = $state(false);
  let addrError = $state('');
  let selectedAddressId = $state<number>(0);
  let showNewAddressForm = $state(false);
  let loadedForUser = $state(0);

  let addrLabel = $state('HOME');
  let addrRecipient = $state('');
  let addrPhone = $state('');
  let addrProvince = $state('DKI JAKARTA');
  let addrCity = $state('');
  let addrDistrict = $state('');
  let addrPostal = $state('');
  let addrStreet = $state('');
  let addrSaving = $state(false);
  let addrFormError = $state('');

  let courierName = $state('AETERNA INSURED COURIER');
  let placingOrder = $state(false);
  let checkoutError = $state('');
  let confirmedOrder = $state<Order | null>(null);

  let proofFiles = $state<FileList | null>(null);
  let proofUploading = $state(false);
  let proofFeedback = $state('');
  let proofError = $state('');

  const shippingFee = $derived(bagState.subtotalIdr >= 10000000 ? 0 : 150000);
  const grandTotal = $derived(bagState.subtotalIdr + shippingFee);

  $effect(() => {
    bagState.hydrate();
    const u = authState.user;
    if (u && loadedForUser !== u.id) {
      loadedForUser = u.id;
      addrRecipient = `${u.first_name} ${u.last_name}`.trim();
      addrPhone = u.phone || '';
      void loadAddresses();
    } else if (!u) {
      loadedForUser = 0;
      addresses = [];
      selectedAddressId = 0;
    }
  });

  async function loadAddresses() {
    addrLoading = true;
    addrError = '';
    try {
      const res = await apiListAddresses();
      addresses = res.items;
      if (res.items.length > 0) {
        const def = res.items.find((a) => a.is_default) ?? res.items[0];
        selectedAddressId = def.id;
        showNewAddressForm = false;
      } else {
        showNewAddressForm = true;
      }
    } catch (err) {
      addrError = err instanceof Error ? err.message : 'Unable to load addresses';
    } finally {
      addrLoading = false;
    }
  }

  async function handleInlineAuth(e: SubmitEvent) {
    e.preventDefault();
    authError = '';
    if (!email.trim() || !email.includes('@')) {
      authError = 'ENTER A VALID EMAIL ADDRESS.';
      return;
    }
    if (password.length < 8) {
      authError = 'PASSWORD MUST BE AT LEAST 8 CHARACTERS.';
      return;
    }
    if (authMode === 'register' && !firstName.trim()) {
      authError = 'FIRST NAME IS REQUIRED.';
      return;
    }
    authSubmitting = true;
    try {
      if (authMode === 'login') {
        const res = await apiLogin(email.trim(), password);
        authState.setSession(res.user, res.csrf_token);
      } else {
        const res = await apiRegister({
          email: email.trim(),
          password,
          salutation,
          first_name: firstName.trim(),
          last_name: lastName.trim(),
          phone: phone.trim()
        });
        authState.setSession(res.user, res.csrf_token);
      }
      password = '';
    } catch (err) {
      authError = err instanceof Error ? err.message.toUpperCase() : 'AUTHENTICATION FAILED.';
    } finally {
      authSubmitting = false;
    }
  }

  async function handleSaveAddress(e: SubmitEvent) {
    e.preventDefault();
    if (!authState.csrfToken) return;
    addrFormError = '';
    if (!addrRecipient.trim() || !addrPhone.trim() || !addrCity.trim() || !addrStreet.trim()) {
      addrFormError = 'RECIPIENT NAME, PHONE, CITY, AND STREET ADDRESS ARE REQUIRED.';
      return;
    }
    addrSaving = true;
    try {
      const res = await apiCreateAddress(
        {
          label: addrLabel.trim() || 'HOME',
          recipient_name: addrRecipient.trim(),
          phone: addrPhone.trim(),
          province: addrProvince.trim(),
          city: addrCity.trim(),
          district: addrDistrict.trim(),
          postal_code: addrPostal.trim(),
          street_address: addrStreet.trim(),
          is_default: addresses.length === 0
        },
        authState.csrfToken
      );
      addresses = [res.address, ...addresses];
      selectedAddressId = res.address.id;
      showNewAddressForm = false;
    } catch (err) {
      addrFormError = err instanceof Error ? err.message.toUpperCase() : 'UNABLE TO SAVE ADDRESS.';
    } finally {
      addrSaving = false;
    }
  }

  async function handlePlaceOrder() {
    if (!authState.csrfToken) return;
    checkoutError = '';
    if (!selectedAddressId) {
      checkoutError = 'SAVE AND SELECT A DELIVERY ADDRESS BEFORE PLACING YOUR ORDER.';
      return;
    }
    if (bagState.items.length === 0) {
      checkoutError = 'YOUR SHOPPING BAG IS EMPTY.';
      return;
    }
    placingOrder = true;
    try {
      const res = await apiCreateCheckout(
        {
          address_id: selectedAddressId,
          courier_name: courierName,
          payment_method: 'MANUAL_TRANSFER',
          items: bagState.items.map((it) => ({
            variant_id: it.variantId,
            quantity: it.quantity
          }))
        },
        authState.csrfToken
      );
      confirmedOrder = res.order;
      bagState.clear();
    } catch (err) {
      checkoutError = err instanceof Error ? err.message.toUpperCase() : 'CHECKOUT FAILED.';
    } finally {
      placingOrder = false;
    }
  }

  async function handleUploadReceipt(e: SubmitEvent) {
    e.preventDefault();
    if (!confirmedOrder || !authState.csrfToken) return;
    proofError = '';
    proofFeedback = '';
    const file = proofFiles?.[0];
    if (!file) {
      proofError = 'SELECT A JPEG, PNG, OR WEBP TRANSFER RECEIPT IMAGE FIRST.';
      return;
    }
    proofUploading = true;
    try {
      const res = await apiUploadPaymentProof(confirmedOrder.order_number, file, authState.csrfToken);
      confirmedOrder = res.order;
      proofFiles = null;
      proofFeedback = 'PAYMENT PROOF RECEIVED. ORDER IS NOW UNDER ADMINISTRATION REVIEW.';
    } catch (err) {
      proofError = err instanceof Error ? err.message.toUpperCase() : 'UPLOAD FAILED.';
    } finally {
      proofUploading = false;
    }
  }
</script>

<section class="checkout-shell">
  {#if confirmedOrder}
    <div class="confirm-box">
      <h1 class="page-h1">ORDER CONFIRMED</h1>
      <p class="confirm-num">{confirmedOrder.order_number}</p>
      <p class="meta-copy">
        STATUS: {confirmedOrder.status} / TOTAL DUE: <strong class="ysl-price">{formatIDR(confirmedOrder.total_idr)}</strong>
      </p>

      <div class="transfer-panel">
        <h2 class="section-h2">MANUAL BANK TRANSFER (IDR)</h2>
        <p class="meta-copy">
          STOCK FOR YOUR SELECTED SKU HAS BEEN RESERVED. TRANSFER EXACTLY {formatIDR(confirmedOrder.total_idr)} TO:
        </p>
        <p class="bank-line">BANK BCA / 0123456789 / PT AETERNA ATELIER INDONESIA</p>

        <form class="proof-form" onsubmit={handleUploadReceipt}>
          {#if proofError}
            <p class="ysl-error-text" role="alert">{proofError}</p>
          {/if}
          {#if proofFeedback}
            <p class="status-feedback" role="status">{proofFeedback}</p>
          {/if}
          <div class="ysl-field">
            <label for="checkout-proof-input" class="ysl-label">UPLOAD TRANSFER RECEIPT (JPG, PNG, WEBP MAX 5 MB)</label>
            <input
              id="checkout-proof-input"
              type="file"
              accept="image/jpeg,image/png,image/webp"
              class="file-input"
              bind:files={proofFiles}
            />
          </div>
          <div class="confirm-actions">
            <button type="submit" class="ysl-btn-primary" disabled={proofUploading}>
              {proofUploading ? 'UPLOADING...' : 'SUBMIT PAYMENT PROOF'}
            </button>
            <a href={`/account?order=${encodeURIComponent(confirmedOrder.order_number)}`} class="ysl-btn-secondary">
              VIEW IN CLIENT DOSSIER
            </a>
          </div>
        </form>
      </div>
    </div>

  {:else if bagState.items.length === 0}
    <div class="ysl-state-box">
      <h1 class="ysl-state-title">YOUR SHOPPING BAG IS EMPTY</h1>
      <p class="ysl-state-copy">ADD PIECES TO YOUR BAG FROM THE CATALOG BEFORE PROCEEDING TO CHECKOUT.</p>
      <a href="/shop" class="ysl-btn-primary">BROWSE CATALOG</a>
    </div>

  {:else}
    <h1 class="page-h1">CHECKOUT</h1>

    <div class="checkout-grid">
      <div class="checkout-left">
        {#if !authState.user}
          <div class="section-block">
            <h2 class="section-h2">1. CLIENT IDENTIFICATION</h2>
            <p class="meta-copy">SIGN IN OR REGISTER TO RESERVE STOCK AND TRACK YOUR ORDER.</p>
            <div class="mode-tabs" role="tablist">
              <button type="button" role="tab" aria-selected={authMode === 'login'} class="mode-tab" class:active={authMode === 'login'} onclick={() => (authMode = 'login')}>SIGN IN</button>
              <button type="button" role="tab" aria-selected={authMode === 'register'} class="mode-tab" class:active={authMode === 'register'} onclick={() => (authMode = 'register')}>REGISTER</button>
            </div>

            <form class="stack-form" onsubmit={handleInlineAuth} novalidate>
              {#if authError}
                <p class="ysl-error-text" role="alert">{authError}</p>
              {/if}
              {#if authMode === 'register'}
                <div class="ysl-field">
                  <label for="chk-first" class="ysl-label">FIRST NAME *</label>
                  <input id="chk-first" type="text" class="ysl-input-underline" placeholder="FIRST NAME" bind:value={firstName} />
                </div>
                <div class="ysl-field">
                  <label for="chk-last" class="ysl-label">LAST NAME</label>
                  <input id="chk-last" type="text" class="ysl-input-underline" placeholder="LAST NAME" bind:value={lastName} />
                </div>
                <div class="ysl-field">
                  <label for="chk-phone" class="ysl-label">PHONE</label>
                  <input id="chk-phone" type="tel" class="ysl-input-underline" placeholder="+628..." bind:value={phone} />
                </div>
              {/if}
              <div class="ysl-field">
                <label for="chk-email" class="ysl-label">EMAIL *</label>
                <input id="chk-email" type="email" class="ysl-input-underline" placeholder="EMAIL@DOMAIN.COM" bind:value={email} />
              </div>
              <div class="ysl-field">
                <label for="chk-password" class="ysl-label">PASSWORD *</label>
                <input id="chk-password" type="password" class="ysl-input-underline" placeholder="MINIMUM 8 CHARACTERS" bind:value={password} />
              </div>
              <button type="submit" class="ysl-btn-primary" disabled={authSubmitting}>
                {authSubmitting ? 'PROCESSING...' : authMode === 'login' ? 'SIGN IN & CONTINUE' : 'CREATE ACCOUNT & CONTINUE'}
              </button>
            </form>
          </div>
        {:else}
          <div class="section-block">
            <div class="section-head-row">
              <h2 class="section-h2">1. DELIVERY ADDRESS</h2>
              {#if addresses.length > 0}
                <button type="button" class="text-btn" onclick={() => (showNewAddressForm = !showNewAddressForm)}>
                  {showNewAddressForm ? 'CLOSE FORM' : '+ NEW ADDRESS'}
                </button>
              {/if}
            </div>

            {#if addrLoading}
              <p class="meta-copy">LOADING SAVED ADDRESSES...</p>
            {:else if addrError}
              <p class="ysl-error-text">{addrError}</p>
            {:else if addresses.length > 0}
              <div class="radio-stack">
                {#each addresses as a (a.id)}
                  <label class="address-radio-row">
                    <input type="radio" class="ysl-radio" name="delivery-addr" value={a.id} bind:group={selectedAddressId} />
                    <div>
                      <span class="radio-title">{a.label} {a.is_default ? '(PRIMARY)' : ''}</span>
                      <span class="radio-sub">
                        {a.recipient_name} / {a.phone} / {a.street_address}, {a.district}, {a.city}, {a.province} {a.postal_code}
                      </span>
                    </div>
                  </label>
                {/each}
              </div>
            {/if}

            {#if showNewAddressForm}
              <form class="stack-form inline-address" onsubmit={handleSaveAddress} novalidate>
                {#if addrFormError}
                  <p class="ysl-error-text" role="alert">{addrFormError}</p>
                {/if}
                <div class="form-grid-2">
                  <div class="ysl-field">
                    <label for="co-label" class="ysl-label">LABEL</label>
                    <input id="co-label" type="text" class="ysl-input-underline" placeholder="HOME / OFFICE" bind:value={addrLabel} />
                  </div>
                  <div class="ysl-field">
                    <label for="co-recip" class="ysl-label">RECIPIENT NAME *</label>
                    <input id="co-recip" type="text" class="ysl-input-underline" placeholder="RECIPIENT FULL NAME" bind:value={addrRecipient} />
                  </div>
                  <div class="ysl-field">
                    <label for="co-phone" class="ysl-label">PHONE *</label>
                    <input id="co-phone" type="tel" class="ysl-input-underline" placeholder="+628..." bind:value={addrPhone} />
                  </div>
                  <div class="ysl-field">
                    <label for="co-prov" class="ysl-label">PROVINCE</label>
                    <input id="co-prov" type="text" class="ysl-input-underline" placeholder="DKI JAKARTA" bind:value={addrProvince} />
                  </div>
                  <div class="ysl-field">
                    <label for="co-city" class="ysl-label">CITY *</label>
                    <input id="co-city" type="text" class="ysl-input-underline" placeholder="JAKARTA SELATAN" bind:value={addrCity} />
                  </div>
                  <div class="ysl-field">
                    <label for="co-dist" class="ysl-label">DISTRICT</label>
                    <input id="co-dist" type="text" class="ysl-input-underline" placeholder="KEBAYORAN BARU" bind:value={addrDistrict} />
                  </div>
                  <div class="ysl-field">
                    <label for="co-postal" class="ysl-label">POSTAL CODE</label>
                    <input id="co-postal" type="text" class="ysl-input-underline" placeholder="12110" bind:value={addrPostal} />
                  </div>
                  <div class="ysl-field">
                    <label for="co-street" class="ysl-label">STREET ADDRESS *</label>
                    <input id="co-street" type="text" class="ysl-input-underline" placeholder="STREET NAME AND NUMBER" bind:value={addrStreet} />
                  </div>
                </div>
                <button type="submit" class="ysl-btn-secondary" disabled={addrSaving}>
                  {addrSaving ? 'SAVING ADDRESS...' : 'SAVE & USE THIS ADDRESS'}
                </button>
              </form>
            {/if}
          </div>

          <div class="section-block">
            <h2 class="section-h2">2. COURIER &amp; PAYMENT</h2>
            <fieldset class="radio-fieldset">
              <legend class="ysl-label">INDONESIA COURIER</legend>
              <label class="ysl-radio-row">
                <input type="radio" class="ysl-radio" name="courier" value="AETERNA INSURED COURIER" bind:group={courierName} />
                AETERNA INSURED COURIER (JAKARTA DISPATCH)
              </label>
              <label class="ysl-radio-row">
                <input type="radio" class="ysl-radio" name="courier" value="JNE YES" bind:group={courierName} />
                JNE YES (NEXT-DAY EXPRESS)
              </label>
              <label class="ysl-radio-row">
                <input type="radio" class="ysl-radio" name="courier" value="DHL DOMESTIC EXPRESS" bind:group={courierName} />
                DHL DOMESTIC EXPRESS
              </label>
            </fieldset>
            <p class="meta-copy">
              PAYMENT METHOD: MANUAL BANK TRANSFER (IDR). AFTER ORDER CONFIRMATION, UPLOAD YOUR RECEIPT FOR ADMINISTRATION VERIFICATION.
            </p>
          </div>
        {/if}
      </div>

      <aside class="checkout-summary" aria-label="Order summary">
        <h2 class="section-h2">ORDER SUMMARY ({bagState.totalCount})</h2>
        <ul class="summary-list">
          {#each bagState.items as item (item.variantId)}
            <li class="summary-item">
              <img src={item.imageUrl} alt={item.name} width="800" height="1000" class="summary-thumb" />
              <div class="summary-meta">
                <span class="item-name">{item.name}</span>
                <span class="item-sub">{item.sku} / {item.color} / {item.size} / QTY {item.quantity}</span>
                <span class="item-price ysl-price">{formatIDR(item.priceIdr * item.quantity)}</span>
              </div>
            </li>
          {/each}
        </ul>

        <div class="totals-block">
          <div class="total-line">
            <span>SUBTOTAL</span>
            <span class="ysl-price">{formatIDR(bagState.subtotalIdr)}</span>
          </div>
          <div class="total-line">
            <span>SHIPPING</span>
            <span class="ysl-price">{shippingFee === 0 ? 'COMPLIMENTARY' : formatIDR(shippingFee)}</span>
          </div>
          <div class="total-line grand">
            <span>TOTAL (IDR)</span>
            <span class="ysl-price">{formatIDR(grandTotal)}</span>
          </div>
        </div>

        {#if checkoutError}
          <p class="ysl-error-text" role="alert">{checkoutError}</p>
        {/if}

        {#if authState.user}
          <button
            type="button"
            class="ysl-btn-primary full-width"
            disabled={placingOrder || !selectedAddressId}
            onclick={() => void handlePlaceOrder()}
          >
            {placingOrder ? 'RESERVING STOCK...' : 'PLACE ORDER & RESERVE STOCK'}
          </button>
        {/if}
      </aside>
    </div>
  {/if}
</section>

<style>
  .checkout-shell {
    max-width: 1180px;
    margin: 0 auto;
    padding: 40px 16px 96px;
  }

  .page-h1 {
    margin: 0 0 32px;
    font-size: 14px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    text-align: center;
  }

  .checkout-grid {
    display: grid;
    grid-template-columns: 1fr;
    gap: 40px;
  }

  .checkout-left {
    display: flex;
    flex-direction: column;
    gap: 36px;
    min-width: 0;
  }

  .section-block {
    padding-top: 24px;
    border-top: 1px solid var(--ysl-border-strong);
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .section-head-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
  }

  .section-h2 {
    margin: 0;
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  .meta-copy {
    margin: 0;
    font-size: 11px;
    line-height: 1.65;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    color: var(--ysl-ink-secondary-on-stone);
  }

  .mode-tabs {
    display: grid;
    grid-template-columns: 1fr 1fr;
    border-bottom: 1px solid var(--ysl-border-subtle);
  }

  .mode-tab {
    min-height: 44px;
    border: none;
    border-bottom: 2px solid transparent;
    background: transparent;
    font-size: 11px;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: var(--ysl-ink-secondary);
  }

  .mode-tab.active {
    color: var(--ysl-ink-primary);
    border-bottom-color: var(--ysl-border-strong);
    font-weight: 700;
  }

  .stack-form {
    display: flex;
    flex-direction: column;
    gap: 18px;
  }

  .inline-address {
    padding: 20px;
    background: var(--ysl-surface-product);
  }

  .form-grid-2 {
    display: grid;
    grid-template-columns: 1fr;
    gap: 14px 20px;
  }

  .radio-stack {
    display: flex;
    flex-direction: column;
    border-top: 1px solid var(--ysl-border-subtle);
  }

  .address-radio-row {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    padding: 14px 4px;
    min-height: 48px;
    border-bottom: 1px solid var(--ysl-border-subtle);
  }

  .radio-title {
    display: block;
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }

  .radio-sub {
    display: block;
    margin-top: 4px;
    font-size: 10px;
    line-height: 1.5;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    color: var(--ysl-ink-secondary);
  }

  .radio-fieldset {
    border: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
  }

  .checkout-summary {
    padding: 24px;
    background: var(--ysl-surface-product);
    display: flex;
    flex-direction: column;
    gap: 20px;
    align-self: start;
  }

  .summary-list {
    list-style: none;
    margin: 0;
    padding: 0;
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .summary-item {
    display: grid;
    grid-template-columns: 64px 1fr;
    gap: 12px;
    align-items: start;
  }

  .summary-thumb {
    width: 64px;
    height: 80px;
    object-fit: cover;
    background: var(--ysl-canvas);
  }

  .summary-meta {
    display: flex;
    flex-direction: column;
    gap: 4px;
    min-width: 0;
  }

  .item-name {
    font-size: 11px;
    font-weight: 500;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }

  .item-sub {
    font-size: 10px;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    color: var(--ysl-ink-secondary-on-stone);
  }

  .item-price {
    font-size: 11px;
    font-weight: 700;
  }

  .totals-block {
    padding-top: 16px;
    border-top: 1px solid var(--ysl-border-strong);
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .total-line {
    display: flex;
    justify-content: space-between;
    font-size: 11px;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }

  .total-line.grand {
    padding-top: 10px;
    border-top: 1px solid var(--ysl-border-subtle);
    font-weight: 700;
  }

  .confirm-box {
    max-width: 640px;
    margin: 0 auto;
    display: flex;
    flex-direction: column;
    gap: 18px;
    text-align: center;
  }

  .confirm-num {
    margin: 0;
    font-size: 14px;
    font-weight: 700;
    letter-spacing: 0.08em;
  }

  .transfer-panel {
    margin-top: 12px;
    padding: 28px 24px;
    background: var(--ysl-surface-product);
    text-align: left;
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .bank-line {
    margin: 0;
    padding: 12px 14px;
    background: var(--ysl-canvas);
    border: 1px solid var(--ysl-border-strong);
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.06em;
  }

  .proof-form {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .file-input {
    min-height: 44px;
    padding: 10px 0;
    font-size: 11px;
  }

  .confirm-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
  }

  .status-feedback {
    margin: 0;
    padding: 10px 14px;
    border-left: 2px solid var(--ysl-border-strong);
    background: var(--ysl-canvas);
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }

  .text-btn {
    min-height: 44px;
    padding: 0 6px;
    border: none;
    background: transparent;
    font-size: 10px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  .full-width {
    width: 100%;
  }

  @media (min-width: 720px) {
    .checkout-shell {
      padding: 48px 32px 112px;
    }

    .form-grid-2 {
      grid-template-columns: repeat(2, 1fr);
    }
  }

  @media (min-width: 1024px) {
    .checkout-grid {
      grid-template-columns: minmax(0, 1.25fr) minmax(360px, 0.75fr);
      gap: 56px;
    }

    .checkout-summary {
      position: sticky;
      top: calc(var(--ysl-header-height-desktop) + 24px);
    }
  }
</style>
