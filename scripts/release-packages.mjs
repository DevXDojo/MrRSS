import { appendFileSync, readFileSync } from 'node:fs';
import { pathToFileURL } from 'node:url';

const targets = [
  { platform: 'windows', arch: 'amd64', os: 'windows-latest' },
  { platform: 'windows', arch: 'arm64', os: 'windows-11-arm' },
  { platform: 'macos', arch: 'universal', os: 'macos-latest' },
  { platform: 'linux', arch: 'amd64', os: 'ubuntu-24.04' },
  { platform: 'linux', arch: 'arm64', os: 'ubuntu-24.04-arm' },
  { platform: 'android', arch: 'arm64', os: 'ubuntu-24.04' },
  { platform: 'ios', arch: 'arm64', os: 'macos-latest' },
  { platform: 'skill', os: 'ubuntu-latest' },
];

// Keep the public filenames used by the updater and the download page.
const formats = {
  windows: { primary: '-installer.exe', portable: '-portable.zip' },
  macos: { primary: '.dmg', portable: '-portable.zip' },
  linux: { primary: '.AppImage', portable: '-portable.tar.gz', tarball: '.tar.gz' },
  android: { primary: '.apk' },
  ios: { primary: '-jailbreak.ipa' },
  skill: { primary: '.zip' },
};

export function packagePlan(inputs, version) {
  if (!/^\d+\.\d+\.\d+(?:-[\w.-]+)?$/.test(version)) {
    throw new Error('Expected a package version such as 1.2.3 or 1.2.3-beta.1');
  }
  const include = [];
  for (const target of targets) {
    const { platform, arch } = target;
    if (inputs[platform] !== true) continue;
    const name = { macos: 'darwin-universal', skill: 'skills' }[platform] ?? `${platform}-${arch}`;
    const files = {};
    for (const [kind, suffix] of Object.entries(formats[platform])) {
      files[kind] = `MrRSS-${version}-${name}${suffix}`;
    }
    const apple = platform === 'macos' || platform === 'ios';
    const os = apple && inputs.intel_macos === true ? 'macos-26-intel' : target.os;
    include.push({ ...target, os, name, files });
  }
  if (!include.length) throw new Error('Select at least one package to build');
  return { matrix: { include }, files: include.flatMap((target) => Object.values(target.files)) };
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const inputs = JSON.parse(process.env.INPUTS);
  const version = inputs.version || JSON.parse(readFileSync('frontend/package.json', 'utf8')).version;
  const { matrix, files } = packagePlan(inputs, version);
  appendFileSync(process.env.GITHUB_OUTPUT,
    `version=${version}\nmatrix=${JSON.stringify(matrix)}\nfiles=${files.join(' ')}\n`);
}
