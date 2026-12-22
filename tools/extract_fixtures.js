// Ekstrak contoh response JSON asli BPJS dari docs/*.txt menjadi fixture
// yang dipakai mock server Go.
// Usage: node mock-server/tools/extract_fixtures.js
const fs = require('fs');
const path = require('path');

const root = path.resolve(__dirname, '..', '..');
const docsDir = path.join(root, 'docs');
const outDir = path.join(root, 'mock-server', 'fixtures');
const spec = JSON.parse(fs.readFileSync(path.join(root, 'mock-server', 'spec', 'endpoints.json'), 'utf8'));

const docMap = {
  vclaim: ['vclaim.txt'],
  antrean_rs: ['antreanrs.txt'],
  antrean_fktp: ['antreanfktp.txt'],
  apotek: ['apotek.txt'],
  pcare: ['pcare.txt'],
  icare: ['icare.txt'],
  ws_rekam_medis: ['rekammedis.txt'],
  aplicares: ['aplicares.txt'],
  tools: ['batalkodebooking.txt'],
};

// Cari blok JSON (object/array) yang valid di rentang baris.
function parseJsonBlocks(lines, start, end) {
  const blocks = [];
  let i = start;
  while (i < end) {
    const t = lines[i].trim();
    if (t.startsWith('{') || t.startsWith('[')) {
      let depth = 0;
      let started = false;
      const buf = [];
      let j = i;
      for (; j < end; j++) {
        const line = lines[j];
        buf.push(line);
        for (const ch of line) {
          if (ch === '{' || ch === '[') { depth++; started = true; }
          else if (ch === '}' || ch === ']') { depth--; }
        }
        if (started && depth <= 0) break;
      }
      try {
        blocks.push({ line: i, json: JSON.parse(buf.join('\n')) });
      } catch {
        /* bukan JSON valid, lewati */
      }
      i = j + 1;
      continue;
    }
    i++;
  }
  return blocks;
}

function classify(block) {
  const j = block.json;
  if (!j || typeof j !== 'object' || Array.isArray(j)) return 'unknown';
  if (j.response !== undefined || j.metaData !== undefined || j.metadata !== undefined) return 'response';
  if (j.request !== undefined) return 'request';
  return 'unknown';
}

// Path docs -> key endpoint spec (cocokkan bentuk path).
const norm = (p) =>
  (p || '')
    .toLowerCase()
    .replace(/\{service[_ ]?name\}/gi, '')
    .replace(/\{[^}]+\}/g, '{}')
    .replace(/\?.*$/, '')
    .replace(/["')\]]+$/, '')
    .replace(/\/+$/, '');

const sameShape = (a, b) => {
  const sa = norm(a).split('/').filter(Boolean);
  const sb = norm(b).split('/').filter(Boolean);
  if (sa.length !== sb.length) return false;
  return sa.every((x, i) => x === sb[i] || (x === '{}' && sb[i] === '{}'));
};

let total = 0;
for (const [service, files] of Object.entries(docMap)) {
  const eps = (spec.services[service] || {}).endpoints || [];
  const fixtures = {};
  for (const f of files) {
    const fp = path.join(docsDir, f);
    if (!fs.existsSync(fp)) continue;
    const lines = fs.readFileSync(fp, 'utf8').split(/\r?\n/);
    // posisi setiap baris path
    const marks = [];
    lines.forEach((line, i) => {
      const m = line.match(/\{BASE[_ ]?URL\}(.+)/i);
      if (m) marks.push({ i, p: m[1].trim() });
    });
    for (let k = 0; k < marks.length; k++) {
      const start = marks[k].i;
      const end = k + 1 < marks.length ? marks[k + 1].i : lines.length;
      const ep = eps.find((e) => sameShape(e.path, marks[k].p));
      if (!ep) continue;
      const blocks = parseJsonBlocks(lines, start, end);
      const responses = blocks.filter((b) => classify(b) === 'response');
      const others = blocks.filter((b) => classify(b) !== 'request');
      const chosen = responses[responses.length - 1] || others[others.length - 1];
      if (!chosen) continue;
      let data = chosen.json;
      if (data && typeof data === 'object' && !Array.isArray(data) && data.response !== undefined) data = data.response;
      if (data === null || data === undefined || data === '') continue;
      if (!fixtures[ep.key]) fixtures[ep.key] = data;
    }
  }
  const keys = Object.keys(fixtures);
  if (!keys.length) continue;
  const dir = path.join(outDir, service);
  fs.mkdirSync(dir, { recursive: true });
  for (const key of keys) {
    fs.writeFileSync(path.join(dir, key + '.json'), JSON.stringify(fixtures[key], null, 2));
    total++;
  }
  console.log(`${service}: ${keys.length} fixture`);
}
console.log('Total fixture:', total);
