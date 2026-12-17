<script lang="ts">
  import { apiLogin, apiRegister, formatIDR } from '../lib/api';
  import { authState, bagState, wishlistState } from '../lib/stores.svelte';

  let mode = $state<'login' | 'register'>('login');
  let email = $state('');
  let password = $state('');
  let salutation = $state('MR');
  let firstName = $state('');
  let lastName = $state('');
  let phone = $state('');
  let submitting = $state(false);
  let formError = $state('');

  async function handleSubmit(e: SubmitEvent) {
    e.preventDefault();
    formError = '';

    if (!email.trim() || !email.includes('@')) {
      formError = 'ENTER A VALID EMAIL ADDRESS.';
      return;
    }
    if (password.length < 8) {
      formError = 'PASSWORD MUST BE AT LEAST 8 CHARACTERS.';
      return;
    }
    if (mode === 'register' && !firstName.trim()) {
      formError = 'FIRST NAME IS REQUIRED TO CREATE AN ACCOUNT.';
      return;
    }

    submitting = true;
    try {
      if (mode === 'login') {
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
      formError = err instanceof Error ? err.message.toUpperCase() : 'AUTHENTICATION FAILED.';
    } finally {
      submitting = false;
    }
  }
</script>

<section class="account-shell">
  {#if authState.loading && !authState.initialized}
    <div class="ysl-state-box">
      <h1 class="ysl-state-title">CHECKING ACCOUNT SESSION...</h1>
    </div>
  {:else if authState.user}
    <div class="account-card">
      <h1 class="account-title">CLIENT ACCOUNT</h1>
      <p class="account-meta">
        {authState.user.salutation} {authState.user.first_name} {authState.user.last_name}
      </p>
      <p class="account-sub">{authState.user.email} ({authState.user.role})</p>

      <div class="summary-grid">
        <div class="summary-cell">
          <span class="cell-label">SAVED WISHLIST</span>
          <span class="cell-val ysl-price">{wishlistState.count} PIECES</span>
        </div>
        <div class="summary-cell">
          <span class="cell-label">SHOPPING BAG</span>
          <span class="cell-val ysl-price">{bagState.totalCount} PIECES ({formatIDR(bagState.subtotalIdr)})</span>
        </div>
      </div>

      <div class="account-actions">
        <a href="/shop" class="ysl-btn-primary">CONTINUE BROWSING</a>
        <button type="button" class="ysl-btn-secondary" onclick={() => void authState.signOut()}>
          SIGN OUT
        </button>
      </div>
    </div>
  {:else}
    <div class="account-card">
      <h1 class="account-title">{mode === 'login' ? 'CLIENT SIGN IN' : 'CREATE CLIENT ACCOUNT'}</h1>

      <div class="mode-tabs" role="tablist" aria-label="Authentication mode">
        <button
          type="button"
          role="tab"
          aria-selected={mode === 'login'}
          class="mode-tab"
          class:active={mode === 'login'}
          onclick={() => {
            mode = 'login';
            formError = '';
          }}
        >
          SIGN IN
        </button>
        <button
          type="button"
          role="tab"
          aria-selected={mode === 'register'}
          class="mode-tab"
          class:active={mode === 'register'}
          onclick={() => {
            mode = 'register';
            formError = '';
          }}
        >
          REGISTER
        </button>
      </div>

      <form class="auth-form" onsubmit={handleSubmit} novalidate>
        {#if formError}
          <p class="ysl-error-text" role="alert">{formError}</p>
        {/if}

        {#if mode === 'register'}
          <fieldset class="salutation-group">
            <legend class="ysl-label">SALUTATION</legend>
            <div class="salutation-row">
              <label class="ysl-radio-row">
                <input type="radio" class="ysl-radio" name="salutation" value="MR" bind:group={salutation} />
                MR
              </label>
              <label class="ysl-radio-row">
                <input type="radio" class="ysl-radio" name="salutation" value="MS" bind:group={salutation} />
                MS
              </label>
              <label class="ysl-radio-row">
                <input type="radio" class="ysl-radio" name="salutation" value="MX" bind:group={salutation} />
                MX
              </label>
            </div>
          </fieldset>

          <div class="ysl-field">
            <label for="acc-first-name" class="ysl-label">FIRST NAME *</label>
            <input
              id="acc-first-name"
              type="text"
              class="ysl-input-underline"
              placeholder="FIRST NAME"
              autocomplete="given-name"
              bind:value={firstName}
            />
          </div>

          <div class="ysl-field">
            <label for="acc-last-name" class="ysl-label">LAST NAME</label>
            <input
              id="acc-last-name"
              type="text"
              class="ysl-input-underline"
              placeholder="LAST NAME"
              autocomplete="family-name"
              bind:value={lastName}
            />
          </div>

          <div class="ysl-field">
            <label for="acc-phone" class="ysl-label">PHONE</label>
            <input
              id="acc-phone"
              type="tel"
              class="ysl-input-underline"
              placeholder="+628..."
              autocomplete="tel"
              bind:value={phone}
            />
          </div>
        {/if}

        <div class="ysl-field">
          <label for="acc-email" class="ysl-label">EMAIL *</label>
          <input
            id="acc-email"
            type="email"
            class="ysl-input-underline"
            placeholder="EMAIL@DOMAIN.COM"
            autocomplete="email"
            bind:value={email}
          />
        </div>

        <div class="ysl-field">
          <label for="acc-password" class="ysl-label">PASSWORD *</label>
          <input
            id="acc-password"
            type="password"
            class="ysl-input-underline"
            placeholder="MINIMUM 8 CHARACTERS"
            autocomplete={mode === 'login' ? 'current-password' : 'new-password'}
            bind:value={password}
          />
        </div>

        <button type="submit" class="ysl-btn-primary full-width" disabled={submitting}>
          {submitting ? 'PROCESSING...' : mode === 'login' ? 'SIGN IN' : 'CREATE ACCOUNT'}
        </button>
      </form>
    </div>
  {/if}
</section>

<style>
  .account-shell {
    max-width: 520px;
    margin: 0 auto;
    padding: 56px 20px 96px;
  }

  .account-card {
    display: flex;
    flex-direction: column;
    gap: 24px;
  }

  .account-title {
    margin: 0;
    font-size: 14px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    text-align: center;
  }

  .account-meta {
    margin: 0;
    font-size: 12px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    text-align: center;
  }

  .account-sub {
    margin: -16px 0 0;
    font-size: 11px;
    letter-spacing: 0.04em;
    color: var(--ysl-ink-secondary);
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

  .auth-form {
    display: flex;
    flex-direction: column;
    gap: 20px;
  }

  .salutation-group {
    border: none;
    margin: 0;
    padding: 0;
  }

  .salutation-row {
    display: flex;
    gap: 20px;
    margin-top: 4px;
  }

  .summary-grid {
    display: grid;
    grid-template-columns: 1fr;
    gap: 12px;
    border-top: 1px solid var(--ysl-border-subtle);
    border-bottom: 1px solid var(--ysl-border-subtle);
    padding: 20px 0;
  }

  .summary-cell {
    display: flex;
    justify-content: space-between;
    font-size: 11px;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }

  .cell-label {
    color: var(--ysl-ink-secondary);
  }

  .cell-val {
    font-weight: 700;
  }

  .account-actions {
    display: grid;
    grid-template-columns: 1fr;
    gap: 10px;
  }

  .full-width {
    width: 100%;
  }

  @media (min-width: 720px) {
    .account-actions {
      grid-template-columns: 1fr 1fr;
    }
  }
</style>
