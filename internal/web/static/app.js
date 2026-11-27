// Progressive enhancement only: every page works without this file.
// Loaded with the CSP nonce; no inline handlers, no third-party code.
(function () {
  "use strict";

  // Order request page: fill the message live from the buyer fields,
  // copy it, and pass it to mailto/WhatsApp links when they can carry it.
  var message = document.getElementById("order-message");
  if (message) {
    var template = message.getAttribute("data-template") || "";
    var fields = document.querySelectorAll("[data-order-field]");
    var contact = document.getElementById("contact-button");
    var baseHref = contact ? contact.getAttribute("href") : "";
    var subject = (contact && contact.getAttribute("data-subject")) || document.title;

    var build = function () {
      var text = template;
      fields.forEach(function (f) {
        var v = (f.value || "").replace(/[\r\n\t]+/g, " ").trim();
        text = text.split("[[" + f.getAttribute("data-order-field") + "]]").join(v);
      });
      // drop the note line when the note is empty
      text = text.replace(/\n[^\n]*: $/, "");
      message.value = text;
      if (contact && baseHref) {
        var kind = contact.getAttribute("data-prefill");
        var base = baseHref.split("?")[0];
        if (kind === "mailto") {
          contact.setAttribute("href", base + "?subject=" + encodeURIComponent(subject) + "&body=" + encodeURIComponent(text));
        } else if (kind === "whatsapp") {
          contact.setAttribute("href", base + "?text=" + encodeURIComponent(text));
        }
      }
    };
    fields.forEach(function (f) { f.addEventListener("input", build); });
    document.querySelectorAll("[data-js-hide]").forEach(function (el) { el.hidden = true; });
    if (template) { build(); }

    var copy = document.getElementById("copy-order");
    if (copy) {
      var label = copy.querySelector("[data-copy-label]");
      var original = label ? label.textContent : "";
      copy.addEventListener("click", function () {
        var done = function () {
          if (label) {
            label.textContent = copy.getAttribute("data-copied") || original;
            setTimeout(function () { label.textContent = original; }, 2000);
          }
        };
        if (navigator.clipboard && navigator.clipboard.writeText) {
          navigator.clipboard.writeText(message.value).then(done, function () {
            message.select(); document.execCommand("copy"); done();
          });
        } else {
          message.select(); document.execCommand("copy"); done();
        }
      });
    }
  }

  // Destructive buttons ask once.
  document.querySelectorAll("[data-confirm]").forEach(function (btn) {
    btn.addEventListener("click", function (e) {
      if (!window.confirm(btn.getAttribute("data-confirm"))) { e.preventDefault(); }
    });
  });
})();
