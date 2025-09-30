package nfa

import (
	"time"

	"github.com/dshills/rxp/internal/engine"
)

// LimitChecker enforces execution limits to prevent resource exhaustion.
//
// This prevents ReDoS (Regular Expression Denial of Service) attacks by
// limiting backtracking depth, recursion depth, and execution time.
type LimitChecker struct {
	backtrackCount int
	recursionDepth int
	startTime      time.Time
	limits         engine.Limits
	enabled        bool
}

// NewLimitChecker creates a new limit checker with the given limits.
func NewLimitChecker(limits engine.Limits) *LimitChecker {
	// Apply defaults if limits are zero
	if limits.MaxBacktrackDepth == 0 {
		limits.MaxBacktrackDepth = 10000
	}
	if limits.MaxRecursionDepth == 0 {
		limits.MaxRecursionDepth = 100
	}

	return &LimitChecker{
		backtrackCount: 0,
		recursionDepth: 0,
		startTime:      time.Now(),
		limits:         limits,
		enabled:        true,
	}
}

// CheckBacktrack checks if backtracking is allowed and increments the counter.
//
// Returns an error if the backtrack limit is exceeded.
func (lc *LimitChecker) CheckBacktrack() error {
	if !lc.enabled {
		return nil
	}

	lc.backtrackCount++

	if lc.limits.MaxBacktrackDepth > 0 && lc.backtrackCount > lc.limits.MaxBacktrackDepth {
		return &engine.ExecutionError{
			Type:     engine.ErrorBacktrackLimit,
			Message:  "backtrack depth limit exceeded",
			Position: -1,
		}
	}

	return nil
}

// CheckRecursion checks if recursion is allowed.
//
// Returns an error if the recursion limit is exceeded.
func (lc *LimitChecker) CheckRecursion(depth int) error {
	if !lc.enabled {
		return nil
	}

	if lc.limits.MaxRecursionDepth > 0 && depth > lc.limits.MaxRecursionDepth {
		return &engine.ExecutionError{
			Type:     engine.ErrorRecursionLimit,
			Message:  "recursion depth limit exceeded",
			Position: -1,
		}
	}

	return nil
}

// CheckTimeout checks if execution time has exceeded the timeout.
//
// Returns an error if the timeout is exceeded.
func (lc *LimitChecker) CheckTimeout() error {
	if !lc.enabled || lc.limits.MatchTimeout == 0 {
		return nil
	}

	elapsed := time.Since(lc.startTime)
	if elapsed > lc.limits.MatchTimeout {
		return &engine.ExecutionError{
			Type:     engine.ErrorTimeout,
			Message:  "match timeout exceeded",
			Position: -1,
		}
	}

	return nil
}

// CheckMatchLength checks if the match length exceeds the limit.
//
// Returns an error if the match is too long.
func (lc *LimitChecker) CheckMatchLength(length int) error {
	if !lc.enabled || lc.limits.MaxMatchLength == 0 {
		return nil
	}

	if length > lc.limits.MaxMatchLength {
		return &engine.ExecutionError{
			Type:     engine.ErrorMatchTooLong,
			Message:  "match length limit exceeded",
			Position: -1,
		}
	}

	return nil
}

// CheckMemory checks if memory usage is within limits.
//
// This is a simplified check; a full implementation would track actual allocations.
func (lc *LimitChecker) CheckMemory(estimatedBytes int64) error {
	if !lc.enabled || lc.limits.MaxMemoryUsage == 0 {
		return nil
	}

	if estimatedBytes > lc.limits.MaxMemoryUsage {
		return &engine.ExecutionError{
			Type:     engine.ErrorMemoryLimit,
			Message:  "memory limit exceeded",
			Position: -1,
		}
	}

	return nil
}

// CheckAll performs all limit checks efficiently.
//
// This is called periodically during execution to check all limits.
// Returns an error if any limit is exceeded.
func (lc *LimitChecker) CheckAll(backtrackDepth, recursionDepth int) error {
	if !lc.enabled {
		return nil
	}

	// Check timeout (most expensive check, do it less frequently)
	if lc.backtrackCount%100 == 0 {
		if err := lc.CheckTimeout(); err != nil {
			return err
		}
	}

	// Check backtrack depth
	if lc.limits.MaxBacktrackDepth > 0 && backtrackDepth > lc.limits.MaxBacktrackDepth {
		return &engine.ExecutionError{
			Type:     engine.ErrorBacktrackLimit,
			Message:  "backtrack depth limit exceeded",
			Position: -1,
		}
	}

	// Check recursion depth
	if lc.limits.MaxRecursionDepth > 0 && recursionDepth > lc.limits.MaxRecursionDepth {
		return &engine.ExecutionError{
			Type:     engine.ErrorRecursionLimit,
			Message:  "recursion depth limit exceeded",
			Position: -1,
		}
	}

	return nil
}

// Reset resets the counters for a new match attempt.
func (lc *LimitChecker) Reset() {
	lc.backtrackCount = 0
	lc.recursionDepth = 0
	lc.startTime = time.Now()
}

// Disable temporarily disables limit checking.
//
// This can be used for testing or in trusted contexts.
func (lc *LimitChecker) Disable() {
	lc.enabled = false
}

// Enable re-enables limit checking.
func (lc *LimitChecker) Enable() {
	lc.enabled = true
}

// BacktrackCount returns the current backtrack count.
func (lc *LimitChecker) BacktrackCount() int {
	return lc.backtrackCount
}

// RecursionDepth returns the current recursion depth.
func (lc *LimitChecker) RecursionDepth() int {
	return lc.recursionDepth
}

// Elapsed returns the elapsed execution time.
func (lc *LimitChecker) Elapsed() time.Duration {
	return time.Since(lc.startTime)
}

// Stats returns execution statistics.
type Stats struct {
	BacktrackCount int
	RecursionDepth int
	Elapsed        time.Duration
}

// GetStats returns current execution statistics.
func (lc *LimitChecker) GetStats() Stats {
	return Stats{
		BacktrackCount: lc.backtrackCount,
		RecursionDepth: lc.recursionDepth,
		Elapsed:        time.Since(lc.startTime),
	}
}
