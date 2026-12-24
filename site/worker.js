const repo = 'https://github.com/ACAne0320/Tomoru';

const installers = {
  mac: /^tomoru-.+-arm64\.dmg$/,
  windows: /^tomoru-setup-.+-amd64\.exe$/,
  'windows-arm64': /^tomoru-setup-.+-arm64\.exe$/,
  linux: /^tomoru_.+_amd64\.deb$/,
  'linux-arm64': /^tomoru_.+_arm64\.deb$/,
};

export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    if (url.pathname === '/') return home(request, env, url);
    if (url.pathname === '/stars') return stars(env);
    const os = url.pathname.match(/^\/download\/(mac|windows(?:-arm64)?|linux(?:-arm64)?)\/?$/)?.[1];
    if (!os) return env.ASSETS.fetch(request);
    const latest = await readLatest(env);
    const name = latest?.files[os];
    if (!name) return Response.redirect(`${repo}/releases/latest`, 302);
    const github = `${repo}/releases/download/${latest.tag}/${name}`;
    const from = url.searchParams.get('from') ?? (request.cf?.country === 'CN' ? 'cloudflare' : 'github');
    if (from !== 'cloudflare') return Response.redirect(github, 302);
    return (await serve(request, env, name)) ?? Response.redirect(github, 302);
  },

  async scheduled(controller, env) {
    const runs = await Promise.allSettled([sync(env), countStars(env)]);
    for (const r of runs) if (r.status === 'rejected') throw r.reason;
  },
};

const homes = { 'zh-Hans': '/', 'zh-Hant': '/zh-hant/', en: '/en/', ja: '/ja/', ko: '/ko/' };

async function home(request, env, url) {
  const vary = 'Accept-Language, Cookie, Referer';
  const lang = pick(request, url);
  if (lang && lang !== 'zh-Hans') {
    return new Response(null, { status: 302, headers: { location: homes[lang] + url.search, vary, 'cache-control': 'private, max-age=0' } });
  }
  const page = await env.ASSETS.fetch(request);
  const res = new Response(page.body, page);
  res.headers.append('vary', vary);
  res.headers.set('cache-control', 'private, max-age=0');
  return res;
}

function pick(request, url) {
  if (request.headers.get('referer')?.startsWith(`${url.origin}/`)) return null;
  const chosen = request.headers.get('cookie')?.match(/(?:^|;\s*)lang=([\w-]+)/)?.[1];
  if (Object.hasOwn(homes, chosen ?? '')) return chosen;
  const wanted = (request.headers.get('accept-language') ?? '').split(',')
    .map((part) => {
      const [tag, ...params] = part.toLowerCase().split(';').map((p) => p.trim());
      const q = params.find((p) => p.startsWith('q='));
      return { tag, q: q ? Number(q.slice(2)) : 1 };
    })
    .filter((w) => w.tag && w.tag !== '*' && w.q > 0)
    .sort((a, b) => b.q - a.q);
  if (!wanted.length) return null;
  for (const { tag } of wanted) {
    const [base] = tag.split('-');
    if (base === 'zh') return !/-hans\b/.test(tag) && /-(hant|tw|hk|mo)\b/.test(tag) ? 'zh-Hant' : 'zh-Hans';
    if (Object.hasOwn(homes, base)) return base;
  }
  return 'en';
}

const readLatest = async (env) => (await env.RELEASES.get('latest.json'))?.json();

async function stars(env) {
  const saved = await env.RELEASES.get('stars.json');
  if (!saved) return new Response(null, { status: 404 });
  return new Response(saved.body, { headers: { 'content-type': 'application/json', 'cache-control': 'public, max-age=1800' } });
}

async function countStars(env) {
  const res = await fetch('https://api.github.com/repos/ACAne0320/Tomoru', {
    headers: { accept: 'application/vnd.github+json', 'user-agent': 'tomoru-site' },
  });
  if (!res.ok) return console.warn(`GitHub repo: ${res.status}, keeping the last star count`);
  const { stargazers_count: count } = await res.json();
  if (typeof count !== 'number') return console.warn('GitHub repo: no star count, keeping the last one');
  await env.RELEASES.put('stars.json', JSON.stringify({ count }), { httpMetadata: { contentType: 'application/json' } });
}

async function serve(request, env, name) {
  const head = await env.RELEASES.head(name);
  if (!head) return null;
  const size = head.size;
  const m = request.headers.get('range')?.match(/^bytes=(\d*)-(\d*)$/);
  let range;
  if (m && (m[1] || m[2])) {
    const offset = m[1] ? Number(m[1]) : Math.max(0, size - Number(m[2]));
    const end = m[1] && m[2] ? Math.min(Number(m[2]), size - 1) : size - 1;
    if (offset > end) return new Response(null, { status: 416, headers: { 'content-range': `bytes */${size}` } });
    range = { offset, length: end - offset + 1 };
  }
  const obj = request.method === 'HEAD' ? head : await env.RELEASES.get(name, { range });
  if (!obj) return null;
  const headers = new Headers();
  obj.writeHttpMetadata(headers);
  headers.set('etag', obj.httpEtag);
  headers.set('accept-ranges', 'bytes');
  headers.set('content-length', String(range ? range.length : size));
  if (range) headers.set('content-range', `bytes ${range.offset}-${range.offset + range.length - 1}/${size}`);
  return new Response(obj.body ?? null, { status: range ? 206 : 200, headers });
}

async function sync(env) {
  const res = await fetch(`${repo}/releases/latest`, { redirect: 'manual' });
  const tag = res.headers.get('location')?.split('/releases/tag/')[1];
  if (!tag) throw new Error(`no latest release: ${res.status}`);
  const old = await readLatest(env);
  if (old?.tag === tag) return;

  const sums = await fetch(`${repo}/releases/download/${tag}/SHA256SUMS`);
  if (!sums.ok) throw new Error(`${tag}/SHA256SUMS: ${sums.status}`);
  const found = {};
  for (const line of (await sums.text()).split('\n')) {
    const [sha256, name] = line.trim().split(/\s+/);
    for (const [os, re] of Object.entries(installers)) if (re.test(name ?? '')) found[os] = { name, sha256 };
  }
  for (const os of Object.keys(installers)) if (!found[os]) throw new Error(`${tag}: no installer for ${os}`);

  for (const { name, sha256 } of Object.values(found)) {
    if (await env.RELEASES.head(name)) continue;
    const file = await fetch(`${repo}/releases/download/${tag}/${name}`);
    if (!file.ok) throw new Error(`${tag}/${name}: ${file.status}`);
    await env.RELEASES.put(name, file.body, {
      sha256,
      httpMetadata: { contentType: 'application/octet-stream', contentDisposition: `attachment; filename="${name}"` },
    });
  }
  const files = Object.fromEntries(Object.entries(found).map(([os, f]) => [os, f.name]));
  await env.RELEASES.put('latest.json', JSON.stringify({ tag, files }), { httpMetadata: { contentType: 'application/json' } });

  const keep = new Set(['latest.json', 'stars.json', ...Object.values(files), ...Object.values(old?.files ?? {})]);
  const listed = await env.RELEASES.list();
  const stale = listed.objects.map((o) => o.key).filter((k) => !keep.has(k));
  if (stale.length) await env.RELEASES.delete(stale);
  console.log(`synced ${tag}`, files);
}
