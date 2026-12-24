//go:build !windows && !darwin

package setup

func userFonts(string) (string, map[string]bool, error) { return "", nil, nil }
func registerFonts([]installedFace) error               { return nil }
