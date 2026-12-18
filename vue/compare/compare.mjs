// node compare.mjs <npmdir> <vizewasi.wasm> <list.tsv> <out.jsonl> [modes=dev,prod,ssr] [filterProject]
// Compiles each .vue with vize (WASI, compile_sfc_for_embedding) and @vue/compiler-sfc,
// evaluates both modules with identical stubs, and compares shape + SSR-rendered HTML.
import { createRequire } from 'node:module';
import fs from 'node:fs'; import path from 'node:path'; import os from 'node:os';
import { WASI } from 'node:wasi';
import crypto from 'node:crypto';

const [npmdir, wasmPath, listPath, outPath, modesArg = 'dev,prod,ssr', only] = process.argv.slice(2);
const modes = modesArg.split(',');
const req = createRequire(path.resolve(npmdir, "x.js"));
const sfc = req('@vue/compiler-sfc'); sfc.registerTS(() => req('typescript')); const FULL = !!process.env.FULL; const esbuild = req('esbuild'); const postcss = req('postcss');
const Vue = req('vue'); const SR = req('vue/server-renderer');
const wasmMod = new WebAssembly.Module(fs.readFileSync(wasmPath));
const tmpOut = path.join(os.tmpdir(), `vizeout-${process.pid}.txt`);
const win = p => p.replace(/^\/([a-z])\//, (_, d) => d.toUpperCase() + ':/');

function runVize(file, mode) {
  const fd = fs.openSync(tmpOut, 'w');
  const wasi = new WASI({ version: 'preview1', args: FULL ? ['vizewasi', file, mode, 'full'] : ['vizewasi', file, mode], preopens: { '/c': 'C:\\' }, stdout: fd, stderr: fd, returnOnExit: true });
  let trap = null;
  try { const inst = new WebAssembly.Instance(wasmMod, wasi.getImportObject()); wasi.start(inst); } catch (e) { trap = String(e.message || e); }
  fs.closeSync(fd);
  const out = fs.readFileSync(tmpOut, 'utf8');
  if (trap) return { fatal: 'TRAP ' + trap + ' ' + out.slice(-300) };
  try { return JSON.parse(out); } catch { return { fatal: 'BADJSON ' + out.slice(0, 300) }; }
}

function official(src, filename, mode, scopeId) {
  const { descriptor, errors } = sfc.parse(src, { filename, sourceMap: false });
  if (errors.length) throw new Error('parse: ' + (errors[0].message || errors[0]));
  const id = scopeId || crypto.createHash('sha256').update(filename).digest('hex').slice(0, 8);
  const scoped = descriptor.styles.some(s => s.scoped);
  const isProd = mode !== 'dev', ssr = mode === 'ssr';
  const lang = (descriptor.scriptSetup || descriptor.script)?.lang;
  const templateOptions = { ssr, slotted: descriptor.slotted, ssrCssVars: descriptor.cssVars, compilerOptions: { scopeId: scoped ? `data-v-${id}` : undefined } };
  let code = '', bindings;
  if (descriptor.script || descriptor.scriptSetup) {
    const s = sfc.compileScript(descriptor, { fs: { fileExists: fs.existsSync, readFile: f => fs.existsSync(f) ? fs.readFileSync(f, 'utf8') : undefined, realpath: f => fs.realpathSync(f) }, id, isProd, inlineTemplate: isProd && !!descriptor.scriptSetup, genDefaultAs: '_sfc_main', templateOptions });
    code = s.content; bindings = s.bindings;
  } else code = 'const _sfc_main = {}';
  if (descriptor.template && !(isProd && descriptor.scriptSetup)) {
    if (descriptor.template.src) throw new Error('template src');
    const t = sfc.compileTemplate({ source: descriptor.template.content, filename, id, scoped, slotted: descriptor.slotted, isProd, ssr, ssrCssVars: descriptor.cssVars, compilerOptions: { ...templateOptions.compilerOptions, bindingMetadata: bindings, expressionPlugins: lang === 'ts' || lang === 'tsx' ? ['typescript'] : undefined }, preprocessLang: descriptor.template.lang });
    if (t.errors.length) throw new Error('template: ' + (t.errors[0].message || t.errors[0]));
    const fn = ssr ? 'ssrRender' : 'render';
    code += '\n' + t.code.replace(`export function ${fn}`, `function _sfc_${fn}`) + `\n_sfc_main.${fn} = _sfc_${fn}`;
  }
  if (scoped) code += `\n_sfc_main.__scopeId = "data-v-${id}"`;
  code += '\nexport default _sfc_main';
  const css = [];
  for (const st of descriptor.styles) {
    if (st.src) { css.push('/*src*/'); continue; }
    if (st.module != null) { css.push('/*module*/'); continue; }
    const r = sfc.compileStyle({ source: st.content, filename, id: `data-v-${id}`, scoped: st.scoped, isProd, preprocessLang: st.lang });
    if (r.errors.length) throw new Error('style: ' + r.errors[0].message);
    css.push(r.code);
  }
  return { code, css: css.join('\n'), lang, hasModule: descriptor.styles.some(s => s.module != null), hasSrc: !!(descriptor.script?.src || descriptor.template?.src || descriptor.styles.some(s => s.src)), styleLangs: descriptor.styles.map(s => s.lang || 'css') };
}

// ---- evaluation with stubs ----
function anything() {
  const f = function () {};
  const p = new Proxy(f, {
    get(t, k) {
      if (k === Symbol.toPrimitive) return () => '[stub]';
      if (k === Symbol.iterator) return function* () {};
      if (k === 'then' || k === 'toJSON') return undefined;
      if (typeof k === 'string' && k.startsWith('__')) return k === '__esModule' ? true : undefined;
      if (k === 'prototype') return t.prototype;
      return p;
    },
    apply(t, self, args) {
      // used as functional component: (props, ctx)
      const ctx = args[1];
      if (ctx && typeof ctx === 'object' && 'slots' in ctx && 'attrs' in ctx) return Vue.h('x-stub', null, ctx.slots.default?.());
      return p;
    },
    construct() { return p; },
    has() { return false },
  });
  return p;
}
const STUB = anything();
function evalModule(code, loader) {
  const js = esbuild.transformSync(code, { loader, format: 'cjs', target: 'es2022', jsx: 'automatic', jsxImportSource: 'vue' }).code;
  const module = { exports: {} };
  const rq = (s) => s === 'vue' ? Vue : s === 'vue/server-renderer' || s === '@vue/server-renderer' ? SR : s === 'vue/jsx-runtime' ? req('vue/jsx-runtime') : STUB;
  new Function('require', 'module', 'exports', js)(rq, module, module.exports);
  return module.exports;
}
const typeName = t => t == null ? String(t) : Array.isArray(t) ? t.map(typeName).join('|') : typeof t === 'function' ? (t.name || 'fn') : typeof t;
function normProps(p) {
  if (!p) return null;
  if (Array.isArray(p)) return p.slice().sort();
  if (typeof p !== 'object') return 'stub';
  const o = {};
  for (const k of Object.keys(p).sort()) {
    const v = p[k];
    if (v == null || typeof v === 'function' || Array.isArray(v)) { o[k] = typeName(v); continue; }
    const d = v.default;
    o[k] = { type: typeName(v.type), required: !!v.required, default: d === undefined ? undefined : typeof d === 'function' ? 'fn' : JSON.stringify(d), skipCheck: v.skipCheck || undefined };
  }
  return o;
}
function shape(mod) {
  const c = mod.default;
  if (!c || (typeof c !== 'object' && typeof c !== 'function')) return { noDefault: true };
  const ignore = new Set(['render', 'ssrRender', 'setup', '__file', '__hmrId', '__ssrInlineRender', '__cssModules', '__vccOpts']);
  const keys = Object.keys(c).filter(k => !ignore.has(k)).sort();
  return {
    keys, named: Object.keys(mod).filter(k => k !== 'default' && k !== '__esModule').sort(),
    props: normProps(c.props), emits: Array.isArray(c.emits) ? c.emits.slice().sort() : c.emits ? Object.keys(c.emits).sort() : null,
    name: c.name, __name: c.__name, inheritAttrs: c.inheritAttrs, __scopeId: c.__scopeId ? 'set' : undefined,
    hasRender: !!(c.render || c.ssrRender || c.setup),
  };
}
async function render(mod) {
  const warns = [];
  const app = Vue.createSSRApp(mod.default);
  app.config.warnHandler = (m) => warns.push(m.split('\n')[0].replace(/at <.*/, ''));
  let err = null; app.config.errorHandler = (e) => { err = err || String(e && e.message || e); };
  try {
    const html = await Promise.race([SR.renderToString(app), new Promise((_, rej) => setTimeout(() => rej(new Error('timeout')), 3000))]);
    return { html, err, warns: [...new Set(warns)].sort() };
  } catch (e) { return { html: null, err: err || String(e && e.message || e), warns: [...new Set(warns)].sort() }; }
}
// ---- css normalization ----
function cssDecls(css) {
  const out = [];
  try {
    postcss.parse(css.replace(/\/\*[\s\S]*?\*\//g, '')).walkDecls(d => {
      const chain = []; let p = d.parent;
      while (p && p.type !== 'root') { chain.unshift(p.type === 'rule' ? p.selector.replace(/\s+/g, ' ').replace(/\s*([>+~,])\s*/g, '$1') : `@${p.name} ${p.params}`.replace(/\s+/g, ' ')); p = p.parent; }
      out.push(chain.join(' / ') + ' :: ' + d.prop.toLowerCase() + ': ' + d.value.replace(/\s+/g, ' ').replace(/var\(--[^)]+\)/g, 'var(--X)').toLowerCase() + (d.important ? ' !important' : ''));
    });
  } catch (e) { return ['PARSE-ERROR ' + e.message]; }
  return out.sort();
}
const styleNorm = v => v.split(';').map(d => d.trim()).filter(Boolean).map(d => d.replace(/\s*:\s*/, ':')).sort().join(';');
const norm = h => h?.replace(/<!--\[-->|<!--\]-->/g, '').replace(/<!--[\s\S]*?-->/g, '<!---->').replace(/\s+/g, ' ')
  .replace(/<([a-zA-Z][\w-]*)((?:\s+[^\s=>]+(?:="[^"]*")?)*)\s*(\/?)>/g, (m, t, attrs, sl) => `<${t}${(attrs.match(/\s+[^\s=>]+(?:="[^"]*")?/g) || []).map(s => s.trim()).map(s => s.startsWith('style="') ? 'style="' + styleNorm(s.slice(7, -1)) + '"' : s).sort().map(s => ' ' + s).join('')}${sl}>`);
const norm2 = h => norm(h)?.replace(/<!---->/g, '').replace(/ viewbox=/g, ' viewBox=');
const J = JSON.stringify;

const lines = fs.readFileSync(listPath, 'utf8').trim().split('\n').map(l => l.split('\t')).filter(([p]) => !only || p === only);
const out = fs.createWriteStream(outPath);
let i = 0;
for (const [project, file] of lines) {
  i++;
  const src = fs.readFileSync(win(file), 'utf8'); const filename = FULL ? win(file) : path.basename(file);
  const rec = { project, file: win(file), modes: {}, vapor: /<script[^>]*\bvapor\b/.test(src), artifact: src.includes('\\n` +') };
  for (const mode of modes) {
    const r = { };
    const t0 = performance.now(); const v = runVize(file, mode); r.vizeMs = +(performance.now() - t0).toFixed(2);
    let o = null;
    try { o = official(src, filename, mode, v.scopeId); r.officialOk = true; } catch (e) { r.officialOk = false; r.officialErr = String(e.message).slice(0, 200); }
    r.vizeOk = !v.fatal && !(v.errors && v.errors.length);
    if (v.fatal) r.vizeErr = v.fatal.slice(0, 300);
    else if (v.errors?.length) r.vizeErr = v.errors.join(' | ').slice(0, 300);
    if (v.warnings?.length) r.vizeWarn = v.warnings.join(' | ').slice(0, 200);
    if (o) { r.hasSrc = o.hasSrc; r.hasModule = o.hasModule; r.styleLangs = o.styleLangs; }
    if (r.vizeOk && r.officialOk) {
      const loader = o.lang === 'tsx' || o.lang === 'jsx' ? 'tsx' : 'ts';
      let mv, mo;
      try { mo = evalModule(o.code, loader); } catch (e) { r.evalOfficialErr = String(e.message).slice(0, 200); }
      try { mv = evalModule(v.code, loader); } catch (e) { r.evalVizeErr = String(e.message).slice(0, 200); }
      if (mv && mo) {
        const sv = shape(mv), so = shape(mo);
        r.shapeMatch = J(sv) === J(so); if (!r.shapeMatch) r.shapeDiff = { vize: sv, official: so };
        const [rv, ro] = [await render(mv), await render(mo)];
        r.renderBothErr = !!(rv.err && ro.err);
        r.htmlMatch = rv.html === ro.html && (rv.err ? 1 : 0) === (ro.err ? 1 : 0);
        if (!r.htmlMatch) { r.htmlNormMatch = norm(rv.html) === norm(ro.html); r.htmlNorm2Match = norm2(rv.html) === norm2(ro.html); r.viewboxLower = /viewbox=/.test(rv.html || '') && !/viewbox=/.test(ro.html || ''); r.html = { vize: rv.html?.slice(0, 3000), official: ro.html?.slice(0, 3000), vizeErr: rv.err, officialErr: ro.err }; }
        else if (rv.err) r.renderErr = rv.err.slice(0, 150);
        r.warnMatch = J(rv.warns) === J(ro.warns); if (!r.warnMatch) r.warns = { vize: rv.warns.slice(0, 5), official: ro.warns.slice(0, 5) };
      } else if (mo && !mv) r.evalGap = true;
      if (mode === 'prod' && o.styleLangs.length) {
        const cv = cssDecls(v.css || ''), co = cssDecls(o.css);
        r.cssComparable = !o.hasModule && !o.hasSrc && o.styleLangs.every(l => l === 'css' || l === 'postcss');
        r.cssMatch = J(cv) === J(co);
        if (!r.cssMatch && r.cssComparable) { const a = new Set(cv), b = new Set(co); r.cssDiff = { onlyVize: cv.filter(x => !b.has(x)).slice(0, 4), onlyOfficial: co.filter(x => !a.has(x)).slice(0, 4) }; }
      }
    }
    rec.modes[mode] = r;
  }
  out.write(J(rec) + '\n');
  if (i % 100 === 0) console.log(i, '/', lines.length);
}
out.end(); console.log('done', i);
