package nfa

// Capture management utilities for the NFA engine.

// SaveCapture saves a position to a capture slot.
func SaveCapture(captures []int, slot int, pos int) {
	if slot >= 0 && slot < len(captures) {
		captures[slot] = pos
	}
}

// RestoreCapture restores a capture from a slot.
func RestoreCapture(captures []int, slot int) int {
	if slot >= 0 && slot < len(captures) {
		return captures[slot]
	}
	return -1
}

// CopyCaptures creates a copy of the captures array.
func CopyCaptures(src []int) []int {
	if src == nil {
		return nil
	}
	dst := make([]int, len(src))
	copy(dst, src)
	return dst
}

// ClearCaptures resets all captures to -1.
func ClearCaptures(captures []int) {
	for i := range captures {
		captures[i] = -1
	}
}

// GetCaptureText extracts the text for a capture group.
func GetCaptureText(input string, groupNum int, captures []int) string {
	startSlot := groupNum * 2
	endSlot := groupNum*2 + 1

	if startSlot >= len(captures) || endSlot >= len(captures) {
		return ""
	}

	start := captures[startSlot]
	end := captures[endSlot]

	if start < 0 || end < 0 || start > end || end > len(input) {
		return ""
	}

	return input[start:end]
}

// IsGroupCaptured checks if a group participated in the match.
func IsGroupCaptured(groupNum int, captures []int) bool {
	startSlot := groupNum * 2
	endSlot := groupNum*2 + 1

	if startSlot >= len(captures) || endSlot >= len(captures) {
		return false
	}

	return captures[startSlot] >= 0 && captures[endSlot] >= 0
}

// SaveGroupCapture saves both start and end for a group.
func SaveGroupCapture(captures []int, groupNum int, start int, end int) {
	startSlot := groupNum * 2
	endSlot := groupNum*2 + 1

	if startSlot < len(captures) && endSlot < len(captures) {
		captures[startSlot] = start
		captures[endSlot] = end
	}
}

// GetGroupCapture retrieves start and end positions for a group.
func GetGroupCapture(captures []int, groupNum int) (start int, end int) {
	startSlot := groupNum * 2
	endSlot := groupNum*2 + 1

	if startSlot >= len(captures) || endSlot >= len(captures) {
		return -1, -1
	}

	return captures[startSlot], captures[endSlot]
}

// ClearGroup resets a specific group's captures.
func ClearGroup(captures []int, groupNum int) {
	startSlot := groupNum * 2
	endSlot := groupNum*2 + 1

	if startSlot < len(captures) && endSlot < len(captures) {
		captures[startSlot] = -1
		captures[endSlot] = -1
	}
}

// CountCapturedGroups returns the number of groups that participated in the match.
func CountCapturedGroups(captures []int) int {
	count := 0
	for i := 0; i < len(captures); i += 2 {
		if i+1 < len(captures) && captures[i] >= 0 && captures[i+1] >= 0 {
			count++
		}
	}
	return count
}

// ValidateCaptures checks if captures are consistent.
//
// Returns true if all set captures have valid positions (start <= end).
func ValidateCaptures(captures []int, inputLen int) bool {
	for i := 0; i < len(captures); i += 2 {
		if i+1 >= len(captures) {
			break
		}

		start := captures[i]
		end := captures[i+1]

		// Both must be set or both unset
		if (start >= 0) != (end >= 0) {
			return false
		}

		// If set, validate positions
		if start >= 0 {
			if start < 0 || end < 0 || start > end || end > inputLen {
				return false
			}
		}
	}

	return true
}

// CompareCaptures returns true if two capture arrays are identical.
func CompareCaptures(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}

	return true
}

// MergeCaptures merges captures from source to destination.
//
// Only non-negative captures from src are copied to dst.
func MergeCaptures(dst, src []int) {
	minLen := len(dst)
	if len(src) < minLen {
		minLen = len(src)
	}

	for i := 0; i < minLen; i++ {
		if src[i] >= 0 {
			dst[i] = src[i]
		}
	}
}

// CaptureInfo provides information about a capture.
type CaptureInfo struct {
	GroupNum int
	Start    int
	End      int
	Length   int
	Set      bool
}

// GetCaptureInfo extracts information about a specific capture group.
func GetCaptureInfo(captures []int, groupNum int) CaptureInfo {
	start, end := GetGroupCapture(captures, groupNum)

	info := CaptureInfo{
		GroupNum: groupNum,
		Start:    start,
		End:      end,
		Set:      start >= 0 && end >= 0,
	}

	if info.Set {
		info.Length = end - start
	}

	return info
}

// GetAllCaptureInfo returns information about all captures.
func GetAllCaptureInfo(captures []int) []CaptureInfo {
	groupCount := len(captures) / 2
	result := make([]CaptureInfo, groupCount)

	for i := 0; i < groupCount; i++ {
		result[i] = GetCaptureInfo(captures, i)
	}

	return result
}
