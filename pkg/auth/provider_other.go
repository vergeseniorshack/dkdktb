// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
//go:build !darwin && !linux

package auth

func nativeStore(Store) (credentialItemStore, error) { return nil, ErrKeyringUnsupported }
func interactiveKeychain(bool) credentialItemStore   { return nil }
