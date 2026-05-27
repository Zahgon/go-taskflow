package utils

import (
	"testing"
	"time"
)

func UnsafeToString(b []byte) string { _ = "STUB: not implemented"; return "" }

func UnsafeToBytes(s string) []byte { _ = "STUB: not implemented"; return nil }

// NormalizeDuration normalize duration
func NormalizeDuration(d time.Duration) string { _ = "STUB: not implemented"; return "" }

func AssertPanics(t *testing.T, name string, f func()) { _ = "STUB: not implemented"; return }
