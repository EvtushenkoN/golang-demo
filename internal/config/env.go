package config

// AI made package

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"time"
)

// env reads variables and collects every problem, so a misconfigured
// deploy reports all of them at once instead of one per restart.
type env struct {
	errs []error
}

func (e *env) fail(format string, args ...any) {
	e.errs = append(e.errs, fmt.Errorf(format, args...))
}

// err returns all collected problems joined, or nil.
func (e *env) err() error {
	return errors.Join(e.errs...)
}

// str returns the variable or def if it is empty.
func (e *env) str(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// required returns the variable or records an error if it is empty.
func (e *env) required(key string) string {
	v := os.Getenv(key)
	if v == "" {
		e.fail("%s: required", key)
	}
	return v
}

// intRange returns the variable as an int within [min, max], or def if empty.
func (e *env) intRange(key string, def, min, max int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return def
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < min || n > max {
		e.fail("%s: must be an integer in %d..%d, got %q", key, min, max, raw)
		return def
	}
	return n
}

// duration returns a positive duration like "10s" or "1m", or def if empty.
func (e *env) duration(key string, def time.Duration) time.Duration {
	raw := os.Getenv(key)
	if raw == "" {
		return def
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d <= 0 {
		e.fail("%s: must be a positive duration like 10s, got %q", key, raw)
		return def
	}
	return d
}

// httpURL returns an absolute http(s) URL, or def if empty.
func (e *env) httpURL(key, def string) string {
	raw := e.str(key, def)
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		e.fail("%s: must be an absolute http(s) URL, got %q", key, raw)
	}
	return raw
}
