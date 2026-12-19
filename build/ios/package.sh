#!/bin/bash
# Use the generated Wails host and the same arm64 target for Go, clang and assets.
set -euo pipefail

sdk=iphonesimulator
minimum=15.0
target="arm64-apple-ios$minimum-simulator"
identity=-
if [[ $1 == device || $1 == jailbreak ]]; then
  sdk=iphoneos
  target="arm64-apple-ios$minimum"
elif [[ $1 != simulator ]]; then
  echo "Expected simulator, device or jailbreak" >&2
  exit 1
fi
if [[ $1 == device ]]; then
  identity=${CODESIGN_IDENTITY:?Set CODESIGN_IDENTITY to a device signing identity}
  [[ $identity != - && -f ${PROVISIONING_PROFILE:?Set PROVISIONING_PROFILE to a .mobileprovision} ]] || exit 1
fi

src=build/ios/xcode/main
out=build/bin/ios
mkdir -p "$out"
work=$(mktemp -d "$out/stage.XXXXXX")
trap 'rm -rf "$work"' EXIT
app="$work/Payload/MrRSS.app"
mkdir -p "$app"
sdkroot=$(xcrun --sdk "$sdk" --show-sdk-path)
GOOS=ios GOARCH=arm64 CGO_ENABLED=1 CC="$(xcrun --sdk "$sdk" --find clang)" \
  CGO_CFLAGS="-isysroot $sdkroot -target $target" CGO_LDFLAGS="-isysroot $sdkroot -target $target" \
  go build -buildmode=c-archive -overlay build/ios/xcode/overlay.json -tags production,sqlite_fts5 \
  -trimpath -buildvcs=false -ldflags="-s -w" -o "$work/MrRSS.a" .

xcrun --sdk "$sdk" clang -target "$target" -isysroot "$sdkroot" \
  -framework Foundation -framework UIKit -framework WebKit -framework Security \
  -framework CoreFoundation -framework UniformTypeIdentifiers -framework LocalAuthentication \
  -framework UserNotifications -framework AVFoundation -framework CoreLocation \
  -framework CoreMotion -framework SystemConfiguration -lresolv \
  -o "$app/MrRSS" "$src/main.m" -Wl,-force_load,"$work/MrRSS.a"
cp "$src/Info.plist" "$app/"
plutil -replace CFBundleExecutable -string MrRSS "$app/Info.plist"
xcrun ibtool --compile "$app/LaunchScreen.storyboardc" "$src/LaunchScreen.storyboard" \
  --minimum-deployment-target "$minimum" --target-device iphone --target-device ipad
xcrun actool --compile "$app" --app-icon AppIcon --platform "$sdk" \
  --target-device iphone --target-device ipad --minimum-deployment-target "$minimum" \
  --product-type com.apple.product-type.application --output-partial-info-plist "$work/assets.plist" \
  "$src/Assets.xcassets"
/usr/libexec/PlistBuddy -c "Merge $work/assets.plist" "$app/Info.plist"

if [[ $1 == device ]]; then
  cp "$PROVISIONING_PROFILE" "$app/embedded.mobileprovision"
  security cms -D -i "$PROVISIONING_PROFILE" > "$work/profile.plist"
  plutil -extract Entitlements xml1 -o "$work/entitlements.plist" "$work/profile.plist"
  bundle=$(plutil -extract CFBundleIdentifier raw "$app/Info.plist")
  appid=$(/usr/libexec/PlistBuddy -c 'Print :application-identifier' "$work/entitlements.plist")
  [[ ${appid#*.} == "$bundle" ]] || { echo "Expected an explicit provisioning profile for $bundle"; exit 1; }
  codesign --force --sign "$identity" --entitlements "$work/entitlements.plist" "$app"
else
  codesign --force --sign - "$app"
fi
codesign --verify --strict "$app"
if [[ $sdk == iphoneos ]]; then
  ipa=MrRSS.ipa
  if [[ $1 == jailbreak ]]; then ipa=MrRSS-jailbreak.ipa; fi
  (cd "$work" && zip -qry "$ipa" Payload)
  unzip -tq "$work/$ipa"
  mv "$work/$ipa" "$out/"
  echo "$out/$ipa"
else
  rm -rf "$out/MrRSS.app"
  mv "$app" "$out/"
  echo "$out/MrRSS.app"
fi
