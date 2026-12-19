package config

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"strings"
	"time"
)

// Reload refreshes APP_API_KEY and optional runtime settings from envFile (or os.Getenv if unset).
func (c *Config) Reload() error {
	if c.envFile == "" {
		c.mu.Lock()
		if v := os.Getenv("APP_API_KEY"); v != "" {
			c.apiKey = v
		}
		c.mu.Unlock()
		c.reloadCount.Add(1)
		c.lastReloadAt.Store(time.Now().Unix())
		return nil
	}
	f, err := os.Open(c.envFile)
	if err != nil {
		return err
	}
	defer f.Close()
	vals := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), "'")
		v = strings.Trim(v, string('"'))
		vals[k] = v
	}
	if err := sc.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	if v := vals["APP_API_KEY"]; v != "" {
		c.apiKey = v
	} else if v := vals["app-api-key"]; v != "" {
		c.apiKey = v
	} else if v := vals["APP_API_KEY_VALUE"]; v != "" {
		c.apiKey = v
	}
	if v := vals["LOG_LEVEL"]; v != "" {
		c.logLevel = v
	}
	c.mu.Unlock()
	c.reloadCount.Add(1)
	c.lastReloadAt.Store(time.Now().Unix())
	return nil
}

func (c *Config) Addr() string         { c.mu.RLock(); defer c.mu.RUnlock(); return c.addr }
func (c *Config) APIKey() string       { c.mu.RLock(); defer c.mu.RUnlock(); return c.apiKey }
func (c *Config) DBPath() string       { c.mu.RLock(); defer c.mu.RUnlock(); return c.dbPath }
func (c *Config) LogLevel() string     { c.mu.RLock(); defer c.mu.RUnlock(); return c.logLevel }
func (c *Config) SetAPIKey(k string)   { c.mu.Lock(); c.apiKey = k; c.mu.Unlock() }
func (c *Config) SetEnvFile(p string)  { c.mu.Lock(); c.envFile = p; c.mu.Unlock() }
func (c *Config) ReloadCount() int64   { return c.reloadCount.Load() }
func (c *Config) UptimeSeconds() int64 { return int64(time.Since(c.startedAt).Seconds()) }

// KeyFingerprint returns a safe 8-char SHA-256 prefix of the active API key (never the raw secret).
func (c *Config) KeyFingerprint() string {
	k := c.APIKey()
	if k == "" {
		return "unset"
	}
	sum := sha256.Sum256([]byte(k))
	return hex.EncodeToString(sum[:4])
}
