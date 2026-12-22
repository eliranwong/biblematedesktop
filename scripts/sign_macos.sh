#!/usr/bin/env bash
set -euo pipefail

# Build, Developer-ID sign, package DMG, notarize, and staple BibleMateAI for macOS.
#
# One-time setup:
#   xcrun notarytool store-credentials "biblemate-notary" \
#     --apple-id "your@email.com" \
#     --team-id "YOUR_TEAM_ID" \
#     --password "xxxx-xxxx-xxxx-xxxx"
#
# Usage:
#   ./scripts/sign_macos.sh                      # full build + sign + DMG + notarize + staple
#   ./scripts/sign_macos.sh --skip-build         # sign/package existing build/bin/BibleMateAI.app
#   ./scripts/sign_macos.sh --skip-notarize      # build + sign + DMG only (no Apple upload)
#   SIGN_IDENTITY="Developer ID Application: ..." NOTARY_PROFILE="biblemate-notary" ./scripts/sign_macos.sh

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

SKIP_BUILD=0
SKIP_NOTARIZE=0
for arg in "$@"; do
  case "$arg" in
    --skip-build) SKIP_BUILD=1 ;;
    --skip-notarize) SKIP_NOTARIZE=1 ;;
    -h|--help)
      sed -n '3,16p' "$0"
      exit 0
      ;;
    *)
      echo "Unknown option: $arg" >&2
      exit 1
      ;;
  esac
done

APP="$ROOT/build/bin/BibleMateAI.app"
DMG="$ROOT/build/bin/BibleMateAI-macOS-universal.dmg"
NOTARY_PROFILE="${NOTARY_PROFILE:-biblemate-notary}"

# Auto-detect Developer ID Application identity if not explicitly set
if [[ -z "${SIGN_IDENTITY:-}" ]]; then
  SIGN_IDENTITY="$(security find-identity -v -p codesigning | awk -F'"' '/Developer ID Application:/ { print $2; exit }')"
fi
if [[ -z "${SIGN_IDENTITY:-}" ]]; then
  echo "Error: No 'Developer ID Application' certificate found in Keychain." >&2
  echo "Create one in Xcode -> Settings -> Accounts -> Manage Certificates, or set SIGN_IDENTITY." >&2
  exit 1
fi
echo "Using signing identity: $SIGN_IDENTITY"

# 1. Build universal macOS app
if [[ "$SKIP_BUILD" -eq 0 ]]; then
  echo "==> Building universal macOS .app..."
  wails build -platform darwin/universal -clean
fi

if [[ ! -d "$APP" ]]; then
  echo "Error: $APP not found. Run without --skip-build first." >&2
  exit 1
fi

# 2. Sign .app with Hardened Runtime + secure timestamp
echo "==> Signing $APP..."
codesign --force --deep --options runtime --timestamp \
  --sign "$SIGN_IDENTITY" "$APP"

echo "==> Verifying .app signature..."
codesign --verify --deep --strict --verbose=2 "$APP"

# 3. Package DMG with Applications drag-and-drop symlink
echo "==> Packaging $DMG..."
TMP_DMG_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DMG_DIR"' EXIT
cp -R "$APP" "$TMP_DMG_DIR/"
ln -s /Applications "$TMP_DMG_DIR/Applications"
rm -f "$DMG"
hdiutil create -volname "BibleMateAI" -srcfolder "$TMP_DMG_DIR" -ov -format UDZO "$DMG"

# 4. Sign DMG
echo "==> Signing $DMG..."
codesign --force --timestamp --sign "$SIGN_IDENTITY" "$DMG"

# 5. Notarize & staple
if [[ "$SKIP_NOTARIZE" -eq 0 ]]; then
  echo "==> Submitting $DMG to Apple Notary Service (profile: $NOTARY_PROFILE)..."
  xcrun notarytool submit "$DMG" --keychain-profile "$NOTARY_PROFILE" --wait

  echo "==> Stapling notarization ticket..."
  xcrun stapler staple "$DMG"

  echo "==> Verifying Gatekeeper acceptance..."
  spctl --assess --type open --context context:primary-signature -vv "$DMG"
else
  echo "==> Skipping notarization (--skip-notarize)."
fi

echo ""
echo "Done: $DMG"
