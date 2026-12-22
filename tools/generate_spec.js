// Generate mock-server/spec/endpoints.json from app/modules/*.php
// Usage: node mock-server/tools/generate_spec.js
const fs = require('fs');
const path = require('path');

const root = path.resolve(__dirname, '..', '..');
const modDir = path.join(root, 'app', 'modules');

const services = {
  vclaim: { label: 'VClaim', prefixes: ['/vclaim-rest', '/vclaim-rest-dev', '/vclaim-rest-2.0', '/new-vclaim-rest'] },
  antrean_rs: { label: 'Antrean RS', prefixes: ['/antreanrs', '/antreanrs_dev'] },
  antrean_fktp: { label: 'Antrean FKTP', prefixes: ['/antreanfktp', '/antreanfktp_dev'] },
  apotek: { label: 'Apotek', prefixes: ['/apotek-rest', '/apotek-rest-dev'] },
  pcare: { label: 'PCare', prefixes: ['/pcare-rest', '/pcare-rest-dev'] },
  icare: { label: 'i-Care', prefixes: ['/wsihs', '/ihs_dev'] },
  ws_rekam_medis: { label: 'WS Rekam Medis', prefixes: ['/erekammedis', '/erekammedis_dev'] },
  aplicares: { label: 'Aplicares', prefixes: ['/aplicaresws/rest'] },
  tools: { label: 'Tools', prefixes: ['/antreanrs'] },
};

function extractArray(chunk, field) {
  const start = chunk.search(new RegExp("'" + field + "'\\s*=>\\s*\\["));
  if (start < 0) return [];
  const i = chunk.indexOf('[', start);
  let depth = 0;
  let end = i;
  for (; end < chunk.length; end++) {
    if (chunk[end] === '[') depth++;
    else if (chunk[end] === ']') {
      depth--;
      if (depth === 0) break;
    }
  }
  const block = chunk.slice(i, end + 1);
  const items = [];
  for (const m of block.matchAll(/\['name'\s*=>\s*'([^']*)'([^\]]*)\]/g)) {
    const rest = m[2];
    const get = (f) => {
      const mm = rest.match(new RegExp("'" + f + "'\\s*=>\\s*'([^']*)'"));
      return mm ? mm[1] : '';
    };
    items.push({ name: m[1], type: get('type'), placeholder: get('placeholder'), default: get('default') });
  }
  return items;
}

function extractHeaders(chunk) {
  const m = chunk.match(/'headers'\s*=>\s*\[([\s\S]*?)\]/);
  if (!m) return [];
  return [...m[1].matchAll(/'([^']+)'/g)].map((x) => x[1]);
}

function extractEndpoints(src) {
  const eps = [];
  const re = /'key'\s*=>\s*'([^']+)'/g;
  const indices = [];
  let m;
  while ((m = re.exec(src))) indices.push({ key: m[1], start: m.index });
  for (let i = 0; i < indices.length; i++) {
    const chunk = src.slice(indices[i].start, i + 1 < indices.length ? indices[i + 1].start : src.length);
    const get = (field) => {
      const mm = chunk.match(new RegExp("'" + field + "'\\s*=>\\s*'([^']*)'"));
      return mm ? mm[1] : null;
    };
    eps.push({
      key: indices[i].key,
      label: get('label') || indices[i].key,
      method: get('method') || 'GET',
      path: get('path') || '/',
      params: extractArray(chunk, 'params'),
      body: extractArray(chunk, 'body'),
      headers: extractHeaders(chunk),
    });
  }
  return eps;
}

const out = { generated: new Date().toISOString(), services: {} };
for (const [mod, meta] of Object.entries(services)) {
  const file = path.join(modDir, mod + '.php');
  if (!fs.existsSync(file)) continue;
  out.services[mod] = { label: meta.label, prefixes: meta.prefixes, endpoints: extractEndpoints(fs.readFileSync(file, 'utf8')) };
}

const outDir = path.join(root, 'mock-server', 'spec');
fs.mkdirSync(outDir, { recursive: true });
const outPath = path.join(outDir, 'endpoints.json');
fs.writeFileSync(outPath, JSON.stringify(out, null, 2));
const total = Object.values(out.services).reduce((n, s) => n + s.endpoints.length, 0);
const withParams = Object.values(out.services).reduce((n, s) => n + s.endpoints.filter((e) => e.params.length).length, 0);
const withBody = Object.values(out.services).reduce((n, s) => n + s.endpoints.filter((e) => e.body.length).length, 0);
const withHeaders = Object.values(out.services).reduce((n, s) => n + s.endpoints.filter((e) => e.headers.length).length, 0);
console.log('Wrote', outPath, '-', Object.keys(out.services).length, 'services,', total, 'endpoints');
console.log('Dengan params:', withParams, '| dengan body:', withBody, '| dengan headers khusus:', withHeaders);
