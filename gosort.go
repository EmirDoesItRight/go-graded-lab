// Emir Zeki Sozer 241ADB171
// Resources used: RTU Concurrent Chunk Sorting lab instructions and starter files; ChatGPT (Codex), lab conversation excerpt: https://github.com/EmirDoesItRight/go-graded-lab/blob/main/AI-CITATION.md

package main

const (
	StudentName    = "EmirZeki"
	StudentSurname = "Sozer"
	StudentID      = "241ADB171"
)

// ChunkCount returns ceil(sqrt(n)), with a minimum of four chunks.
// AI (ChatGPT/Codex) prompt: complete the linked RTU lab. Drafted the exact integer square-root search.
func ChunkCount(n int) int {
	if n <= 16 {
		return 4
	}
	low, high := 5, n
	for low < high {
		mid := low + (high-low)/2
		// mid*mid >= n, expressed with division to avoid overflowing an int.
		if mid > (n-1)/mid {
			high = mid
		} else {
			low = mid + 1
		}
	}
	return low
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most one, and the larger chunks come first.
// AI (ChatGPT/Codex) prompt: complete the linked RTU lab. Drafted the quotient-and-remainder split.
func SplitChunks(nums []int, k int) [][]int {
	chunks := make([][]int, k)
	size, extra := len(nums)/k, len(nums)%k
	start := 0
	for i := range chunks {
		end := start + size
		if i < extra {
			end++
		}
		// Clamp the capacity to keep an append from overwriting the next chunk.
		chunks[i] = nums[start:end:end]
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into a new sorted slice.
// AI (ChatGPT/Codex) prompt: complete the linked RTU lab. Drafted the two-index merge.
func MergeTwo(a, b []int) []int {
	merged := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			merged = append(merged, a[i])
			i++
		} else {
			merged = append(merged, b[j])
			j++
		}
	}
	merged = append(merged, a[i:]...)
	return append(merged, b[j:]...)
}

// MergeAll merges any number of sorted chunks into one sorted slice.
// AI (ChatGPT/Codex) prompt: complete the linked RTU lab. Drafted the balanced merge of adjacent halves.
func MergeAll(chunks [][]int) []int {
	switch len(chunks) {
	case 0:
		return nil
	case 1:
		return append([]int(nil), chunks[0]...)
	default:
		mid := len(chunks) / 2
		return MergeTwo(MergeAll(chunks[:mid]), MergeAll(chunks[mid:]))
	}
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	// TODO
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
	// TODO
	return nil
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
	// TODO
	return nil, nil
}
