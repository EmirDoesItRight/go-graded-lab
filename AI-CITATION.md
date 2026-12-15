# AI citation for the Go graded lab

## Lab conversation excerpt

**Tool** · ChatGPT (Codex), 15 December 2026

**Student request (excerpt)** · “do also this i opened github for you repostiry must be public”

The request referred to the RTU E-studiju assignment **Go Graded Lab: Concurrent Chunk Sorting in Go**. Its instructions supplied the function signatures, required behaviors, file header, `sync.WaitGroup` example, and parsing approach. The starter ZIP supplied the original project and public tests.

**Codex response (excerpt)** · “The lab requires seven functions, an AI citation, and a link to the final GitHub commit. I’ll use your name and student ID in the required `gosort.go` header and keep the public AI citation limited to this lab.”

## How AI was used

Codex drafted the implementation in `gosort.go` from the assignment and checked it against the starter tests. The comments above each implemented function identify the assistance received. The prompt was the request quoted above together with the linked lab instructions.

- `ChunkCount` finds the ceiling of the square root using integer comparisons, avoiding overflow at the largest `int` values.
- `SplitChunks` divides the input into balanced consecutive views. `MergeTwo` walks the two sorted inputs, and `MergeAll` combines adjacent halves to keep merging efficient for large inputs.
- `SortChunks` starts one goroutine for each chunk and waits for every call to finish. `ConcurrentSort` copies the input first because the chunks share the backing array they came from.
- `ParseNumbers` trims each line and keeps its original index for reporting the first invalid integer.
