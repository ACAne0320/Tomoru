export function readRig(buffer) {
  const header = new Uint8Array(buffer, 0, 6);
  if (String.fromCharCode(...header) !== 'MOC3\x01\x00') throw Error('Expected a little-endian Cubism 3.0 model');

  const offsets = new Uint32Array(buffer, 64, 81);
  const ints = (slot) => new Int32Array(buffer, offsets[slot]);
  const floats = (slot) => new Float32Array(buffer, offsets[slot]);
  const count = ints(0);
  const [ppu, , , width, height] = floats(1);
  const deformerCount = count[1], warpCount = count[2], meshCount = count[4], paramCount = count[5];
  const bindingCount = count[13], uvCount = count[15], indexCount = count[16];
  if (!width || !height || deformerCount !== warpCount || bindingCount !== paramCount || !meshCount) {
    throw Error('Expected warp deformers and one binding per parameter');
  }
  const warpParents = ints(16), warpBindings = ints(19), warpStarts = ints(20), warpFrames = ints(60);
  const rows = ints(23), cols = ints(24);
  const meshParents = ints(40), meshBindings = ints(34), meshStarts = ints(35), meshFrames = ints(70);
  const vertexCounts = ints(43), uvStarts = ints(44), indexStarts = ints(45), indexCounts = ints(46);
  const masks = ints(80), maskStarts = ints(47), maskCounts = ints(48);
  const defaults = floats(53), opacity = floats(68), positions = floats(71);
  const paramIndices = ints(72), starts = ints(73), lengths = ints(74);
  const keyStarts = ints(75), keyCounts = ints(76), keys = floats(77);
  const decoder = new TextDecoder();
  const params = Array.from({ length: paramCount }, (_, i) => {
    const id = new Uint8Array(buffer, offsets[50] + i * 64, 64);
    return {
      name: decoder.decode(id.subarray(0, id.indexOf(0))),
      keys: keys.subarray(keyStarts[i], keyStarts[i] + keyCounts[i]),
      low: 0, t: 0,
    };
  });

  function node(parentIndex, binding, first, frames, xy) {
    const parent = warps[parentIndex];
    if (parentIndex >= 0 && !parent) throw Error('Expected parent warps first');
    const axes = [];
    let stride = 1;
    for (let j = 0; j < lengths[binding]; j++) {
      const param = params[paramIndices[starts[binding] + j]];
      axes.push({ param, stride });
      stride *= param.keys.length;
    }
    const forms = Array.from({ length: stride }, (_, j) => positions.subarray(frames[first + j], frames[first + j] + xy.length));
    return { xy, parent, axes, forms, first, alpha: 1 };
  }

  const warps = [];
  for (let i = 0; i < warpCount; i++) {
    const size = (rows[i] + 1) * (cols[i] + 1) * 2;
    const warp = node(warpParents[i], warpBindings[i], warpStarts[i], warpFrames, new Float32Array(size));
    warps.push({ ...warp, rows: rows[i], cols: cols[i] });
  }
  const vertices = new Float32Array(uvCount);
  const uv = new Float32Array(buffer, offsets[78], uvCount);
  const indices = new Uint16Array(buffer, offsets[79], indexCount).slice();
  const meshes = Array.from({ length: meshCount }, (_, i) => {
    const start = uvStarts[i], size = vertexCounts[i] * 2;
    const mesh = node(meshParents[i], meshBindings[i], meshStarts[i], meshFrames, vertices.subarray(start, start + size));
    const offset = indexStarts[i], length = indexCounts[i];
    for (let j = offset; j < offset + length; j++) indices[j] += start / 2;
    const clip = maskCounts[i] ? masks[maskStarts[i]] : -1;
    if (maskCounts[i] > 1 || (clip >= 0 && clip !== i - 1)) throw Error('Unsupported clipping order');
    return { ...mesh, offset, length, clip };
  });

  function pose(values) {
    for (let i = 0; i < params.length; i++) {
      const p = params[i], k = p.keys;
      const value = values[p.name] ?? defaults[i];
      let j = 0;
      while (j + 2 < k.length && k[j + 1] < value) j++;
      p.low = j;
      p.t = Math.max(0, Math.min(1, (value - k[j]) / (k[j + 1] - k[j])));
    }
    for (const warp of warps) deform(warp);
    for (const mesh of meshes) deform(mesh, opacity);
  }
  return { pose, meshes, vertices, uv, indices, scale: [2 * ppu / width, -2 * ppu / height] };
}

function deform(node, opacity) {
  const { axes, xy, parent } = node;
  xy.fill(0);
  node.alpha = opacity ? 0 : 1;
  for (let corner = 0; corner < 1 << axes.length; corner++) {
    let weight = 1, index = 0;
    for (let i = 0; i < axes.length; i++) {
      const { param, stride } = axes[i], high = (corner >> i) & 1;
      weight *= high ? param.t : 1 - param.t;
      index += (param.low + high) * stride;
    }
    if (!weight) continue;
    const form = node.forms[index];
    if (opacity) node.alpha += weight * opacity[node.first + index];
    for (let j = 0; j < xy.length; j++) xy[j] += weight * form[j];
  }
  if (parent) applyWarp(parent, xy);
}

function applyWarp({ cols, rows, xy: grid }, xy) {
  const row = (cols + 1) * 2;
  for (let j = 0; j < xy.length; j += 2) {
    const u = xy[j] * cols, v = xy[j + 1] * rows;
    const x = Math.floor(u), y = Math.floor(v), fx = u - x, fy = v - y;
    const a = y * row + x * 2;
    const below = fx + fy > 1;
    const origin = below ? a + 2 + row : a;
    const right = below ? 1 - fy : fx, down = below ? 1 - fx : fy;
    for (let k = 0; k < 2; k++) {
      xy[j + k] = grid[origin + k] * (1 - right - down) + grid[a + 2 + k] * right + grid[a + row + k] * down;
    }
  }
}

export function renderer(gl, rig, atlas) {
  const program = gl.createProgram();
  function shader(type, source) {
    const s = gl.createShader(type);
    gl.shaderSource(s, source);
    gl.compileShader(s);
    gl.attachShader(program, s);
    gl.deleteShader(s);
  }
  shader(gl.VERTEX_SHADER, `
    attribute vec2 position, uv;
    uniform vec2 scale;
    varying vec2 tex;
    void main() {
      tex = uv;
      gl_Position = vec4(position * scale, 0., 1.);
    }`);
  shader(gl.FRAGMENT_SHADER, `
    precision mediump float;
    varying vec2 tex;
    uniform sampler2D atlas;
    uniform float alpha;
    void main() {
      vec4 color = texture2D(atlas, tex);
      if (color.a < .035) discard;
      gl_FragColor = color * alpha;
    }`);
  gl.linkProgram(program);
  if (!gl.getProgramParameter(program, gl.LINK_STATUS)) throw Error(gl.getProgramInfoLog(program));
  gl.useProgram(program);
  gl.uniform2fv(gl.getUniformLocation(program, 'scale'), rig.scale);
  const alpha = gl.getUniformLocation(program, 'alpha');
  gl.bindTexture(gl.TEXTURE_2D, gl.createTexture());
  gl.pixelStorei(gl.UNPACK_PREMULTIPLY_ALPHA_WEBGL, true);
  gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, atlas);
  gl.generateMipmap(gl.TEXTURE_2D);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR_MIPMAP_LINEAR);
  gl.enable(gl.BLEND);
  gl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA);
  gl.enable(gl.STENCIL_TEST);
  gl.stencilOp(gl.KEEP, gl.KEEP, gl.REPLACE);
  gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, gl.createBuffer());
  gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, rig.indices, gl.STATIC_DRAW);
  function attribute(name, data, usage) {
    const location = gl.getAttribLocation(program, name);
    gl.bindBuffer(gl.ARRAY_BUFFER, gl.createBuffer());
    gl.bufferData(gl.ARRAY_BUFFER, data, usage);
    gl.enableVertexAttribArray(location);
    gl.vertexAttribPointer(location, 2, gl.FLOAT, false, 0, 0);
  }
  attribute('uv', rig.uv, gl.STATIC_DRAW);
  attribute('position', rig.vertices, gl.DYNAMIC_DRAW);
  if (gl.getError() !== gl.NO_ERROR) throw Error('Could not initialize WebGL buffers or texture');
  return (values) => {
    rig.pose(values);
    gl.bufferSubData(gl.ARRAY_BUFFER, 0, rig.vertices);
    gl.clear(gl.COLOR_BUFFER_BIT | gl.STENCIL_BUFFER_BIT);
    for (let i = 0; i < rig.meshes.length; i++) {
      const m = rig.meshes[i];
      if (!m.alpha) continue;
      if (m.clip < 0) gl.stencilFunc(gl.ALWAYS, i + 1, 255);
      else gl.stencilFunc(gl.EQUAL, m.clip + 1, 255);
      gl.uniform1f(alpha, m.alpha);
      gl.drawElements(gl.TRIANGLES, m.length, gl.UNSIGNED_SHORT, m.offset * 2);
    }
  };
}
