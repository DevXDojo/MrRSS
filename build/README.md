# Wails v3 Build System Guide

This document describes how to build and package MrRSS using the Wails v3 build system with Task runner.

## Prerequisites

### Required Tools

- **Go 1.27+**: [https://golang.org/dl/](https://golang.org/dl/)
- **Node.js 22.22.2 LTS or 24.15+**: [https://nodejs.org/](https://nodejs.org/)
- **Wails CLI v3** (from the repository root): `go install "github.com/wailsapp/wails/v3/cmd/wails3@$(go list -m -f '{{.Version}}' github.com/wailsapp/wails/v3)"`
- **Task**: [https://taskfile.dev/installation/](https://taskfile.dev/installation/)

### Platform-Specific Dependencies

#### Windows

```powershell
choco install mingw nsis -y
```

#### Linux (Ubuntu/Debian)

```bash
sudo apt-get install -y \
  libgtk-4-dev \
  libwebkitgtk-6.0-dev \
  libsoup-3.0-dev \
  gcc \
  pkg-config
```

#### macOS

```bash
xcode-select --install
```

## Quick Start

### Development Mode

Run the application in development mode with hot reload:

```bash
# Using wails3 dev command
wails3 dev

# Or using task
task dev
```

The dev server will start on port 5173 (configurable via WAILS_VITE_PORT).

### Building for Your Platform

Build for your current platform:

```bash
# Using task (recommended)
task build

# Or directly via platform-specific task
task windows:build  # on Windows
task linux:build    # on Linux
task darwin:build   # on macOS
```

Build output: `build/bin/`

### Packaging

Create installers and packages:

```bash
# Using task
task package

# Platform-specific
task windows:package  # Creates NSIS installer
task linux:package    # Creates AppImage + tar.gz
task darwin:package   # Creates DMG
```

## Advanced Usage

### Cross-Platform Builds

#### Using Docker (Linux/Windows only)

First, build the Docker image (one-time setup):

```bash
task setup:docker
```

Then build for other platforms:

```bash
# From any OS, build for Windows
task windows:build CGO_ENABLED=1

# From any OS, build for Linux
task linux:build CGO_ENABLED=1
```

**Note**: macOS builds should be done on native macOS runners due to signing requirements.

### Architecture-Specific Builds

```bash
# Build for specific architecture
task windows:build ARCH=amd64
task windows:build ARCH=arm64

task linux:build ARCH=amd64
task linux:build ARCH=arm64

task darwin:build ARCH=universal  # Intel + Apple Silicon
```

### Mobile builds

Run these tasks from the repository root with Go, Node.js, npm and Task.
They use the Wails CLI pinned by the root Taskfile, build the reader assets,
and embed a private SQLite database backend with FTS5. No server is needed.
Select **Android**, **iOS** or both in [Release or Pre-release Check](#release-and-pre-release-check).

| Task | Output |
| --- | --- |
| `task android:build` | `build/bin/MrRSS-arm64-v8a-debug.apk` for ARM64 devices |
| `task android:build ARCH=amd64` | `build/bin/MrRSS-x86_64-debug.apk` for x86-64 emulators |
| `task android:preview` | Launch an emulator, install the matching debug APK and open MrRSS |
| `task android:package` | `build/bin/MrRSS-arm64-v8a-release.apk` with your signing key |
| `task ios:build` | `build/bin/ios/MrRSS.app` for the arm64 iOS Simulator |
| `task ios:package:jailbreak` | `build/bin/ios/MrRSS-jailbreak.ipa` for compatible jailbroken devices |
| `task ios:package` | `build/bin/ios/MrRSS.ipa` for provisioned iPhones and iPads |

#### Android

Use JDK 21 and set `ANDROID_HOME` to the Android SDK. Install the platform,
build tools and NDK using Android Studio or the command-line tools.

```sh
sdkmanager "platforms;android-36" "build-tools;36.0.0" "platform-tools" "ndk;28.2.13676358"
task android:build
adb install -r build/bin/MrRSS-arm64-v8a-debug.apk
```

`ANDROID_NDK_HOME` selects a specific NDK. By default the build uses the newest
installed NDK under the SDK. The staging script copies the pinned Wails host
to `build/bin/android` and generates the Android entry point there. Change
`build/android/build.mjs` to customize it. Keep the Java namespace for JNI.

For release builds provide `ANDROID_KEYSTORE_FILE`, `ANDROID_KEYSTORE_PASSWORD`,
`ANDROID_KEY_ALIAS` and `ANDROID_KEY_PASSWORD` through the environment.
Keep signing materials outside the repository. Debug and release keys differ.
Back up app data before changing signing keys, as uninstalling clears private storage.

#### Preview on Windows

In Android Studio, install Android Emulator and Platform-Tools. In Device Manager,
create an x86_64 virtual phone on Intel/AMD Windows. Run these from the repository root.

```powershell
task android:preview
task android:preview REBUILD=true
task android:preview AVD=Pixel_8
```

The first command starts or reuses the emulator. It reuses a matching local APK
or builds it if missing. Use `REBUILD=true` after editing the code. If you have
multiple virtual phones, pass the AVD name shown by Device Manager. The task
targets emulators only and preserves existing app data on compatible updates.
SDK defaults to `%LOCALAPPDATA%\Android\Sdk`. For a custom setup, set
`ANDROID_HOME` and optionally `ANDROID_AVD_HOME` in your shell or the ignored
`build/bin/android-preview.env` file. Shell values take precedence.

#### iOS

Use macOS with full Xcode and the iOS platform installed. The build targets
arm64 and iOS 15 or later. Run `task ios:prepare` to inspect the generated
Xcode project and Go overlay in `build/ios/xcode`. The build tasks compile and
link directly with Xcode tools and regenerate the project on each invocation.

```sh
task ios:build
xcrun simctl install booted build/bin/ios/MrRSS.app
xcrun simctl launch booted com.mrrss.app
```

For a jailbroken device run `task ios:package:jailbreak`. It targets
`iphoneos`, signs locally with `codesign -s -` and creates a Payload archive
without an Apple provisioning profile. The device must support locally signed
apps. This package is unsuitable for standard iOS installation or App Store submission.

For a provisioned device IPA set `CODESIGN_IDENTITY` to a signing identity in the macOS
keychain and `PROVISIONING_PROFILE` to an explicit .mobileprovision file
matching the bundle ID in `build/config.yml`. The simulator bundle uses
ad hoc signing and cannot be installed on a phone.

## Task Commands Reference

### Common Tasks

- `task build` - Build application for current platform
- `task package` - Package application with installer
- `task run` - Run the built application
- `task dev` - Run in development mode
- `task setup:docker` - Build Docker image for cross-compilation

### Platform-Specific Tasks

#### Windows

- `task windows:build` - Build Windows executable
- `task windows:package` - Create NSIS installer
- `task windows:sign` - Sign executable (requires certificate)

#### Linux

- `task linux:build` - Build Linux binary
- `task linux:package` - Create AppImage + packages
- `task linux:create:appimage` - Create AppImage only
- `task linux:create:tarball` - Create tar.gz only

#### macOS

- `task darwin:build` - Build macOS app bundle
- `task darwin:package` - Create DMG installer
- `task darwin:sign` - Sign app bundle (requires certificate)
- `task darwin:notarize` - Notarize with Apple (requires profile)

### Frontend Tasks

- `task common:install:frontend:deps` - Install frontend dependencies
- `task common:build:frontend` - Build frontend for production
- `task common:dev:frontend` - Run frontend dev server

### Utility Tasks

- `task common:generate:icons` - Generate platform icons from appicon.png
- `task common:generate:bindings` - Generate TypeScript bindings
- `task common:update:build-assets` - Update build assets from config

## Configuration

### Main Configuration

Edit `build/config.yml` to change:

- Application name and version
- Company information
- Bundle identifiers
- Dev mode settings

### Platform-Specific Configuration

Each platform has its own Taskfile in `build/<platform>/Taskfile.yml`:

- `build/windows/Taskfile.yml` - Windows build configuration
- `build/linux/Taskfile.yml` - Linux build configuration
- `build/darwin/Taskfile.yml` - macOS build configuration

### Signing Configuration

#### Windows

Edit `build/windows/Taskfile.yml`:

```yaml
vars:
  SIGN_CERTIFICATE: "path/to/certificate.pfx"
  TIMESTAMP_SERVER: "http://timestamp.digicert.com"
```

Then setup password:

```bash
wails3 setup signing
```

#### macOS

Edit `build/darwin/Taskfile.yml`:

```yaml
vars:
  SIGN_IDENTITY: "Developer ID Application: Your Name (TEAM_ID)"
  NOTARIZATION_PROFILE: "notarization-profile-name"
```

#### Linux

Edit `build/linux/Taskfile.yml`:

```yaml
vars:
  PGP_KEY: "path/to/signing-key.asc"
```

## GitHub Actions

The project includes automated workflows:

### Release and Pre-release Check

Open **Actions → Release** or **Actions → Pre-release Check** and choose
**Run workflow**. Both workflows start with all six packages checked.
Select any combination of at least one package. If Apple Silicon runners are
busy, select **Use Intel runners** for the macOS and iOS jobs. The macOS build
still includes both architectures and the iOS package still targets ARM64.

| Selection | Targets |
| --- | --- |
| Windows | AMD64 and ARM64 installers and portable ZIPs |
| macOS | Universal DMG and portable ZIP |
| Linux | AMD64 and ARM64 AppImages, tarballs and portable tarballs |
| Android | Signed ARM64 release APK |
| iOS | ARM64 IPA for jailbroken devices |
| Skill | MrRSS assistant ZIP with the verified API reference |

**Pre-release Check** builds the selected packages using the version in
`frontend/package.json` and saves them as workflow artifacts. It never creates
a tag or a GitHub Release.

**Release** pre-fills the version from the last version bump. You can edit it
before running the workflow.
Check **Force pre-release** to mark any version as a pre-release. Leaving it
unchecked keeps automatic detection for alpha and beta versions.
Release runs the same packaging jobs on the selected commit, using the tagged
commit if the tag already exists. It waits for every selected build and checks
the downloaded files before creating or verifying the tag. It then publishes
those files together in one GitHub Release. A failed build or a missing or
empty file stops publication.

Only **Android** requires these repository **Actions secrets**.

| Secret | Value |
| --- | --- |
| `ANDROID_KEYSTORE_BASE64` | Base64 encoding of the binary Android release keystore |
| `ANDROID_KEYSTORE_PASSWORD` | Keystore password |
| `ANDROID_KEY_ALIAS` | Release key alias |
| `ANDROID_KEY_PASSWORD` | Private key password |

CI builds an unsigned release APK first, then uses Android Build Tools to
sign it and verify the signature, alignment and debug flag. Keep an independent
secure backup of the keystore and passwords for future updates. Use trusted
branches and tags for signing. The jailbreak IPA needs no Apple signing secrets.

### Test Build Workflow

Triggered on push/PR to main:

- Tests build on all platforms
- Validates configuration

## Troubleshooting

### CGO is disabled

**Solution**: CGO must be enabled for Wails v3:

```bash
export CGO_ENABLED=1
task build
```

### Missing dependencies (Linux)

**Solution**: Install all required libraries:

```bash
sudo apt-get update
sudo apt-get install -y libgtk-4-dev libwebkitgtk-6.0-dev libsoup-3.0-dev gcc pkg-config
```

### Task not found

**Solution**: Install Task runner:

```bash
# macOS
brew install go-task

# Linux
sh -c "$(curl --location https://taskfile.dev/install.sh)" -- -d -b /usr/local/bin

# Windows
choco install go-task
```

### Frontend build fails

**Solution**: Clean and reinstall dependencies:

```bash
cd frontend
rm -rf node_modules package-lock.json
npm install
npm run build
```

## Resources

- [Wails v3 Documentation](https://v3.wails.io/)
- [Task Documentation](https://taskfile.dev/)
- [Build Configuration Reference](./config.yml)
- [GitHub Actions Workflows](../.github/workflows/)

## Support

For issues:

1. Check [GitHub Issues](https://github.com/DevXDojo/MrRSS/issues)
2. Review [Build Requirements](../docs/BUILD_REQUIREMENTS.md)
3. Check [Wails Discord](https://discord.gg/wails)
