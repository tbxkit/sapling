// Thin wrapper around Tebex's own checkout embed
// (https://docs.tebex.io/developers/tebex.js/checkout). Tebex owns 100% of
// the checkout UI and PCI surface here — this file only loads their script
// and forwards to Tebex.checkout.init/launch/on exactly as documented; it
// never reimplements checkout itself.

const TEBEX_JS_URL = "https://js.tebex.io/v/1.js";

/** @type {Promise<any> | null} */
let tebexReadyPromise = null;

/**
 * Injects Tebex.js (once, idempotent across repeated calls) and resolves
 * once `window.Tebex` is available. Tebex's own docs call out waiting for
 * the page `load` event before use, so this does the same.
 * @returns {Promise<any>} the global Tebex object
 */
export function loadTebex() {
  if (tebexReadyPromise) return tebexReadyPromise;

  tebexReadyPromise = new Promise((resolve) => {
    const ready = () => {
      if (window.Tebex) {
        resolve(window.Tebex);
        return;
      }
      window.addEventListener("load", () => resolve(window.Tebex), { once: true });
    };

    if (!document.querySelector(`script[src="${TEBEX_JS_URL}"]`)) {
      const script = document.createElement("script");
      script.src = TEBEX_JS_URL;
      script.defer = true;
      document.head.appendChild(script);
    }

    if (document.readyState === "complete") {
      ready();
    } else {
      window.addEventListener("load", ready, { once: true });
    }
  });

  return tebexReadyPromise;
}

/**
 * Initializes and launches Tebex's hosted checkout popup for the given
 * checkout ident (a classic webstore's `basket.ident`, or the `ident` field
 * of a Headless API basket).
 * @param {string} ident
 * @param {object} [opts] - passed through to Tebex.checkout.init verbatim
 *   (locale, theme, colors, defaultPaymentMethod, closeOnPaymentComplete, ...
 *   see https://docs.tebex.io/developers/tebex.js/checkout).
 */
export async function launchCheckout(ident, opts = {}) {
  const Tebex = await loadTebex();
  Tebex.checkout.init({ ident, ...opts });
  Tebex.checkout.launch();
}

/**
 * Subscribes to a Tebex.checkout event, e.g. onCheckoutEvent("PAYMENT_COMPLETE", cb).
 * eventName is looked up against Tebex.events first (the documented event
 * name constants); a caller can also pass the raw event string directly.
 * @param {string} eventName
 * @param {(event: any) => void} callback
 */
export async function onCheckoutEvent(eventName, callback) {
  const Tebex = await loadTebex();
  Tebex.checkout.on(Tebex.events?.[eventName] ?? eventName, callback);
}
