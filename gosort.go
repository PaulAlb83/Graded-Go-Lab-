// Paul ALberti 260ADB178
// Resources used: <every AI tool, website and book you used; details in comments where you used them>

package main

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// Fill in your details: plain ASCII, no spaces (for example "Anna", "Berzina", "221RDB123").
const (
	StudentName    = "Name"
	StudentSurname = "Surname"
	StudentID      = "StudentID"
)

// Do not import "sort" or "slices" in this file. Sorting of chunks is done by
// SortChunk (in given.go); merging is your own code.

// ChunkCount returns how many chunks n numbers are split into:
// ceil(sqrt(n)), but never fewer than 4.      
// i asked to claude : "What the firste step ? write me the skeleton" 
// I write the body                       (grade 4)
func ChunkCount(n int) int {
	func ChunkCount(n int) int {
	k := 1
	for k*k < n { // on cherche le plus petit k tel que k*k >= n
		k++
	}
	if k < 4 {
		return 4
	}
	return k
}
}

// SplitChunks splits nums into exactly k chunks, keeping the original order.
// Chunk sizes differ by at most 1, and the larger chunks come first.  (grade 5)
func SplitChunks(nums []int, k int) [][]int {
		chunks := make([][]int, 0, k)
	size := len(nums) / k  // taille de base
	extra := len(nums) % k // nombre de chunks qui ont 1 élément de plus
	start := 0
	for i := 0; i < k; i++ {
		end := start + size
		if i < extra { // les premiers chunks sont les plus grands
			end++
		}
		chunks = append(chunks, nums[start:end])
		start = end
	}
	return chunks
}

// MergeTwo merges two sorted slices into one new sorted slice.        (grade 6)
func MergeTwo(a, b []int) []int {
	result := make([]int, 0, len(a)+len(b)) // nouvelle slice, a et b ne changent pas
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] { // on prend toujours le plus petit élément de devant
			result = append(result, a[i])
			i++
		} else {
			result = append(result, b[j])
			j++
		}
	}
	result = append(result, a[i:]...) // il reste au plus une des deux listes
	result = append(result, b[j:]...)
	return result
}

// MergeAll merges any number of sorted chunks into one sorted slice.  (grade 7)
func MergeAll(chunks [][]int) []int {
result := []int{} // sans chunk, on renvoie une slice vide
	for _, chunk := range chunks {
		result = MergeTwo(result, chunk) // on fusionne les chunks un par un
	}
	return result
}

// SortChunks calls sortFn on every chunk, each in its own goroutine,
// and returns only after all of them have finished.                   (grade 8)
func SortChunks(chunks [][]int, sortFn func([]int)) {
	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1) // avant le "go" : une goroutine de plus à attendre
		go func(c []int) {
			defer wg.Done() // cette goroutine a fini
			sortFn(c)
		}(chunk)
	}
	wg.Wait() // bloque jusqu'à ce que toutes les goroutines aient fini
}

// ConcurrentSort returns a new sorted slice with the numbers from nums,
// using ChunkCount, SplitChunks, SortChunks (with SortChunk) and MergeAll.
// nums itself must not change.                                        (grade 9)
func ConcurrentSort(nums []int) []int {
copied := make([]int, len(nums))
	copy(copied, nums) // copie : sinon trier les sous-slices modifierait nums

	k := ChunkCount(len(copied))
	chunks := SplitChunks(copied, k)
	SortChunks(chunks, SortChunk) // SortChunk est dans given.go
	return MergeAll(chunks)
}

// ParseNumbers reads one integer per line from text. Blank lines are
// skipped. An invalid line returns an error that names its line number. (grade 10)
func ParseNumbers(text string) ([]int, error) {
nums := []int{}
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line) // enlève espaces, tabs et \r
		if line == "" {
			continue // ligne vide ignorée, mais elle compte dans la numérotation
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: invalid integer %q", i+1, line)
		}
		nums = append(nums, n)
	}
	return nums, nil
}