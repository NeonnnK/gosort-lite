// Kuzey Yildiz 251ADB230
// Resources used: AI: Claude Opus 5.5 (Anthropic) in the Claude Code desktop app, one session, no share link (Claude Code desktop session), transcript available on request; assignment text and starter files; Go docs pkg.go.dev (strconv, strings, sync)

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Kuzey"
	StudentSurname = "Yildiz"
	StudentID      = "251ADB230"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.                              (grade 4)
// AI (Claude Opus 5.5): prompt "write the code in gosort.go as the ORTUS assignment says; every AI usage must be cited" (translated from Turkish).
// Integer-only ceil(sqrt(n)) avoids float rounding.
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
// AI (Claude Opus 5.5): prompt "write the code in gosort.go as the ORTUS assignment says; every AI usage must be cited" (translated from Turkish).
// The first len%k chunks get one extra element.
func SplitChunks(nums []int, k int) [][]int {
	if k <= 0 {
		return nil
	}
	chunks := make([][]int, k)
	base, extra := len(nums)/k, len(nums)%k
	start := 0
	for i := 0; i < k; i++ {
		size := base
		if i < extra {
			size++
		}
		chunk := make([]int, size)
		copy(chunk, nums[start:start+size])
		chunks[i] = chunk
		start += size
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
// AI (Claude Opus 5.5): prompt "write the code in gosort.go as the ORTUS assignment says; every AI usage must be cited" (translated from Turkish).
// Classic two-pointer merge.
func MergeTwo(a, b []int) []int {
	if len(a)+len(b) == 0 {
		return nil
	}
	out := make([]int, 0, len(a)+len(b))
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			out = append(out, a[i])
			i++
		} else {
			out = append(out, b[j])
			j++
		}
	}
	out = append(out, a[i:]...)
	out = append(out, b[j:]...)
	return out
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
// AI (Claude Opus 5.5): prompt "write the code in gosort.go as the ORTUS assignment says; every AI usage must be cited" (translated from Turkish).
// Merges chunks pairwise, round by round.
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return nil
	}
	cur := chunks
	for len(cur) > 1 {
		next := make([][]int, 0, (len(cur)+1)/2)
		for i := 0; i < len(cur); i += 2 {
			if i+1 < len(cur) {
				next = append(next, MergeTwo(cur[i], cur[i+1]))
			} else {
				next = append(next, MergeTwo(cur[i], nil))
			}
		}
		cur = next
	}
	return MergeTwo(cur[0], nil)
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
// AI (Claude Opus 5.5): prompt "write the code in gosort.go as the ORTUS assignment says; every AI usage must be cited" (translated from Turkish).
// One goroutine per chunk, sync.WaitGroup to wait.
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, c := range chunks {
		wg.Add(1)
		go func(c []int) {
			defer wg.Done()
			sortFn(c)
		}(c)
	}
	wg.Wait()
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
// AI (Claude Opus 5.5): prompt "write the code in gosort.go as the ORTUS assignment says; every AI usage must be cited" (translated from Turkish).
// SplitChunks copies, so nums is never modified.
func ConcurrentSort(nums []int) []int {
	chunks := SplitChunks(nums, ChunkCount(len(nums)))
	SortChunks(chunks, SortChunk)
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
// AI (Claude Opus 5.5): prompt "write the code in gosort.go as the ORTUS assignment says; every AI usage must be cited" (translated from Turkish).
// TrimSpace also removes "\r" from Windows line endings.
func ParseNumbers(text string) ([]int, error) {
	var nums []int
	for i, line := range strings.Split(text, "\n") {
		s := strings.TrimSpace(line)
		if s == "" {
			continue
		}
		n, err := strconv.Atoi(s)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, s)
		}
		nums = append(nums, n)
	}
	return nums, nil
}
