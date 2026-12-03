// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
//go:build darwin

package auth

// macOS always uses the Keychain, never the file store.
const fileStoreSupported = false
