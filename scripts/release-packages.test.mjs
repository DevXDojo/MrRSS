import { test } from 'node:test';
import assert from 'node:assert/strict';
import { packagePlan } from './release-packages.mjs';

const targets = {
  windows: ['windows-amd64', 'windows-arm64'],
  macos: ['darwin-universal'],
  linux: ['linux-amd64', 'linux-arm64'],
  android: ['android-arm64'],
  ios: ['ios-arm64'],
  skill: ['skills'],
};

test('each checkbox combination schedules exactly the selected builds', () => {
  const platforms = Object.keys(targets);
  for (let mask = 0; mask < 2 ** platforms.length; mask++) {
    const inputs = Object.fromEntries(platforms.map((key, i) => [key, Boolean(mask & (1 << i))]));
    if (!mask) {
      assert.throws(() => packagePlan(inputs, '1.2.3'), /at least one package/);
      continue;
    }
    const { matrix, files } = packagePlan(inputs, '1.2.3');
    const names = platforms.filter((key) => inputs[key]).flatMap((key) => targets[key]);
    assert.deepEqual(matrix.include.map((job) => job.name).sort(), names.sort());
    assert.ok(matrix.include.every((job) => inputs[job.platform] && job.os && job.files.primary));
    assert.equal(new Set(files).size, files.length);
    assert.deepEqual(files, matrix.include.flatMap((job) => Object.values(job.files)));
  }
});

test('the manifest includes all desktop variants, mobile packages and Skill for a pre-release', () => {
  const inputs = Object.fromEntries(Object.keys(targets).map((key) => [key, true]));
  const { files } = packagePlan(inputs, '1.2.3-beta.1');
  const expected = [
    'darwin-universal.dmg', 'darwin-universal-portable.zip',
    'android-arm64.apk', 'ios-arm64-jailbreak.ipa', 'skills.zip',
  ];
  for (const arch of ['amd64', 'arm64']) {
    expected.push(
      `windows-${arch}-installer.exe`, `windows-${arch}-portable.zip`,
      `linux-${arch}.AppImage`, `linux-${arch}.tar.gz`, `linux-${arch}-portable.tar.gz`,
    );
  }
  assert.deepEqual(files.sort(), expected.map((name) => `MrRSS-1.2.3-beta.1-${name}`).sort());
});

test('Intel runners change only Apple build hosts and preserve all package targets', () => {
  const inputs = { macos: true, ios: true, linux: true };
  const normal = packagePlan(inputs, '1.2.3');
  const intel = packagePlan({ ...inputs, intel_macos: true }, '1.2.3');
  assert.deepEqual(intel.files, normal.files);
  for (const [i, target] of normal.matrix.include.entries()) {
    const apple = ['macos', 'ios'].includes(target.platform);
    if (apple) assert.equal(target.os, 'macos-latest');
    assert.deepEqual(intel.matrix.include[i], { ...target, os: apple ? 'macos-26-intel' : target.os });
  }
});

test('invalid versions cannot change file paths or workflow outputs', () => {
  for (const version of ['../1.2.3', '1.2.3 release', '1.2.3\nfiles=other']) {
    assert.throws(() => packagePlan({ skill: true }, version), /package version/);
  }
});
