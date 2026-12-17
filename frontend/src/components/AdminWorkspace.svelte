<script lang="ts">
  import {
    apiAdminCreateCollection,
    apiAdminCreateProduct,
    apiAdminCreateVariant,
    apiAdminDashboard,
    apiAdminDeleteCollection,
    apiAdminDeleteProduct,
    apiAdminDeleteProductMedia,
    apiAdminDeleteVariant,
    apiAdminGetProduct,
    apiAdminListAuditLogs,
    apiAdminListCollections,
    apiAdminListCustomers,
    apiAdminListOrders,
    apiAdminListProducts,
    apiAdminReviewPayment,
    apiAdminUpdateCollection,
    apiAdminUpdateOrderStatus,
    apiAdminUpdateProduct,
    apiAdminUpdateProductMedia,
    apiAdminUpdateVariant,
    apiAdminUploadProductMedia,
    apiGetCategories,
    apiLogin,
    formatIDR,
    type AuditLog,
    type Category,
    type Collection,
    type CustomerSummary,
    type DashboardMetrics,
    type Order,
    type Product,
    type ProductMedia,
    type ProductVariant
  } from '../lib/api';
  import { authState } from '../lib/stores.svelte';

  type SectionId = 'overview' | 'orders' | 'products' | 'collections' | 'clients' | 'audit';

  const ORDER_STATUSES = [
    '',
    'PENDING_PAYMENT',
    'PAYMENT_REVIEW',
    'PAID',
    'PROCESSING',
    'SHIPPED',
    'COMPLETED',
    'CANCELLED'
  ] as const;

  const AVAILABILITY_OPTIONS = [
    'AVAILABLE',
    'PRE-ORDER',
    'ONLINE EXCLUSIVE',
    'JOIN THE WAITLIST',
    'ARCHIVED'
  ] as const;

  const PUBLISH_OPTIONS = ['DRAFT', 'PUBLISHED'] as const;
  const DISPATCH_STATUSES = ['PROCESSING', 'SHIPPED', 'COMPLETED', 'CANCELLED'] as const;

  // Admin sign-in state
  let loginEmail = $state('');
  let loginPassword = $state('');
  let loginSubmitting = $state(false);
  let loginError = $state('');

  // Workspace navigation state
  let activeSection = $state<SectionId>('overview');
  let railCollapsed = $state(false);
  let loadedAdminUserId = $state(0);

  // Overview metrics
  let metrics = $state<DashboardMetrics | null>(null);
  let metricsLoading = $state(false);
  let metricsError = $state('');

  // Orders & Dispatch
  let orders = $state<Order[]>([]);
  let ordersLoading = $state(false);
  let ordersError = $state('');
  let orderStatusFilter = $state('');
  let selectedOrderId = $state<number | null>(null);
  let reviewNote = $state('');
  let reviewSubmitting = $state(false);
  let dispatchStatus = $state('PROCESSING');
  let dispatchCourier = $state('');
  let dispatchTracking = $state('');
  let dispatchSubmitting = $state(false);
  let orderFeedback = $state('');
  let orderActionError = $state('');
  let proofBust = $state(0);

  // Products, Variants & Media
  let categories = $state<Category[]>([]);
  let collections = $state<Collection[]>([]);
  let products = $state<Product[]>([]);
  let productsLoading = $state(false);
  let productsError = $state('');
  let productSearch = $state('');
  let productAvailFilter = $state('');
  let selectedProductId = $state<number | null>(null);
  let selectedProduct = $state<Product | null>(null);
  let productEditorMode = $state<'new' | 'edit'>('edit');
  let productDetailLoading = $state(false);
  let productSaving = $state(false);
  let productDeleting = $state(false);
  let productFeedback = $state('');
  let productFormError = $state('');

  let prodSkuBase = $state('');
  let prodSlug = $state('');
  let prodName = $state('');
  let prodCategoryId = $state<number>(0);
  let prodCollectionId = $state<string>('');
  let prodPriceIdr = $state<string>('0');
  let prodAvailability = $state('AVAILABLE');
  let prodPublish = $state('DRAFT');
  let prodDescription = $state('');
  let prodMaterial = $state('');
  let prodDimensions = $state('');
  let prodCare = $state('');

  // Variant editing & creation
  interface VariantDraft {
    id: number;
    sku: string;
    size_label: string;
    color_label: string;
    material_label: string;
    price_override_idr: string;
    stock_on_hand: string;
    stock_reserved: number;
    low_stock_threshold: string;
  }
  let variantDrafts = $state<VariantDraft[]>([]);
  let variantBusyId = $state<number | null>(null);
  let variantFeedback = $state('');
  let variantError = $state('');

  let newVarSku = $state('');
  let newVarSize = $state('');
  let newVarColor = $state('');
  let newVarMaterial = $state('');
  let newVarPriceOverride = $state('');
  let newVarStock = $state('1');
  let newVarThreshold = $state('2');
  let newVarSubmitting = $state(false);

  // Media editing & upload
  interface MediaDraft {
    id: number;
    file_path: string;
    role: 'STUDIO_CUTOUT' | 'EDITORIAL_MODEL';
    alt_text: string;
    sort_order: string;
  }
  let mediaDrafts = $state<MediaDraft[]>([]);
  let mediaBusyId = $state<number | null>(null);
  let mediaFeedback = $state('');
  let mediaError = $state('');
  let uploadFiles = $state<FileList | null>(null);
  let uploadRole = $state<'STUDIO_CUTOUT' | 'EDITORIAL_MODEL'>('STUDIO_CUTOUT');
  let uploadAlt = $state('');
  let uploadSort = $state('1');
  let uploadSubmitting = $state(false);

  // Collections CRUD
  let collectionsLoading = $state(false);
  let collectionsError = $state('');
  let collectionFormOpen = $state(false);
  let editingCollectionId = $state<number | null>(null);
  let colTitle = $state('');
  let colSlug = $state('');
  let colSeason = $state('');
  let colHeroUrl = $state('');
  let colCtaLabel = $state('DISCOVER');
  let colSortOrder = $state('1');
  let colIsActive = $state(true);
  let colSaving = $state(false);
  let colFeedback = $state('');
  let colFormError = $state('');

  // Clients & Audit Logs
  let customers = $state<CustomerSummary[]>([]);
  let customersLoading = $state(false);
  let customersError = $state('');

  let auditLogs = $state<AuditLog[]>([]);
  let auditLoading = $state(false);
  let auditError = $state('');

  const selectedOrder = $derived<Order | null>(
    orders.find((o) => o.id === selectedOrderId) ?? orders[0] ?? null
  );

  const pendingReviewOrders = $derived<Order[]>(
    orders.filter((o) => o.status === 'PAYMENT_REVIEW' || o.status === 'PENDING_PAYMENT')
  );

  $effect(() => {
    const u = authState.user;
    if (u && u.role === 'ADMIN' && loadedAdminUserId !== u.id) {
      loadedAdminUserId = u.id;
      void loadInitialWorkspace();
    } else if (!u || u.role !== 'ADMIN') {
      loadedAdminUserId = 0;
    }
  });

  $effect(() => {
    const ord = selectedOrder;
    if (ord) {
      reviewNote = ord.review_note || '';
      dispatchCourier = ord.courier_name || '';
      dispatchTracking = ord.tracking_number || '';
      if (DISPATCH_STATUSES.includes(ord.status as (typeof DISPATCH_STATUSES)[number])) {
        dispatchStatus = ord.status;
      } else {
        dispatchStatus = 'PROCESSING';
      }
    }
  });

  async function loadInitialWorkspace() {
    await Promise.all([
      loadMetrics(),
      loadOrders(),
      loadCategoriesAndCollections(),
      loadProducts(),
      loadCustomers(),
      loadAuditLogs()
    ]);
  }

  async function handleAdminLogin(e: SubmitEvent) {
    e.preventDefault();
    loginError = '';
    if (!loginEmail.trim() || !loginEmail.includes('@')) {
      loginError = 'ENTER A VALID ADMINISTRATOR EMAIL.';
      return;
    }
    if (loginPassword.length < 8) {
      loginError = 'PASSWORD MUST BE AT LEAST 8 CHARACTERS.';
      return;
    }
    loginSubmitting = true;
    try {
      const res = await apiLogin(loginEmail.trim(), loginPassword);
      authState.setSession(res.user, res.csrf_token);
      loginPassword = '';
    } catch (err) {
      loginError = err instanceof Error ? err.message.toUpperCase() : 'AUTHENTICATION FAILED.';
    } finally {
      loginSubmitting = false;
    }
  }

  async function loadMetrics() {
    metricsLoading = true;
    metricsError = '';
    try {
      const res = await apiAdminDashboard();
      metrics = res.metrics;
    } catch (err) {
      metricsError = err instanceof Error ? err.message : 'Unable to load dashboard metrics';
    } finally {
      metricsLoading = false;
    }
  }

  async function loadOrders(statusFilter = orderStatusFilter) {
    ordersLoading = true;
    ordersError = '';
    try {
      const res = await apiAdminListOrders(statusFilter);
      orders = res.items;
      if (res.items.length > 0 && !res.items.some((o) => o.id === selectedOrderId)) {
        selectedOrderId = res.items[0].id;
      } else if (res.items.length === 0) {
        selectedOrderId = null;
      }
    } catch (err) {
      ordersError = err instanceof Error ? err.message : 'Unable to load orders';
    } finally {
      ordersLoading = false;
    }
  }

  function jumpToOrder(orderId: number) {
    orderStatusFilter = '';
    selectedOrderId = orderId;
    orderFeedback = '';
    orderActionError = '';
    activeSection = 'orders';
    void loadOrders('');
  }

  async function handleReviewPayment(action: 'APPROVE' | 'REJECT') {
    if (!selectedOrder || !authState.csrfToken) return;
    orderActionError = '';
    orderFeedback = '';
    reviewSubmitting = true;
    try {
      const res = await apiAdminReviewPayment(selectedOrder.id, action, reviewNote.trim(), authState.csrfToken);
      orders = orders.map((o) => (o.id === res.order.id ? res.order : o));
      proofBust = Date.now();
      orderFeedback =
        action === 'APPROVE'
          ? `PAYMENT APPROVED. ORDER ${res.order.order_number} IS NOW PAID.`
          : `PAYMENT REJECTED. ORDER ${res.order.order_number} CANCELLED AND STOCK RESTORED.`;
      await Promise.all([loadMetrics(), loadCustomers(), loadAuditLogs()]);
    } catch (err) {
      orderActionError = err instanceof Error ? err.message.toUpperCase() : 'PAYMENT REVIEW FAILED.';
    } finally {
      reviewSubmitting = false;
    }
  }

  async function handleUpdateDispatch(e: SubmitEvent) {
    e.preventDefault();
    if (!selectedOrder || !authState.csrfToken) return;
    orderActionError = '';
    orderFeedback = '';
    dispatchSubmitting = true;
    try {
      const res = await apiAdminUpdateOrderStatus(
        selectedOrder.id,
        {
          status: dispatchStatus,
          courier_name: dispatchCourier.trim(),
          tracking_number: dispatchTracking.trim()
        },
        authState.csrfToken
      );
      orders = orders.map((o) => (o.id === res.order.id ? res.order : o));
      orderFeedback = `ORDER ${res.order.order_number} UPDATED TO ${res.order.status}.`;
      await Promise.all([loadMetrics(), loadCustomers(), loadAuditLogs()]);
    } catch (err) {
      orderActionError = err instanceof Error ? err.message.toUpperCase() : 'DISPATCH UPDATE FAILED.';
    } finally {
      dispatchSubmitting = false;
    }
  }

  async function loadCategoriesAndCollections() {
    collectionsLoading = true;
    collectionsError = '';
    try {
      const [catRes, colRes] = await Promise.all([apiGetCategories(), apiAdminListCollections()]);
      categories = catRes.items;
      collections = colRes.items;
      if (prodCategoryId === 0 && catRes.items[0]) {
        prodCategoryId = catRes.items[0].id;
      }
    } catch (err) {
      collectionsError = err instanceof Error ? err.message : 'Unable to load collections and categories';
    } finally {
      collectionsLoading = false;
    }
  }

  async function loadProducts() {
    productsLoading = true;
    productsError = '';
    try {
      const res = await apiAdminListProducts({
        q: productSearch.trim() || undefined,
        status: productAvailFilter || undefined
      });
      products = res.items;
      if (productEditorMode === 'edit') {
        if (selectedProductId && res.items.some((p) => p.id === selectedProductId)) {
          await selectProductById(selectedProductId);
        } else if (res.items[0]) {
          await selectProductById(res.items[0].id);
        } else {
          selectedProductId = null;
          selectedProduct = null;
        }
      }
    } catch (err) {
      productsError = err instanceof Error ? err.message : 'Unable to load catalog pieces';
    } finally {
      productsLoading = false;
    }
  }

  function hydrateProductForm(p: Product) {
    prodSkuBase = p.sku_base;
    prodSlug = p.slug;
    prodName = p.name;
    prodCategoryId = p.category_id;
    prodCollectionId = p.collection_id ? String(p.collection_id) : '';
    prodPriceIdr = String(p.price_idr);
    prodAvailability = p.availability_status;
    prodPublish = p.publish_status;
    prodDescription = p.description;
    prodMaterial = p.material_details;
    prodDimensions = p.dimensions;
    prodCare = p.care_instructions;

    variantDrafts = (p.variants ?? []).map((v: ProductVariant) => ({
      id: v.id,
      sku: v.sku,
      size_label: v.size_label,
      color_label: v.color_label,
      material_label: v.material_label,
      price_override_idr: v.price_override_idr != null ? String(v.price_override_idr) : '',
      stock_on_hand: String(v.stock_on_hand),
      stock_reserved: v.stock_reserved,
      low_stock_threshold: String(v.low_stock_threshold)
    }));

    mediaDrafts = (p.media ?? []).map((m: ProductMedia) => ({
      id: m.id,
      file_path: m.file_path,
      role: m.role,
      alt_text: m.alt_text,
      sort_order: String(m.sort_order)
    }));

    uploadSort = String((p.media?.length ?? 0) + 1);
  }

  async function selectProductById(id: number) {
    productEditorMode = 'edit';
    selectedProductId = id;
    productDetailLoading = true;
    productFormError = '';
    variantError = '';
    mediaError = '';
    try {
      const res = await apiAdminGetProduct(id);
      selectedProduct = res.product;
      hydrateProductForm(res.product);
    } catch (err) {
      productFormError = err instanceof Error ? err.message.toUpperCase() : 'UNABLE TO LOAD PIECE.';
    } finally {
      productDetailLoading = false;
    }
  }

  function jumpToProduct(productId: number) {
    activeSection = 'products';
    productFeedback = '';
    variantFeedback = '';
    mediaFeedback = '';
    void selectProductById(productId);
  }

  function startNewProduct() {
    productEditorMode = 'new';
    selectedProductId = null;
    selectedProduct = null;
    prodSkuBase = '';
    prodSlug = '';
    prodName = '';
    prodCategoryId = categories[0]?.id ?? 0;
    prodCollectionId = '';
    prodPriceIdr = '0';
    prodAvailability = 'AVAILABLE';
    prodPublish = 'PUBLISHED';
    prodDescription = '';
    prodMaterial = '';
    prodDimensions = '';
    prodCare = '';
    variantDrafts = [];
    mediaDrafts = [];
    productFeedback = '';
    productFormError = '';
    variantFeedback = '';
    variantError = '';
    mediaFeedback = '';
    mediaError = '';
  }

  function slugify(input: string): string {
    return input
      .toLowerCase()
      .trim()
      .replace(/[^a-z0-9]+/g, '-')
      .replace(/^-+|-+$/g, '');
  }

  async function handleSaveProduct(e: SubmitEvent) {
    e.preventDefault();
    if (!authState.csrfToken) return;
    productFormError = '';
    productFeedback = '';

    const resolvedSlug = prodSlug.trim() || slugify(prodName);
    const parsedPrice = Number.parseInt(prodPriceIdr, 10);
    if (!prodSkuBase.trim() || !resolvedSlug || !prodName.trim() || !prodCategoryId || Number.isNaN(parsedPrice) || parsedPrice < 0) {
      productFormError = 'SKU BASE, SLUG, PIECE NAME, CATEGORY, AND NON-NEGATIVE IDR PRICE ARE REQUIRED.';
      return;
    }

    const payload = {
      sku_base: prodSkuBase.trim().toUpperCase(),
      slug: resolvedSlug,
      name: prodName.trim(),
      category_id: Number(prodCategoryId),
      collection_id: prodCollectionId ? Number.parseInt(prodCollectionId, 10) : null,
      price_idr: parsedPrice,
      availability_status: prodAvailability,
      publish_status: prodPublish,
      description: prodDescription.trim(),
      material_details: prodMaterial.trim(),
      dimensions: prodDimensions.trim(),
      care_instructions: prodCare.trim()
    };

    productSaving = true;
    try {
      if (productEditorMode === 'new' || !selectedProductId) {
        const res = await apiAdminCreateProduct(payload, authState.csrfToken);
        productEditorMode = 'edit';
        selectedProductId = res.product.id;
        selectedProduct = res.product;
        hydrateProductForm(res.product);
        productFeedback = `PIECE ${res.product.name.toUpperCase()} CREATED. ADD SKU VARIANTS AND 4:5 MEDIA BELOW.`;
      } else {
        const res = await apiAdminUpdateProduct(selectedProductId, payload, authState.csrfToken);
        selectedProduct = res.product;
        hydrateProductForm(res.product);
        productFeedback = `PIECE ${res.product.name.toUpperCase()} SAVED.`;
      }
      await Promise.all([loadProducts(), loadMetrics(), loadAuditLogs()]);
    } catch (err) {
      productFormError = err instanceof Error ? err.message.toUpperCase() : 'FAILED TO SAVE PIECE.';
    } finally {
      productSaving = false;
    }
  }

  async function handleDeleteProduct() {
    if (!selectedProductId || !authState.csrfToken) return;
    productFormError = '';
    productFeedback = '';
    productDeleting = true;
    try {
      await apiAdminDeleteProduct(selectedProductId, authState.csrfToken);
      productFeedback = 'PIECE REMOVED OR ARCHIVED.';
      selectedProductId = null;
      selectedProduct = null;
      await Promise.all([loadProducts(), loadMetrics(), loadAuditLogs()]);
    } catch (err) {
      productFormError = err instanceof Error ? err.message.toUpperCase() : 'FAILED TO REMOVE PIECE.';
    } finally {
      productDeleting = false;
    }
  }

  async function handleSaveVariant(v: VariantDraft) {
    if (!authState.csrfToken || !selectedProductId) return;
    variantError = '';
    variantFeedback = '';
    const stock = Number.parseInt(v.stock_on_hand, 10);
    const threshold = Number.parseInt(v.low_stock_threshold, 10);
    const overrideVal = v.price_override_idr.trim() ? Number.parseInt(v.price_override_idr, 10) : null;
    if (!v.sku.trim() || !v.size_label.trim() || !v.color_label.trim() || Number.isNaN(stock) || stock < 0) {
      variantError = 'SKU, SIZE, COLOR, AND NON-NEGATIVE STOCK ARE REQUIRED.';
      return;
    }
    variantBusyId = v.id;
    try {
      await apiAdminUpdateVariant(
        v.id,
        {
          sku: v.sku.trim().toUpperCase(),
          size_label: v.size_label.trim(),
          color_label: v.color_label.trim(),
          material_label: v.material_label.trim(),
          price_override_idr: overrideVal,
          stock_on_hand: stock,
          low_stock_threshold: Number.isNaN(threshold) || threshold < 0 ? 2 : threshold
        },
        authState.csrfToken
      );
      variantFeedback = `VARIANT ${v.sku.trim().toUpperCase()} UPDATED.`;
      await Promise.all([selectProductById(selectedProductId), loadMetrics(), loadAuditLogs()]);
    } catch (err) {
      variantError = err instanceof Error ? err.message.toUpperCase() : 'VARIANT UPDATE FAILED.';
    } finally {
      variantBusyId = null;
    }
  }

  async function handleDeleteVariant(variantId: number) {
    if (!authState.csrfToken || !selectedProductId) return;
    variantError = '';
    variantFeedback = '';
    variantBusyId = variantId;
    try {
      await apiAdminDeleteVariant(variantId, authState.csrfToken);
      variantFeedback = 'SKU VARIANT DELETED.';
      await Promise.all([selectProductById(selectedProductId), loadMetrics(), loadAuditLogs()]);
    } catch (err) {
      variantError = err instanceof Error ? err.message.toUpperCase() : 'UNABLE TO DELETE VARIANT.';
    } finally {
      variantBusyId = null;
    }
  }

  async function handleAddVariant(e: SubmitEvent) {
    e.preventDefault();
    if (!authState.csrfToken || !selectedProductId) return;
    variantError = '';
    variantFeedback = '';
    const stock = Number.parseInt(newVarStock, 10);
    const threshold = Number.parseInt(newVarThreshold, 10);
    const overrideVal = newVarPriceOverride.trim() ? Number.parseInt(newVarPriceOverride, 10) : null;
    if (!newVarSku.trim() || !newVarSize.trim() || !newVarColor.trim() || Number.isNaN(stock) || stock < 0) {
      variantError = 'SKU, SIZE, COLOR, AND NON-NEGATIVE STOCK ARE REQUIRED TO ADD A VARIANT.';
      return;
    }
    newVarSubmitting = true;
    try {
      await apiAdminCreateVariant(
        selectedProductId,
        {
          sku: newVarSku.trim().toUpperCase(),
          size_label: newVarSize.trim(),
          color_label: newVarColor.trim(),
          material_label: newVarMaterial.trim(),
          price_override_idr: overrideVal,
          stock_on_hand: stock,
          low_stock_threshold: Number.isNaN(threshold) || threshold < 0 ? 2 : threshold
        },
        authState.csrfToken
      );
      variantFeedback = `SKU VARIANT ${newVarSku.trim().toUpperCase()} ADDED.`;
      newVarSku = '';
      newVarSize = '';
      newVarColor = '';
      newVarMaterial = '';
      newVarPriceOverride = '';
      newVarStock = '1';
      newVarThreshold = '2';
      await Promise.all([selectProductById(selectedProductId), loadMetrics(), loadAuditLogs()]);
    } catch (err) {
      variantError = err instanceof Error ? err.message.toUpperCase() : 'FAILED TO ADD VARIANT.';
    } finally {
      newVarSubmitting = false;
    }
  }

  async function handleUpdateMedia(m: MediaDraft) {
    if (!authState.csrfToken || !selectedProductId) return;
    mediaError = '';
    mediaFeedback = '';
    const sortVal = Number.parseInt(m.sort_order, 10);
    mediaBusyId = m.id;
    try {
      await apiAdminUpdateProductMedia(
        m.id,
        {
          role: m.role,
          alt_text: m.alt_text.trim(),
          sort_order: Number.isNaN(sortVal) ? 0 : sortVal
        },
        authState.csrfToken
      );
      mediaFeedback = 'MEDIA METADATA UPDATED.';
      await Promise.all([selectProductById(selectedProductId), loadProducts(), loadAuditLogs()]);
    } catch (err) {
      mediaError = err instanceof Error ? err.message.toUpperCase() : 'MEDIA UPDATE FAILED.';
    } finally {
      mediaBusyId = null;
    }
  }

  async function handleDeleteMedia(mediaId: number) {
    if (!authState.csrfToken || !selectedProductId) return;
    mediaError = '';
    mediaFeedback = '';
    mediaBusyId = mediaId;
    try {
      await apiAdminDeleteProductMedia(mediaId, authState.csrfToken);
      mediaFeedback = 'PHOTO REMOVED.';
      await Promise.all([selectProductById(selectedProductId), loadProducts(), loadAuditLogs()]);
    } catch (err) {
      mediaError = err instanceof Error ? err.message.toUpperCase() : 'FAILED TO DELETE PHOTO.';
    } finally {
      mediaBusyId = null;
    }
  }

  async function handleUploadMedia(e: SubmitEvent) {
    e.preventDefault();
    if (!authState.csrfToken || !selectedProductId) return;
    mediaError = '';
    mediaFeedback = '';
    const file = uploadFiles?.[0];
    if (!file) {
      mediaError = 'SELECT A JPEG, PNG, OR WEBP PHOTO TO UPLOAD.';
      return;
    }
    const fd = new FormData();
    fd.append('image', file);
    fd.append('role', uploadRole);
    fd.append('alt_text', uploadAlt.trim() || `${selectedProduct?.name ?? 'AETERNA PIECE'} ${uploadRole}`);
    fd.append('sort_order', uploadSort.trim() || '1');

    uploadSubmitting = true;
    try {
      await apiAdminUploadProductMedia(selectedProductId, fd, authState.csrfToken);
      uploadFiles = null;
      uploadAlt = '';
      mediaFeedback = '4:5 PHOTO UPLOADED AND ATTACHED TO PIECE.';
      await Promise.all([selectProductById(selectedProductId), loadProducts(), loadAuditLogs()]);
    } catch (err) {
      mediaError = err instanceof Error ? err.message.toUpperCase() : 'MEDIA UPLOAD FAILED.';
    } finally {
      uploadSubmitting = false;
    }
  }

  function startNewCollection() {
    editingCollectionId = null;
    colTitle = '';
    colSlug = '';
    colSeason = '';
    colHeroUrl = '/api/media/seed-hero-mens-winter-26.jpg';
    colCtaLabel = 'DISCOVER';
    colSortOrder = String(collections.length + 1);
    colIsActive = true;
    colFormError = '';
    colFeedback = '';
    collectionFormOpen = true;
  }

  function startEditCollection(c: Collection) {
    editingCollectionId = c.id;
    colTitle = c.title;
    colSlug = c.slug;
    colSeason = c.season_code;
    colHeroUrl = c.hero_media_url;
    colCtaLabel = c.cta_label;
    colSortOrder = String(c.sort_order);
    colIsActive = c.is_active;
    colFormError = '';
    colFeedback = '';
    collectionFormOpen = true;
  }

  async function handleSaveCollection(e: SubmitEvent) {
    e.preventDefault();
    if (!authState.csrfToken) return;
    colFormError = '';
    colFeedback = '';
    const slug = colSlug.trim() || slugify(colTitle);
    if (!colTitle.trim() || !slug || !colHeroUrl.trim()) {
      colFormError = 'TITLE, SLUG, AND HERO MEDIA URL ARE REQUIRED.';
      return;
    }
    const payload = {
      title: colTitle.trim(),
      slug,
      season_code: colSeason.trim() || 'ATELIER',
      hero_media_url: colHeroUrl.trim(),
      cta_label: colCtaLabel.trim() || 'DISCOVER',
      sort_order: Number.parseInt(colSortOrder, 10) || 0,
      is_active: colIsActive
    };
    colSaving = true;
    try {
      if (editingCollectionId) {
        await apiAdminUpdateCollection(editingCollectionId, payload, authState.csrfToken);
        colFeedback = 'COLLECTION UPDATED.';
      } else {
        await apiAdminCreateCollection(payload, authState.csrfToken);
        colFeedback = 'COLLECTION CREATED.';
      }
      collectionFormOpen = false;
      await Promise.all([loadCategoriesAndCollections(), loadAuditLogs()]);
    } catch (err) {
      colFormError = err instanceof Error ? err.message.toUpperCase() : 'FAILED TO SAVE COLLECTION.';
    } finally {
      colSaving = false;
    }
  }

  async function handleDeleteCollection(id: number) {
    if (!authState.csrfToken) return;
    collectionsError = '';
    colFeedback = '';
    try {
      await apiAdminDeleteCollection(id, authState.csrfToken);
      colFeedback = 'COLLECTION DELETED.';
      await Promise.all([loadCategoriesAndCollections(), loadAuditLogs()]);
    } catch (err) {
      collectionsError = err instanceof Error ? err.message : 'Unable to delete collection';
    }
  }

  async function loadCustomers() {
    customersLoading = true;
    customersError = '';
    try {
      const res = await apiAdminListCustomers();
      customers = res.items;
    } catch (err) {
      customersError = err instanceof Error ? err.message : 'Unable to load client directory';
    } finally {
      customersLoading = false;
    }
  }

  async function loadAuditLogs() {
    auditLoading = true;
    auditError = '';
    try {
      const res = await apiAdminListAuditLogs(50);
      auditLogs = res.items;
    } catch (err) {
      auditError = err instanceof Error ? err.message : 'Unable to load audit trail';
    } finally {
      auditLoading = false;
    }
  }
</script>

{#if authState.loading && !authState.initialized}
  <section class="gate-shell">
    <div class="ysl-state-box">
      <h1 class="ysl-state-title">VERIFYING ADMINISTRATOR SESSION...</h1>
    </div>
  </section>
{:else if !authState.user}
  <section class="gate-shell">
    <div class="gate-card">
      <h1 class="gate-title">ADMINISTRATION SIGN IN</h1>
      <p class="gate-sub">AUTHENTICATE WITH AN AUTHORIZED AETERNA ADMINISTRATOR ACCOUNT.</p>
      <form class="gate-form" onsubmit={handleAdminLogin} novalidate>
        {#if loginError}
          <p class="ysl-error-text" role="alert">{loginError}</p>
        {/if}
        <div class="ysl-field">
          <label for="admin-login-email" class="ysl-label">ADMINISTRATOR EMAIL *</label>
          <input
            id="admin-login-email"
            type="email"
            class="ysl-input-underline"
            placeholder="ADMIN@AETERNA.BHARESWARA.SITE"
            autocomplete="email"
            bind:value={loginEmail}
          />
        </div>
        <div class="ysl-field">
          <label for="admin-login-password" class="ysl-label">PASSWORD *</label>
          <input
            id="admin-login-password"
            type="password"
            class="ysl-input-underline"
            placeholder="MINIMUM 8 CHARACTERS"
            autocomplete="current-password"
            bind:value={loginPassword}
          />
        </div>
        <button type="submit" class="ysl-btn-primary full-width" disabled={loginSubmitting}>
          {loginSubmitting ? 'AUTHENTICATING...' : 'SIGN IN TO ATELIER ADMIN'}
        </button>
      </form>
    </div>
  </section>
{:else if authState.user.role !== 'ADMIN'}
  <section class="gate-shell">
    <div class="ysl-state-box">
      <h1 class="ysl-state-title">403 ADMINISTRATOR ACCESS REQUIRED</h1>
      <p class="ysl-state-copy">
        SIGNED IN AS {authState.user.email} ({authState.user.role}). THIS WORKSPACE IS RESTRICTED TO AETERNA ADMINISTRATORS.
      </p>
      <div class="gate-actions">
        <a href="/account" class="ysl-btn-primary">RETURN TO CLIENT ACCOUNT</a>
        <button type="button" class="ysl-btn-secondary" onclick={() => void authState.signOut()}>SIGN OUT</button>
      </div>
    </div>
  </section>
{:else}
  <div class="admin-layout" class:collapsed={railCollapsed}>
    <aside class="admin-rail" aria-label="Atelier administration navigation">
      <div class="rail-head">
        {#if !railCollapsed}
          <div class="rail-brand">
            <p class="rail-title">AETERNA ADMIN</p>
            <p class="rail-sub">{authState.user.email}</p>
          </div>
        {/if}
        <button
          type="button"
          class="rail-collapse-btn"
          aria-label={railCollapsed ? 'Expand atelier rail' : 'Collapse atelier rail'}
          aria-expanded={!railCollapsed}
          onclick={() => (railCollapsed = !railCollapsed)}
        >
          {railCollapsed ? '>>' : '<<'}
        </button>
      </div>

      <nav class="rail-nav" aria-label="Admin sections">
        {#if !railCollapsed}
          <p class="rail-group">OPERATIONS</p>
        {/if}
        <button
          type="button"
          class="rail-link"
          class:active={activeSection === 'overview'}
          aria-current={activeSection === 'overview' ? 'page' : undefined}
          onclick={() => (activeSection = 'overview')}
        >
          <span class="rail-code">01</span>
          {#if !railCollapsed}<span>OVERVIEW &amp; QUEUE</span>{/if}
        </button>
        <button
          type="button"
          class="rail-link"
          class:active={activeSection === 'orders'}
          aria-current={activeSection === 'orders' ? 'page' : undefined}
          onclick={() => (activeSection = 'orders')}
        >
          <span class="rail-code">02</span>
          {#if !railCollapsed}<span>ORDERS &amp; DISPATCH ({orders.length})</span>{/if}
        </button>

        {#if !railCollapsed}
          <p class="rail-group">CATALOG ATELIER</p>
        {/if}
        <button
          type="button"
          class="rail-link"
          class:active={activeSection === 'products'}
          aria-current={activeSection === 'products' ? 'page' : undefined}
          onclick={() => (activeSection = 'products')}
        >
          <span class="rail-code">03</span>
          {#if !railCollapsed}<span>PRODUCTS &amp; VARIANTS ({products.length})</span>{/if}
        </button>
        <button
          type="button"
          class="rail-link"
          class:active={activeSection === 'collections'}
          aria-current={activeSection === 'collections' ? 'page' : undefined}
          onclick={() => (activeSection = 'collections')}
        >
          <span class="rail-code">04</span>
          {#if !railCollapsed}<span>COLLECTIONS ({collections.length})</span>{/if}
        </button>

        {#if !railCollapsed}
          <p class="rail-group">GOVERNANCE</p>
        {/if}
        <button
          type="button"
          class="rail-link"
          class:active={activeSection === 'clients'}
          aria-current={activeSection === 'clients' ? 'page' : undefined}
          onclick={() => (activeSection = 'clients')}
        >
          <span class="rail-code">05</span>
          {#if !railCollapsed}<span>CLIENTS ({customers.length})</span>{/if}
        </button>
        <button
          type="button"
          class="rail-link"
          class:active={activeSection === 'audit'}
          aria-current={activeSection === 'audit' ? 'page' : undefined}
          onclick={() => (activeSection = 'audit')}
        >
          <span class="rail-code">06</span>
          {#if !railCollapsed}<span>AUDIT LOGS</span>{/if}
        </button>

        <div class="rail-footer">
          <a href="/" class="rail-link">
            <span class="rail-code">ST</span>
            {#if !railCollapsed}<span>VIEW STOREFRONT</span>{/if}
          </a>
          <button type="button" class="rail-link" onclick={() => void authState.signOut()}>
            <span class="rail-code">EX</span>
            {#if !railCollapsed}<span>SIGN OUT</span>{/if}
          </button>
        </div>
      </nav>
    </aside>

    <div class="mobile-switcher" role="tablist" aria-label="Admin workspace sections">
      <button type="button" role="tab" aria-selected={activeSection === 'overview'} class="mobile-tab" class:active={activeSection === 'overview'} onclick={() => (activeSection = 'overview')}>OVERVIEW</button>
      <button type="button" role="tab" aria-selected={activeSection === 'orders'} class="mobile-tab" class:active={activeSection === 'orders'} onclick={() => (activeSection = 'orders')}>ORDERS</button>
      <button type="button" role="tab" aria-selected={activeSection === 'products'} class="mobile-tab" class:active={activeSection === 'products'} onclick={() => (activeSection = 'products')}>PRODUCTS</button>
      <button type="button" role="tab" aria-selected={activeSection === 'collections'} class="mobile-tab" class:active={activeSection === 'collections'} onclick={() => (activeSection = 'collections')}>COLLECTIONS</button>
      <button type="button" role="tab" aria-selected={activeSection === 'clients'} class="mobile-tab" class:active={activeSection === 'clients'} onclick={() => (activeSection = 'clients')}>CLIENTS</button>
      <button type="button" role="tab" aria-selected={activeSection === 'audit'} class="mobile-tab" class:active={activeSection === 'audit'} onclick={() => (activeSection = 'audit')}>AUDIT</button>
    </div>

    <section class="admin-main">
      <header class="workspace-head">
        <div>
          <h1 class="workspace-h1">
            {#if activeSection === 'overview'}ATELIER OVERVIEW &amp; QUEUE
            {:else if activeSection === 'orders'}ORDERS &amp; DISPATCH
            {:else if activeSection === 'products'}PRODUCTS, VARIANTS &amp; 4:5 MEDIA
            {:else if activeSection === 'collections'}CAMPAIGN COLLECTIONS
            {:else if activeSection === 'clients'}REGISTERED CLIENTS
            {:else}SECURITY &amp; MUTATION AUDIT LOGS
            {/if}
          </h1>
          <p class="workspace-sub">OPERATOR: {authState.user.email}</p>
        </div>
        <div class="head-actions">
          <button type="button" class="ysl-btn-secondary" onclick={() => void loadInitialWorkspace()}>REFRESH</button>
          <button type="button" class="ysl-btn-secondary mobile-only-btn" onclick={() => void authState.signOut()}>SIGN OUT</button>
        </div>
      </header>

      {#if activeSection === 'overview'}
        {#if metricsLoading && !metrics}
          <div class="ysl-state-box">
            <p class="ysl-state-title">LOADING ATELIER METRICS...</p>
          </div>
        {:else if metricsError}
          <div class="ysl-state-box">
            <p class="ysl-state-title">UNABLE TO LOAD METRICS</p>
            <p class="ysl-state-copy">{metricsError}</p>
            <button type="button" class="ysl-btn-secondary" onclick={() => void loadMetrics()}>RETRY</button>
          </div>
        {:else if metrics}
          <div class="metric-ledger" aria-label="Operational summary">
            <div class="metric-cell">
              <span class="metric-label">PENDING PAYMENT REVIEW</span>
              <span class="metric-value ysl-price">{metrics.pending_payment_review_count}</span>
            </div>
            <div class="metric-cell">
              <span class="metric-label">ACTIVE ORDERS</span>
              <span class="metric-value ysl-price">{metrics.active_orders_count}</span>
            </div>
            <div class="metric-cell">
              <span class="metric-label">VERIFIED REVENUE (IDR)</span>
              <span class="metric-value ysl-price">{formatIDR(metrics.verified_revenue_idr)}</span>
            </div>
            <div class="metric-cell">
              <span class="metric-label">ACTIVE PIECES</span>
              <span class="metric-value ysl-price">{metrics.total_products}</span>
            </div>
            <div class="metric-cell">
              <span class="metric-label">REGISTERED CLIENTS</span>
              <span class="metric-value ysl-price">{metrics.total_clients}</span>
            </div>
          </div>

          <div class="overview-queues">
            <section class="queue-section">
              <div class="queue-head">
                <h2 class="section-h2">PENDING PAYMENT REVIEW QUEUE ({pendingReviewOrders.length})</h2>
                <button type="button" class="text-btn" onclick={() => (activeSection = 'orders')}>OPEN ALL ORDERS</button>
              </div>
              {#if pendingReviewOrders.length === 0}
                <p class="empty-inline">NO TRANSFERS AWAITING VERIFICATION.</p>
              {:else}
                <ul class="flat-list">
                  {#each pendingReviewOrders as ord (ord.id)}
                    <li class="flat-row">
                      <div class="row-primary">
                        <p class="row-title">{ord.order_number} / {ord.status}</p>
                        <p class="row-meta">
                          {ord.customer_email || ord.shipping_snapshot.recipient_name} / {formatIDR(ord.total_idr)} / {ord.has_payment_proof ? 'RECEIPT ATTACHED' : 'AWAITING RECEIPT'}
                        </p>
                      </div>
                      <button type="button" class="ysl-btn-secondary compact-btn" onclick={() => jumpToOrder(ord.id)}>
                        REVIEW ORDER
                      </button>
                    </li>
                  {/each}
                </ul>
              {/if}
            </section>

            <section class="queue-section">
              <div class="queue-head">
                <h2 class="section-h2">LOW-STOCK SKU ALERTS ({metrics.low_stock_variants.length})</h2>
                <button type="button" class="text-btn" onclick={() => (activeSection = 'products')}>OPEN CATALOG</button>
              </div>
              {#if metrics.low_stock_variants.length === 0}
                <p class="empty-inline">ALL ACTIVE SKU VARIANTS ARE ABOVE LOW-STOCK THRESHOLDS.</p>
              {:else}
                <ul class="flat-list">
                  {#each metrics.low_stock_variants as ls (ls.variant_id)}
                    <li class="flat-row">
                      <div class="row-primary">
                        <p class="row-title">{ls.product_name} ({ls.sku})</p>
                        <p class="row-meta">
                          {ls.color_label} / SIZE {ls.size_label} / ON HAND: {ls.stock_on_hand} (THRESHOLD {ls.low_stock_threshold})
                        </p>
                      </div>
                      <button type="button" class="ysl-btn-secondary compact-btn" onclick={() => jumpToProduct(ls.product_id)}>
                        EDIT STOCK
                      </button>
                    </li>
                  {/each}
                </ul>
              {/if}
            </section>
          </div>
        {/if}

      {:else if activeSection === 'orders'}
        <div class="filter-strip" role="group" aria-label="Filter orders by status">
          {#each ORDER_STATUSES as st}
            <button
              type="button"
              class="filter-chip"
              class:active={orderStatusFilter === st}
              onclick={() => {
                orderStatusFilter = st;
                orderFeedback = '';
                orderActionError = '';
                void loadOrders(st);
              }}
            >
              {st || 'ALL'}
            </button>
          {/each}
        </div>

        {#if ordersLoading}
          <div class="ysl-state-box">
            <p class="ysl-state-title">LOADING ORDERS...</p>
          </div>
        {:else if ordersError}
          <div class="ysl-state-box">
            <p class="ysl-state-title">UNABLE TO LOAD ORDERS</p>
            <p class="ysl-state-copy">{ordersError}</p>
            <button type="button" class="ysl-btn-secondary" onclick={() => void loadOrders()}>RETRY</button>
          </div>
        {:else if orders.length === 0}
          <div class="ysl-state-box">
            <p class="ysl-state-title">NO ORDERS MATCH THIS FILTER</p>
            <p class="ysl-state-copy">NEW CLIENT CHECKOUTS AND MANUAL TRANSFERS WILL APPEAR IN THIS LEDGER.</p>
          </div>
        {:else}
          <div class="split-workspace">
            <ul class="side-ledger">
              {#each orders as ord (ord.id)}
                <li>
                  <button
                    type="button"
                    class="ledger-row-btn"
                    class:active={selectedOrder?.id === ord.id}
                    onclick={() => {
                      selectedOrderId = ord.id;
                      orderFeedback = '';
                      orderActionError = '';
                    }}
                  >
                    <span class="ledger-main-txt">{ord.order_number}</span>
                    <span class="ledger-sub-txt">{ord.status} / {ord.customer_email || ord.shipping_snapshot.recipient_name}</span>
                    <span class="ledger-val ysl-price">{formatIDR(ord.total_idr)}</span>
                  </button>
                </li>
              {/each}
            </ul>

            {#if selectedOrder}
              <article class="detail-pane">
                <div class="detail-head">
                  <div>
                    <h2 class="section-h2">ORDER {selectedOrder.order_number}</h2>
                    <p class="row-meta">STATUS: {selectedOrder.status} / PLACED: {selectedOrder.created_at}</p>
                  </div>
                  <p class="detail-total ysl-price">{formatIDR(selectedOrder.total_idr)}</p>
                </div>

                {#if orderActionError}
                  <p class="ysl-error-text" role="alert">{orderActionError}</p>
                {/if}
                {#if orderFeedback}
                  <p class="status-feedback" role="status">{orderFeedback}</p>
                {/if}

                <div class="meta-2col">
                  <div>
                    <p class="ysl-label">CLIENT &amp; SHIPPING SNAPSHOT</p>
                    <p class="body-copy">
                      {selectedOrder.customer_name || selectedOrder.shipping_snapshot.recipient_name}<br />
                      {selectedOrder.customer_email || ''}<br />
                      {selectedOrder.shipping_snapshot.phone}<br />
                      {selectedOrder.shipping_snapshot.street_address}, {selectedOrder.shipping_snapshot.district}<br />
                      {selectedOrder.shipping_snapshot.city}, {selectedOrder.shipping_snapshot.province} {selectedOrder.shipping_snapshot.postal_code}
                    </p>
                  </div>
                  <div>
                    <p class="ysl-label">PAYMENT &amp; LOGISTICS</p>
                    <p class="body-copy">
                      METHOD: {selectedOrder.payment_method}<br />
                      COURIER: {selectedOrder.courier_name || 'UNASSIGNED'}<br />
                      TRACKING: {selectedOrder.tracking_number || 'PENDING'}<br />
                      NOTE: {selectedOrder.review_note || 'NONE'}
                    </p>
                  </div>
                </div>

                <div class="table-scroll">
                  <table class="data-table">
                    <thead>
                      <tr>
                        <th>PIECE &amp; SKU</th>
                        <th>VARIANT</th>
                        <th>QTY</th>
                        <th class="num-col">LINE TOTAL</th>
                      </tr>
                    </thead>
                    <tbody>
                      {#each selectedOrder.items as it (it.id)}
                        <tr>
                          <td>
                            <div class="cell-strong">{it.product_name_snapshot}</div>
                            <div class="cell-sub">{it.sku_snapshot}</div>
                          </td>
                          <td>{it.color_snapshot} / {it.size_snapshot}</td>
                          <td class="ysl-price">{it.quantity}</td>
                          <td class="num-col ysl-price">{formatIDR(it.unit_price_idr * it.quantity)}</td>
                        </tr>
                      {/each}
                    </tbody>
                  </table>
                </div>

                <div class="sub-section">
                  <h3 class="section-h3">TRANSFER RECEIPT &amp; VERIFICATION</h3>
                  {#if selectedOrder.has_payment_proof}
                    <div class="receipt-wrap">
                      <img
                        src={`/api/admin/orders/${selectedOrder.id}/payment-proof?v=${proofBust}`}
                        alt={`Payment proof for order ${selectedOrder.order_number}`}
                        width="320"
                        height="400"
                        class="receipt-img"
                      />
                    </div>
                  {:else}
                    <p class="empty-inline">CLIENT HAS NOT UPLOADED A BANK TRANSFER RECEIPT YET.</p>
                  {/if}

                  {#if selectedOrder.status === 'PENDING_PAYMENT' || selectedOrder.status === 'PAYMENT_REVIEW'}
                    <div class="review-controls">
                      <div class="ysl-field">
                        <label for="admin-review-note" class="ysl-label">REVIEW NOTE (STORED ON ORDER)</label>
                        <input
                          id="admin-review-note"
                          type="text"
                          class="ysl-input-underline"
                          placeholder="BCA MUTATION VERIFIED OR REJECTION REASON"
                          bind:value={reviewNote}
                        />
                      </div>
                      <div class="action-row">
                        <button
                          type="button"
                          class="ysl-btn-primary"
                          disabled={reviewSubmitting}
                          onclick={() => void handleReviewPayment('APPROVE')}
                        >
                          {reviewSubmitting ? 'SAVING...' : 'APPROVE PAYMENT'}
                        </button>
                        <button
                          type="button"
                          class="ysl-btn-secondary"
                          disabled={reviewSubmitting}
                          onclick={() => void handleReviewPayment('REJECT')}
                        >
                          REJECT &amp; RESTORE STOCK
                        </button>
                      </div>
                    </div>
                  {/if}
                </div>

                <form class="sub-section" onsubmit={handleUpdateDispatch}>
                  <h3 class="section-h3">DISPATCH &amp; FULFILLMENT STATUS</h3>
                  <div class="form-grid-3">
                    <div class="ysl-field">
                      <label for="admin-disp-status" class="ysl-label">NEXT STATUS</label>
                      <select id="admin-disp-status" class="ysl-input-underline" bind:value={dispatchStatus}>
                        {#each DISPATCH_STATUSES as st}
                          <option value={st}>{st}</option>
                        {/each}
                      </select>
                    </div>
                    <div class="ysl-field">
                      <label for="admin-disp-courier" class="ysl-label">COURIER</label>
                      <input
                        id="admin-disp-courier"
                        type="text"
                        class="ysl-input-underline"
                        placeholder="JNE YES / AETERNA COURIER"
                        bind:value={dispatchCourier}
                      />
                    </div>
                    <div class="ysl-field">
                      <label for="admin-disp-tracking" class="ysl-label">TRACKING / RESI NUMBER</label>
                      <input
                        id="admin-disp-tracking"
                        type="text"
                        class="ysl-input-underline"
                        placeholder="AETJKT..."
                        bind:value={dispatchTracking}
                      />
                    </div>
                  </div>
                  <div class="action-row">
                    <button type="submit" class="ysl-btn-primary" disabled={dispatchSubmitting}>
                      {dispatchSubmitting ? 'UPDATING...' : 'UPDATE DISPATCH'}
                    </button>
                  </div>
                </form>
              </article>
            {/if}
          </div>
        {/if}

      {:else if activeSection === 'products'}
        <div class="catalog-toolbar">
          <form
            class="search-bar"
            onsubmit={(e) => {
              e.preventDefault();
              void loadProducts();
            }}
          >
            <label for="admin-prod-search" class="sr-only">Search pieces by name or SKU</label>
            <input
              id="admin-prod-search"
              type="search"
              class="ysl-input-underline search-input"
              placeholder="SEARCH PIECE NAME OR SKU..."
              bind:value={productSearch}
            />
            <label for="admin-prod-avail-filter" class="sr-only">Filter by availability status</label>
            <select
              id="admin-prod-avail-filter"
              class="ysl-input-underline filter-select"
              bind:value={productAvailFilter}
              onchange={() => void loadProducts()}
            >
              <option value="">ALL AVAILABILITY</option>
              {#each AVAILABILITY_OPTIONS as av}
                <option value={av}>{av}</option>
              {/each}
            </select>
            <button type="submit" class="ysl-btn-secondary">SEARCH</button>
          </form>
          <button type="button" class="ysl-btn-primary" onclick={startNewProduct}>+ NEW PIECE</button>
        </div>

        {#if productsLoading && products.length === 0}
          <div class="ysl-state-box">
            <p class="ysl-state-title">LOADING CATALOG ATELIER...</p>
          </div>
        {:else if productsError}
          <div class="ysl-state-box">
            <p class="ysl-state-title">UNABLE TO LOAD CATALOG</p>
            <p class="ysl-state-copy">{productsError}</p>
            <button type="button" class="ysl-btn-secondary" onclick={() => void loadProducts()}>RETRY</button>
          </div>
        {:else}
          <div class="split-workspace">
            <ul class="side-ledger">
              {#if products.length === 0}
                <li class="empty-inline">NO PIECES FOUND FOR THIS QUERY.</li>
              {:else}
                {#each products as p (p.id)}
                  <li>
                    <button
                      type="button"
                      class="prod-ledger-btn"
                      class:active={productEditorMode === 'edit' && selectedProductId === p.id}
                      onclick={() => {
                        productFeedback = '';
                        variantFeedback = '';
                        mediaFeedback = '';
                        void selectProductById(p.id);
                      }}
                    >
                      <span class="prod-thumb">
                        {#if p.media[0]}
                          <img src={p.media[0].file_path} alt={p.name} width="64" height="80" loading="lazy" />
                        {/if}
                      </span>
                      <span class="prod-ledger-info">
                        <span class="ledger-main-txt">{p.name}</span>
                        <span class="ledger-sub-txt">{p.sku_base} / {p.category_name || 'CATEGORY'}</span>
                        <span class="ledger-sub-txt">{p.publish_status} / {p.availability_status}</span>
                        <span class="ledger-val ysl-price">{formatIDR(p.price_idr)}</span>
                      </span>
                    </button>
                  </li>
                {/each}
              {/if}
            </ul>

            <div class="detail-pane">
              {#if productDetailLoading}
                <div class="ysl-state-box">
                  <p class="ysl-state-title">LOADING PIECE SPECIFICATION...</p>
                </div>
              {:else}
                <form class="sub-section" onsubmit={handleSaveProduct} novalidate>
                  <div class="detail-head">
                    <h2 class="section-h2">
                      {productEditorMode === 'new' ? 'NEW CATALOG PIECE' : `EDIT PIECE: ${selectedProduct?.name ?? ''}`}
                    </h2>
                    {#if productEditorMode === 'edit' && selectedProductId}
                      <button
                        type="button"
                        class="text-btn"
                        disabled={productDeleting}
                        onclick={() => void handleDeleteProduct()}
                      >
                        {productDeleting ? 'REMOVING...' : 'DELETE / ARCHIVE'}
                      </button>
                    {/if}
                  </div>

                  {#if productFormError}
                    <p class="ysl-error-text" role="alert">{productFormError}</p>
                  {/if}
                  {#if productFeedback}
                    <p class="status-feedback" role="status">{productFeedback}</p>
                  {/if}

                  <div class="form-grid-2">
                    <div class="ysl-field">
                      <label for="prod-name" class="ysl-label">PIECE NAME *</label>
                      <input
                        id="prod-name"
                        type="text"
                        class="ysl-input-underline"
                        placeholder="ATELIER WOOL CAPE"
                        bind:value={prodName}
                        onblur={() => {
                          if (productEditorMode === 'new' && !prodSlug.trim() && prodName.trim()) {
                            prodSlug = slugify(prodName);
                          }
                        }}
                      />
                    </div>
                    <div class="ysl-field">
                      <label for="prod-sku-base" class="ysl-label">SKU BASE *</label>
                      <input
                        id="prod-sku-base"
                        type="text"
                        class="ysl-input-underline"
                        placeholder="AET-CAPE-01"
                        bind:value={prodSkuBase}
                      />
                    </div>
                    <div class="ysl-field">
                      <label for="prod-slug" class="ysl-label">URL SLUG *</label>
                      <input
                        id="prod-slug"
                        type="text"
                        class="ysl-input-underline"
                        placeholder="atelier-wool-cape"
                        bind:value={prodSlug}
                      />
                    </div>
                    <div class="ysl-field">
                      <label for="prod-price" class="ysl-label">BASE PRICE (IDR) *</label>
                      <input
                        id="prod-price"
                        type="number"
                        min="0"
                        step="1000"
                        class="ysl-input-underline ysl-price"
                        bind:value={prodPriceIdr}
                      />
                    </div>
                    <div class="ysl-field">
                      <label for="prod-cat" class="ysl-label">CATEGORY *</label>
                      <select id="prod-cat" class="ysl-input-underline" bind:value={prodCategoryId}>
                        {#each categories as cat (cat.id)}
                          <option value={cat.id}>{cat.gender} / {cat.name}</option>
                        {/each}
                      </select>
                    </div>
                    <div class="ysl-field">
                      <label for="prod-col" class="ysl-label">CAMPAIGN COLLECTION</label>
                      <select id="prod-col" class="ysl-input-underline" bind:value={prodCollectionId}>
                        <option value="">NONE</option>
                        {#each collections as col (col.id)}
                          <option value={String(col.id)}>{col.title} ({col.season_code})</option>
                        {/each}
                      </select>
                    </div>
                    <div class="ysl-field">
                      <label for="prod-avail" class="ysl-label">AVAILABILITY STATUS</label>
                      <select id="prod-avail" class="ysl-input-underline" bind:value={prodAvailability}>
                        {#each AVAILABILITY_OPTIONS as av}
                          <option value={av}>{av}</option>
                        {/each}
                      </select>
                    </div>
                    <div class="ysl-field">
                      <label for="prod-pub" class="ysl-label">PUBLISH STATUS</label>
                      <select id="prod-pub" class="ysl-input-underline" bind:value={prodPublish}>
                        {#each PUBLISH_OPTIONS as pub}
                          <option value={pub}>{pub}</option>
                        {/each}
                      </select>
                    </div>
                  </div>

                  <div class="ysl-field">
                    <label for="prod-desc" class="ysl-label">EDITORIAL DESCRIPTION</label>
                    <textarea id="prod-desc" rows="3" class="ysl-textarea" bind:value={prodDescription}></textarea>
                  </div>
                  <div class="form-grid-3">
                    <div class="ysl-field">
                      <label for="prod-mat" class="ysl-label">MATERIAL DETAILS</label>
                      <input id="prod-mat" type="text" class="ysl-input-underline" placeholder="100% VIRGIN WOOL" bind:value={prodMaterial} />
                    </div>
                    <div class="ysl-field">
                      <label for="prod-dim" class="ysl-label">DIMENSIONS / FIT</label>
                      <input id="prod-dim" type="text" class="ysl-input-underline" placeholder="TAILORED SILHOUETTE" bind:value={prodDimensions} />
                    </div>
                    <div class="ysl-field">
                      <label for="prod-care" class="ysl-label">CARE INSTRUCTIONS</label>
                      <input id="prod-care" type="text" class="ysl-input-underline" placeholder="SPECIALIST DRY CLEAN ONLY" bind:value={prodCare} />
                    </div>
                  </div>

                  <div class="action-row">
                    <button type="submit" class="ysl-btn-primary" disabled={productSaving}>
                      {productSaving ? 'SAVING...' : productEditorMode === 'new' ? 'CREATE PIECE' : 'SAVE PIECE'}
                    </button>
                  </div>
                </form>

                {#if productEditorMode === 'edit' && selectedProductId}
                  <section class="sub-section">
                    <h3 class="section-h3">SKU VARIANT &amp; STOCK MATRIX ({variantDrafts.length})</h3>
                    {#if variantError}
                      <p class="ysl-error-text" role="alert">{variantError}</p>
                    {/if}
                    {#if variantFeedback}
                      <p class="status-feedback" role="status">{variantFeedback}</p>
                    {/if}

                    {#if variantDrafts.length === 0}
                      <p class="empty-inline">NO SKU VARIANTS ATTACHED YET. ADD AT LEAST ONE VARIANT BELOW SO CLIENTS CAN SELECT SIZE AND RESERVE STOCK.</p>
                    {:else}
                      <div class="variant-stack">
                        {#each variantDrafts as v (v.id)}
                          <div class="variant-card">
                            <div class="variant-grid">
                              <div class="ysl-field">
                                <label for={`var-sku-${v.id}`} class="ysl-label">SKU</label>
                                <input id={`var-sku-${v.id}`} type="text" class="ysl-input-underline" bind:value={v.sku} />
                              </div>
                              <div class="ysl-field">
                                <label for={`var-size-${v.id}`} class="ysl-label">SIZE</label>
                                <input id={`var-size-${v.id}`} type="text" class="ysl-input-underline" bind:value={v.size_label} />
                              </div>
                              <div class="ysl-field">
                                <label for={`var-color-${v.id}`} class="ysl-label">COLOR</label>
                                <input id={`var-color-${v.id}`} type="text" class="ysl-input-underline" bind:value={v.color_label} />
                              </div>
                              <div class="ysl-field">
                                <label for={`var-mat-${v.id}`} class="ysl-label">MATERIAL</label>
                                <input id={`var-mat-${v.id}`} type="text" class="ysl-input-underline" bind:value={v.material_label} />
                              </div>
                              <div class="ysl-field">
                                <label for={`var-ovr-${v.id}`} class="ysl-label">PRICE OVERRIDE (IDR)</label>
                                <input id={`var-ovr-${v.id}`} type="number" min="0" class="ysl-input-underline ysl-price" placeholder="OPTIONAL" bind:value={v.price_override_idr} />
                              </div>
                              <div class="ysl-field">
                                <label for={`var-stock-${v.id}`} class="ysl-label">ON HAND (RES: {v.stock_reserved})</label>
                                <input id={`var-stock-${v.id}`} type="number" min="0" class="ysl-input-underline ysl-price" bind:value={v.stock_on_hand} />
                              </div>
                              <div class="ysl-field">
                                <label for={`var-low-${v.id}`} class="ysl-label">LOW THRESHOLD</label>
                                <input id={`var-low-${v.id}`} type="number" min="0" class="ysl-input-underline ysl-price" bind:value={v.low_stock_threshold} />
                              </div>
                            </div>
                            <div class="action-row">
                              <button
                                type="button"
                                class="ysl-btn-secondary compact-btn"
                                disabled={variantBusyId === v.id}
                                onclick={() => void handleSaveVariant(v)}
                              >
                                {variantBusyId === v.id ? 'SAVING...' : 'SAVE VARIANT'}
                              </button>
                              <button
                                type="button"
                                class="text-btn"
                                disabled={variantBusyId === v.id}
                                onclick={() => void handleDeleteVariant(v.id)}
                              >
                                DELETE
                              </button>
                            </div>
                          </div>
                        {/each}
                      </div>
                    {/if}

                    <form class="add-subform" onsubmit={handleAddVariant} novalidate>
                      <p class="ysl-label">+ ADD SKU VARIANT</p>
                      <div class="variant-grid">
                        <div class="ysl-field">
                          <label for="new-var-sku" class="ysl-label">SKU *</label>
                          <input id="new-var-sku" type="text" class="ysl-input-underline" placeholder="AET-CAPE-NOIR-OS" bind:value={newVarSku} />
                        </div>
                        <div class="ysl-field">
                          <label for="new-var-size" class="ysl-label">SIZE *</label>
                          <input id="new-var-size" type="text" class="ysl-input-underline" placeholder="OS / 36 / 38" bind:value={newVarSize} />
                        </div>
                        <div class="ysl-field">
                          <label for="new-var-color" class="ysl-label">COLOR *</label>
                          <input id="new-var-color" type="text" class="ysl-input-underline" placeholder="NOIR" bind:value={newVarColor} />
                        </div>
                        <div class="ysl-field">
                          <label for="new-var-mat" class="ysl-label">MATERIAL</label>
                          <input id="new-var-mat" type="text" class="ysl-input-underline" placeholder="VIRGIN WOOL" bind:value={newVarMaterial} />
                        </div>
                        <div class="ysl-field">
                          <label for="new-var-ovr" class="ysl-label">PRICE OVERRIDE</label>
                          <input id="new-var-ovr" type="number" min="0" class="ysl-input-underline ysl-price" placeholder="OPTIONAL" bind:value={newVarPriceOverride} />
                        </div>
                        <div class="ysl-field">
                          <label for="new-var-stock" class="ysl-label">STOCK ON HAND *</label>
                          <input id="new-var-stock" type="number" min="0" class="ysl-input-underline ysl-price" bind:value={newVarStock} />
                        </div>
                        <div class="ysl-field">
                          <label for="new-var-low" class="ysl-label">LOW THRESHOLD</label>
                          <input id="new-var-low" type="number" min="0" class="ysl-input-underline ysl-price" bind:value={newVarThreshold} />
                        </div>
                      </div>
                      <div class="action-row">
                        <button type="submit" class="ysl-btn-primary compact-btn" disabled={newVarSubmitting}>
                          {newVarSubmitting ? 'ADDING...' : 'ADD VARIANT'}
                        </button>
                      </div>
                    </form>
                  </section>

                  <section class="sub-section">
                    <h3 class="section-h3">4:5 STUDIO &amp; EDITORIAL GALLERY ({mediaDrafts.length})</h3>
                    {#if mediaError}
                      <p class="ysl-error-text" role="alert">{mediaError}</p>
                    {/if}
                    {#if mediaFeedback}
                      <p class="status-feedback" role="status">{mediaFeedback}</p>
                    {/if}

                    {#if mediaDrafts.length === 0}
                      <p class="empty-inline">NO 4:5 PHOTOS ATTACHED TO THIS PIECE YET.</p>
                    {:else}
                      <div class="media-grid">
                        {#each mediaDrafts as m (m.id)}
                          <div class="media-item">
                            <div class="media-frame">
                              <img src={m.file_path} alt={m.alt_text || 'Piece media'} width="400" height="500" loading="lazy" />
                            </div>
                            <div class="ysl-field">
                              <label for={`med-role-${m.id}`} class="ysl-label">ROLE</label>
                              <select id={`med-role-${m.id}`} class="ysl-input-underline" bind:value={m.role}>
                                <option value="STUDIO_CUTOUT">STUDIO_CUTOUT</option>
                                <option value="EDITORIAL_MODEL">EDITORIAL_MODEL</option>
                              </select>
                            </div>
                            <div class="ysl-field">
                              <label for={`med-alt-${m.id}`} class="ysl-label">ALT TEXT</label>
                              <input id={`med-alt-${m.id}`} type="text" class="ysl-input-underline" bind:value={m.alt_text} />
                            </div>
                            <div class="ysl-field">
                              <label for={`med-sort-${m.id}`} class="ysl-label">SORT ORDER</label>
                              <input id={`med-sort-${m.id}`} type="number" class="ysl-input-underline ysl-price" bind:value={m.sort_order} />
                            </div>
                            <div class="action-row">
                              <button
                                type="button"
                                class="ysl-btn-secondary compact-btn"
                                disabled={mediaBusyId === m.id}
                                onclick={() => void handleUpdateMedia(m)}
                              >
                                UPDATE
                              </button>
                              <button
                                type="button"
                                class="text-btn"
                                disabled={mediaBusyId === m.id}
                                onclick={() => void handleDeleteMedia(m.id)}
                              >
                                DELETE
                              </button>
                            </div>
                          </div>
                        {/each}
                      </div>
                    {/if}

                    <form class="add-subform" onsubmit={handleUploadMedia}>
                      <p class="ysl-label">UPLOAD 4:5 PHOTO (JPG, PNG, WEBP MAX 5 MB)</p>
                      <div class="form-grid-3">
                        <div class="ysl-field">
                          <label for="admin-media-file" class="ysl-label">IMAGE FILE *</label>
                          <input
                            id="admin-media-file"
                            type="file"
                            accept="image/jpeg,image/png,image/webp"
                            class="file-input"
                            bind:files={uploadFiles}
                          />
                        </div>
                        <div class="ysl-field">
                          <label for="admin-media-role" class="ysl-label">MEDIA ROLE</label>
                          <select id="admin-media-role" class="ysl-input-underline" bind:value={uploadRole}>
                            <option value="STUDIO_CUTOUT">STUDIO_CUTOUT</option>
                            <option value="EDITORIAL_MODEL">EDITORIAL_MODEL</option>
                          </select>
                        </div>
                        <div class="ysl-field">
                          <label for="admin-media-sort" class="ysl-label">SORT ORDER</label>
                          <input id="admin-media-sort" type="number" class="ysl-input-underline ysl-price" bind:value={uploadSort} />
                        </div>
                      </div>
                      <div class="ysl-field">
                        <label for="admin-media-alt" class="ysl-label">ALT TEXT</label>
                        <input id="admin-media-alt" type="text" class="ysl-input-underline" placeholder="FRONT STUDIO SHOT ON STONE BACKGROUND" bind:value={uploadAlt} />
                      </div>
                      <div class="action-row">
                        <button type="submit" class="ysl-btn-primary compact-btn" disabled={uploadSubmitting}>
                          {uploadSubmitting ? 'UPLOADING...' : 'UPLOAD 4:5 PHOTO'}
                        </button>
                      </div>
                    </form>
                  </section>
                {/if}
              {/if}
            </div>
          </div>
        {/if}

      {:else if activeSection === 'collections'}
        <div class="toolbar-simple">
          <button type="button" class="ysl-btn-primary" onclick={startNewCollection}>+ NEW COLLECTION</button>
        </div>

        {#if colFeedback}
          <p class="status-feedback" role="status">{colFeedback}</p>
        {/if}

        {#if collectionFormOpen}
          <form class="sub-section" onsubmit={handleSaveCollection} novalidate>
            <h2 class="section-h2">{editingCollectionId ? 'EDIT COLLECTION' : 'NEW CAMPAIGN COLLECTION'}</h2>
            {#if colFormError}
              <p class="ysl-error-text" role="alert">{colFormError}</p>
            {/if}
            <div class="form-grid-2">
              <div class="ysl-field">
                <label for="col-title" class="ysl-label">TITLE *</label>
                <input
                  id="col-title"
                  type="text"
                  class="ysl-input-underline"
                  placeholder="WOMEN WINTER 26"
                  bind:value={colTitle}
                  onblur={() => {
                    if (!editingCollectionId && !colSlug.trim() && colTitle.trim()) {
                      colSlug = slugify(colTitle);
                    }
                  }}
                />
              </div>
              <div class="ysl-field">
                <label for="col-slug" class="ysl-label">SLUG *</label>
                <input id="col-slug" type="text" class="ysl-input-underline" placeholder="women-winter-26" bind:value={colSlug} />
              </div>
              <div class="ysl-field">
                <label for="col-season" class="ysl-label">SEASON CODE</label>
                <input id="col-season" type="text" class="ysl-input-underline" placeholder="FW26" bind:value={colSeason} />
              </div>
              <div class="ysl-field">
                <label for="col-cta" class="ysl-label">CTA LABEL</label>
                <input id="col-cta" type="text" class="ysl-input-underline" placeholder="DISCOVER" bind:value={colCtaLabel} />
              </div>
              <div class="ysl-field">
                <label for="col-hero" class="ysl-label">HERO MEDIA URL *</label>
                <input id="col-hero" type="text" class="ysl-input-underline" placeholder="/api/media/seed-hero-mens-winter-26.jpg" bind:value={colHeroUrl} />
              </div>
              <div class="ysl-field">
                <label for="col-sort" class="ysl-label">SORT ORDER</label>
                <input id="col-sort" type="number" class="ysl-input-underline ysl-price" bind:value={colSortOrder} />
              </div>
            </div>
            <label class="checkbox-row">
              <input type="checkbox" bind:checked={colIsActive} />
              ACTIVE ON HOMEPAGE CAMPAIGN STACK
            </label>
            <div class="action-row">
              <button type="submit" class="ysl-btn-primary" disabled={colSaving}>
                {colSaving ? 'SAVING...' : 'SAVE COLLECTION'}
              </button>
              <button type="button" class="ysl-btn-secondary" onclick={() => (collectionFormOpen = false)}>CANCEL</button>
            </div>
          </form>
        {/if}

        {#if collectionsLoading}
          <div class="ysl-state-box">
            <p class="ysl-state-title">LOADING COLLECTIONS...</p>
          </div>
        {:else if collectionsError}
          <div class="ysl-state-box">
            <p class="ysl-state-title">UNABLE TO LOAD COLLECTIONS</p>
            <p class="ysl-state-copy">{collectionsError}</p>
            <button type="button" class="ysl-btn-secondary" onclick={() => void loadCategoriesAndCollections()}>RETRY</button>
          </div>
        {:else if collections.length === 0}
          <div class="ysl-state-box">
            <p class="ysl-state-title">NO CAMPAIGN COLLECTIONS CONFIGURED</p>
          </div>
        {:else}
          <ul class="flat-list">
            {#each collections as c (c.id)}
              <li class="flat-row">
                <div class="row-primary">
                  <p class="row-title">{c.title} ({c.season_code}) / {c.is_active ? 'ACTIVE' : 'INACTIVE'}</p>
                  <p class="row-meta">SLUG: {c.slug} / CTA: {c.cta_label} / SORT: {c.sort_order} / MEDIA: {c.hero_media_url}</p>
                </div>
                <div class="action-row">
                  <button type="button" class="text-btn" onclick={() => startEditCollection(c)}>EDIT</button>
                  <button type="button" class="text-btn" onclick={() => void handleDeleteCollection(c.id)}>DELETE</button>
                </div>
              </li>
            {/each}
          </ul>
        {/if}

      {:else if activeSection === 'clients'}
        {#if customersLoading}
          <div class="ysl-state-box">
            <p class="ysl-state-title">LOADING CLIENT DIRECTORY...</p>
          </div>
        {:else if customersError}
          <div class="ysl-state-box">
            <p class="ysl-state-title">UNABLE TO LOAD CLIENTS</p>
            <p class="ysl-state-copy">{customersError}</p>
            <button type="button" class="ysl-btn-secondary" onclick={() => void loadCustomers()}>RETRY</button>
          </div>
        {:else if customers.length === 0}
          <div class="ysl-state-box">
            <p class="ysl-state-title">NO REGISTERED CLIENTS YET</p>
          </div>
        {:else}
          <div class="table-scroll">
            <table class="data-table">
              <thead>
                <tr>
                  <th>CLIENT</th>
                  <th>EMAIL</th>
                  <th>PHONE</th>
                  <th>ORDERS</th>
                  <th class="num-col">VERIFIED SPEND</th>
                  <th>REGISTERED</th>
                </tr>
              </thead>
              <tbody>
                {#each customers as cu (cu.id)}
                  <tr>
                    <td class="cell-strong">{cu.salutation} {cu.first_name} {cu.last_name}</td>
                    <td>{cu.email}</td>
                    <td>{cu.phone || 'NONE'}</td>
                    <td class="ysl-price">{cu.order_count}</td>
                    <td class="num-col ysl-price">{formatIDR(cu.verified_spend_idr)}</td>
                    <td>{cu.created_at}</td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
        {/if}

      {:else}
        {#if auditLoading}
          <div class="ysl-state-box">
            <p class="ysl-state-title">LOADING AUDIT LOGS...</p>
          </div>
        {:else if auditError}
          <div class="ysl-state-box">
            <p class="ysl-state-title">UNABLE TO LOAD AUDIT LOGS</p>
            <p class="ysl-state-copy">{auditError}</p>
            <button type="button" class="ysl-btn-secondary" onclick={() => void loadAuditLogs()}>RETRY</button>
          </div>
        {:else if auditLogs.length === 0}
          <div class="ysl-state-box">
            <p class="ysl-state-title">NO AUDIT EVENTS RECORDED YET</p>
          </div>
        {:else}
          <div class="table-scroll">
            <table class="data-table">
              <thead>
                <tr>
                  <th>TIMESTAMP</th>
                  <th>ACTOR</th>
                  <th>ACTION</th>
                  <th>ENTITY</th>
                  <th>METADATA</th>
                </tr>
              </thead>
              <tbody>
                {#each auditLogs as log (log.id)}
                  <tr>
                    <td class="ysl-price">{log.created_at}</td>
                    <td>{log.actor_email || `USER #${log.actor_user_id ?? 0}`}</td>
                    <td class="cell-strong">{log.action}</td>
                    <td>{log.entity_type} #{log.entity_id}</td>
                    <td class="meta-json">{log.metadata_json}</td>
                  </tr>
                {/each}
              </tbody>
            </table>
          </div>
        {/if}
      {/if}
    </section>
  </div>
{/if}

<style>
  .gate-shell {
    max-width: 520px;
    margin: 0 auto;
    padding: 56px 20px 96px;
  }

  .gate-card,
  .gate-form {
    display: flex;
    flex-direction: column;
    gap: 20px;
  }

  .gate-title {
    margin: 0;
    font-size: 14px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
    text-align: center;
  }

  .gate-sub {
    margin: 0;
    font-size: 11px;
    line-height: 1.55;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    text-align: center;
    color: var(--ysl-ink-secondary);
  }

  .gate-actions {
    display: flex;
    flex-wrap: wrap;
    justify-content: center;
    gap: 10px;
  }

  .full-width {
    width: 100%;
  }

  .admin-layout {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: auto 1fr;
    min-height: calc(100dvh - 80px);
    background: var(--ysl-canvas);
  }

  .admin-rail {
    display: none;
  }

  .mobile-switcher {
    display: flex;
    flex-wrap: wrap;
    gap: 2px 6px;
    padding: 4px 12px;
    border-bottom: 1px solid var(--ysl-border-subtle);
  }

  .mobile-tab {
    min-height: 44px;
    padding: 0 8px;
    border: none;
    border-bottom: 2px solid transparent;
    background: transparent;
    font-size: 10px;
    font-weight: 500;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    color: var(--ysl-ink-secondary);
  }

  .mobile-tab.active {
    color: var(--ysl-ink-primary);
    border-bottom-color: var(--ysl-border-strong);
    font-weight: 700;
  }

  .admin-main {
    padding: 24px 16px 88px;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 28px;
  }

  .workspace-head {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    align-items: flex-end;
    gap: 16px;
    padding-bottom: 20px;
    border-bottom: 1px solid var(--ysl-border-strong);
  }

  .workspace-h1 {
    margin: 0 0 6px;
    font-size: 14px;
    font-weight: 700;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  .workspace-sub {
    margin: 0;
    font-size: 10px;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    color: var(--ysl-ink-secondary);
  }

  .head-actions {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .metric-ledger {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    border-top: 1px solid var(--ysl-border-strong);
    border-bottom: 1px solid var(--ysl-border-strong);
  }

  .metric-cell {
    padding: 18px 12px;
    border-bottom: 1px solid var(--ysl-border-subtle);
    display: flex;
    flex-direction: column;
    gap: 8px;
    min-width: 0;
  }

  .metric-label {
    font-size: 10px;
    font-weight: 500;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    color: var(--ysl-ink-secondary);
  }

  .metric-value {
    font-size: 14px;
    font-weight: 700;
    letter-spacing: 0.04em;
    word-break: break-word;
  }

  .overview-queues {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 36px;
  }

  .queue-section {
    display: flex;
    flex-direction: column;
    gap: 14px;
    min-width: 0;
  }

  .queue-head {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    align-items: center;
    gap: 10px;
    padding-bottom: 10px;
    border-bottom: 1px solid var(--ysl-border-strong);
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

  .flat-list {
    list-style: none;
    margin: 0;
    padding: 0;
    border-top: 1px solid var(--ysl-border-subtle);
  }

  .flat-row {
    padding: 16px 0;
    border-bottom: 1px solid var(--ysl-border-subtle);
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
  }

  .row-primary {
    min-width: 0;
    flex: 1 1 220px;
  }

  .row-title {
    margin: 0;
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.05em;
    text-transform: uppercase;
  }

  .row-meta {
    margin: 4px 0 0;
    font-size: 10px;
    line-height: 1.5;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    color: var(--ysl-ink-secondary);
    word-break: break-word;
  }

  .empty-inline {
    margin: 0;
    padding: 16px 0;
    font-size: 11px;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    color: var(--ysl-ink-secondary);
  }

  .filter-strip {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .filter-chip {
    min-height: 44px;
    padding: 0 12px;
    border: 1px solid var(--ysl-border-subtle);
    border-radius: var(--ysl-radius-none);
    background: var(--ysl-canvas);
    font-size: 10px;
    font-weight: 500;
    letter-spacing: 0.05em;
    text-transform: uppercase;
    color: var(--ysl-ink-secondary);
  }

  .filter-chip.active {
    border-color: var(--ysl-border-strong);
    background: var(--ysl-ink-primary);
    color: var(--ysl-ink-inverse);
    font-weight: 700;
  }

  .split-workspace {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 28px;
  }

  .side-ledger {
    list-style: none;
    margin: 0;
    padding: 0;
    border-top: 1px solid var(--ysl-border-subtle);
  }

  .ledger-row-btn {
    width: 100%;
    min-height: 60px;
    padding: 12px 10px;
    border: none;
    border-bottom: 1px solid var(--ysl-border-subtle);
    border-left: 2px solid transparent;
    background: transparent;
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 4px;
    text-align: left;
  }

  .ledger-row-btn.active,
  .prod-ledger-btn.active {
    border-left-color: var(--ysl-border-strong);
    background: var(--ysl-surface-product);
  }

  .prod-ledger-btn {
    width: 100%;
    padding: 10px;
    border: none;
    border-bottom: 1px solid var(--ysl-border-subtle);
    border-left: 2px solid transparent;
    background: transparent;
    display: grid;
    grid-template-columns: 56px minmax(0, 1fr);
    gap: 12px;
    align-items: center;
    text-align: left;
  }

  .prod-thumb {
    width: 56px;
    aspect-ratio: 4 / 5;
    background: var(--ysl-surface-product);
    display: block;
    overflow: hidden;
  }

  .prod-thumb img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .prod-ledger-info {
    display: flex;
    flex-direction: column;
    gap: 3px;
    min-width: 0;
  }

  .ledger-main-txt {
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    word-break: break-word;
  }

  .ledger-sub-txt {
    font-size: 10px;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    color: var(--ysl-ink-secondary-on-stone);
    word-break: break-word;
  }

  .ledger-val {
    font-size: 11px;
    font-weight: 500;
    color: var(--ysl-ink-primary);
  }

  .detail-pane {
    display: flex;
    flex-direction: column;
    gap: 28px;
    min-width: 0;
  }

  .detail-head {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
    padding-bottom: 12px;
    border-bottom: 1px solid var(--ysl-border-strong);
  }

  .detail-total {
    margin: 0;
    font-size: 13px;
    font-weight: 700;
  }

  .meta-2col {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 18px;
  }

  .body-copy {
    margin: 6px 0 0;
    font-size: 11px;
    line-height: 1.65;
    letter-spacing: 0.03em;
    text-transform: uppercase;
    word-break: break-word;
  }

  .table-scroll {
    width: 100%;
    max-width: 100%;
    overflow-x: auto;
  }

  .data-table {
    width: 100%;
    border-collapse: collapse;
    font-size: 11px;
    text-transform: uppercase;
  }

  .data-table th {
    text-align: left;
    padding: 10px 8px;
    border-top: 1px solid var(--ysl-border-strong);
    border-bottom: 1px solid var(--ysl-border-strong);
    font-size: 10px;
    font-weight: 700;
    letter-spacing: 0.05em;
    white-space: nowrap;
  }

  .data-table td {
    padding: 12px 8px;
    border-bottom: 1px solid var(--ysl-border-subtle);
    vertical-align: top;
  }

  .num-col {
    text-align: right;
    white-space: nowrap;
  }

  .cell-strong {
    font-weight: 700;
  }

  .cell-sub {
    margin-top: 3px;
    font-size: 10px;
    color: var(--ysl-ink-secondary);
  }

  .meta-json {
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    font-size: 10px;
    text-transform: none;
    max-width: 280px;
    word-break: break-all;
  }

  .sub-section {
    display: flex;
    flex-direction: column;
    gap: 16px;
    padding-top: 20px;
    border-top: 1px solid var(--ysl-border-subtle);
    min-width: 0;
  }

  .receipt-wrap {
    max-width: 280px;
    border: 1px solid var(--ysl-border-subtle);
    background: var(--ysl-surface-product);
  }

  .receipt-img {
    width: 100%;
    height: auto;
  }

  .review-controls {
    display: flex;
    flex-direction: column;
    gap: 14px;
    padding: 18px;
    background: var(--ysl-surface-product);
  }

  .action-row {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
    align-items: center;
  }

  .compact-btn {
    padding: 0 16px;
  }

  .text-btn {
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

  .text-btn:hover {
    color: var(--ysl-ink-secondary);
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

  .catalog-toolbar {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
  }

  .search-bar {
    display: flex;
    flex-wrap: wrap;
    gap: 10px;
    flex: 1 1 280px;
    align-items: center;
  }

  .search-input {
    flex: 1 1 180px;
    min-width: 0;
  }

  .filter-select {
    flex: 0 1 200px;
    min-width: 0;
  }

  .toolbar-simple {
    display: flex;
    justify-content: flex-start;
  }

  .form-grid-2,
  .form-grid-3,
  .variant-grid {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 14px 20px;
  }

  .ysl-textarea {
    width: 100%;
    padding: 10px 0;
    border: none;
    border-bottom: 1px solid var(--ysl-border-strong);
    border-radius: var(--ysl-radius-none);
    background: transparent;
    font-size: 12px;
    line-height: 1.5;
    resize: vertical;
  }

  .variant-stack {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .variant-card {
    padding: 16px 0;
    border-bottom: 1px solid var(--ysl-border-subtle);
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .add-subform {
    padding: 18px;
    background: var(--ysl-surface-product);
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .media-grid {
    display: grid;
    grid-template-columns: minmax(0, 1fr);
    gap: 20px;
  }

  .media-item {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding-bottom: 16px;
    border-bottom: 1px solid var(--ysl-border-subtle);
  }

  .media-frame {
    aspect-ratio: 4 / 5;
    background: var(--ysl-surface-product);
    max-width: 220px;
  }

  .media-frame img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  .file-input {
    min-height: 44px;
    padding: 10px 0;
    font-size: 11px;
    max-width: 100%;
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

  @media (min-width: 720px) {
    .admin-main {
      padding: 32px 28px 96px;
    }

    .metric-ledger {
      grid-template-columns: repeat(5, minmax(0, 1fr));
    }

    .metric-cell {
      border-bottom: none;
      border-right: 1px solid var(--ysl-border-subtle);
    }

    .metric-cell:last-child {
      border-right: none;
    }

    .meta-2col,
    .form-grid-2,
    .media-grid {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }

    .form-grid-3 {
      grid-template-columns: repeat(3, minmax(0, 1fr));
    }

    .variant-grid {
      grid-template-columns: repeat(3, minmax(0, 1fr));
    }
  }

  @media (min-width: 1024px) {
    .admin-layout {
      grid-template-columns: 260px minmax(0, 1fr);
      grid-template-rows: 1fr;
    }

    .admin-layout.collapsed {
      grid-template-columns: 76px minmax(0, 1fr);
    }

    .mobile-switcher,
    .mobile-only-btn {
      display: none;
    }

    .admin-rail {
      display: flex;
      flex-direction: column;
      border-right: 1px solid var(--ysl-border-subtle);
      padding: 24px 14px;
      gap: 20px;
    }

    .rail-head {
      display: flex;
      justify-content: space-between;
      align-items: flex-start;
      gap: 8px;
      padding-bottom: 14px;
      border-bottom: 1px solid var(--ysl-border-subtle);
    }

    .rail-title {
      margin: 0;
      font-size: 11px;
      font-weight: 700;
      letter-spacing: 0.06em;
      text-transform: uppercase;
    }

    .rail-sub {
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
    }

    .rail-nav {
      display: flex;
      flex-direction: column;
      gap: 2px;
      flex: 1;
    }

    .rail-group {
      margin: 16px 0 6px;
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

    .rail-footer {
      margin-top: auto;
      padding-top: 16px;
      border-top: 1px solid var(--ysl-border-subtle);
      display: flex;
      flex-direction: column;
      gap: 2px;
    }

    .overview-queues {
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 32px;
    }

    .split-workspace {
      grid-template-columns: 310px minmax(0, 1fr);
      gap: 32px;
    }
  }
</style>
