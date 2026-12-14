// KRISHNAPRIYA KIZHAKKOOTGOPALAKRISHNAN 241ADB174
// Resources used: ChatGPT (AI assistance with Go implementation, goroutines,
// WaitGroup, merging and parsing). Conversation link: ADD YOUR CHATGPT SHARE URL.

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
)

// Student details
const (
	StudentName    = "KRISHNAPRIYA"
	StudentSurname = "KIZHAKKOOTGOPALAKRISHNAN"
	StudentID      = "241ADB174"
)

// ChunkCount returns ceil(sqrt(n)), but never fewer than 4.
// AI (ChatGPT): prompt "Implement ceil square root with a minimum of four."
func ChunkCount(n int) int {
	if n <= 0 {
		return 4
	}

	count := int(math.Ceil(math.Sqrt(float64(n))))

	if count < 4 {
		return 4
	}

	return count
}

// SplitChunks divides nums into exactly k balanced chunks.
// Larger chunks come first.
// AI (ChatGPT): prompt "Split a slice into balanced chunks, larger first."
func SplitChunks(nums []int, k int) [][]int {
	if k <= 0 {
		return nil
	}

	chunks := make([][]int, k)
	baseSize := len(nums) / k
	extra := len(nums) % k
	start := 0

	for i := 0; i < k; i++ {
		size := baseSize

		if i < extra {
			size++
		}

		chunks[i] = make([]int, size)
		copy(chunks[i], nums[start:start+size])
		start += size
	}

	return chunks
}

// MergeTwo merges two sorted slices without modifying the inputs.
// AI (ChatGPT): prompt "Merge two sorted slices using two indexes."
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
	merged = append(merged, b[j:]...)

	return merged
}

// MergeAll merges any number of sorted chunks.
// AI (ChatGPT): prompt "Merge multiple sorted chunks using MergeTwo."
func MergeAll(chunks [][]int) []int {
	if len(chunks) == 0 {
		return []int{}
	}

	current := chunks

	for len(current) > 1 {
		next := make([][]int, (len(current)+1)/2)

		for i := 0; i < len(current); i += 2 {
			if i+1 < len(current) {
				next[i/2] = MergeTwo(current[i], current[i+1])
			} else {
				next[i/2] = current[i]
			}
		}

		current = next
	}

	return current[0]
}

// SortChunks sorts every chunk in a separate goroutine.
// AI (ChatGPT): prompt "Use goroutines and sync.WaitGroup to sort chunks concurrently."
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup

	for i := range chunks {
		wg.Add(1)

		go func(chunk []int) {
			defer wg.Done()
			sortFn(chunk)
		}(chunks[i])
	}

	wg.Wait()
}

// ConcurrentSort sorts nums without modifying the original slice.
// AI (ChatGPT): prompt "Combine chunking, concurrent sorting and merging."
func ConcurrentSort(nums []int) []int {
	chunks := SplitChunks(nums, ChunkCount(len(nums)))

	SortChunks(chunks, SortChunk)

	return MergeAll(chunks)
}

// ParseNumbers reads integers line by line and reports invalid line numbers.
// AI (ChatGPT): prompt "Parse integers with strconv.Atoi and report invalid line numbers."
func ParseNumbers(text string) ([]int, error) {
	lines := strings.Split(text, "\n")
	numbers := make([]int, 0, len(lines))

	for i, line := range lines {
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		number, err := strconv.Atoi(line)

		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}

		numbers = append(numbers, number)
	}

	return numbers, nil
}
