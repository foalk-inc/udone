// What udone's engine has besides the language: a console for the harness to
// capture, timers on the real clock, queueMicrotask, performance.now,
// TextEncoder/TextDecoder, URL/URLSearchParams and Symbol.dispose (Intl
// comes from Go). Nothing more of the browser's: a test that needs
// more asks for the browser. It also holds the event loop the host drives.
// Run once in each engine, before any module.
(function (g) {
  "use strict";

  // The harness sends what is logged to udone test; the engine's own console
  // writes nowhere.
  var quiet = function () {};
  g.console = {};
  ["log", "info", "warn", "error", "debug", "trace", "dir", "table", "group", "groupCollapsed", "groupEnd", "time",
    "timeEnd", "timeLog", "count", "countReset", "assert"].forEach(function (name) {
    g.console[name] = quiet;
  });

  // Explicit resource management: QuickJS has neither the symbols nor the
  // syntax. udone lowers using declarations as esbuild does, and its helpers
  // look these symbols up as Symbol.for("Symbol.dispose") where they are
  // missing, so a class that defines [Symbol.dispose] must get the same one.
  if (typeof Symbol.dispose !== "symbol") Symbol.dispose = Symbol.for("Symbol.dispose");
  if (typeof Symbol.asyncDispose !== "symbol") Symbol.asyncDispose = Symbol.for("Symbol.asyncDispose");

  g.queueMicrotask = function (f) {
    if (typeof f !== "function") throw new TypeError("queueMicrotask: not a function");
    Promise.resolve().then(f);
  };

  var origin = Date.now();
  g.performance = { timeOrigin: origin, now: function () { return Date.now() - origin; } };

  // Timers are due by the real clock, as in a browser: the host waits for the
  // next one when nothing else is left to run. What a timer throws is
  // uncaught, which the harness takes.
  var timers = [], seq = 0;
  var add = function (fn, delay, args, every) {
    var id = ++seq;
    delay = Math.max(0, Number(delay) || 0);
    timers.push({ id: id, due: Date.now() + delay, seq: id, fn: fn, args: args, every: every ? delay : -1 });
    return id;
  };
  g.setTimeout = function (fn, delay) {
    return add(fn, delay, Array.prototype.slice.call(arguments, 2), false);
  };
  g.setInterval = function (fn, delay) {
    return add(fn, delay, Array.prototype.slice.call(arguments, 2), true);
  };
  g.clearTimeout = g.clearInterval = function (id) {
    for (var i = 0; i < timers.length; i++) {
      if (timers[i].id === id) {
        timers.splice(i, 1);
        return;
      }
    }
  };
  // next is the index of the timer due first, the earliest set first among
  // equals, or -1.
  var next = function () {
    var n = -1;
    for (var i = 0; i < timers.length; i++) {
      if (n < 0 || timers[i].due < timers[n].due || (timers[i].due === timers[n].due && timers[i].seq < timers[n].seq)) n = i;
    }
    return n;
  };
  var fire = function (i) {
    var t = timers[i];
    if (t.every >= 0) {
      t.due = Date.now() + t.every;
      t.seq = ++seq;
    } else timers.splice(i, 1);
    try {
      if (typeof t.fn === "function") t.fn.apply(undefined, t.args);
    } catch (e) {
      if (typeof g.__udoneUncaught === "function") g.__udoneUncaught(e);
      else throw e;
    }
  };

  // encode writes s as UTF-8, a lone surrogate as U+FFFD, as the standard
  // says.
  var encode = function (s) {
    var out = [];
    for (var i = 0; i < s.length; i++) {
      var c = s.charCodeAt(i);
      if (c >= 0xd800 && c <= 0xdbff && i + 1 < s.length) {
        var d = s.charCodeAt(i + 1);
        if (d >= 0xdc00 && d <= 0xdfff) {
          c = 0x10000 + ((c - 0xd800) << 10) + (d - 0xdc00);
          i++;
        } else c = 0xfffd;
      } else if (c >= 0xd800 && c <= 0xdfff) c = 0xfffd;
      if (c < 0x80) out.push(c);
      else if (c < 0x800) out.push(0xc0 | (c >> 6), 0x80 | (c & 63));
      else if (c < 0x10000) out.push(0xe0 | (c >> 12), 0x80 | ((c >> 6) & 63), 0x80 | (c & 63));
      else out.push(0xf0 | (c >> 18), 0x80 | ((c >> 12) & 63), 0x80 | ((c >> 6) & 63), 0x80 | (c & 63));
    }
    return new Uint8Array(out);
  };
  g.TextEncoder = function TextEncoder() {};
  g.TextEncoder.prototype.encoding = "utf-8";
  g.TextEncoder.prototype.encode = function (s) {
    return encode(s === undefined ? "" : String(s));
  };

  g.TextDecoder = function TextDecoder() { this.pending = []; };
  g.TextDecoder.prototype.encoding = "utf-8";
  // decode reads UTF-8; with { stream: true } an incomplete sequence at the
  // end waits for the next call. An invalid byte becomes U+FFFD.
  g.TextDecoder.prototype.decode = function (input, options) {
    var bytes = this.pending.slice();
    if (input !== undefined) {
      var view = ArrayBuffer.isView(input)
        ? new Uint8Array(input.buffer, input.byteOffset, input.byteLength)
        : new Uint8Array(input);
      for (var k = 0; k < view.length; k++) bytes.push(view[k]);
    }
    var stream = Boolean(options && options.stream);
    var out = "", i = 0;
    while (i < bytes.length) {
      var c = bytes[i];
      var n = c < 0x80 ? 1 : c >= 0xc2 && c < 0xe0 ? 2 : c >= 0xe0 && c < 0xf0 ? 3 : c >= 0xf0 && c < 0xf5 ? 4 : 0;
      if (n === 0) {
        out += "�";
        i++;
        continue;
      }
      if (i + n > bytes.length) {
        if (stream) break;
        out += "�";
        i = bytes.length;
        break;
      }
      var cp = n === 1 ? c : c & (0xff >> (n + 1)), ok = true;
      for (var j = 1; j < n; j++) {
        var b = bytes[i + j];
        if ((b & 0xc0) !== 0x80) {
          ok = false;
          break;
        }
        cp = (cp << 6) | (b & 63);
      }
      if (!ok) {
        out += "�";
        i++;
        continue;
      }
      out += String.fromCodePoint(cp);
      i += n;
    }
    this.pending = stream ? bytes.slice(i) : [];
    return out;
  };

  // URL and URLSearchParams, which much code needs as a value (@std/assert
  // names them as it loads). The host parses, with Go's net/url, normalized
  // as the URL standard says for what tests meet.
  var parseURL = g.__udoneParseURL;
  delete g.__udoneParseURL;
  var formEncode = function (s) {
    return encodeURIComponent(s).replace(/%20/g, "+").replace(/[!'()~]/g, function (c) {
      return "%" + c.charCodeAt(0).toString(16).toUpperCase();
    });
  };
  var formDecode = function (s) {
    try {
      return decodeURIComponent(s.replace(/\+/g, " "));
    } catch (e) {
      return s;
    }
  };
  var URLSearchParams = function URLSearchParams(init) {
    this._list = [];
    this._url = null;
    if (init === undefined || init === null) return;
    if (typeof init === "object" && typeof init[Symbol.iterator] === "function") {
      for (var pair of init) {
        var p = Array.from(pair);
        if (p.length !== 2) throw new TypeError("URLSearchParams: each pair must have two items");
        this._list.push([String(p[0]), String(p[1])]);
      }
    } else if (typeof init === "object") {
      for (var k of Object.keys(init)) this._list.push([k, String(init[k])]);
    } else this._parse(String(init));
  };
  URLSearchParams.prototype._parse = function (s) {
    this._list = [];
    if (s.charAt(0) === "?") s = s.slice(1);
    for (var part of s.split("&")) {
      if (part === "") continue;
      var i = part.indexOf("=");
      this._list.push(i < 0 ? [formDecode(part), ""] : [formDecode(part.slice(0, i)), formDecode(part.slice(i + 1))]);
    }
  };
  URLSearchParams.prototype._changed = function () {
    if (this._url) this._url._setSearch(this.toString(), true);
  };
  URLSearchParams.prototype.append = function (k, v) { this._list.push([String(k), String(v)]); this._changed(); };
  URLSearchParams.prototype.delete = function (k, v) {
    k = String(k);
    this._list = this._list.filter(function (p) { return !(p[0] === k && (v === undefined || p[1] === String(v))); });
    this._changed();
  };
  URLSearchParams.prototype.get = function (k) {
    k = String(k);
    for (var p of this._list) if (p[0] === k) return p[1];
    return null;
  };
  URLSearchParams.prototype.getAll = function (k) {
    k = String(k);
    return this._list.filter(function (p) { return p[0] === k; }).map(function (p) { return p[1]; });
  };
  URLSearchParams.prototype.has = function (k, v) {
    k = String(k);
    return this._list.some(function (p) { return p[0] === k && (v === undefined || p[1] === String(v)); });
  };
  URLSearchParams.prototype.set = function (k, v) {
    k = String(k);
    v = String(v);
    var i = this._list.findIndex(function (p) { return p[0] === k; });
    if (i < 0) this._list.push([k, v]);
    else {
      this._list[i][1] = v;
      this._list = this._list.filter(function (p, j) { return j <= i || p[0] !== k; });
    }
    this._changed();
  };
  URLSearchParams.prototype.sort = function () {
    this._list.sort(function (a, b) { return a[0] < b[0] ? -1 : a[0] > b[0] ? 1 : 0; });
    this._changed();
  };
  URLSearchParams.prototype.forEach = function (fn, self) {
    for (var p of this._list.slice()) fn.call(self, p[1], p[0], this);
  };
  URLSearchParams.prototype.entries = function () { return this._list.map(function (p) { return [p[0], p[1]]; })[Symbol.iterator](); };
  URLSearchParams.prototype.keys = function () { return this._list.map(function (p) { return p[0]; })[Symbol.iterator](); };
  URLSearchParams.prototype.values = function () { return this._list.map(function (p) { return p[1]; })[Symbol.iterator](); };
  URLSearchParams.prototype[Symbol.iterator] = URLSearchParams.prototype.entries;
  Object.defineProperty(URLSearchParams.prototype, "size", { get: function () { return this._list.length; } });
  URLSearchParams.prototype.toString = function () {
    return this._list.map(function (p) { return formEncode(p[0]) + "=" + formEncode(p[1]); }).join("&");
  };
  g.URLSearchParams = URLSearchParams;

  var parsed = function (input, base) {
    var json;
    try {
      json = parseURL(String(input), base === undefined ? "" : String(base));
    } catch (e) {
      throw new TypeError("Invalid URL: " + String(input));
    }
    return JSON.parse(json);
  };
  var URL = function URL(input, base) {
    this._parts = parsed(input, base);
    this._params = new URLSearchParams(this._parts.search);
    this._params._url = this;
  };
  URL.canParse = function (input, base) {
    try {
      parsed(input, base);
      return true;
    } catch (e) {
      return false;
    }
  };
  URL.parse = function (input, base) {
    try {
      return new URL(input, base);
    } catch (e) {
      return null;
    }
  };
  URL.prototype._reparse = function (href) {
    this._parts = parsed(href);
    this._params._parse(this._parts.search);
  };
  URL.prototype._setSearch = function (search, fromParams) {
    var p = this._parts;
    search = String(search);
    if (search !== "" && search.charAt(0) !== "?") search = "?" + search;
    var href = p.href.slice(0, p.href.length - p.search.length - p.hash.length) + (search === "?" ? "" : search) + p.hash;
    if (fromParams) {
      this._parts = parsed(href);
    } else this._reparse(href);
  };
  var part = function (name, set) {
    Object.defineProperty(URL.prototype, name, {
      get: function () { return this._parts[name]; },
      set: set,
      enumerable: true,
    });
  };
  part("href", function (v) { this._reparse(v); });
  part("origin");
  part("protocol");
  part("username");
  part("password");
  part("host");
  part("hostname");
  part("port");
  part("pathname", function (v) {
    var p = this._parts;
    v = String(v);
    if (v.charAt(0) !== "/") v = "/" + v;
    this._reparse(p.href.slice(0, p.href.length - p.pathname.length - p.search.length - p.hash.length) + v + p.search + p.hash);
  });
  part("search", function (v) { this._setSearch(v, false); });
  part("hash", function (v) {
    var p = this._parts;
    v = String(v);
    if (v !== "" && v.charAt(0) !== "#") v = "#" + v;
    this._reparse(p.href.slice(0, p.href.length - p.hash.length) + (v === "#" ? "" : v));
  });
  Object.defineProperty(URL.prototype, "searchParams", { get: function () { return this._params; } });
  URL.prototype.toString = URL.prototype.toJSON = function () { return this._parts.href; };
  g.URL = URL;

  // The host's side: start calls fn and records when its promise settles;
  // turn reports -1 once it has, or runs the next timer that is due and
  // reports 0, or reports how many milliseconds until one is, or -2 when
  // nothing is left to run.
  var settled = false;
  g.__udoneStart = function (fn) {
    settled = false;
    Promise.resolve().then(fn).then(
      function () { settled = true; },
      function (e) {
        settled = true;
        if (typeof g.__udoneUncaught === "function") g.__udoneUncaught(e);
      },
    );
  };
  g.__udoneTurn = function () {
    if (settled) return -1;
    var i = next();
    if (i < 0) return -2;
    var wait = timers[i].due - Date.now();
    if (wait > 0) return wait;
    fire(i);
    return 0;
  };
})(globalThis);
