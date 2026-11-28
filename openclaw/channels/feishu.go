package channels

import (
	"context"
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
	now := time.Now().UnixMilli()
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

func (f *FeishuMessageDedup) checkDisk(_ context.Context, messageId, ns string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()

	entries := f.readDiskEntries(f.resolveDiskPath(ns))
	now := time.Now().UnixMilli()
	expMs, ok := entries[messageId]
	return ok && expMs > now
}

func (f *FeishuMessageDedup) setMemory(key string, expMs int64) {
	f.memory[key] = expMs
	// Lazy eviction: run a sweep when the dictionary exceeds the size limit.
	if len(f.memory) > MemoryMaxSize {
		f.evictExpiredMemory()
	}
}

func (f *FeishuMessageDedup) evictExpiredMemory() {
	now := time.Now().UnixMilli()
	toRemove := []string{}
	for k, v := range f.memory {
		if v <= now {
			toRemove = append(toRemove, k)
		}
	}

	for _, key := range toRemove {
		delete(f.memory, key)
	}
}

func (f *FeishuMessageDedup) writeDisk(ctx context.Context, messageId, ns string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	f.mu.Lock()
	defer f.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}

	path := f.resolveDiskPath(ns)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create dedup dir: %w", err)
	}

	// Check disk space before write (10MB threshold)
	avail, err := util.GetDiskFreeSpace(path)
	if err != nil {
		return err
	}
	if avail < 10*1024*1024 {
		return fmt.Errorf("Insufficient disk space for dedup store: %dMB available", avail/1024/1024)
	}

	entries := f.readDiskEntries(path)
	now := time.Now().UnixMilli()

	// Remove expired entries to keep the file compact.
	for k, v := range entries {
		if v <= now {
			delete(entries, k)
		}
	}

	// Evict the entry with the smallest expiry when over the size limit.
	for len(entries) >= DiskMaxEntries {
		var oldestKey string
		var minExpiry int64
		hasMin := false

		for k, v := range entries {
			if !hasMin || v < minExpiry {
				minExpiry = v
				oldestKey = k
				hasMin = true
			}
		}

		if !hasMin {
			break
		}
		delete(entries, oldestKey)
	}

	entries[messageId] = now + DiskTtlMs

	data, err := json.Marshal(entries)
	if err != nil {
		return fmt.Errorf("marshal dedup entries: %w", err)
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("write dedup store: %w", err)
	}

	return nil
}

func (f *FeishuMessageDedup) TryClaim(ctx context.Context, messageId, ns string, logger *slog.Logger) bool {
	key := fmt.Sprintf("%s:%s", ns, messageId)
	now := time.Now().UnixMilli()

	// ── Layer 1: memory fast-path ──────────────────────────────────────
	memExpMs, ok := f.memory[key]
	if ok && memExpMs > now {
		if logger != nil {
			logger.Debug(fmt.Sprintf("Feishu dedup: in-flight duplicate %s (ns=%s) suppressed.", messageId, ns))
		}
		return false
	}

	// ── Layer 2: disk check ────────────────────────────────────────────
	if f.checkDisk(ctx, messageId, ns) {
		// Promote to memory to avoid repeated disk reads for the same id.
		f.setMemory(key, now+MemoryTtlMs)
		if logger != nil {
			logger.Debug(fmt.Sprintf("Feishu dedup: persisted duplicate %s (ns=%s) suppressed.", messageId, ns))
		}

		return false
	}

	// ── Claim: mark in memory, then persist ────────────────────────────
	f.setMemory(key, now+MemoryTtlMs)

	if err := f.writeDisk(ctx, messageId, ns); err != nil {
		if logger != nil {
			logger.Warn("Feishu dedup: disk write failed; will process but may replay after restart.", "MessageId", messageId, "Error", err.Error())
		}
	}

	return true
}
