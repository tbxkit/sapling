// Minimal fetch client for the Tebex Headless API, whose schema
// (https://github.com/tebexio/TebexHeadless-OpenAPI/blob/main/headless-api.yaml)
// is the single source of truth this file mirrors. Every exported method
// name matches that schema's operationId 1:1, and every request/response
// body is passed through as plain JSON rather than reshaped into a
// competing model — this file defines no data types of its own.
//
// That's deliberate: once a generated client exists for this schema, only
// this file's internals need to change (delegate to the generated client
// instead of calling fetch() directly); nothing in basket.js or any theme
// script depends on how a call is made, only on the method names above.
// Don't add endpoints, fields, or behavior here that the schema doesn't
// already define — that's exactly the duplication this file exists to avoid.
//
// Two distinct servers are involved, per the schema's own per-path
// `servers:` overrides:
//   - accountsBaseURL ("https://headless.tebex.io/api/accounts/{token}"):
//     account-scoped reads/writes — basket creation, categories, packages,
//     coupons, gift cards, creator codes.
//   - basketsBaseURL ("https://headless.tebex.io/api/baskets"): basket-only
//     package mutations that need just the basket ident, no account token.

const DEFAULT_ACCOUNTS_BASE_URL = "https://headless.tebex.io/api/accounts";
const DEFAULT_BASKETS_BASE_URL = "https://headless.tebex.io/api/baskets";

/**
 * @param {object} options
 * @param {string} options.token - the store's public Headless API token.
 * @param {string} [options.accountsBaseURL]
 * @param {string} [options.basketsBaseURL]
 */
export function createHeadlessClient({
  token,
  accountsBaseURL = DEFAULT_ACCOUNTS_BASE_URL,
  basketsBaseURL = DEFAULT_BASKETS_BASE_URL,
} = {}) {
  if (!token) {
    throw new Error("createHeadlessClient: a store token is required");
  }

  const accountsRoot = `${accountsBaseURL.replace(/\/$/, "")}/${token}`;

  async function request(baseUrl, path, { method = "GET", body } = {}) {
    const res = await fetch(`${baseUrl}${path}`, {
      method,
      headers: body !== undefined ? { "Content-Type": "application/json" } : undefined,
      body: body !== undefined ? JSON.stringify(body) : undefined,
    });

    if (!res.ok) {
      const detail = await res.text().catch(() => "");
      throw new Error(`Tebex Headless API ${method} ${path} failed: ${res.status} ${detail}`);
    }

    if (res.status === 204) return null;

    const text = await res.text();
    return text ? JSON.parse(text) : null;
  }

  const accounts = (path, opts) => request(accountsRoot, path, opts);
  const baskets = (basketIdent, path, opts) => request(basketsBaseURL, `/${basketIdent}${path}`, opts);

  return {
    // Webstore / catalogue (account-scoped)
    getWebstore: () => accounts(""),
    getCategories: (params = {}) => accounts(`/categories${toQuery(params)}`),
    getCategory: (categoryId, params = {}) => accounts(`/categories/${categoryId}${toQuery(params)}`),
    getAllPackages: (params = {}) => accounts(`/packages${toQuery(params)}`),
    getPackage: (packageId) => accounts(`/packages/${packageId}`),
    getSidebar: () => accounts("/sidebar"),

    // Basket lifecycle (account-scoped)
    createBasket: (body = {}) => accounts("/baskets", { method: "POST", body }),
    getBasket: (basketIdent) => accounts(`/baskets/${basketIdent}`),
    getBasketAuthUrl: (basketIdent, returnUrl) =>
      accounts(`/baskets/${basketIdent}/auth?returnUrl=${encodeURIComponent(returnUrl)}`),

    // Basket package mutations (basket-only server, no account token required)
    addBasketPackage: (basketIdent, packageId, quantity = 1, { dynamic } = {}) =>
      baskets(basketIdent, "/packages", {
        method: "POST",
        body: { package_id: packageId, quantity, dynamic },
      }),
    removeBasketPackage: (basketIdent, packageId) =>
      baskets(basketIdent, "/packages/remove", { method: "POST", body: { package_id: packageId } }),
    updatePackageQuantity: (basketIdent, packageId, quantity) =>
      baskets(basketIdent, `/packages/${packageId}`, { method: "PUT", body: { quantity } }),

    // Coupons / gift cards / creator codes (account-scoped)
    applyCoupon: (basketIdent, couponCode) =>
      accounts(`/baskets/${basketIdent}/coupons`, { method: "POST", body: { coupon_code: couponCode } }),
    removeCoupon: (basketIdent, couponCode) =>
      accounts(`/baskets/${basketIdent}/coupons/remove`, { method: "POST", body: { coupon_code: couponCode } }),
    applyGiftCard: (basketIdent, cardNumber) =>
      accounts(`/baskets/${basketIdent}/giftcards`, { method: "POST", body: { card_number: cardNumber } }),
    removeGiftCard: (basketIdent, cardNumber) =>
      accounts(`/baskets/${basketIdent}/giftcards/remove`, { method: "POST", body: { card_number: cardNumber } }),
    applyCreatorCode: (basketIdent, creatorCode) =>
      accounts(`/baskets/${basketIdent}/creator-codes`, { method: "POST", body: { creator_code: creatorCode } }),
    removeCreatorCode: (basketIdent) =>
      accounts(`/baskets/${basketIdent}/creator-codes/remove`, { method: "POST" }),
  };
}

function toQuery(params) {
  const entries = Object.entries(params).filter(([, v]) => v !== undefined && v !== null);
  if (entries.length === 0) return "";
  return `?${new URLSearchParams(entries).toString()}`;
}
