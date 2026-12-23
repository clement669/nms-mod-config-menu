// Transforme le formulaire « Document a mod » en entrée de contributions.json.
// Le texte vient d'inconnus : rien n'est exécuté, tout est contrôlé et borné.
import fs from 'node:fs';
const fail = m => { fs.writeFileSync('reponse.txt', '❌ ' + m); console.error(m); process.exit(1) };
const LANG = { English: 'en', 'Français': 'fr', 'Español': 'es', 'Português (Brasil)': 'pt', Deutsch: 'de' };
const HEADS = ['Mod name', 'Nexus Mods number', 'Folder name', 'Language of the explanations', 'Settings', 'Translations (optional)', 'Permission'];

export function parse(body) {
  const sec = {};
  let cur = null;
  for (const l of body.replace(/\r/g, '').split('\n')) {
    const h = l.startsWith('### ') && l.slice(4).trim();
    if (h && HEADS.includes(h)) { cur = h; sec[h] = [] } else if (cur) sec[cur].push(l);
  }
  const one = k => { const v = (sec[k] || []).join(' ').trim(); return v === '_No response_' ? '' : v };
  const text = (s, n) => (s || '').replace(/<[^>]*>/g, '').replace(/[\u0000-\u001f\u200b-\u200f\u202a-\u202e]/g, ' ').replace(/\s+/g, ' ').trim().slice(0, n);
  const rows = k => (sec[k] || []).map(l => l.trim()).filter(l => l.startsWith('|')).map(l => l.replace(/^\||\|$/g, '').split('|').map(c => c.trim()))
    .filter(c => c[0] && !/^:?-+:?$/.test(c[0]) && c[0] !== 'Setting' && c[0] !== 'ExampleSetting');
  const num = s => { if (!s) return undefined; const v = s.replace(',', '.'); if (!/^-?\d+(\.\d+)?$/.test(v)) throw Error(`"${s}" is not a number.`); return +v };

  const name = text(one('Mod name'), 80), nexus = one('Nexus Mods number').match(/^\D*(\d{1,6})\D*$/)?.[1], folder = text(one('Folder name'), 120);
  const lang = LANG[one('Language of the explanations')];
  if (!name) throw Error('The mod name is missing.');
  if (!nexus && !folder) throw Error('A Nexus Mods number or a folder name is needed.');
  if (!lang) throw Error('The language is missing.');
  const params = {};
  for (const [set, label, help, warn, def, min, max, low, high, step] of rows('Settings')) {
    if (!/^[A-Za-z_][\w .\-]{0,79}$/.test(set)) throw Error(`"${text(set, 60)}" is not a valid setting name.`);
    const p = { min: num(min), max: num(max), low: num(low), high: num(high), step: num(step), text: {} };
    if (p.step <= 0) throw Error(`The step of ${set} must be above 0.`);
    if (def) p.default = text(def, 40);
    if (p.min > p.max || p.low > p.high || p.low < p.min || p.high > p.max) throw Error(`The limits of ${set} contradict each other.`);
    if (text(help, 400)) p.text[lang] = { l: text(label, 60), h: text(help, 400), w: text(warn, 300) || undefined };
    if (Object.keys(p.text).length || [p.min, p.max, p.low, p.high, p.step].some(x => x !== undefined)) params[set] = p;
  }
  for (const [set, l, label, help, warn] of rows('Translations (optional)')) {
    const k = (l || '').toLowerCase();
    if (!Object.values(LANG).includes(k)) throw Error(`"${text(l, 20)}" is not one of en, fr, es, pt, de.`);
    if (params[set] && text(help, 400)) params[set].text[k] = { l: text(label, 60), h: text(help, 400), w: text(warn, 300) || undefined };
  }
  if (!Object.keys(params).length) throw Error('No setting is explained yet.');
  if (Object.keys(params).length > 200) throw Error('Too many settings (200 at most).');
  return { key: nexus || 'folder:' + folder.toLowerCase(), doc: { name, folder: folder || undefined, params } };
}

if (process.env.CORPS !== undefined) {
  let r;
  try { r = parse(process.env.CORPS) } catch (e) { fail(e.message) }
  const f = 'contributions.json', all = JSON.parse(fs.readFileSync(f, 'utf8')), old = all[r.key];
  // Une nouvelle proposition complète la précédente, réglage par réglage et langue par langue.
  if (process.env.APERCU) {
    // Simple aperçu pour la relecture : rien n'est enregistré.
    const q = x => String(x ?? '').replace(/[|\n`]/g, ' ').replace(/[@#<>\[\]]/g, ' ');
    let o = `**Aperçu pour la relecture.** Mod \`${q(r.key)}\`, ${Object.keys(r.doc.params).length} réglages.\n\n| Réglage | Langue | Statut | Texte proposé | Texte actuel |\n|---|---|---|---|---|\n`;
    for (const [k, v] of Object.entries(r.doc.params).slice(0, 60)) for (const [l, x] of Object.entries(v.text)) {
      const a = old?.params[k]?.text[l]?.h;
      o += `| ${q(k)} | ${l} | ${!a ? '🆕 nouveau' : a === x.h ? 'identique' : '✏️ modifie'} | ${q(x.h)} | ${q(a)} |\n`;
    }
    fs.writeFileSync('reponse.txt', o + '\nRien n\'est visible dans l\'outil pour l\'instant. Le propriétaire répond `/ok` pour accepter, ou ferme la demande.');
    process.exit(0);
  }
  if (old) for (const [k, v] of Object.entries(old.params)) {
    const n = r.doc.params[k];
    r.doc.params[k] = n ? { ...v, ...JSON.parse(JSON.stringify(n)), text: { ...v.text, ...n.text } } : v;
  }
  all[r.key] = r.doc;
  fs.writeFileSync(f, JSON.stringify(Object.fromEntries(Object.entries(all).sort()), null, 1) + '\n');
  fs.writeFileSync('reponse.txt', `✅ ${Object.keys(r.doc.params).length} settings of **${r.doc.name.replace(/[*_\`[\]@#<>]/g, '')}** are documented. Players will see them the next time they open the tool. Thank you! / Merci !`);
}
