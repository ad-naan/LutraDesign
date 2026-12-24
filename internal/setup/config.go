// Package setup owns the user-local integration. The installer does not need
// an API key, a network connection, a shell profile or an elevated account.
package setup

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

//go:embed SKILL.md
var skill []byte

const (
	begin = "\n# LutraDesign managed "
	end   = "# LutraDesign end\n"
)

var ErrConflict = errors.New("已有同名配置或文件已被修改。为保护现有设置，安装已停止，请检查本机权限或联系管理员")
var ErrConfig = errors.New("MCP 注册配置无法安全更新，请联系管理员检查现有配置。")

var ErrUpdating = errors.New("安装器正在更新")

func (p Paths) RegisteredCommand() (string, error) {
	if _, e := os.Stat(filepath.Join(p.Codex, "lutradesign.install.lock")); !os.IsNotExist(e) {
		return "", ErrUpdating
	}
	cfg, e := read(p.config())
	if e != nil || !cfg.exists {
		return "", ErrConfig
	}
	servers, e := parseConfig(cfg.data)
	if e != nil {
		return "", e
	}
	entry, ok := servers["lutradesign"].(map[string]any)
	if !ok {
		return "", ErrConfig
	}
	path, ok := entry["command"].(string)
	if !ok || filepath.Dir(path) != p.bin() || !bytes.Contains(cfg.data, []byte(serverConfig(path))) {
		return "", ErrConflict
	}
	return path, nil
}

func hash(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func serverConfig(path string) string {
	// JSON string quoting also escapes Windows backslashes, quotes and newlines for TOML.
	quoted, _ := json.Marshal(path)
	// Codex's subprocess environment can omit a custom CODEX_HOME.
	codex, _ := json.Marshal(filepath.Dir(filepath.Dir(filepath.Dir(path))))
	body := "[mcp_servers.lutradesign]\ncommand = " + string(quoted) + "\nargs = [\"serve\"]\n"
	body += "env = { CODEX_HOME = " + string(codex) + " }\n"
	return begin + hash([]byte(body)) + "\n" + body + end
}

// Confirm that this exact binary is the content-addressed personal registration.
func (p Paths) VerifyRegistration(path string) error {
	if filepath.Dir(path) != p.bin() {
		return ErrConflict
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return ErrConflict
	}
	file, err := os.Open(path)
	if err != nil {
		return ErrConflict
	}
	defer file.Close()
	sum := sha256.New()
	if _, err = io.Copy(sum, file); err != nil || strings.TrimSuffix(filepath.Base(path), ".exe") != fmt.Sprintf("%x", sum.Sum(nil)) {
		return ErrConflict
	}
	cfg, err := read(p.config())
	if err != nil || !cfg.exists || !bytes.Contains(cfg.data, []byte(serverConfig(path))) {
		return ErrConflict
	}
	_, err = configure(cfg.data, path, false)
	return err
}

func parseConfig(data []byte) (map[string]any, error) {
	var doc map[string]any
	if err := toml.Unmarshal(data, &doc); err != nil {
		return nil, ErrConfig
	}
	if v, ok := doc["mcp_servers"]; ok {
		servers, ok := v.(map[string]any)
		if !ok {
			return nil, ErrConfig
		}
		return servers, nil
	}
	return nil, nil
}

// Preserve every byte outside our block, including comments, BOM and line endings.
// Reject edited blocks and duplicate namespaces, never reserialize an entire user config.
func configure(data []byte, command string, uninstall bool) ([]byte, error) {
	if _, err := parseConfig(data); err != nil {
		return nil, err
	}
	raw := string(data)
	if strings.Contains(raw, "# LutraDesign managed ") || strings.Contains(raw, end) {
		head, tail, ok := strings.Cut(raw, begin)
		if !ok || strings.Count(raw, begin) != 1 || strings.Count(raw, end) != 1 {
			return nil, ErrConflict
		}
		checksum, tail, ok := strings.Cut(tail, "\n")
		if !ok {
			return nil, ErrConflict
		}
		body, rest, ok := strings.Cut(tail, end)
		if !ok || hash([]byte(body)) != checksum || !strings.HasPrefix(body, "[mcp_servers.lutradesign]\n") {
			return nil, ErrConflict
		}
		if rest != "" && !strings.HasSuffix(head, "\n") {
			head += "\n"
		}
		raw = head + rest
	}
	servers, err := parseConfig([]byte(raw))
	if err != nil {
		return nil, err
	}
	if _, exists := servers["lutradesign"]; exists {
		return nil, ErrConflict
	}
	if !uninstall {
		raw += serverConfig(command)
		result, err := parseConfig([]byte(raw))
		if err != nil {
			return nil, err
		}
		s, ok := result["lutradesign"].(map[string]any)
		if !ok || s["command"] != command {
			return nil, ErrConfig
		}
	}
	return []byte(raw), nil
}

func sealedSkill() []byte {
	return []byte(string(skill) + "\n<!-- LutraDesign " + hash(skill) + " -->\n")
}
func ownedSkill(data []byte) bool {
	body, stamp, ok := bytes.Cut(data, []byte("\n<!-- LutraDesign "))
	return ok && string(stamp) == hash(body)+" -->\n"
}
