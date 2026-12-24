package setup

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

func userFonts(home string) (string, map[string]bool, error) {
	actual, err := os.UserHomeDir()
	if err != nil || filepath.Clean(home) != actual {
		return "", nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	data, err := exec.CommandContext(ctx, "/usr/sbin/system_profiler", "SPFontsDataType", "-json").Output()
	if err != nil {
		return "", nil, err
	}
	var report struct {
		Fonts []struct {
			Name  string `json:"_name"`
			Faces []struct {
				Name string `json:"_name"`
				Full string `json:"fullname"`
			} `json:"typefaces"`
		} `json:"SPFontsDataType"`
	}
	if json.Unmarshal(data, &report) != nil || len(report.Fonts) == 0 {
		return "", nil, ErrConflict
	}
	found := map[string]bool{}
	for _, file := range report.Fonts {
		found[fontKey(file.Name)] = true
		for _, face := range file.Faces {
			found[fontKey(face.Name)] = true
			found[fontKey(face.Full)] = true
		}
	}
	return filepath.Join(home, "Library", "Fonts"), found, nil
}
func registerFonts([]installedFace) error { return nil }
