// Ahmet Kamcici 241AEC014
// Resources used: Claude (Anthropic) AI - https://claude.ai/share/941c751c-3736-4f09-9122-a9c7ec0ef8e2; A Tour of Go (go.dev/tour)

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Ahmet"
	StudentSurname = "Kamcici"
	StudentID      = "241AEC014"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
//
// AI (Claude): prompt "help me write ChunkCount: ceil(sqrt(n)), never fewer than 4" Link: https://claude.ai/share/941c751c-3736-4f09-9122-a9c7ec0ef8e2
// Integer-only: the smallest k with k*k >= n, so there is no float rounding.
func ChunkCount(n int) int {
	k := 0
	for k*k < n {
		k++
	}
	if k < 4 {
		return 4
	}
	return k
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
//
// AI (Claude): prompt "help me write SplitChunks: sizes differ by at most 1, larger first" Link: https://claude.ai/share/941c751c-3736-4f09-9122-a9c7ec0ef8e2
// Every chunk gets n/k numbers; the first n%k chunks get one extra.
func SplitChunks(nums []int, k int) [][]int {
	n := len(nums)
	base := n / k
	extra := n % k
	chunks := make([][]int, k)
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < extra {
			size++
		}
		chunks[i] = nums[start : start+size]
		start += size
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
//
// AI (Claude): prompt "help me write MergeTwo with two indexes" Link: https://claude.ai/share/941c751c-3736-4f09-9122-a9c7ec0ef8e2
// i walks a, j walks b; the smaller front element is appended each time.
// a and b are only read, the result is a new slice.
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	result = append(result, a[i:]...)
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
//
// AI (Claude): prompt "help me write MergeAll using MergeTwo" Link: https://claude.ai/share/941c751c-3736-4f09-9122-a9c7ec0ef8e2
// Starts from an empty slice and merges the chunks into it one by one.
func MergeAll(chunks [][]int) []int {
	result := []int{}
	for _, c := range chunks {
		result = MergeTwo(result, c)
	}
	return result
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
//
// AI (Claude): prompt "how do I wait for several goroutines in Go" Link: https://claude.ai/share/941c751c-3736-4f09-9122-a9c7ec0ef8e2
// One goroutine per chunk; sync.WaitGroup waits for all of them.
// Each goroutine touches only its own chunk, so there is no data race.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, c := range chunks {
		wg.Add(1)
		go func(chunk []int) {
			defer wg.Done()
			sortFn(chunk)
		}(c)
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
//
// AI (Claude): prompt "help me write ConcurrentSort without changing nums" Link: https://claude.ai/share/941c751c-3736-4f09-9122-a9c7ec0ef8e2
// The chunks are sub-slices that are sorted in place, so nums is copied first.
func ConcurrentSort(nums []int) []int {
	data := make([]int, len(nums))
	copy(data, nums)
	chunks := SplitChunks(data, ChunkCount(len(data)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
//
// AI (Claude): prompt "help me write ParseNumbers with line numbers in errors" Link: https://claude.ai/share/941c751c-3736-4f09-9122-a9c7ec0ef8e2
// Line numbers count every line, blank lines included (i+1).
func ParseNumbers(text string) ([]int, error) {
	nums := []int{}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		v, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, v)
	}
	return nums, nil
}
