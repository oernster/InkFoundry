//go:build darwin || linux

package keystore

// account names InkFoundry's secret in the system's vault, beside the program's own name.
const account = "tablet key"

func seal(data []byte) ([]byte, error)   { return sealWith(systemVault{}, data) }
func open(sealed []byte) ([]byte, error) { return openWith(systemVault{}, sealed) }
