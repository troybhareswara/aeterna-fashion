<script lang="ts">
  import { onMount } from 'svelte';
  import {
    apiCreateAddress,
    apiDeleteAddress,
    apiListAddresses,
    apiListClientOrders,
    apiLogin,
    apiRegister,
    apiUpdateAddress,
    apiUpdatePassword,
    apiUpdateProfile,
    apiUploadPaymentProof,
    formatIDR,
    type Address,
    type Order
  } from '../lib/api';
  import { authState, wishlistState } from '../lib/stores.svelte';

  type TabId = 'orders' | 'addresses' | 'wishlist' | 'profile';

  let authMode = $state<'login' | 'register'>('login');
  let email = $state('');
  let password = $state('');
  let salutation = $state('MR');
  let firstName = $state('');
  let lastName = $state('');
  let phone = $state('');
  let authSubmitting = $state(false);
  let authError = $state('');

  let activeTab = $state<TabId>('orders');
  let railCollapsed = $state(false);
  let dataLoadedForUserId = $state(0);

  let orders = $state<Order[]>([]);
  let ordersLoading = $state(false);
  let ordersError = $state('');
  let selectedOrderNumber = $state('');
  let proofUploading = $state(false);
  let proofFeedback = $state('');
  let proofError = $state('');
  let proofFiles = $state<FileList | null>(null);
  let proofBust = $state(0);

  let addresses = $state<Address[]>([]);
  let addressesLoading = $state(false);
  let addressesError = $state('');
  let addressFormOpen = $state(false);
  let editingAddressId = $state<number | null>(null);
  let addrLabel = $state('HOME');
  let addrRecipient = $state('');
  let addrPhone = $state('');
  let addrProvince = $state('');
  let addrCity = $state('');
  let addrDistrict = $state('');
  let addrPostal = $state('');
  let addrStreet = $state('');
  let addrDefault = $state(true);
  let addrSaving = $state(false);
  let addrFeedback = $state('');
  let addrFormError = $state('');

  let profSalutation = $state('MR');
  let profFirstName = $state('');
  let profLastName = $state('');
  let profPhone = $state('');
  let profSaving = $state(false);
  let profFeedback = $state('');
  let profError = $state('');

  let currentPassword = $state('');
  let newPassword = $state('');
  let passSaving = $state(false);
  let passFeedback = $state('');
  let passError = $state('');

  const selectedOrder = $derived<Order | null>(
    orders.find((o) => o.order_number === selectedOrderNumber) ?? orders[0] ?? null
  );

  onMount(() => {
    if (typeof window !== 'undefined') {
      const sp = new URLSearchParams(window.location.search);
      const qOrder = sp.get('order');
      if (qOrder) {
        selectedOrderNumber = qOrder;
        activeTab = 'orders';
      }
      const qTab = sp.get('tab');
      if (qTab === 'orders' || qTab === 'addresses' || qTab === 'wishlist' || qTab === 'profile') {
        activeTab = qTab;
      }
    }
  });

  $effect(() => {
    const u = authState.user;
    if (u && dataLoadedForUserId !== u.id) {
      dataLoadedForUserId = u.id;
      profSalutation = u.salutation || 'MR';
      profFirstName = u.first_name || '';
      profLastName = u.last_name || '';
      profPhone = u.phone || '';
      void loadOrders();
      void loadAddresses();
    } else if (!u) {
      dataLoadedForUserId = 0;
      orders = [];
      addresses = [];
    }
  });

  async function handleAuthSubmit(e: SubmitEvent) {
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
      authError = 'FIRST NAME IS REQUIRED TO CREATE AN ACCOUNT.';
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

  async function loadOrders() {
    ordersLoading = true;
    ordersError = '';
    try {
      const res = await apiListClientOrders();
      orders = res.items;
      if (!selectedOrderNumber && res.items[0]) {
        selectedOrderNumber = res.items[0].order_number;
      }
    } catch (err) {
      ordersError = err instanceof Error ? err.message : 'Unable to load orders';
    } finally {
      ordersLoading = false;
    }
  }

  async function handleProofUpload(e: SubmitEvent) {
    e.preventDefault();
    if (!selectedOrder || !authState.csrfToken) return;
    proofError = '';
    proofFeedback = '';
    const file = proofFiles?.[0];
    if (!file) {
      proofError = 'SELECT A JPEG, PNG, OR WEBP TRANSFER RECEIPT IMAGE FIRST.';
      return;
    }
    proofUploading = true;
    try {
      const res = await apiUploadPaymentProof(selectedOrder.order_number, file, authState.csrfToken);
      orders = orders.map((o) => (o.order_number === res.order.order_number ? res.order : o));
      proofBust = Date.now();
      proofFiles = null;
      proofFeedback = 'TRANSFER RECEIPT UPLOADED. STATUS UPDATED TO PAYMENT_REVIEW.';
    } catch (err) {
      proofError = err instanceof Error ? err.message.toUpperCase() : 'RECEIPT UPLOAD FAILED.';
    } finally {
      proofUploading = false;
    }
  }

  async function loadAddresses() {
    addressesLoading = true;
    addressesError = '';
    try {
      const res = await apiListAddresses();
      addresses = res.items;
    } catch (err) {
      addressesError = err instanceof Error ? err.message : 'Unable to load address book';
    } finally {
      addressesLoading = false;
    }
  }

  function startNewAddress() {
    editingAddressId = null;
    addrLabel = 'HOME';
    addrRecipient = authState.user ? `${authState.user.first_name} ${authState.user.last_name}`.trim() : '';
    addrPhone = authState.user?.phone ?? '';
    addrProvince = '';
    addrCity = '';
    addrDistrict = '';
    addrPostal = '';
    addrStreet = '';
    addrDefault = addresses.length === 0;
    addrFormError = '';
    addrFeedback = '';
    addressFormOpen = true;
  }

  function startEditAddress(a: Address) {
    editingAddressId = a.id;
    addrLabel = a.label;
    addrRecipient = a.recipient_name;
    addrPhone = a.phone;
    addrProvince = a.province;
    addrCity = a.city;
    addrDistrict = a.district;
    addrPostal = a.postal_code;
    addrStreet = a.street_address;
    addrDefault = a.is_default;
    addrFormError = '';
    addrFeedback = '';
    addressFormOpen = true;
  }

  async function handleSaveAddress(e: SubmitEvent) {
    e.preventDefault();
    if (!authState.csrfToken) return;
    addrFormError = '';
    addrFeedback = '';
    if (!addrRecipient.trim() || !addrPhone.trim() || !addrCity.trim() || !addrStreet.trim()) {
      addrFormError = 'RECIPIENT NAME, PHONE, CITY, AND STREET ADDRESS ARE REQUIRED.';
      return;
    }
    addrSaving = true;
    try {
      const payload = {
        label: addrLabel.trim() || 'PRIMARY',
        recipient_name: addrRecipient.trim(),
        phone: addrPhone.trim(),
        province: addrProvince.trim(),
        city: addrCity.trim(),
        district: addrDistrict.trim(),
        postal_code: addrPostal.trim(),
        street_address: addrStreet.trim(),
        is_default: addrDefault
      };
      if (editingAddressId) {
        await apiUpdateAddress(editingAddressId, payload, authState.csrfToken);
        addrFeedback = 'ADDRESS UPDATED.';
      } else {
        await apiCreateAddress(payload, authState.csrfToken);
        addrFeedback = 'ADDRESS SAVED.';
      }
      addressFormOpen = false;
      await loadAddresses();
    } catch (err) {
      addrFormError = err instanceof Error ? err.message.toUpperCase() : 'FAILED TO SAVE ADDRESS.';
    } finally {
      addrSaving = false;
    }
  }

  async function setPrimaryAddress(a: Address) {
    if (!authState.csrfToken) return;
    try {
      await apiUpdateAddress(
        a.id,
        {
          label: a.label,
          recipient_name: a.recipient_name,
          phone: a.phone,
          province: a.province,
          city: a.city,
          district: a.district,
          postal_code: a.postal_code,
          street_address: a.street_address,
          is_default: true
        },
        authState.csrfToken
      );
      await loadAddresses();
    } catch (err) {
      addressesError = err instanceof Error ? err.message : 'Unable to update default address';
    }
  }

  async function removeAddress(id: number) {
    if (!authState.csrfToken) return;
    try {
      await apiDeleteAddress(id, authState.csrfToken);
      await loadAddresses();
    } catch (err) {
      addressesError = err instanceof Error ? err.message : 'Unable to delete address';
    }
  }

  async function handleSaveProfile(e: SubmitEvent) {
    e.preventDefault();
    if (!authState.csrfToken) return;
    profError = '';
    profFeedback = '';
    if (!profFirstName.trim()) {
      profError = 'FIRST NAME IS REQUIRED.';
      return;
    }
    profSaving = true;
    try {
      const res = await apiUpdateProfile(
        {
          salutation: profSalutation,
          first_name: profFirstName.trim(),
          last_name: profLastName.trim(),
          phone: profPhone.trim()
        },
        authState.csrfToken
      );
      authState.updateUser(res.user);
      profFeedback = 'PROFILE UPDATED.';
    } catch (err) {
      profError = err instanceof Error ? err.message.toUpperCase() : 'FAILED TO UPDATE PROFILE.';
    } finally {
      profSaving = false;
    }
  }

  async function handleSavePassword(e: SubmitEvent) {
    e.preventDefault();
    if (!authState.csrfToken) return;
    passError = '';
    passFeedback = '';
    if (currentPassword.length < 8 || newPassword.length < 8) {
      passError = 'CURRENT AND NEW PASSWORD MUST BE AT LEAST 8 CHARACTERS.';
      return;
    }
    passSaving = true;
    try {
      await apiUpdatePassword(currentPassword, newPassword, authState.csrfToken);
      currentPassword = '';
      newPassword = '';
      passFeedback = 'PASSWORD UPDATED. OTHER SESSIONS REVOKED.';
    } catch (err) {
      passError = err instanceof Error ? err.message.toUpperCase() : 'PASSWORD UPDATE FAILED.';
    } finally {
      passSaving = false;
    }
  }
</script>

{#if authState.loading && !authState.initialized}
  <section class="auth-shell">
    <div class="ysl-state-box">
      <h1 class="ysl-state-title">CHECKING ACCOUNT SESSION...</h1>
    </div>
  </section>
{:else if !authState.user}
  <section class="auth-shell">
    <div class="auth-card">
      <h1 class="auth-title">{authMode === 'login' ? 'CLIENT SIGN IN' : 'CREATE CLIENT ACCOUNT'}</h1>

      <div class="mode-tabs" role="tablist" aria-label="Authentication mode">
        <button
          type="button"
          role="tab"
          aria-selected={authMode === 'login'}
          class="mode-tab"
          class:active={authMode === 'login'}
          onclick={() => {
            authMode = 'login';
            authError = '';
          }}
        >
          SIGN IN
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={authMode === 'register'}
          class="mode-tab"
          class:active={authMode === 'register'}
          onclick={() => {
            authMode = 'register';
            authError = '';
          }}
        >
          REGISTER
        </button>
      </div>

      <form class="auth-form" onsubmit={handleAuthSubmit} novalidate>
        {#if authError}
          <p class="ysl-error-text" role="alert">{authError}</p>
        {/if}

        {#if authMode === 'register'}
          <fieldset class="radio-fieldset">
            <legend class="ysl-label">SALUTATION</legend>
            <div class="radio-inline">
              <label class="ysl-radio-row">
                <input type="radio" class="ysl-radio" name="reg-salutation" value="MR" bind:group={salutation} />
                MR
              </label>
              <label class="ysl-radio-row">
                <input type="radio" class="ysl-radio" name="reg-salutation" value="MS" bind:group={salutation} />
                MS
              </label>
              <label class="ysl-radio-row">
                <input type="radio" class="ysl-radio" name="reg-salutation" value="MX" bind:group={salutation} />
                MX
              </label>
            </div>
          </fieldset>

          <div class="ysl-field">
            <label for="acc-first-name" class="ysl-label">FIRST NAME *</label>
            <input id="acc-first-name" type="text" class="ysl-input-underline" placeholder="FIRST NAME" autocomplete="given-name" bind:value={firstName} />
          </div>

          <div class="ysl-field">
            <label for="acc-last-name" class="ysl-label">LAST NAME</label>
            <input id="acc-last-name" type="text" class="ysl-input-underline" placeholder="LAST NAME" autocomplete="family-name" bind:value={lastName} />
          </div>

          <div class="ysl-field">
            <label for="acc-phone" class="ysl-label">PHONE</label>
            <input id="acc-phone" type="tel" class="ysl-input-underline" placeholder="+628..." autocomplete="tel" bind:value={phone} />
          </div>
        {/if}

        <div class="ysl-field">
          <label for="acc-email" class="ysl-label">EMAIL *</label>
          <input id="acc-email" type="email" class="ysl-input-underline" placeholder="EMAIL@DOMAIN.COM" autocomplete="email" bind:value={email} />
        </div>

        <div class="ysl-field">
          <label for="acc-password" class="ysl-label">PASSWORD *</label>
          <input id="acc-password" type="password" class="ysl-input-underline" placeholder="MINIMUM 8 CHARACTERS" autocomplete={authMode === 'login' ? 'current-password' : 'new-password'} bind:value={password} />
        </div>

        <button type="submit" class="ysl-btn-primary full-width" disabled={authSubmitting}>
          {authSubmitting ? 'PROCESSING...' : authMode === 'login' ? 'SIGN IN' : 'CREATE ACCOUNT'}
        </button>
      </form>
    </div>
  </section>
{:else}
  <div class="dossier-layout" class:collapsed={railCollapsed}>
    <aside class="dossier-rail no-print" aria-label="Client dossier navigation">
      <div class="rail-head">
        {#if !railCollapsed}
          <div class="rail-identity">
            <p class="rail-name">{authState.user.salutation} {authState.user.first_name} {authState.user.last_name}</p>
            <p class="rail-email">{authState.user.email}</p>
          </div>
        {/if}
        <button
          type="button"
          class="rail-collapse-btn"
          aria-label={railCollapsed ? 'Expand navigation rail' : 'Collapse navigation rail'}
          aria-expanded={!railCollapsed}
          onclick={() => (railCollapsed = !railCollapsed)}
        >
          {railCollapsed ? '>>' : '<<'}
        </button>
      </div>

      <nav class="rail-nav" aria-label="Client sections">
        {#if !railCollapsed}
          <p class="rail-group-label">CLIENT DOSSIER</p>
        {/if}
        <button
          type="button"
          class="rail-link"
          class:active={activeTab === 'orders'}
          aria-current={activeTab === 'orders' ? 'page' : undefined}
          onclick={() => (activeTab = 'orders')}
        >
          <span class="rail-code">01</span>
          {#if !railCollapsed}<span>ORDERS ({orders.length})</span>{/if}
        </button>
        <button
          type="button"
          class="rail-link"
          class:active={activeTab === 'addresses'}
          aria-current={activeTab === 'addresses' ? 'page' : undefined}
          onclick={() => (activeTab = 'addresses')}
        >
          <span class="rail-code">02</span>
          {#if !railCollapsed}<span>ADDRESS BOOK ({addresses.length})</span>{/if}
        </button>
        <button
          type="button"
          class="rail-link"
          class:active={activeTab === 'wishlist'}
          aria-current={activeTab === 'wishlist' ? 'page' : undefined}
          onclick={() => (activeTab = 'wishlist')}
        >
          <span class="rail-code">03</span>
          {#if !railCollapsed}<span>WISHLIST ({wishlistState.count})</span>{/if}
        </button>

        {#if !railCollapsed}
          <p class="rail-group-label">ACCOUNT</p>
        {/if}
        <button
          type="button"
          class="rail-link"
          class:active={activeTab === 'profile'}
          aria-current={activeTab === 'profile' ? 'page' : undefined}
          onclick={() => (activeTab = 'profile')}
        >
          <span class="rail-code">04</span>
          {#if !railCollapsed}<span>PROFILE &amp; SECURITY</span>{/if}
        </button>

        {#if authState.user.role === 'ADMIN'}
          <a href="/admin" class="rail-link">
            <span class="rail-code">AD</span>
            {#if !railCollapsed}<span>ADMIN WORKSPACE</span>{/if}
          </a>
        {/if}

        <button type="button" class="rail-link signout-link" onclick={() => void authState.signOut()}>
          <span class="rail-code">EX</span>
          {#if !railCollapsed}<span>SIGN OUT</span>{/if}
        </button>
      </nav>
    </aside>

    <div class="mobile-tab-bar no-print" role="tablist" aria-label="Client account sections">
      <button type="button" role="tab" aria-selected={activeTab === 'orders'} class="mobile-tab" class:active={activeTab === 'orders'} onclick={() => (activeTab = 'orders')}>ORDERS</button>
      <button type="button" role="tab" aria-selected={activeTab === 'addresses'} class="mobile-tab" class:active={activeTab === 'addresses'} onclick={() => (activeTab = 'addresses')}>ADDRESSES</button>
      <button type="button" role="tab" aria-selected={activeTab === 'wishlist'} class="mobile-tab" class:active={activeTab === 'wishlist'} onclick={() => (activeTab = 'wishlist')}>WISHLIST</button>
      <button type="button" role="tab" aria-selected={activeTab === 'profile'} class="mobile-tab" class:active={activeTab === 'profile'} onclick={() => (activeTab = 'profile')}>PROFILE</button>
    </div>

    <section class="dossier-main">
      <header class="dossier-header no-print">
        <div>
          <h1 class="dossier-h1">
            {#if activeTab === 'orders'}CLIENT ORDERS
            {:else if activeTab === 'addresses'}ADDRESS BOOK
            {:else if activeTab === 'wishlist'}SAVED WISHLIST
            {:else}PROFILE &amp; SECURITY
            {/if}
          </h1>
          <p class="dossier-sub">{authState.user.email} ({authState.user.role})</p>
        </div>
        <div class="header-actions">
          <a href="/checkout" class="ysl-btn-secondary">CHECKOUT</a>
          <button type="button" class="ysl-btn-secondary mobile-signout" onclick={() => void authState.signOut()}>SIGN OUT</button>
        </div>
      </header>

      {#if activeTab === 'orders'}
        {#if ordersLoading}
          <div class="ysl-state-box">
            <p class="ysl-state-title">LOADING CLIENT ORDERS...</p>
          </div>
        {:else if ordersError}
          <div class="ysl-state-box">
            <p class="ysl-state-title">UNABLE TO LOAD ORDERS</p>
            <p class="ysl-state-copy">{ordersError}</p>
            <button type="button" class="ysl-btn-secondary" onclick={() => void loadOrders()}>RETRY</button>
          </div>
        {:else if orders.length === 0}
          <div class="ysl-state-box">
            <p class="ysl-state-title">NO ORDERS RECORDED YET</p>
            <p class="ysl-state-copy">YOUR CONFIRMED AETERNA ORDERS AND INVOICES WILL APPEAR HERE.</p>
            <a href="/shop" class="ysl-btn-primary">BROWSE CATALOG</a>
          </div>
        {:else}
          <div class="orders-split">
            <ul class="order-ledger no-print">
              {#each orders as ord (ord.id)}
                <li>
                  <button
                    type="button"
                    class="order-row-btn"
                    class:active={selectedOrder?.order_number === ord.order_number}
                    onclick={() => {
                      selectedOrderNumber = ord.order_number;
                      proofFeedback = '';
                      proofError = '';
                    }}
                  >
                    <span class="row-num">{ord.order_number}</span>
                    <span class="row-status">{ord.status}</span>
                    <span class="row-total ysl-price">{formatIDR(ord.total_idr)}</span>
                  </button>
                </li>
              {/each}
            </ul>

            {#if selectedOrder}
              <article class="invoice-dossier">
                <div class="invoice-head">
                  <div>
                    <h2 class="section-h2">INVOICE {selectedOrder.order_number}</h2>
                    <p class="meta-line">PLACED {selectedOrder.created_at} / STATUS: {selectedOrder.status}</p>
                  </div>
                  <button type="button" class="ysl-btn-secondary no-print" onclick={() => window.print()}>
                    PRINT INVOICE
                  </button>
                </div>

                <div class="meta-grid">
                  <div>
                    <p class="ysl-label">DELIVERY DESTINATION</p>
                    <p class="meta-body">
                      {selectedOrder.shipping_snapshot.recipient_name}<br />
                      {selectedOrder.shipping_snapshot.phone}<br />
                      {selectedOrder.shipping_snapshot.street_address}, {selectedOrder.shipping_snapshot.district}<br />
                      {selectedOrder.shipping_snapshot.city}, {selectedOrder.shipping_snapshot.province} {selectedOrder.shipping_snapshot.postal_code}
                    </p>
                  </div>
                  <div>
                    <p class="ysl-label">DISPATCH &amp; PAYMENT</p>
                    <p class="meta-body">
                      METHOD: {selectedOrder.payment_method}<br />
                      COURIER: {selectedOrder.courier_name || 'AETERNA COURIER'}<br />
                      TRACKING: {selectedOrder.tracking_number || 'PENDING DISPATCH'}
                    </p>
                    {#if selectedOrder.review_note}
                      <p class="meta-body">NOTE: {selectedOrder.review_note}</p>
                    {/if}
                  </div>
                </div>

                <table class="ledger-table">
                  <thead>
                    <tr>
                      <th>PIECE &amp; SKU</th>
                      <th>QTY</th>
                      <th class="num-col">AMOUNT</th>
                    </tr>
                  </thead>
                  <tbody>
                    {#each selectedOrder.items as it (it.id)}
                      <tr>
                        <td>
                          <div class="item-title">{it.product_name_snapshot}</div>
                          <div class="item-sku">{it.sku_snapshot} / {it.color_snapshot} / {it.size_snapshot}</div>
                        </td>
                        <td class="ysl-price">{it.quantity}</td>
                        <td class="num-col ysl-price">{formatIDR(it.unit_price_idr * it.quantity)}</td>
                      </tr>
                    {/each}
                  </tbody>
                </table>

                <div class="totals-ledger">
                  <div class="total-row">
                    <span>SUBTOTAL</span>
                    <span class="ysl-price">{formatIDR(selectedOrder.subtotal_idr)}</span>
                  </div>
                  <div class="total-row">
                    <span>SHIPPING</span>
                    <span class="ysl-price">{selectedOrder.shipping_fee_idr === 0 ? 'COMPLIMENTARY' : formatIDR(selectedOrder.shipping_fee_idr)}</span>
                  </div>
                  <div class="total-row grand-total">
                    <span>TOTAL (IDR)</span>
                    <span class="ysl-price">{formatIDR(selectedOrder.total_idr)}</span>
                  </div>
                </div>

                {#if selectedOrder.status === 'PENDING_PAYMENT' || selectedOrder.status === 'PAYMENT_REVIEW'}
                  <form class="proof-block no-print" onsubmit={handleProofUpload}>
                    <h3 class="section-h3">BANK TRANSFER VERIFICATION</h3>
                    <p class="meta-body">
                      TRANSFER EXACT TOTAL {formatIDR(selectedOrder.total_idr)} TO AETERNA ATELIER INDONESIA (BCA 0123456789) AND UPLOAD YOUR RECEIPT BELOW.
                    </p>
                    {#if proofError}
                      <p class="ysl-error-text" role="alert">{proofError}</p>
                    {/if}
                    {#if proofFeedback}
                      <p class="status-feedback" role="status">{proofFeedback}</p>
                    {/if}
                    <div class="ysl-field">
                      <label for="client-proof-file" class="ysl-label">TRANSFER RECEIPT IMAGE (JPG, PNG, WEBP MAX 5 MB)</label>
                      <input
                        id="client-proof-file"
                        type="file"
                        accept="image/jpeg,image/png,image/webp"
                        class="file-input"
                        bind:files={proofFiles}
                      />
                    </div>
                    <button type="submit" class="ysl-btn-primary" disabled={proofUploading}>
                      {proofUploading ? 'UPLOADING...' : selectedOrder.has_payment_proof ? 'REPLACE TRANSFER PROOF' : 'UPLOAD TRANSFER PROOF'}
                    </button>
                  </form>
                {/if}

                {#if selectedOrder.has_payment_proof}
                  <div class="proof-preview-block no-print">
                    <p class="ysl-label">SUBMITTED TRANSFER RECEIPT</p>
                    <img
                      src={`/api/account/orders/${encodeURIComponent(selectedOrder.order_number)}/payment-proof?v=${proofBust}`}
                      alt={`Transfer receipt for ${selectedOrder.order_number}`}
                      width="400"
                      height="500"
                      class="proof-img"
                    />
                  </div>
                {/if}
              </article>
            {/if}
          </div>
        {/if}

      {:else if activeTab === 'addresses'}
        <div class="section-bar">
          <button type="button" class="ysl-btn-primary" onclick={startNewAddress}>+ ADD ADDRESS</button>
        </div>

        {#if addrFeedback}
          <p class="status-feedback" role="status">{addrFeedback}</p>
        {/if}

        {#if addressFormOpen}
          <form class="ledger-form" onsubmit={handleSaveAddress} novalidate>
            <h2 class="section-h2">{editingAddressId ? 'EDIT ADDRESS' : 'NEW DELIVERY ADDRESS'}</h2>
            {#if addrFormError}
              <p class="ysl-error-text" role="alert">{addrFormError}</p>
            {/if}
            <div class="form-grid-2">
              <div class="ysl-field">
                <label for="addr-label" class="ysl-label">ADDRESS LABEL</label>
                <input id="addr-label" type="text" class="ysl-input-underline" placeholder="HOME / OFFICE" bind:value={addrLabel} />
              </div>
              <div class="ysl-field">
                <label for="addr-recipient" class="ysl-label">RECIPIENT FULL NAME *</label>
                <input id="addr-recipient" type="text" class="ysl-input-underline" placeholder="RECIPIENT FULL NAME" bind:value={addrRecipient} />
              </div>
              <div class="ysl-field">
                <label for="addr-phone" class="ysl-label">PHONE *</label>
                <input id="addr-phone" type="tel" class="ysl-input-underline" placeholder="+628..." bind:value={addrPhone} />
              </div>
              <div class="ysl-field">
                <label for="addr-province" class="ysl-label">PROVINCE</label>
                <input id="addr-province" type="text" class="ysl-input-underline" placeholder="DKI JAKARTA" bind:value={addrProvince} />
              </div>
              <div class="ysl-field">
                <label for="addr-city" class="ysl-label">CITY / REGENCY *</label>
                <input id="addr-city" type="text" class="ysl-input-underline" placeholder="JAKARTA SELATAN" bind:value={addrCity} />
              </div>
              <div class="ysl-field">
                <label for="addr-district" class="ysl-label">DISTRICT</label>
                <input id="addr-district" type="text" class="ysl-input-underline" placeholder="KEBAYORAN BARU" bind:value={addrDistrict} />
              </div>
              <div class="ysl-field">
                <label for="addr-postal" class="ysl-label">POSTAL CODE</label>
                <input id="addr-postal" type="text" class="ysl-input-underline" placeholder="12110" bind:value={addrPostal} />
              </div>
              <div class="ysl-field">
                <label for="addr-street" class="ysl-label">STREET ADDRESS *</label>
                <input id="addr-street" type="text" class="ysl-input-underline" placeholder="STREET NAME AND NUMBER" bind:value={addrStreet} />
              </div>
            </div>
            <label class="checkbox-row">
              <input type="checkbox" bind:checked={addrDefault} />
              SET AS PRIMARY SHIPPING ADDRESS
            </label>
            <div class="form-actions">
              <button type="submit" class="ysl-btn-primary" disabled={addrSaving}>
                {addrSaving ? 'SAVING...' : 'SAVE ADDRESS'}
              </button>
              <button type="button" class="ysl-btn-secondary" onclick={() => (addressFormOpen = false)}>CANCEL</button>
            </div>
          </form>
        {/if}

        {#if addressesLoading}
          <div class="ysl-state-box">
            <p class="ysl-state-title">LOADING ADDRESS BOOK...</p>
          </div>
        {:else if addressesError}
          <div class="ysl-state-box">
            <p class="ysl-state-title">UNABLE TO LOAD ADDRESSES</p>
            <p class="ysl-state-copy">{addressesError}</p>
            <button type="button" class="ysl-btn-secondary" onclick={() => void loadAddresses()}>RETRY</button>
          </div>
        {:else if addresses.length === 0}
          <div class="ysl-state-box">
            <p class="ysl-state-title">NO SAVED ADDRESSES</p>
            <p class="ysl-state-copy">ADD AN INDONESIAN DELIVERY ADDRESS FOR FASTER CHECKOUT.</p>
          </div>
        {:else}
          <ul class="address-list">
            {#each addresses as a (a.id)}
              <li class="address-row">
                <div>
                  <p class="address-head">
                    {a.label} {#if a.is_default}<span>(PRIMARY)</span>{/if}
                  </p>
                  <p class="meta-body">
                    {a.recipient_name} / {a.phone}<br />
                    {a.street_address}, {a.district}, {a.city}, {a.province} {a.postal_code}
                  </p>
                </div>
                <div class="row-actions">
                  {#if !a.is_default}
                    <button type="button" class="text-btn" onclick={() => void setPrimaryAddress(a)}>SET PRIMARY</button>
                  {/if}
                  <button type="button" class="text-btn" onclick={() => startEditAddress(a)}>EDIT</button>
                  <button type="button" class="text-btn" onclick={() => void removeAddress(a.id)}>DELETE</button>
                </div>
              </li>
            {/each}
          </ul>
        {/if}

      {:else if activeTab === 'wishlist'}
        {#if wishlistState.items.length === 0}
          <div class="ysl-state-box">
            <p class="ysl-state-title">YOUR WISHLIST IS EMPTY</p>
            <p class="ysl-state-copy">SAVE PIECES FROM THE CATALOG TO ACCESS THEM ACROSS DEVICES.</p>
            <a href="/shop" class="ysl-btn-primary">BROWSE CATALOG</a>
          </div>
        {:else}
          <div class="wishlist-grid">
            {#each wishlistState.items as item (item.id)}
              <article class="wish-item">
                <a href={`/product?slug=${encodeURIComponent(item.slug)}`} class="wish-frame">
                  {#if item.media[0]}
                    <img src={item.media[0].file_path} alt={item.name} width="800" height="1000" loading="lazy" />
                  {/if}
                </a>
                <a href={`/product?slug=${encodeURIComponent(item.slug)}`} class="wish-name">{item.name}</a>
                <p class="wish-price ysl-price">{formatIDR(item.price_idr)}</p>
                <div class="row-actions">
                  <a href={`/product?slug=${encodeURIComponent(item.slug)}`} class="text-btn">VIEW PIECE</a>
                  <button type="button" class="text-btn" onclick={() => void wishlistState.toggle(item)}>REMOVE</button>
                </div>
              </article>
            {/each}
          </div>
        {/if}

      {:else}
        <div class="profile-grid">
          <form class="ledger-form" onsubmit={handleSaveProfile} novalidate>
            <h2 class="section-h2">CLIENT PROFILE</h2>
            {#if profError}
              <p class="ysl-error-text" role="alert">{profError}</p>
            {/if}
            {#if profFeedback}
              <p class="status-feedback" role="status">{profFeedback}</p>
            {/if}
            <fieldset class="radio-fieldset">
              <legend class="ysl-label">SALUTATION</legend>
              <div class="radio-inline">
                <label class="ysl-radio-row">
                  <input type="radio" class="ysl-radio" name="prof-sal" value="MR" bind:group={profSalutation} />
                  MR
                </label>
                <label class="ysl-radio-row">
                  <input type="radio" class="ysl-radio" name="prof-sal" value="MS" bind:group={profSalutation} />
                  MS
                </label>
                <label class="ysl-radio-row">
                  <input type="radio" class="ysl-radio" name="prof-sal" value="MX" bind:group={profSalutation} />
                  MX
                </label>
              </div>
            </fieldset>
            <div class="ysl-field">
              <label for="prof-first" class="ysl-label">FIRST NAME *</label>
              <input id="prof-first" type="text" class="ysl-input-underline" bind:value={profFirstName} />
            </div>
            <div class="ysl-field">
              <label for="prof-last" class="ysl-label">LAST NAME</label>
              <input id="prof-last" type="text" class="ysl-input-underline" bind:value={profLastName} />
            </div>
            <div class="ysl-field">
              <label for="prof-phone" class="ysl-label">PHONE</label>
              <input id="prof-phone" type="tel" class="ysl-input-underline" placeholder="+628..." bind:value={profPhone} />
            </div>
            <button type="submit" class="ysl-btn-primary" disabled={profSaving}>
              {profSaving ? 'SAVING...' : 'SAVE PROFILE'}
            </button>
          </form>

          <form class="ledger-form" onsubmit={handleSavePassword} novalidate>
            <h2 class="section-h2">SECURITY &amp; PASSWORD</h2>
            {#if passError}
              <p class="ysl-error-text" role="alert">{passError}</p>
            {/if}
            {#if passFeedback}
              <p class="status-feedback" role="status">{passFeedback}</p>
            {/if}
            <div class="ysl-field">
              <label for="sec-current" class="ysl-label">CURRENT PASSWORD *</label>
              <input id="sec-current" type="password" class="ysl-input-underline" autocomplete="current-password" bind:value={currentPassword} />
            </div>
            <div class="ysl-field">
              <label for="sec-new" class="ysl-label">NEW PASSWORD *</label>
              <input id="sec-new" type="password" class="ysl-input-underline" placeholder="MINIMUM 8 CHARACTERS" autocomplete="new-password" bind:value={newPassword} />
            </div>
            <button type="submit" class="ysl-btn-primary" disabled={passSaving}>
              {passSaving ? 'UPDATING...' : 'UPDATE PASSWORD'}
            </button>
          </form>
        </div>
      {/if}
    </section>
  </div>
{/if}

<style>
  .auth-shell {
    max-width: 520px;
    margin: 0 auto;
    padding: 56px 20px 96px;
  }

  .auth-card,
  .auth-form {
    display: flex;
    flex-direction: column;
    gap: 20px;
  }

  .auth-title {
    margin: 0;
    font-size: 14px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    text-align: center;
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
    font-weight: 500;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: var(--ysl-ink-secondary);
  }

  .mode-tab.active {
    color: var(--ysl-ink-primary);
    border-bottom-color: var(--ysl-border-strong);
    font-weight: 700;
  }

  .radio-fieldset {
    border: none;
    margin: 0;
    padding: 0;
  }

  .radio-inline {
    display: flex;
    flex-wrap: wrap;
    gap: 20px;
  }

  .dossier-layout {
    display: grid;
    grid-template-columns: 1fr;
    grid-template-rows: auto 1fr;
    min-height: calc(100dvh - 80px);
    background: var(--ysl-canvas);
  }

  .dossier-rail {
    display: none;
  }

  .mobile-tab-bar {
    display: flex;
    flex-wrap: wrap;
    border-bottom: 1px solid var(--ysl-border-subtle);
    padding: 0 12px;
    gap: 4px;
  }

  .mobile-tab {
    min-height: 44px;
    padding: 0 12px;
    border: none;
    border-bottom: 2px solid transparent;
    background: transparent;
    font-size: 10px;
    font-weight: 500;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    color: var(--ysl-ink-secondary);
  }

  .mobile-tab.active {
    color: var(--ysl-ink-primary);
    border-bottom-color: var(--ysl-border-strong);
    font-weight: 700;
  }

  .dossier-main {
    padding: 28px 16px 80px;
    min-width: 0;
  }

  .dossier-header {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    align-items: flex-end;
    gap: 16px;
    padding-bottom: 24px;
    margin-bottom: 32px;
    border-bottom: 1px solid var(--ysl-border-strong);
  }

  .dossier-h1 {
    margin: 0 0 6px;
    font-size: 14px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  .dossier-sub {
    margin: 0;
    font-size: 11px;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    color: var(--ysl-ink-secondary);
  }

  .header-actions {
    display: flex;
    gap: 8px;
  }

  .orders-split {
    display: grid;
    grid-template-columns: 1fr;
    gap: 32px;
  }

  .order-ledger {
    list-style: none;
    margin: 0;
    padding: 0;
    border-top: 1px solid var(--ysl-border-subtle);
  }

  .order-row-btn {
    width: 100%;
    min-height: 56px;
    padding: 12px 10px;
    border: none;
    border-bottom: 1px solid var(--ysl-border-subtle);
    border-left: 2px solid transparent;
    background: transparent;
    display: grid;
    grid-template-columns: 1fr auto;
    gap: 4px 12px;
    text-align: left;
  }

  .order-row-btn.active {
    border-left-color: var(--ysl-border-strong);
    background: var(--ysl-surface-product);
  }

  .row-num {
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }

  .row-status {
    grid-column: 1;
    font-size: 10px;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    color: var(--ysl-ink-secondary-on-stone);
  }

  .row-total {
    grid-column: 2;
    grid-row: 1 / span 2;
    align-self: center;
    font-size: 11px;
    font-weight: 500;
  }

  .invoice-dossier {
    display: flex;
    flex-direction: column;
    gap: 24px;
    min-width: 0;
  }

  .invoice-head {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
    padding-bottom: 16px;
    border-bottom: 1px solid var(--ysl-border-subtle);
  }

  .section-h2 {
    margin: 0;
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  .section-h3 {
    margin: 0;
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  .meta-line {
    margin: 6px 0 0;
    font-size: 10px;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    color: var(--ysl-ink-secondary);
  }

  .meta-grid {
    display: grid;
    grid-template-columns: 1fr;
    gap: 20px;
  }

  .meta-body {
    margin: 6px 0 0;
    font-size: 11px;
    line-height: 1.65;
    letter-spacing: 0.03em;
    text-transform: uppercase;
  }

  .ledger-table {
    width: 100%;
    border-collapse: collapse;
    font-size: 11px;
    text-transform: uppercase;
  }

  .ledger-table th {
    text-align: left;
    padding: 10px 4px;
    border-top: 1px solid var(--ysl-border-strong);
    border-bottom: 1px solid var(--ysl-border-strong);
    font-size: 10px;
    font-weight: 700;
    letter-spacing: 0.06em;
  }

  .ledger-table td {
    padding: 14px 4px;
    border-bottom: 1px solid var(--ysl-border-subtle);
    vertical-align: top;
  }

  .num-col {
    text-align: right;
  }

  .item-title {
    font-weight: 500;
    letter-spacing: 0.04em;
  }

  .item-sku {
    margin-top: 4px;
    font-size: 10px;
    color: var(--ysl-ink-secondary);
    letter-spacing: 0.04em;
  }

  .totals-ledger {
    display: flex;
    flex-direction: column;
    gap: 8px;
    max-width: 340px;
    margin-left: auto;
    width: 100%;
  }

  .total-row {
    display: flex;
    justify-content: space-between;
    font-size: 11px;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }

  .grand-total {
    padding-top: 10px;
    border-top: 1px solid var(--ysl-border-strong);
    font-weight: 700;
  }

  .proof-block {
    padding: 24px;
    background: var(--ysl-surface-product);
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .file-input {
    min-height: 44px;
    padding: 10px 0;
    font-size: 11px;
    text-transform: uppercase;
  }

  .proof-preview-block {
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .proof-img {
    max-width: 280px;
    height: auto;
    border: 1px solid var(--ysl-border-subtle);
    background: var(--ysl-surface-product);
  }

  .status-feedback {
    margin: 0;
    padding: 10px 14px;
    border-left: 2px solid var(--ysl-border-strong);
    background: var(--ysl-surface-product);
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }

  .section-bar {
    margin-bottom: 24px;
  }

  .ledger-form {
    display: flex;
    flex-direction: column;
    gap: 18px;
    padding-bottom: 32px;
    margin-bottom: 32px;
    border-bottom: 1px solid var(--ysl-border-subtle);
  }

  .form-grid-2 {
    display: grid;
    grid-template-columns: 1fr;
    gap: 16px 24px;
  }

  .checkbox-row {
    min-height: 44px;
    display: inline-flex;
    align-items: center;
    gap: 10px;
    font-size: 11px;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }

  .form-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .address-list {
    list-style: none;
    margin: 0;
    padding: 0;
    border-top: 1px solid var(--ysl-border-subtle);
  }

  .address-row {
    padding: 20px 0;
    border-bottom: 1px solid var(--ysl-border-subtle);
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 16px;
    align-items: center;
  }

  .address-head {
    margin: 0;
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  .row-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 12px;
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
    display: inline-flex;
    align-items: center;
  }

  .text-btn:hover {
    color: var(--ysl-ink-secondary);
  }

  .wishlist-grid {
    display: grid;
    grid-template-columns: repeat(2, 1fr);
    gap: 24px 8px;
  }

  .wish-item {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .wish-frame {
    aspect-ratio: 4 / 5;
    background: var(--ysl-surface-product);
    display: block;
  }

  .wish-frame img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .wish-name,
  .wish-price {
    margin: 0;
    font-size: 11px;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }

  .profile-grid {
    display: grid;
    grid-template-columns: 1fr;
    gap: 40px;
  }

  .full-width {
    width: 100%;
  }

  @media (min-width: 720px) {
    .dossier-main {
      padding: 36px 32px 96px;
    }

    .meta-grid,
    .form-grid-2,
    .profile-grid {
      grid-template-columns: repeat(2, 1fr);
    }

    .wishlist-grid {
      grid-template-columns: repeat(3, 1fr);
      gap: 28px 16px;
    }
  }

  @media (min-width: 1024px) {
    .dossier-layout {
      grid-template-columns: 260px minmax(0, 1fr);
      grid-template-rows: 1fr;
    }

    .dossier-layout.collapsed {
      grid-template-columns: 76px minmax(0, 1fr);
    }

    .mobile-tab-bar,
    .mobile-signout {
      display: none;
    }

    .dossier-rail {
      display: flex;
      flex-direction: column;
      border-right: 1px solid var(--ysl-border-subtle);
      padding: 28px 16px;
      gap: 24px;
    }

    .rail-head {
      display: flex;
      justify-content: space-between;
      align-items: flex-start;
      gap: 8px;
      padding-bottom: 16px;
      border-bottom: 1px solid var(--ysl-border-subtle);
    }

    .rail-name {
      margin: 0;
      font-size: 11px;
      font-weight: 700;
      letter-spacing: 0.06em;
      text-transform: uppercase;
    }

    .rail-email {
      margin: 4px 0 0;
      font-size: 10px;
      letter-spacing: 0.04em;
      color: var(--ysl-ink-secondary);
      word-break: break-all;
    }

    .rail-collapse-btn {
      width: 44px;
      height: 44px;
      flex-shrink: 0;
      border: 1px solid var(--ysl-border-subtle);
      background: var(--ysl-canvas);
      font-size: 10px;
      font-weight: 700;
      letter-spacing: 0.04em;
    }

    .rail-nav {
      display: flex;
      flex-direction: column;
      gap: 4px;
    }

    .rail-group-label {
      margin: 14px 0 6px;
      font-size: 10px;
      font-weight: 700;
      letter-spacing: 0.06em;
      color: var(--ysl-ink-secondary);
      text-transform: uppercase;
    }

    .rail-link {
      min-height: 44px;
      padding: 0 10px;
      border: none;
      border-left: 2px solid transparent;
      background: transparent;
      display: flex;
      align-items: center;
      gap: 10px;
      font-size: 11px;
      font-weight: 400;
      letter-spacing: 0.05em;
      text-transform: uppercase;
      text-align: left;
    }

    .rail-link.active {
      border-left-color: var(--ysl-border-strong);
      font-weight: 700;
    }

    .rail-code {
      font-size: 10px;
      font-weight: 700;
      min-width: 20px;
      font-variant-numeric: tabular-nums;
    }

    .signout-link {
      margin-top: 20px;
      border-top: 1px solid var(--ysl-border-subtle);
      padding-top: 12px;
    }

    .orders-split {
      grid-template-columns: 300px minmax(0, 1fr);
      gap: 40px;
    }
  }

  @media print {
    .no-print {
      display: none !important;
    }
  }
</style>
