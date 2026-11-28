package channels

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/futugyou/openclaw/util"
)

const MemoryTtlMs int64 = 5 * 60 * 1_000
const DiskTtlMs int64 = 24 * 60 * 60 * 1_000
const MemoryMaxSize int = 2_000
const DiskMaxEntries int = 10_000

type FeishuMessageDedup struct {
	stateDir string
	memory   map[string]int64

	mu sync.Mutex
}

func resolveDefaultStateDir() string {
	env := os.Getenv("OPENCLAW_STATE_DIR")
	if env != "" {
		return env
	}
	// ~/.openclaw (cross-platform)
	homeDir, err := os.UserHomeDir()
	if err != nil {
		homeDir = "~"
	}

	return filepath.Join(homeDir, ".openclaw")
}

func (f *FeishuMessageDedup) resolveDiskPath(ns string) string {
	safe := []rune{}
	for _, c := range ns {
		isLetterOrDigit := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
		if isLetterOrDigit || c == '_' || c == '-' {
			safe = append(safe, c)
		} else {
			safe = append(safe, '_')
		}
	}

	return filepath.Join(f.stateDir, "feishu", "dedup", fmt.Sprintf("%s.json", string(safe)))
}

func NewFeishuMessageDedup(stateDir string) *FeishuMessageDedup {
	if stateDir == "" {
		stateDir = resolveDefaultStateDir()
	}

	return &FeishuMessageDedup{
		stateDir: stateDir,
	}
}

func (f *FeishuMessageDedup) readDiskEntries(path string) map[string]int64 {
	if !util.FileExists(path) {
		return map[string]int64{}
	}

	jsondata, err := os.ReadFile(path)
	if err != nil {
		return map[string]int64{}
	}

	var data map[string]int64
	json.Unmarshal(jsondata, &data)
	return data
}

func (f *FeishuMessageDedup) Warmup(ns string, logger *slog.Logger) {
	entries := f.readDiskEntries(f.resolveDiskPath(ns))
	now := time.Now().Unix()
	loaded := 0
	for id, expMs := range entries {
		if expMs > now {
			f.memory[fmt.Sprintf("%s:%s", ns, id)] = expMs
			loaded++
		}
	}

	if logger != nil {
		logger.Debug(fmt.Sprintf("Feishu dedup warmup: loaded %d/%d valid entries from disk (ns=%sns).", loaded, len(entries), ns))
	}
}
