// Basket/checkout DOM wiring for a Sapling-built static Tebex theme.
//
// A real, in-production Tebex theme's own main.js (see
// https://github.com/BuycraftPlugin/webstore-templates) is written against a
// live, session-aware backend: every basket action is a same-origin fetch to
// routes like `/checkout/packages/add/{id}/{type}`, which only exist because
// a server holding Tebex's private API credentials re-renders Twig on every
// request. A Sapling build has no such backend — it's static HTML — so that
// exact script cannot work unmodified here, and reimplementing that backend
// is out of scope for a template engine and static compiler.
//
// This file reimplements the same DOM contract observed in that real theme
// (.product-actions[data-package], .quantity-field, button.open-basket,
// a.remove, button.checkout, ...) against the Tebex Headless API instead,
// which is designed to be called straight from the browser with only a
// public store token. See headless-client.js for the API calls themselves
// and tebex-checkout.js for the final checkout hand-off.
//
// Configuration: set `window.__saplingTebex = { token: "..." }` in an inline
// script before this one loads. Without a token this file logs once and
// does nothing else — a theme with no store configured still builds and
// serves without a broken page.

import { createHeadlessClient } from "./headless-client.js";
import { launchCheckout } from "./tebex-checkout.js";

const BASKET_IDENT_KEY = "sapling:tebex:basketIdent";

function debounce(fn, wait) {
  let timer;
  return (...args) => {
    clearTimeout(timer);
    timer = setTimeout(() => fn(...args), wait);
  };
}

function init() {
  const config = window.__saplingTebex;
  if (!config || !config.token) {
    console.info(
      "sapling/tebex: window.__saplingTebex.token is not set, basket.js is inactive."
    );
    return;
  }

  const client = createHeadlessClient(config);
  let basketIdentPromise = null;

  function getBasketIdent() {
    if (!basketIdentPromise) {
      basketIdentPromise = (async () => {
        const existing = localStorage.getItem(BASKET_IDENT_KEY);
        if (existing) return existing;

        const basket = await client.createBasket({
          complete_url: config.completeUrl ?? location.href,
          cancel_url: config.cancelUrl ?? location.href,
        });
        const ident = basket?.data?.ident ?? basket?.ident;
        if (ident) localStorage.setItem(BASKET_IDENT_KEY, ident);
        return ident;
      })();
    }
    return basketIdentPromise;
  }

  function broadcastBasketChanged(basket) {
    document.dispatchEvent(new CustomEvent("tebex:basket-changed", { detail: { basket } }));

    const count = basket?.data?.packages?.length ?? basket?.packages?.length ?? 0;
    document
      .querySelectorAll("[data-tebex-basket-count]")
      .forEach((el) => (el.textContent = String(count)));
  }

  function updatePackageActionsState(packageId, quantity) {
    document
      .querySelectorAll(`.product-actions[data-package="${packageId}"]`)
      .forEach((actions) => {
        const addLink = actions.querySelector(".add");
        const subscribeLink = actions.querySelector(".subscribe");
        const quantityField = actions.querySelector(".quantity-field");
        const quantityInput = quantityField?.querySelector("input.quantity");
        const isZero = quantity === 0;

        if (addLink) addLink.hidden = !isZero;
        if (subscribeLink) subscribeLink.hidden = !isZero;
        if (quantityField) quantityField.hidden = isZero;
        if (quantityInput) quantityInput.value = String(quantity);
      });
  }

  async function addToBasket(packageId, type) {
    const ident = await getBasketIdent();
    if (!ident) return;

    const basket = await client.addBasketPackage(ident, packageId, 1, {
      dynamic: type === "dynamic",
    });
    updatePackageActionsState(packageId, 1);
    broadcastBasketChanged(basket);
  }

  async function removeFromBasket(packageId) {
    const ident = await getBasketIdent();
    if (!ident) return;

    const basket = await client.removeBasketPackage(ident, packageId);
    updatePackageActionsState(packageId, 0);
    broadcastBasketChanged(basket);
  }

  async function updateQuantity(packageId, quantity) {
    const ident = await getBasketIdent();
    if (!ident) return;

    if (quantity <= 0) {
      await removeFromBasket(packageId);
      return;
    }

    const basket = await client.updatePackageQuantity(ident, packageId, quantity);
    updatePackageActionsState(packageId, quantity);
    broadcastBasketChanged(basket);
  }

  const updateQuantityDebounced = debounce(updateQuantity, 500);

  function wirePackageActions(actions) {
    if (actions.dataset.tebexWired) return;
    actions.dataset.tebexWired = "true";

    const packageId = actions.dataset.package;
    const addLink = actions.querySelector(".add");
    const subscribeLink = actions.querySelector(".subscribe");
    const giftLink = actions.querySelector(".gift");
    const quantityField = actions.querySelector(".quantity-field");
    const decreaseButton = quantityField?.querySelector("button.decrease");
    const increaseButton = quantityField?.querySelector("button.increase");
    const quantityInput = quantityField?.querySelector("input.quantity");

    addLink?.addEventListener("click", (e) => {
      e.preventDefault();
      addToBasket(packageId, "single");
    });

    subscribeLink?.addEventListener("click", (e) => {
      e.preventDefault();
      addToBasket(packageId, "subscribe");
    });

    giftLink?.addEventListener("click", (e) => {
      e.preventDefault();
      document.dispatchEvent(
        new CustomEvent("tebex:gift-requested", {
          detail: { packageId, type: actions.dataset.packageType },
        })
      );
    });

    decreaseButton?.addEventListener("click", () => {
      const value = Math.max(0, parseInt(quantityInput?.value ?? "0", 10) - 1);
      if (quantityInput) quantityInput.value = String(value);
      updateQuantityDebounced(packageId, value);
    });

    increaseButton?.addEventListener("click", () => {
      const max = quantityInput?.max ? parseInt(quantityInput.max, 10) : Infinity;
      const value = Math.min(max, parseInt(quantityInput?.value ?? "0", 10) + 1);
      if (quantityInput) quantityInput.value = String(value);
      updateQuantityDebounced(packageId, value);
    });

    quantityInput?.addEventListener("input", () => {
      updateQuantityDebounced(packageId, parseInt(quantityInput.value, 10) || 0);
    });
  }

  function wireBasketPanel(panel) {
    if (panel.dataset.tebexWired) return;
    panel.dataset.tebexWired = "true";

    panel.querySelectorAll(".basket-item[data-package]").forEach((item) => {
      const packageId = item.dataset.package;

      item.querySelector("a.remove")?.addEventListener("click", (e) => {
        e.preventDefault();
        removeFromBasket(packageId);
      });

      const quantityInput = item.querySelector("input.quantity");
      quantityInput?.addEventListener("input", () => {
        updateQuantityDebounced(packageId, parseInt(quantityInput.value, 10) || 0);
      });
    });

    panel.querySelector("form[data-tebex-coupon]")?.addEventListener("submit", async (e) => {
      e.preventDefault();
      const input = e.target.querySelector("input[name=coupon_code]");
      const ident = await getBasketIdent();
      if (!ident || !input?.value) return;
      const basket = await client.applyCoupon(ident, input.value.trim());
      broadcastBasketChanged(basket);
    });

    panel.querySelector("button.checkout")?.addEventListener("click", async (e) => {
      e.preventDefault();
      const ident = await getBasketIdent();
      if (ident) launchCheckout(ident, config.checkoutOptions);
    });
  }

  document.querySelectorAll(".product-actions[data-package]").forEach(wirePackageActions);
  document.querySelectorAll("[data-tebex-basket]").forEach(wireBasketPanel);

  document.querySelectorAll("button.open-basket").forEach((button) => {
    if (button.dataset.tebexWired) return;
    button.dataset.tebexWired = "true";
    button.addEventListener("click", () => {
      document.querySelectorAll("[data-tebex-basket]").forEach((panel) => {
        panel.hidden = !panel.hidden;
      });
    });
  });
}

if (document.readyState === "loading") {
  document.addEventListener("DOMContentLoaded", init);
} else {
  init();
}
