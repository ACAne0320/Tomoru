const repo = 'https://github.com/ACAne0320/Tomoru';
const link = /\[([^\]]+)\]\(https:\/\/github\.com\/ACAne0320\/Tomoru\/(issues|pull|commit)\/(\w+)\)(?:\s+by\s+@([A-Za-z0-9-]+))?/g;

const newer = (a, b) => {
  const x = a.split('.').map(Number), y = b.split('.').map(Number);
  for (let i = 0; i < 3; i++) if (x[i] !== y[i]) return x[i] > y[i];
  return false;
};

export function credits(changelog) {
  const items = [];
  let version = null, item = null;
  for (const line of changelog.split('\n')) {
    const heading = line.match(/^## (\d+\.\d+\.\d+)$/);
    if (heading) version = heading[1], item = null;
    else if (version && line.startsWith('- ')) items.push(item = { version, text: line });
    else if (item && line.startsWith('  ')) item.text += ' ' + line.trim();
    else item = null;
  }
  const byId = new Map();
  for (const item of items) {
    const refs = { issues: [], prs: [], commits: [] }, people = [];
    for (const [, , kind, ref, login] of item.text.matchAll(link)) {
      refs[{ issues: 'issues', pull: 'prs', commit: 'commits' }[kind]].push(ref);
      if (login) people.push({ login, id: `${login.toLowerCase()}-${ref}` });
    }
    for (const { login, id } of people) {
      const c = byId.get(id) ?? { id, login, version: item.version, issues: [], prs: [], commits: [] };
      if (newer(c.version, item.version)) c.version = item.version;
      for (const k of ['issues', 'prs', 'commits']) for (const r of refs[k]) if (!c[k].includes(r)) c[k].push(r);
      byId.set(id, c);
    }
  }
  return [...byId.values()].sort((a, b) => (a.version === b.version ? 0 : newer(a.version, b.version) ? -1 : 1));
}

const escape = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
const avatar = (login, size) => `<img src="https://avatars.githubusercontent.com/${login}?s=${size * 2}" width="${size}" height="${size}" alt="" loading="lazy">`;
const versions = (list) => [...new Set(list.map((c) => c.version))];

function refs(c) {
  const issues = c.issues.map((n) => `<a href="${repo}/issues/${n}">Issue #${n}</a>`);
  const changes = [...c.prs.map((n) => `<a href="${repo}/pull/${n}">PR #${n}</a>`),
    ...c.commits.map((sha) => `<a href="${repo}/commit/${sha}">${sha}</a>`)];
  return [issues.join(' '), changes.join(' ')].filter(Boolean).join('<span aria-hidden="true">→</span>');
}

export function roll(list, t) {
  return versions(list).map((v) => `<section class="ep"><h2 class="ep-no">${v}</h2>${list.filter((c) => c.version === v).map((c) => `
          <div class="cue">
            <a class="cue-who" href="https://github.com/${c.login}">${avatar(c.login, 20)}<span>${c.login}</span></a>
            <p class="cue-line">${escape(t.credits[c.id])}</p>
            <p class="cue-refs">${refs(c)}</p>
          </div>`).join('')}
        </section>`).join('\n        ');
}

export function people(list, t) {
  const logins = [...new Set(list.map((c) => c.login))];
  return logins.map((login) => `<li class="who" data-name="${login.toLowerCase()}">
            <a class="who-id" href="https://github.com/${login}">${avatar(login, 32)}<span>${login}</span></a>
            <ul>${list.filter((c) => c.login === login).map((c) => `<li><span class="chip">${c.version}</span>${escape(t.credits[c.id])}</li>`).join('')}</ul>
          </li>`).join('\n          ');
}

export function svg(list) {
  const rows = [];
  for (const v of versions(list).slice(0, 8)) {
    let line = [], first = true;
    const flush = () => { rows.push({ v: first ? v : '', names: line }); first = false; line = []; };
    for (const n of new Set(list.filter((c) => c.version === v).map((c) => c.login))) {
      if (line.length && [...line, n].join('   ').length > 44) flush();
      line.push(n);
    }
    flush();
  }
  const w = 800, top = 112, step = 40, h = top + rows.length * step + 56;
  const stars = [[60, 40], [150, 96], [262, 30], [380, 74], [520, 36], [618, 92], [700, 48], [752, 120], [96, 170], [724, 210]]
    .map(([x, y], i) => `<circle cx="${x}" cy="${y}" r="${i % 3 ? 1 : 1.4}" fill="#fff" opacity="${i % 2 ? 0.45 : 0.75}"/>`).join('');
  const text = rows.map((r, i) => {
    const y = top + i * step;
    return (r.v ? `<text x="${w / 2 - 24}" y="${y}" text-anchor="end" class="v">${r.v}</text>` : '')
      + `<text x="${w / 2 + 24}" y="${y}" class="n">${r.names.map(escape).join('\u2003\u2003')}</text>`;
  }).join('\n  ');
  return `<svg xmlns="http://www.w3.org/2000/svg" width="${w}" height="${h}" viewBox="0 0 ${w} ${h}">
  <defs>
    <linearGradient id="sky" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#13123a"/><stop offset="1" stop-color="#33215c"/></linearGradient>
    <radialGradient id="glow" cx="50%" cy="112%" r="55%"><stop offset="0" stop-color="#f5a524" stop-opacity=".3"/><stop offset="1" stop-color="#f5a524" stop-opacity="0"/></radialGradient>
    <style>
      text { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", system-ui, sans-serif; }
      .e { font-size: 13px; font-weight: 800; letter-spacing: .3em; fill: #f5a524; }
      .v { font-size: 14px; font-weight: 600; letter-spacing: .12em; fill: #d3cff6; opacity: .75; }
      .n { font-size: 18px; font-weight: 700; fill: #fbf3e2; }
      .u { font-size: 13px; fill: #d3cff6; opacity: .6; }
    </style>
  </defs>
  <rect width="${w}" height="${h}" rx="20" fill="url(#sky)"/>
  <rect width="${w}" height="${h}" rx="20" fill="url(#glow)"/>
  ${stars}
  <text x="${w / 2}" y="58" text-anchor="middle" class="e">STAFF</text>
  ${text}
  <text x="${w / 2}" y="${h - 28}" text-anchor="middle" class="u">tomoru.acane.dev/contributors</text>
</svg>
`;
}
