(() => {
  'use strict';

  const CART_KEY = 'raki_cart_v1';
  const CART_ICON = `<svg viewBox="0 0 24 24" class="h-5 w-5" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true"><path d="M3 4h2l2.4 11h10.2L20 7H7"/><circle cx="9" cy="19" r="1.5"/><circle cx="17" cy="19" r="1.5"/></svg>`;
  const UNIT_SHORT = { kg: 'кг', piece: 'шт.' };
  const AVAILABILITY = {
    in_stock: { label: 'В наличии', color: '#2F7D4F' },
    on_order: { label: 'Под заказ', color: '#B36A1B' },
    out_of_stock: { label: 'Нет в наличии', color: '#9A3B2E' },
  };
  const EMAIL_RE = /^[^@\s]+@[^@\s]+\.[^@\s]+$/;

  const state = {
    categories: [],
    products: new Map(),
    cart: new Map(),
    step: 'cart',
    lastOrder: null,
    loading: true,
    loadError: '',
    submitting: false,
  };

  const $ = (sel, root = document) => root.querySelector(sel);
  const $$ = (sel, root = document) => Array.from(root.querySelectorAll(sel));

  function escapeHtml(value) {
    return String(value === undefined || value === null ? '' : value).replace(/[&<>"']/g, (ch) => ({
      '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;',
    }[ch]));
  }

  function formatRub(kopecks) {
    const n = Number(kopecks) || 0;
    const rub = Math.trunc(n / 100);
    const kop = Math.abs(n % 100);
    const rubStr = String(rub).replace(/\B(?=(\d{3})+(?!\d))/g, '\u00A0');
    if (kop) return `${rubStr},${String(kop).padStart(2, '0')}\u00A0₽`;
    return `${rubStr}\u00A0₽`;
  }

  function unitShort(product) {
    return UNIT_SHORT[product.unit] || product.unit || '';
  }

  // --- cart persistence ---------------------------------------------------

  function loadCart() {
    try {
      const raw = JSON.parse(localStorage.getItem(CART_KEY) || '[]');
      if (!Array.isArray(raw)) return;
      for (const row of raw) {
        const rawId = row && (row.productId !== undefined ? row.productId : row.product_id);
        const rawQty = row && (row.quantity !== undefined ? row.quantity : row.qty);
        const id = Number(rawId);
        const qty = Math.floor(Number(rawQty));
        if (id > 0 && qty > 0) state.cart.set(id, Math.min(100, qty));
      }
    } catch (_) {
      // Ignore malformed localStorage data.
    }
  }

  function persistCart() {
    try {
      const rows = Array.from(state.cart.entries()).map(([productId, quantity]) => ({ productId, quantity }));
      localStorage.setItem(CART_KEY, JSON.stringify(rows));
    } catch (_) {
      // Storage can be unavailable in private mode; keep in-memory cart.
    }
  }

  function updateBadge() {
    const count = Array.from(state.cart.values()).reduce((sum, qty) => sum + qty, 0);
    $$('[data-cart-count]').forEach((el) => { el.textContent = String(count); });
  }

  // --- catalog ------------------------------------------------------------

  function productCard(p) {
    const avail = AVAILABILITY[p.availability] || AVAILABILITY.out_of_stock;
    const short = unitShort(p);
    let k1 = 'Вес одного рака';
    let v1 = p.weight_per_piece || '—';
    let k2 = 'В 1 кг';
    let v2 = p.pieces_per_kg || '—';
    if (p.unit !== 'kg') {
      k1 = p.category_slug === 'bouquets' ? 'Состав' : 'Назначение';
      v1 = p.composition || '—';
      k2 = p.category_slug === 'bouquets' ? 'Вес / комплект' : 'Фасовка';
      v2 = p.package_info || '—';
    }
    const photo = p.photo_url || '/img/card-live.jpg';
    const disabled = p.availability === 'out_of_stock';
    const badge = p.badge
      ? `<span class="absolute left-3 top-3 rounded-full bg-[#170B03]/85 px-3 py-1.5 text-[13px] font-semibold leading-[18px] text-[#F1D7B7]">${escapeHtml(p.badge)}</span>`
      : '';
    return `
    <article class="card flex h-full w-[260px] shrink-0 snap-start flex-col overflow-hidden rounded-2xl bg-[#EBCCA2] text-[#2B1606] lg:w-auto" data-product-card="${p.id}" data-qty="1">
      <div class="relative h-[195px] shrink-0 lg:h-[236px]">
        <img data-slot="card-photo" src="${escapeHtml(photo)}" alt="${escapeHtml(p.name)}" loading="lazy" class="absolute inset-0 h-full w-full object-cover" onerror="this.onerror=null;this.src='/img/card-live.jpg'">
        ${badge}
      </div>
      <div class="flex flex-1 flex-col p-4 lg:p-5">
        <h3 class="font-display text-lg lg:text-xl font-medium leading-6 lg:leading-7">${escapeHtml(p.name)}</h3>
        <p class="mt-2 flex items-center gap-2 text-[13px] leading-[18px] font-medium text-[#2B1606]"><span class="h-2 w-2 rounded-full" style="background:${avail.color}"></span>${avail.label}</p>
        <dl class="mb-4 mt-3 border-t border-dashed border-[#C59B5F]/60 text-sm leading-5">
          <div class="flex justify-between gap-2 py-1.5"><dt class="text-[#2B1606]">${k1}</dt><dd class="text-right font-semibold">${escapeHtml(v1)}</dd></div>
          <div class="flex justify-between gap-2 border-t border-dashed border-[#C59B5F]/60 py-1.5"><dt class="text-[#2B1606]">${k2}</dt><dd class="text-right font-semibold">${escapeHtml(v2)}</dd></div>
        </dl>
        <p class="mt-4 font-display text-[24px] lg:text-[28px] font-bold leading-8">${formatRub(p.price_kopecks)} <span class="font-body text-sm font-normal text-[#2B1606]">/ ${escapeHtml(short)}</span></p>
        <div class="mt-auto flex h-11 w-[132px] items-center justify-between rounded-full border border-[#C59B5F]/25 text-base font-semibold ${disabled ? 'hidden' : ''}">
          <button type="button" class="qty-btn" data-card-dec aria-label="Уменьшить количество">−</button>
          <span data-card-qty-label>1 ${escapeHtml(short)}</span>
          <button type="button" class="qty-btn" data-card-inc aria-label="Увеличить количество">+</button>
        </div>
        <button type="button" data-add-to-cart="${p.id}" ${disabled ? 'disabled' : ''} class="mt-3 flex h-12 w-full items-center justify-center gap-2 rounded-full bg-[#772206] text-base font-semibold text-[#F1D7B7] ${disabled ? 'cursor-not-allowed opacity-50' : ''}">${CART_ICON}${disabled ? 'Нет в наличии' : 'В корзину'}</button>
      </div>
    </article>`;
  }

  function renderCatalog() {
    for (const category of state.categories) {
      const el = document.getElementById(category.slug);
      if (!el) continue;
      if (state.loading) {
        el.innerHTML = `<p class="text-sm text-[#C59B5F]">Загружаем каталог…</p>`;
        continue;
      }
      const products = category.products || [];
      const cards = products.map(productCard).join('');
      el.innerHTML = `
        <div class="flex items-center justify-between">
          <h2 class="font-display font-medium text-2xl leading-8 lg:text-[32px] lg:leading-10 text-[#F1D7B7]">${escapeHtml(category.name)}</h2>
          <span class="text-sm lg:text-base font-semibold text-[#C59B5F]">${products.length} поз.</span>
        </div>
        <div class="mt-4 lg:mt-6 flex gap-4 overflow-x-auto scroll-x snap-x lg:grid lg:grid-cols-5 lg:gap-5 lg:overflow-visible pb-2">
          ${cards || '<p class="text-sm text-[#C59B5F]">Пока нет товаров в этой категории.</p>'}
        </div>`;
    }
    if (state.loadError) {
      for (const id of ['live', 'boiled', 'bouquets']) {
        const el = document.getElementById(id);
        if (el) el.innerHTML = `<p class="rounded-2xl border border-[#F08A76]/40 bg-[#F08A76]/10 p-4 text-sm text-[#F6B3A6]">${escapeHtml(state.loadError)}</p>`;
      }
    }
  }

  async function loadCatalog() {
    try {
      const res = await fetch('/api/v1/catalog', { headers: { Accept: 'application/json' } });
      if (!res.ok) throw new Error(`HTTP ${res.status}`);
      const data = await res.json();
      state.categories = Array.isArray(data.categories) ? data.categories : [];
      state.products.clear();
      for (const category of state.categories) {
        for (const product of category.products || []) {
          state.products.set(Number(product.id), product);
        }
      }
      for (const id of Array.from(state.cart.keys())) {
        if (!state.products.has(id)) state.cart.delete(id);
      }
      persistCart();
      updateBadge();
    } catch (_) {
      state.loadError = 'Не удалось загрузить каталог. Проверьте соединение и обновите страницу.';
    } finally {
      state.loading = false;
      renderCatalog();
    }
  }

  function addToCart(productId, quantity) {
    const product = state.products.get(productId);
    if (!product || product.availability === 'out_of_stock') return;
    const next = Math.min(100, (state.cart.get(productId) || 0) + quantity);
    state.cart.set(productId, next);
    persistCart();
    updateBadge();
    if (!$('#cart-panel').classList.contains('hidden')) renderCart();
  }

  function setCartQty(productId, quantity) {
    if (quantity <= 0) state.cart.delete(productId);
    else state.cart.set(productId, Math.min(100, quantity));
    persistCart();
    updateBadge();
    renderCart();
  }

  function cartItems() {
    const items = [];
    for (const [productId, quantity] of state.cart.entries()) {
      const product = state.products.get(productId);
      if (!product) continue;
      items.push({
        product,
        quantity,
        lineTotal: product.price_kopecks * quantity,
      });
    }
    return items;
  }

  function cartTotal(items) {
    return items.reduce((sum, item) => sum + item.lineTotal, 0);
  }

  // --- cart / checkout rendering ------------------------------------------

  function renderCart() {
    const body = $('#cart-body');
    const title = $('#cart-title');
    if (!body || !title) return;

    if (state.step === 'success' && state.lastOrder) {
      title.textContent = 'Заказ принят';
      const order = state.lastOrder;
      const lines = (order.items || []).map((item) => `
        <li class="flex justify-between gap-3 border-b border-dashed border-[#C59B5F]/30 py-2 text-sm">
          <span>${escapeHtml(item.product_name)} — ${item.quantity} ${escapeHtml(UNIT_SHORT[item.unit] || item.unit)}</span>
          <span class="shrink-0 font-semibold">${formatRub(item.line_total_kopecks)}</span>
        </li>`).join('');
      body.innerHTML = `
        <div class="flex flex-col gap-4">
          <div class="rounded-2xl border border-[#C59B5F]/25 bg-[#170B03] p-5 text-center">
            <p class="text-xs font-semibold uppercase tracking-[0.2em] text-[#C59B5F]">Номер заявки</p>
            <p class="mt-2 font-display text-3xl font-bold text-[#EBCCA2]">${escapeHtml(order.number)}</p>
            <p class="mt-2 text-sm leading-5 text-[#C59B5F]">Мы сохранили заявку. Менеджер свяжется с вами, подтвердит наличие, состав и итоговую сумму, затем пришлёт реквизиты для оплаты.</p>
          </div>
          <div>
            <h3 class="font-display text-lg font-medium">Состав заявки</h3>
            <ul class="mt-2">${lines}</ul>
            <p class="mt-3 flex items-center justify-between text-lg font-semibold"><span>Итого</span><span class="font-display text-2xl text-[#EBCCA2]">${formatRub(order.total_kopecks)}</span></p>
          </div>
          <p class="rounded-xl border border-[#C59B5F]/25 p-3 text-xs leading-5 text-[#C59B5F]">Онлайн-оплаты на сайте нет. Оплата — переводом после подтверждения заказа менеджером.</p>
          <button type="button" data-success-close class="flex h-12 w-full items-center justify-center rounded-full bg-[#EBCCA2] text-base font-semibold text-[#2B1606]">Продолжить покупки</button>
        </div>`;
      return;
    }

    const items = cartItems();
    if (items.length === 0) {
      state.step = 'cart';
      title.textContent = 'Корзина';
      body.innerHTML = `
        <div class="flex flex-col items-center gap-4 py-12 text-center">
          <p class="font-display text-xl text-[#F1D7B7]">Корзина пока пуста</p>
          <p class="text-sm leading-5 text-[#C59B5F]">Выберите раков или букет в каталоге — добавим их сюда.</p>
          <button type="button" data-cart-close class="inline-flex h-11 items-center justify-center rounded-full bg-[#EBCCA2] px-6 text-base font-semibold text-[#2B1606]">К каталогу</button>
        </div>`;
      return;
    }

    const total = cartTotal(items);
    if (state.step === 'checkout') {
      title.textContent = 'Оформление заказа';
      renderCheckout(body, items, total);
      return;
    }

    title.textContent = 'Корзина';
    const rows = items.map(({ product, quantity, lineTotal }) => `
      <div class="rounded-2xl border border-[#C59B5F]/25 p-4">
        <div class="flex justify-between gap-3">
          <div>
            <h3 class="font-display text-lg font-medium leading-6">${escapeHtml(product.name)}</h3>
            <p class="mt-1 text-xs leading-4 text-[#C59B5F]">${formatRub(product.price_kopecks)} / ${escapeHtml(unitShort(product))}</p>
          </div>
          <button type="button" data-cart-remove="${product.id}" class="self-start text-xs text-[#C59B5F] hover:text-[#EBCCA2]">Удалить</button>
        </div>
        <div class="mt-3 flex items-center justify-between">
          <div class="flex h-10 items-center justify-between rounded-full border border-[#C59B5F]/30 text-sm font-semibold">
            <button type="button" class="qty-btn h-10 w-10" data-cart-dec="${product.id}" aria-label="Уменьшить количество">−</button>
            <span class="min-w-14 text-center">${quantity} ${escapeHtml(unitShort(product))}</span>
            <button type="button" class="qty-btn h-10 w-10" data-cart-inc="${product.id}" aria-label="Увеличить количество">+</button>
          </div>
          <p class="font-display text-lg font-semibold">${formatRub(lineTotal)}</p>
        </div>
      </div>`).join('');

    body.innerHTML = `
      <div class="space-y-3">${rows}</div>
      <div class="mt-5 border-t border-[#C59B5F]/25 pt-4">
        <div class="flex items-center justify-between text-lg font-semibold">
          <span>Итого</span>
          <span class="font-display text-2xl text-[#EBCCA2]">${formatRub(total)}</span>
        </div>
        <p class="mt-3 text-xs leading-5 text-[#C59B5F]">Это заявка, а не онлайн-оплата. Менеджер подтвердит наличие, состав и итоговую сумму, затем пришлёт реквизиты для оплаты.</p>
        <button type="button" data-cart-step="checkout" class="mt-5 flex h-12 w-full items-center justify-center rounded-full bg-[#EBCCA2] text-base font-semibold text-[#2B1606]">Оформить заявку</button>
      </div>`;
  }

  function renderCheckout(body, items, total) {
    const summary = items.map(({ product, quantity, lineTotal }) => `
      <li class="flex justify-between gap-3 text-xs leading-5">
        <span>${escapeHtml(product.name)} — ${quantity} ${escapeHtml(unitShort(product))}</span>
        <span class="shrink-0 font-semibold">${formatRub(lineTotal)}</span>
      </li>`).join('');

    body.innerHTML = `
      <form id="checkout-form" novalidate class="space-y-4">
        <div class="rounded-2xl border border-[#C59B5F]/25 bg-[#170B03] p-4">
          <ul class="space-y-1">${summary}</ul>
          <p class="mt-3 flex items-center justify-between border-t border-[#C59B5F]/25 pt-3 text-base font-semibold">
            <span>Итого</span>
            <span class="font-display text-xl text-[#EBCCA2]">${formatRub(total)}</span>
          </p>
        </div>

        <div class="grid gap-3">
          <div>
            <label class="field-label" for="f-name">Имя *</label>
            <input class="field" id="f-name" name="name" type="text" autocomplete="name" maxlength="100" data-field="customer.name" placeholder="Как к вам обращаться">
          </div>
          <div>
            <label class="field-label" for="f-phone">Телефон *</label>
            <input class="field" id="f-phone" name="phone" type="tel" autocomplete="tel" inputmode="tel" data-field="customer.phone" placeholder="+7 913 000-00-00">
          </div>
          <div>
            <label class="field-label" for="f-email">Email</label>
            <input class="field" id="f-email" name="email" type="email" autocomplete="email" data-field="customer.email" placeholder="Необязательно">
          </div>
          <div>
            <label class="field-label" for="f-contact">Способ связи</label>
            <select class="field" id="f-contact" name="contact_method" data-field="customer.contact_method">
              <option value="phone">Телефон</option>
              <option value="whatsapp">WhatsApp</option>
              <option value="telegram">Telegram</option>
            </select>
          </div>
        </div>

        <fieldset>
          <legend class="field-label">Способ получения *</legend>
          <div class="grid grid-cols-2 gap-2">
            <label class="flex cursor-pointer items-center gap-2 rounded-2xl border border-[#C59B5F]/30 px-3 py-3 text-sm">
              <input type="radio" name="method" value="delivery" checked class="accent-[#EBCCA2]"> Доставка
            </label>
            <label class="flex cursor-pointer items-center gap-2 rounded-2xl border border-[#C59B5F]/30 px-3 py-3 text-sm">
              <input type="radio" name="method" value="pickup" class="accent-[#EBCCA2]"> Самовывоз
            </label>
          </div>
          <p id="pickup-hint" class="mt-2 hidden text-xs leading-4 text-[#C59B5F]">Адрес и время самовывоза подтвердит менеджер.</p>
        </fieldset>

        <div id="address-wrap">
          <label class="field-label" for="f-address">Адрес доставки *</label>
          <input class="field" id="f-address" name="address" type="text" autocomplete="street-address" maxlength="300" data-field="fulfillment.address" placeholder="Улица, дом, квартира">
        </div>

        <div>
          <label class="field-label" for="f-desired">Желаемая дата и время</label>
          <input class="field" id="f-desired" name="desired_at" type="datetime-local">
        </div>

        <div>
          <label class="field-label" for="f-comment">Комментарий</label>
          <textarea class="field" id="f-comment" name="comment" rows="3" maxlength="1000" placeholder="Пожелания к заказу"></textarea>
        </div>

        <div style="position:absolute;left:-9999px;top:0;width:1px;height:1px;overflow:hidden" aria-hidden="true">
          <label>Компания <input type="text" id="f-company" name="company" tabindex="-1" autocomplete="off"></label>
        </div>

        <div>
          <label class="flex items-start gap-2 text-xs leading-5 text-[#F1D7B7]">
            <input type="checkbox" id="f-consent" name="consent" class="mt-1 h-4 w-4 accent-[#EBCCA2]" data-field="consent">
            <span>Согласен(на) на обработку персональных данных в соответствии с <a href="/consent.html" target="_blank" rel="noopener" class="text-[#EBCCA2] underline">согласием</a> и <a href="/privacy.html" target="_blank" rel="noopener" class="text-[#EBCCA2] underline">политикой конфиденциальности</a>.</span>
          </label>
        </div>

        <div id="checkout-error" class="hidden rounded-xl border border-[#F08A76]/40 bg-[#F08A76]/10 p-3 text-sm text-[#F6B3A6]"></div>

        <p class="rounded-xl border border-[#C59B5F]/25 p-3 text-xs leading-5 text-[#C59B5F]">Это заявка, а не онлайн-оплата. После отправки менеджер свяжется с вами, подтвердит наличие, состав, итоговую сумму и пришлёт реквизиты для оплаты.</p>

        <div class="flex flex-col gap-2">
          <button type="submit" id="checkout-submit" class="flex h-12 w-full items-center justify-center rounded-full bg-[#EBCCA2] text-base font-semibold text-[#2B1606]">Отправить заявку</button>
          <button type="button" data-cart-step="cart" class="flex h-11 w-full items-center justify-center rounded-full border border-[#C59B5F]/40 text-sm font-semibold text-[#F1D7B7]">← Назад в корзину</button>
        </div>
      </form>`;
    updateSubmitState();
  }

  function updateSubmitState() {
    const btn = $('#checkout-submit');
    if (!btn) return;
    btn.disabled = state.submitting;
    btn.classList.toggle('opacity-60', state.submitting);
    btn.textContent = state.submitting ? 'Отправляем…' : 'Отправить заявку';
  }

  function clearFieldErrors(form) {
    $$('.field-error', form).forEach((el) => el.remove());
    const box = $('#checkout-error', form);
    if (box) { box.classList.add('hidden'); box.textContent = ''; }
  }

  function showFormError(message) {
    const box = $('#checkout-error');
    if (!box) return;
    box.textContent = message;
    box.classList.remove('hidden');
  }

  function showFieldErrors(form, fields) {
    let first = null;
    for (const [key, message] of Object.entries(fields || {})) {
      const el = form.querySelector(`[data-field="${String(key).replace(/"/g, '')}"]`);
      if (!el) {
        showFormError(message);
        continue;
      }
      if (!first) first = el;
      const err = document.createElement('p');
      err.className = 'field-error';
      err.textContent = message;
      if (key === 'consent') {
        const label = el.closest('label');
        if (label) label.insertAdjacentElement('afterend', err);
      } else {
        el.insertAdjacentElement('afterend', err);
      }
    }
    if (first && typeof first.focus === 'function') first.focus();
  }

  function validateCheckout(payload) {
    const errors = {};
    const name = payload.customer.name.trim();
    if (name.length < 2 || name.length > 100) {
      errors['customer.name'] = 'Укажите имя (от 2 до 100 символов)';
    }
    const digits = (payload.customer.phone.match(/\d/g) || []).length;
    if (digits < 10 || digits > 15) {
      errors['customer.phone'] = 'Укажите телефон в формате +7 913 000-00-00';
    }
    if (payload.customer.email && !EMAIL_RE.test(payload.customer.email)) {
      errors['customer.email'] = 'Укажите корректный email';
    }
    if (payload.fulfillment.method === 'delivery') {
      const addr = payload.fulfillment.address.trim();
      if (addr.length < 5 || addr.length > 300) {
        errors['fulfillment.address'] = 'Укажите адрес доставки';
      }
    }
    if (!payload.consent) {
      errors.consent = 'Нужно согласие на обработку персональных данных';
    }
    return errors;
  }

  // --- open / close -------------------------------------------------------

  function openCart() {
    $('#cart-overlay').classList.remove('hidden');
    $('#cart-panel').classList.remove('hidden');
    document.body.classList.add('cart-panel-open');
    renderCart();
  }

  function closeCart() {
    $('#cart-overlay').classList.add('hidden');
    $('#cart-panel').classList.add('hidden');
    document.body.classList.remove('cart-panel-open');
    if (state.step === 'success') state.step = 'cart';
  }

  // --- event handlers -----------------------------------------------------

  document.addEventListener('click', (event) => {
    const target = event.target;
    if (!(target instanceof Element)) return;

    if (target.closest('[data-cart-open]')) {
      event.preventDefault();
      openCart();
      return;
    }
    if (target.closest('[data-cart-close]')) {
      closeCart();
      return;
    }
    if (target.closest('[data-success-close]')) {
      closeCart();
      const catalog = document.getElementById('catalog');
      if (catalog) catalog.scrollIntoView({ behavior: 'smooth' });
      return;
    }

    const stepBtn = target.closest('[data-cart-step]');
    if (stepBtn) {
      state.step = stepBtn.dataset.cartStep === 'checkout' ? 'checkout' : 'cart';
      renderCart();
      return;
    }

    const cardDec = target.closest('[data-card-dec]');
    const cardInc = target.closest('[data-card-inc]');
    if (cardDec || cardInc) {
      const card = (cardDec || cardInc).closest('[data-product-card]');
      if (!card) return;
      const product = state.products.get(Number(card.dataset.productCard));
      let qty = Number(card.dataset.qty) || 1;
      qty = Math.max(1, Math.min(100, qty + (cardInc ? 1 : -1)));
      card.dataset.qty = String(qty);
      const label = $('[data-card-qty-label]', card);
      if (label) label.textContent = `${qty} ${unitShort(product || {})}`;
      return;
    }

    const addBtn = target.closest('[data-add-to-cart]');
    if (addBtn) {
      const card = addBtn.closest('[data-product-card]');
      const productId = Number(addBtn.dataset.addToCart);
      const qty = Number(card && card.dataset.qty) || 1;
      addToCart(productId, qty);
      if (!addBtn.dataset.original) addBtn.dataset.original = addBtn.innerHTML;
      addBtn.innerHTML = 'Добавлено ✓';
      setTimeout(() => {
        if (addBtn.dataset.original) addBtn.innerHTML = addBtn.dataset.original;
      }, 1200);
      return;
    }

    const cartDec = target.closest('[data-cart-dec]');
    const cartInc = target.closest('[data-cart-inc]');
    if (cartDec || cartInc) {
      const id = Number((cartDec || cartInc).dataset.cartDec || (cartDec || cartInc).dataset.cartInc);
      const current = state.cart.get(id) || 0;
      setCartQty(id, current + (cartInc ? 1 : -1));
      return;
    }

    const removeBtn = target.closest('[data-cart-remove]');
    if (removeBtn) {
      setCartQty(Number(removeBtn.dataset.cartRemove), 0);
    }
  });

  document.addEventListener('change', (event) => {
    const target = event.target;
    if (!(target instanceof HTMLInputElement) || target.name !== 'method') return;
    if (!target.closest('#checkout-form')) return;
    const isDelivery = target.value === 'delivery';
    const wrap = $('#address-wrap');
    const hint = $('#pickup-hint');
    if (wrap) wrap.classList.toggle('hidden', !isDelivery);
    if (hint) hint.classList.toggle('hidden', isDelivery);
  });

  document.addEventListener('submit', async (event) => {
    if (event.target.id !== 'checkout-form') return;
    event.preventDefault();
    if (state.submitting) return;

    const form = event.target;
    clearFieldErrors(form);

    const fd = new FormData(form);
    const payload = {
      customer: {
        name: String(fd.get('name') || '').trim(),
        phone: String(fd.get('phone') || '').trim(),
        email: String(fd.get('email') || '').trim(),
        contact_method: String(fd.get('contact_method') || 'phone'),
      },
      fulfillment: {
        method: String(fd.get('method') || 'delivery'),
        address: String(fd.get('address') || '').trim(),
        desired_at: String(fd.get('desired_at') || '').trim(),
      },
      comment: String(fd.get('comment') || '').trim(),
      items: Array.from(state.cart.entries()).map(([productId, quantity]) => ({
        product_id: productId,
        quantity,
      })),
      consent: Boolean(form.querySelector('#f-consent') && form.querySelector('#f-consent').checked),
      company: String(fd.get('company') || ''),
    };

    const clientErrors = validateCheckout(payload);
    if (Object.keys(clientErrors).length > 0) {
      showFieldErrors(form, clientErrors);
      return;
    }

    state.submitting = true;
    updateSubmitState();
    try {
      const res = await fetch('/api/v1/orders', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
        body: JSON.stringify(payload),
      });
      let data = null;
      try { data = await res.json(); } catch (_) { /* ignore non-JSON error body */ }

      if (res.status === 201 && data && data.order) {
        state.lastOrder = data.order;
        state.cart.clear();
        persistCart();
        updateBadge();
        state.step = 'success';
        state.submitting = false;
        renderCart();
        return;
      }

      const err = (data && data.error) || {};
      if (err.fields) showFieldErrors(form, err.fields);
      if (!err.fields || Object.keys(err.fields).length === 0) {
        showFormError(err.message || 'Не удалось отправить заявку. Попробуйте ещё раз.');
      }
      if (res.status === 422 && !err.fields) {
        showFormError(err.message || 'Проверьте состав корзины и попробуйте ещё раз.');
      }
    } catch (_) {
      showFormError('Не удалось отправить заявку. Проверьте соединение и попробуйте ещё раз.');
    } finally {
      state.submitting = false;
      if (state.step === 'checkout') updateSubmitState();
    }
  });

  document.addEventListener('keydown', (event) => {
    if (event.key === 'Escape' && !$('#cart-panel').classList.contains('hidden')) {
      closeCart();
    }
  });

  // --- init ---------------------------------------------------------------

  loadCart();
  updateBadge();
  renderCatalog();
  loadCatalog();
})();
