// Stage the host from the exact Wails module resolved by go.mod. Never edit
// the read-only module cache or check a duplicate Gradle wrapper into source.
import { execFileSync } from 'node:child_process';
import {
  chmodSync,
  copyFileSync,
  existsSync,
  mkdirSync,
  readFileSync,
  readdirSync,
  statSync,
  writeFileSync,
} from 'node:fs';
import { homedir } from 'node:os';
import { join, resolve } from 'node:path';

const out = resolve('build/bin/android');
const main = join(out, 'app/src/main');
const [command, mode] = process.argv.slice(2);
const env = process.env;
const windows = process.platform === 'win32';

function patch(file, before, after) {
  const original = readFileSync(file, 'utf8');
  const updated = original.replace(before, after);
  if (original === updated) throw new Error('Check Wails Android template in ' + file);
  writeFileSync(file, updated);
}

function stage(source, destination) {
  if (statSync(source).isDirectory()) {
    mkdirSync(destination, { recursive: true });
    for (const name of readdirSync(source)) stage(join(source, name), join(destination, name));
  } else {
    if (existsSync(destination)) chmodSync(destination, 0o644);
    writeFileSync(destination, readFileSync(source));
  }
}

function prepare() {
  const module = execFileSync(
    'go',
    ['list', '-m', '-f', '{{.Dir}}', 'github.com/wailsapp/wails/v3'],
    { encoding: 'utf8' }
  ).trim();
  if (!module) throw new Error('Run go mod download before generating the Android host');
  const template = join(module, 'internal/commands/build_assets/android');
  for (const file of [
    'app',
    'gradle',
    'gradle.properties',
    'settings.gradle',
    'build.gradle',
    'gradlew',
    'gradlew.bat',
  ]) {
    stage(join(template, file), join(out, file));
  }
  chmodSync(join(out, 'gradlew'), 0o755);

  const config = readFileSync('build/config.yml', 'utf8');
  const id = config.match(/^  productIdentifier: "([\w.]+)"/m)?.[1];
  const version = config.match(/^  version: "(\d+\.\d+\.\d+)"/m)?.[1];
  if (!id || !version)
    throw new Error('Check info.productIdentifier and info.version in build/config.yml');
  const [major, minor, patchNumber] = version.split('.').map(Number);
  const code = major * 1000000 + minor * 1000 + patchNumber;
  // JNI symbol names depend on the Java namespace com.wails.app.
  const gradle = join(out, 'app/build.gradle');
  patch(
    gradle,
    /applicationId = "com.wails.app"[\s\S]*?versionName = "1.0"/,
    'applicationId = "' +
      id +
      '"\n        minSdk = 26\n        targetSdk = 36\n        versionCode = ' +
      code +
      '\n        versionName = "' +
      version +
      '"'
  );
  patch(gradle, "abiFilters 'arm64-v8a', 'x86_64'", "abiFilters project.property('mrrssAbi')");
  // Wails otherwise signs a release with the debug key when no keystore is present.
  patch(gradle, 'hasKeystore ? signingConfigs.release : signingConfigs.debug',
    'hasKeystore ? signingConfigs.release : null');
  patch(join(main, 'res/values/strings.xml'), 'Wails App', 'MrRSS');
  for (const density of ['m', 'h', 'xh', 'xxh', 'xxxh']) {
    for (const icon of ['ic_launcher', 'ic_launcher_round']) {
      copyFileSync('build/appicon.png', join(main, 'res/mipmap-' + density + 'dpi', icon + '.png'));
    }
  }
  const manifest = join(main, 'AndroidManifest.xml');
  patch(
    manifest,
    /    <uses-permission android:name="android.permission.(?!INTERNET|ACCESS_NETWORK_STATE).*\/>\r?\n/g,
    ''
  );
  // AndroidX adds biometric permissions back during manifest merging.
  patch(
    manifest,
    /    <queries>[\s\S]*?<\/queries>/,
    ['USE_BIOMETRIC', 'USE_FINGERPRINT']
      .map(name => `    <uses-permission android:name="android.permission.${name}" tools:node="remove" />`)
      .join('\n')
  );
  patch(manifest, 'android:allowBackup="true"', 'android:allowBackup="false"');
  patch(
    join(main, 'res/layout/activity_main.xml'),
    '<FrameLayout ',
    '<FrameLayout android:fitsSystemWindows="true" '
  );

  const java = join(main, 'java/com/wails/app');
  const activity = join(java, 'MainActivity.java');
  // Keep untrusted pages outside the JS bridge and the bundled reader origin.
  patch(
    activity,
    'new WebViewClient() {',
    `new WebViewClient() {
            @Override
            public boolean shouldOverrideUrlLoading(WebView view, WebResourceRequest request) {
                if (!request.isForMainFrame()) return false;
                Uri uri = request.getUrl();
                return !WAILS_SCHEME.equals(uri.getScheme()) || !WAILS_HOST.equals(uri.getAuthority())
                    || !("/".equals(uri.getPath()) || "/index.html".equals(uri.getPath()));
            }`
  );
  // AssetLoader drops query parameters. Preserve encoded URLs for non-fetch
  // resource loads (images, audio and sandboxed previews).
  patch(
    activity,
    '// For regular assets, use the asset loader',
    'if (path != null && path.startsWith("/api/")) {\n' +
      '                        Uri uri = request.getUrl();\n' +
      '                        return new WailsPathHandler(bridge).handle(uri.getEncodedPath() +\n' +
      '                            (uri.getEncodedQuery() == null ? "" : "?" + uri.getEncodedQuery()));\n' +
      '                    }\n'
  );
  patch(
    join(java, 'WailsPathHandler.java'),
    'headers.put("Access-Control-Allow-Origin", "*");',
    ''
  );
  patch(
    join(java, 'WailsPathHandler.java'),
    'String mimeType = bridge.getAssetMimeType(path);',
    'String mimeType = path.startsWith("/api/webpage/proxy?") ? "text/html" : bridge.getAssetMimeType(path);'
  );
  // Even debug builds may handle private URLs and credentials.
  for (const file of ['WailsBridge.java', 'WailsPathHandler.java']) {
    patch(join(java, file), 'boolean DEBUG = BuildConfig.DEBUG;', 'boolean DEBUG = false;');
  }
  patch(join(java, 'WailsJSBridge.java'), / +if \(DEBUG\) Log.d\(TAG, "Invoke.*$/gm, '');
  // Android 13+ dispatches Back through OnBackPressedDispatcher.
  patch(
    activity,
    'setupWebView();',
    'setupWebView();\n' +
      '        getOnBackPressedDispatcher().addCallback(this, new androidx.activity.OnBackPressedCallback(true) {\n' +
      '            @Override public void handleOnBackPressed() {\n' +
      '                webView.evaluateJavascript(\n' +
      '                    "window.dispatchEvent(new Event(\'mrrss-native-back\',{cancelable:true}))",\n' +
      '                    result -> { if ("true".equals(result)) moveTaskToBack(true); });\n' +
      '            }\n' +
      '        });'
  );
}

function build() {
  const arch = env.ANDROID_ARCH || 'arm64';
  if (!['arm64', 'amd64'].includes(arch)) throw new Error('ARCH must be arm64 or amd64');
  const abi = arch === 'arm64' ? 'arm64-v8a' : 'x86_64';
  const target = arch === 'arm64' ? 'aarch64' : 'x86_64';
  const host = { win32: 'windows', darwin: 'darwin', linux: 'linux' }[process.platform];
  const sdk =
    env.ANDROID_HOME ||
    env.ANDROID_SDK_ROOT ||
    (windows
      ? join(env.LOCALAPPDATA, 'Android/Sdk')
      : join(homedir(), host === 'darwin' ? 'Library/Android/sdk' : 'Android/Sdk'));
  if (!existsSync(join(sdk, 'platforms/android-36/android.jar')))
    throw new Error('Set ANDROID_HOME and install platforms;android-36');
  const versions = join(sdk, 'ndk');
  const latest =
    existsSync(versions) &&
    readdirSync(versions)
      .sort((a, b) => a.localeCompare(b, 'en', { numeric: true }))
      .at(-1);
  const ndk = env.ANDROID_NDK_HOME || join(versions, latest || '');
  const bin = join(ndk, 'toolchains/llvm/prebuilt', host + '-x86_64', 'bin');
  const compiler = (name) =>
    '"' + join(bin, name + (windows ? '.exe' : '')) + '" --target=' + target + '-linux-android26';
  if (!existsSync(bin)) throw new Error('Install Android NDK or set ANDROID_NDK_HOME');
  if (mode === 'unsigned') {
    delete env.ANDROID_KEYSTORE_FILE;
  } else if (mode === 'release') {
    for (const key of ['KEYSTORE_FILE', 'KEYSTORE_PASSWORD', 'KEY_ALIAS', 'KEY_PASSWORD']) {
      if (!env['ANDROID_' + key]) throw new Error('Release signing requires ANDROID_' + key);
    }
    env.ANDROID_KEYSTORE_FILE = resolve(env.ANDROID_KEYSTORE_FILE);
  }
  if (command === 'check') return;
  const lib = join(main, 'jniLibs', abi);
  mkdirSync(lib, { recursive: true });
  execFileSync(
    'go',
    [
      'build',
      '-buildmode=c-shared',
      '-overlay',
      join(out, 'overlay.json'),
      '-tags',
      'production,sqlite_fts5',
      '-trimpath',
      '-buildvcs=false',
      '-ldflags=-w -s',
      '-o',
      join(lib, 'libwails.so'),
      '.',
    ],
    {
      stdio: 'inherit',
      env: {
        ...env,
        GOOS: 'android',
        GOARCH: arch,
        CGO_ENABLED: '1',
        CC: compiler('clang'),
        CXX: compiler('clang++'),
      },
    }
  );
  const variant = mode === 'debug' ? 'debug' : 'release';
  const args = [variant === 'release' ? 'assembleRelease' : 'assembleDebug', '-PmrrssAbi=' + abi];
  execFileSync(
    windows ? 'cmd.exe' : './gradlew',
    windows ? ['/d', '/c', 'gradlew.bat', ...args] : args,
    { cwd: out, stdio: 'inherit', env: { ...env, ANDROID_HOME: sdk } }
  );
  const apk = resolve('build/bin/MrRSS-' + abi + '-' + mode + '.apk');
  const name = mode === 'unsigned' ? 'app-release-unsigned.apk' : 'app-' + mode + '.apk';
  copyFileSync(join(out, 'app/build/outputs/apk', variant, name), apk);
  console.log(apk);
}

if (command === 'prepare') prepare();
else build();
