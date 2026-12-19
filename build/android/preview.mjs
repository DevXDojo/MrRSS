import { execFileSync, spawn } from 'node:child_process';
import { existsSync, readFileSync } from 'node:fs';
import { homedir } from 'node:os';
import { join, resolve } from 'node:path';
import { setTimeout as sleep } from 'node:timers/promises';

// Developers can keep a local SDK/AVD outside Android Studio's default location.
const overrides = 'build/bin/android-preview.env';
if (existsSync(overrides)) process.loadEnvFile(overrides);
const env = process.env;
const windows = process.platform === 'win32';
const sdk =
  env.ANDROID_HOME ||
  env.ANDROID_SDK_ROOT ||
  (windows
    ? join(env.LOCALAPPDATA, 'Android/Sdk')
    : join(homedir(), process.platform === 'darwin' ? 'Library/Android/sdk' : 'Android/Sdk'));
const emulator = join(sdk, 'emulator', windows ? 'emulator.exe' : 'emulator');
const adb = join(sdk, 'platform-tools', windows ? 'adb.exe' : 'adb');
const query = (file, ...args) =>
  execFileSync(file, args, {
    encoding: 'utf8',
    timeout: 10000,
    windowsHide: true,
  }).trim();

function findDevice(name) {
  for (const match of query(adb, 'devices').matchAll(/^(emulator-\d+)\s+device\b/gm)) {
    const serial = match[1];
    if (query(adb, '-s', serial, 'emu', 'avd', 'name').split(/[\r\n]+/)[0] === name) return serial;
  }
}

async function boot(name) {
  let serial = findDevice(name);
  if (!serial) {
    console.log('Starting Android emulator ' + name);
    const child = spawn(emulator, ['-avd', name, '-no-snapshot', '-no-boot-anim'], {
      detached: true,
      stdio: 'ignore',
      windowsHide: true,
    });
    child.unref();
  }
  const deadline = Date.now() + 180000;
  while (Date.now() < deadline) {
    serial ||= findDevice(name);
    if (serial && query(adb, '-s', serial, 'shell', 'getprop', 'sys.boot_completed') === '1') {
      return serial;
    }
    await sleep(1500);
  }
  throw new Error('Timed out starting ' + name + '. Check the emulator in Android Studio.');
}

async function preview() {
  if (!existsSync(emulator) || !existsSync(adb)) {
    throw new Error('Install Android Emulator and Platform-Tools and set ANDROID_HOME.');
  }
  const names = query(emulator, '-list-avds')
    .split(/[\r\n]+/)
    .filter(Boolean);
  const name = env.MRRSS_AVD || (names.length === 1 && names[0]);
  if (!names.length) throw new Error('Create a virtual phone in Android Studio Device Manager.');
  if (!names.includes(name)) throw new Error('Choose AVD=<name> from ' + names.join(', '));
  const serial = await boot(name);
  const abi = query(adb, '-s', serial, 'shell', 'getprop', 'ro.product.cpu.abi');
  if (!['arm64-v8a', 'x86_64'].includes(abi)) throw new Error('Unsupported emulator ABI ' + abi);
  const apk = resolve('build/bin/MrRSS-' + abi + '-debug.apk');
  if (!existsSync(apk) || env.MRRSS_REBUILD === 'true') {
    execFileSync('task', ['android:build', 'ARCH=' + (abi === 'x86_64' ? 'amd64' : 'arm64')], {
      stdio: 'inherit',
    });
  }
  const id = readFileSync('build/config.yml', 'utf8').match(
    /^  productIdentifier: "([\w.]+)"/m
  )?.[1];
  if (!id) throw new Error('Check info.productIdentifier in build/config.yml');
  console.log('Installing ' + apk + ' on ' + name);
  execFileSync(adb, ['-s', serial, 'install', '-r', apk], {
    stdio: 'inherit',
    timeout: 120000,
  });
  execFileSync(
    adb,
    ['-s', serial, 'shell', 'am', 'start', '-W', '-n', id + '/com.wails.app.MainActivity'],
    { stdio: 'inherit', timeout: 30000 }
  );
}

preview().catch((error) => {
  console.error(error.message);
  process.exitCode = 1;
});
