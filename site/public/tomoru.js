import { readRig, renderer } from './live2d.js';

const clamp = (x, limit = 1) => Math.max(-limit, Math.min(limit, x));
const smooth = (x) => x * x * (3 - 2 * x);
const mix = (a, b, t) => a + (b - a) * t;

function sampleIdle(motion, time) {
  const pose = {};
  for (const { Id, Segments: s } of motion.Curves) {
    let i = 0;
    while (time > s[i + 7]) i += 7;
    pose[Id] = mix(s[i + 1], s[i + 8], smooth((time - s[i]) / (s[i + 7] - s[i])));
  }
  return pose;
}

function captionShapes({ text, ms }) {
  const letters = [...text.replace(/[\s、。！？,.!?]/g, '')
    .replace(/[ァ-ヶ]/g, (c) => String.fromCharCode(c.charCodeAt(0) - 0x60))];
  const n = Math.max(1, Math.min(letters.length, Math.round(ms / 165)));
  return Array.from({ length: n }, (_, i) => {
    const letter = letters[Math.floor((i + .5) * letters.length / n)] ?? '';
    if (/[ouおこごそぞとどのほぼぽもょよろをうくぐすずつづぬふぶぷむゅゆる]/i.test(letter)) return [.68, -.96];
    if (/[iいきぎしじちにひびぴみり]/i.test(letter)) return [.35, .92];
    if (/[aあかがさざただなはばぱまゃやらわ]/i.test(letter)) return [.98, .65];
    return [.73, .25];
  });
}

function spring(rate, damping) {
  let x = 0, velocity = 0;
  return (target, dt) => {
    for (let left = dt; left > 0; left -= 1 / 120) {
      const step = Math.min(left, 1 / 120);
      velocity += ((target - x) * rate * rate - velocity * damping) * step;
      x += velocity * step;
    }
    return clamp(x);
  };
}

function gazeTarget(event, rect) {
  return {
    x: clamp(((event.clientX - rect.left) / rect.width - .5) * 1.75),
    y: clamp((.49 - (event.clientY - rect.top) / rect.height) * 1.75),
  };
}

export function createPose(motion) {
  const front = spring(18, 15), hair = spring(13, 10), tuft = spring(21, 9);
  const lantern = spring(12, 8), tassel = spring(16, 7);
  let time = 0, lastX = 0, lookX = 0, lookY = 0, focus = 0;
  let chunk, elapsed, shapes, open = 0, form = 0;

  return (dt, cue, pointer) => {
    time = (time + dt) % motion.Meta.Duration;
    const p = sampleIdle(motion, time);
    if (cue !== chunk) {
      chunk = cue;
      elapsed = 0;
      if (cue) shapes = captionShapes(cue);
    }
    let height = 0, shape = p.ParamMouthForm;
    if (cue && elapsed < cue.ms) {
      elapsed += dt * 1000;
      const beat = elapsed / cue.ms * shapes.length;
      const [h, f] = shapes[Math.min(Math.floor(beat), shapes.length - 1)];
      height = h * (.13 + .87 * Math.sin(Math.PI * beat) ** 2);
      shape = f;
      p.ParamBrowLY += .28 * height;
      p.ParamBrowRY += .21 * height;
    }
    open = mix(open, height, 1 - Math.exp(-dt * 29));
    form = mix(form, shape, 1 - Math.exp(-dt * 23));
    p.ParamMouthOpenY = open < .01 ? 0 : open;
    p.ParamMouthForm = form;

    const follow = 1 - Math.exp(-dt * 7);
    focus = mix(focus, pointer ? 1 : 0, follow);
    lookX = mix(lookX, pointer?.x ?? 0, follow);
    lookY = mix(lookY, pointer?.y ?? 0, follow);
    p.ParamEyeBallX = clamp(p.ParamEyeBallX * (1 - .85 * focus) + .95 * lookX);
    p.ParamEyeBallY = clamp(p.ParamEyeBallY * (1 - .85 * focus) + .90 * lookY);
    p.ParamAngleX = clamp(p.ParamAngleX * (1 - .62 * focus) + 21 * lookX, 30);
    p.ParamAngleY = clamp(p.ParamAngleY * (1 - .62 * focus) + 15 * lookY + 2 * open, 30);

    const speed = dt ? (p.ParamAngleX - lastX) / dt : 0;
    lastX = p.ParamAngleX;
    const lean = p.ParamAngleZ / 30, inertia = clamp(speed / 74);
    p.ParamHairFront = front(-.46 * lean - .56 * inertia, dt);
    p.ParamHairSide = hair(-.85 * lean - .9 * inertia, dt);
    p.ParamAhoge = tuft(.42 * lean - .82 * inertia, dt);
    p.ParamLantern = lantern(1.16 * lean + .59 * inertia, dt);
    p.ParamTassel = tassel(.56 * p.ParamLantern + .5 * inertia, dt);
    return p;
  };
}

async function load() {
  const base = '/assets/tomoru/';
  async function get(file) {
    const res = await fetch(base + file);
    if (!res.ok) throw Error(file + ' ' + res.status);
    return res;
  }
  const { FileReferences: files } = await (await get('Tomoru.model3.json')).json();
  const atlas = new Image();
  atlas.src = base + files.Textures[0] + '?v=2';
  const [buffer, motion] = await Promise.all([
    get(files.Moc).then((r) => r.arrayBuffer()),
    get(files.Motions.Idle[0].File).then((r) => r.json()),
    atlas.decode(),
  ]);
  return { rig: readRig(buffer), atlas, motion };
}

let assets;
export function mount(host, cue) {
  const canvas = host.querySelector('canvas');
  const scene = host.closest('.studio, .shot-vtuber');
  const reduce = matchMedia('(prefers-reduced-motion: reduce)');
  let draw, pose, last, raf, visible, loading, lost, failed;
  let pointer;
  scene.addEventListener('pointermove', (event) => {
    if (event.pointerType !== 'touch') pointer = gazeTarget(event, canvas.getBoundingClientRect());
  });
  scene.addEventListener('pointerleave', () => { pointer = null; });

  function fallback(error) {
    failed = true;
    host.classList.remove('on');
    console.warn('Tomoru Live2D', error);
  }

  function frame(now) {
    if (!last || now - last >= 32) {
      const dt = last ? Math.min((now - last) / 1000, .08) : 0;
      try {
        draw(pose(dt, cue(), pointer));
      } catch (error) {
        return fallback(error);
      }
      if (!last) host.classList.add('on');
      last = now;
    }
    raf = requestAnimationFrame(frame);
  }

  async function update() {
    cancelAnimationFrame(raf);
    last = 0;
    if (lost || failed || reduce.matches) host.classList.remove('on');
    if (loading || lost || failed || reduce.matches || document.hidden || !visible) return;
    if (draw) {
      raf = requestAnimationFrame(frame);
      return;
    }
    loading = true;
    try {
      const gl = canvas.getContext('webgl', { stencil: true, depth: false, antialias: false });
      if (!gl?.getContextAttributes()?.stencil) throw Error('WebGL stencil unavailable');
      const { rig, atlas, motion } = await (assets ??= load());
      if (!lost) {
        draw = renderer(gl, rig, atlas);
        pose = createPose(motion);
      }
    } catch (error) {
      fallback(error);
    }
    loading = false;
    update();
  }

  canvas.addEventListener('webglcontextlost', (e) => {
    e.preventDefault();
    lost = true;
    draw = null;
    update();
  });
  canvas.addEventListener('webglcontextrestored', () => { lost = false; update(); });
  document.addEventListener('visibilitychange', update);
  reduce.addEventListener('change', update);
  new IntersectionObserver(([e]) => { visible = e.isIntersecting; update(); }).observe(canvas);
}
