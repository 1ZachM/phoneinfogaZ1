# PhoneInfoga Z1 — Android App

Standalone Android APK packaging the PhoneInfoga Go backend + embedded Vue.js web UI via `gomobile` (`phoneinfoga.aar`) and a Kotlin Material 3 WebView shell.

## Features

- Runs the full PhoneInfoga v2 HTTP server and Vue web client locally on `127.0.0.1` in-process via JNI (`gomobile`).
- Supports all built-in scanners (`local`, `googlesearch`, `ovh`, `numverify`, `googlecse`).
- In-app **API Keys** dialog (key icon in the toolbar) to configure `NUMVERIFY_API_KEY`, `GOOGLE_API_KEY`, `GOOGLECSE_CX`, and `GOOGLECSE_MAX_RESULTS` without rebuilding.
- External links (such as Google Search dork links) open in the system browser.

## Rebuilding from Source

1. Build the Vue web client (embedded into Go via `//go:embed client/dist/*`):
   ```bash
   cd web/client
   NODE_OPTIONS=--openssl-legacy-provider yarn install
   NODE_OPTIONS=--openssl-legacy-provider yarn build
   ```
2. Build `android/app/libs/phoneinfoga.aar` using `gomobile` and Android NDK:
   ```bash
   mkdir -p android/app/libs
   gomobile bind \
     -target=android/arm64,android/arm,android/amd64 \
     -androidapi=24 \
     -javapkg=com.zachm.phoneinfogaz1.bridge \
     -ldflags="-s -w -X 'github.com/sundowndev/phoneinfoga/v2/build.Version=v2.11.0-z1'" \
     -o android/app/libs/phoneinfoga.aar ./mobile
   ```
3. Build the APKs (`arm64-v8a` + `universal`):
   ```bash
   cd android
   gradle assembleRelease
   ```
   Outputs are written to `android/app/build/outputs/apk/release/`.
