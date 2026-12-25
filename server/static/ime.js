// Keep Solid's controlled fields from rewriting marked text in WebKit.
(function () {
  var active = null;

  function textField(el) {
    return el.nodeName === 'TEXTAREA' ||
      (el.nodeName === 'INPUT' && /^(text|search|email|tel|url|password)$/.test(el.type));
  }

  function finish(e) {
    var el = e.target;
    if (active !== el) return;
    active = null;
    // Some browsers send a final input after compositionend, others before.
    var commit = el.__openlistCommit = {};
    setTimeout(function () {
      if (el.__openlistCommit !== commit) return;
      delete el.__openlistCommit;
      var input = document.createEvent('Event');
      input.initEvent('input', true, false);
      el.dispatchEvent(input);
    }, 0);
  }

  document.addEventListener('compositionstart', function (e) {
    if (!textField(e.target)) return;
    delete e.target.__openlistCommit;
    active = e.target;
  }, true);
  document.addEventListener('input', function (e) {
    if (e.target.__openlistCommit) {
      delete e.target.__openlistCommit;
      return;
    }
    if (active === e.target || (e.isComposing && textField(e.target))) {
      active = e.target;
      e.stopImmediatePropagation();
    }
  }, true);
  document.addEventListener('keydown', function (e) {
    if ((active === e.target || e.isComposing || e.keyCode === 229) &&
        textField(e.target) && (e.key === 'Enter' || e.keyCode === 13)) {
      e.stopImmediatePropagation();
    }
  }, true);
  document.addEventListener('compositionend', finish, true);
  document.addEventListener('blur', finish, true);
})();
