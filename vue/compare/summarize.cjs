// node summarize.cjs <out.jsonl>  -> per project/mode table + cause buckets
const fs = require('fs'), path = require('path');
const recs = fs.readFileSync(process.argv[2], 'utf8').trim().split('\n').map(l => JSON.parse(l));
const T = {}; const causes = {};
const add = (k, ex) => { (causes[k] ||= { n: 0, ex: [] }).n++; if (causes[k].ex.length < 3) causes[k].ex.push(ex); };
const skipped = { vapor: 0, artifact: 0 };
for (const r of recs) for (const [m, x] of Object.entries(r.modes)) {
  if (r.vapor || r.artifact) { if (m === 'dev') skipped[r.vapor ? 'vapor' : 'artifact']++; continue; }
  const t = (T[r.project + ' ' + m] ||= { files: 0, offOk: 0, vizeOk: 0, both: 0, vizeOnlyFail: 0, evalGap: 0, shapeMis: 0, htmlExact: 0, htmlNorm: 0, htmlNorm2: 0, htmlMis: 0, bothRenderErr: 0, cssCmp: 0, cssMis: 0, ms: 0 });
  t.files++; t.ms += x.vizeMs || 0;
  const f = path.basename(r.file);
  if (x.officialOk) t.offOk++;
  if (x.vizeOk) t.vizeOk++;
  if (x.officialOk && !x.vizeOk) { t.vizeOnlyFail++; add(`${m} vize-fail: ${(x.vizeErr || '').replace(/\d+/g, 'N').slice(0, 120)}`, r.file); }
  if (!x.officialOk) continue;
  if (!x.vizeOk) continue;
  t.both++;
  if (x.evalGap) { t.evalGap++; add(`${m} vize-eval: ${(x.evalVizeErr || '').slice(0, 80)}`, r.file); }
  if (x.shapeMatch === false) { t.shapeMis++; const d = x.shapeDiff; const ks = Object.keys(d.vize).filter(k => JSON.stringify(d.vize[k]) !== JSON.stringify(d.official[k])); add(`${m} shape: ${ks.join(',')}`, r.file + ' ' + ks.map(k => `${k}: V=${JSON.stringify(d.vize[k])?.slice(0, 150)} O=${JSON.stringify(d.official[k])?.slice(0, 150)}`).join('; ')); }
  if (x.htmlMatch === true) { t.htmlExact++; if (x.renderErr) t.bothRenderErr++; }
  else if (x.htmlMatch === false) {
    if (x.htmlNormMatch) { t.htmlNorm++; add(`${m} html: cosmetic (comment text/attr order/style ws)`, r.file); }
    else if (x.htmlNorm2Match) { t.htmlNorm2++; add(`${m} html: equal ignoring comment nodes` + (x.viewboxLower ? ' + viewBox lowercased' : ''), r.file); }
    else { t.htmlMis++; add(`${m} html mismatch` + (x.html.vizeErr || x.html.officialErr ? ` (errV=${!!x.html.vizeErr} errO=${!!x.html.officialErr})` : ''), r.file); }
  }
  if (x.cssComparable) { t.cssCmp++; if (!x.cssMatch) { t.cssMis++; add(`css mismatch`, r.file + ' ' + JSON.stringify(x.cssDiff).slice(0, 300)); } }
}
const cols = ['files', 'offOk', 'vizeOk', 'vizeOnlyFail', 'both', 'evalGap', 'shapeMis', 'htmlExact', 'bothRenderErr', 'htmlNorm', 'htmlNorm2', 'htmlMis', 'cssCmp', 'cssMis'];
console.log(['project mode', ...cols, 'avgMs'].join('\t'));
for (const [k, t] of Object.entries(T).sort()) console.log([k, ...cols.map(c => t[c]), (t.ms / t.files).toFixed(2)].join('\t'));
console.log('skipped', JSON.stringify(skipped));
console.log('\n== causes ==');
for (const [k, v] of Object.entries(causes).sort((a, b) => b[1].n - a[1].n)) { console.log(v.n, k); for (const e of v.ex) console.log('     ', e.replace(/.*scratchpad.vue./, '').slice(0, 400)); }
