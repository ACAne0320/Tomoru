import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import test from 'node:test';
import { readRig } from './public/live2d.js';
import { createPose } from './public/tomoru.js';

const asset = (name) => readFileSync(new URL('./public/assets/tomoru/' + name, import.meta.url));
const { FileReferences: files } = JSON.parse(asset('Tomoru.model3.json'));
const moc = asset(files.Moc);
const model = () => readRig(moc.buffer.slice(moc.byteOffset, moc.byteOffset + moc.byteLength));
const motion = JSON.parse(asset(files.Motions.Idle[0].File));

test('the site model fits the renderer and each lid clips its own iris', () => {
  assert.equal(files.Textures.length, 1);
  const png = asset(files.Textures[0]);
  assert.equal(png.readUInt32BE(16), png.readUInt32BE(20));
  assert.ok(Number.isInteger(Math.log2(png.readUInt32BE(16))), 'WebGL 1 mipmaps need a power of two');
  const rig = model();
  assert.equal(rig.vertices.length, rig.uv.length);
  assert.ok(rig.uv.every((v) => v >= 0 && v <= 1));
  assert.ok(rig.indices.every((i) => i * 2 < rig.vertices.length));
  const irises = rig.meshes.filter((m) => m.clip >= 0);
  assert.equal(irises.length, 2);
  for (const [left, right] of [[1, 1], [1, 0], [0, 1], [0, 0]]) {
    rig.pose({ ParamEyeLOpen: left, ParamEyeROpen: right });
    assert.equal(irises.filter((m) => m.alpha > 0).length, left + right);
    for (const iris of irises) assert.equal(iris.alpha, rig.meshes[iris.clip].alpha);
  }
});

test('the entire idle loop interpolates without seams or flipped triangles', () => {
  const { Duration, Fps } = motion.Meta;
  assert.equal(motion.Meta.AreBeziersRestricted, true);
  for (const { Segments: s } of motion.Curves) {
    assert.equal(s[0], 0);
    assert.equal(s.at(-2), Duration);
    assert.equal(s.at(-1), s[1]);
    for (let i = 0; i < s.length - 2; i += 7) {
      assert.equal(s[i + 2], 1);
      assert.equal(s[i + 4], s[i + 1]);
      assert.equal(s[i + 6], s[i + 8]);
      const third = (s[i + 7] - s[i]) / 3;
      assert.ok(third > 0);
      assert.ok(Math.abs(s[i + 3] - s[i] - third) < .00002);
      assert.ok(Math.abs(s[i + 7] - s[i + 5] - third) < .00002);
    }
  }
  const rig = model(), pose = createPose(motion);
  const { indices, vertices: v } = rig;
  for (let frame = 0; frame <= Duration * Fps; frame++) {
    rig.pose(pose(frame ? 1 / Fps : 0));
    for (let j = 0; j < indices.length; j += 3) {
      const a = indices[j] * 2, b = indices[j + 1] * 2, c = indices[j + 2] * 2;
      const area = (v[b] - v[a]) * (v[c + 1] - v[a + 1]) - (v[b + 1] - v[a + 1]) * (v[c] - v[a]);
      if (!(area > 0)) assert.fail(`frame ${frame}, triangle ${j / 3}, area ${area}`);
    }
  }
});

test('a caption changes the mouth shape and the mouth closes on silence', () => {
  const pose = createPose(motion);
  const say = (text) => {
    const cue = { text, ms: 200 };
    let p;
    for (let i = 0; i < 3; i++) p = pose(1 / 30, cue);
    return p;
  };
  assert.equal(pose(0).ParamMouthOpenY, 0);
  const wide = say('あ'), round = say('お');
  assert.ok(wide.ParamMouthOpenY > round.ParamMouthOpenY && round.ParamMouthOpenY > 0);
  assert.ok(wide.ParamMouthForm > 0 && round.ParamMouthForm < 0);
  for (let i = 0; i < 5; i++) pose(1 / 30);
  assert.equal(pose(1 / 30).ParamMouthOpenY, 0);
});

test('the pointer overrides a glance, then releases it back to idle', () => {
  const follow = createPose(motion), idle = createPose(motion);
  const pointer = { x: -1, y: -1 };
  let p, rest;
  for (let i = 0; i < 70; i++) {
    p = follow(1 / 30, null, pointer);
    rest = idle(1 / 30);
  }
  assert.ok(rest.ParamEyeBallX > 0 && rest.ParamAngleX > 0);
  assert.ok(p.ParamEyeBallX < -.7 && p.ParamAngleX < 0 && p.ParamAngleY < 0);
  for (let i = 0; i < 45; i++) {
    p = follow(1 / 30);
    rest = idle(1 / 30);
  }
  assert.ok(Math.abs(p.ParamAngleX - rest.ParamAngleX) < .01);
});
