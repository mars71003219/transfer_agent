package transfer

import (
	"container/heap"
	"os"
	"sync"
)

type Priority int

const (
	PriorityLow Priority = iota
	PriorityNormal
	PriorityHigh
	PriorityUrgent
)

type PriorityJob struct {
	Job      *TransferJob
	Priority Priority
	FileSize int64
	Index    int
}

type PriorityQueue struct {
	items []*PriorityJob
	mu    sync.RWMutex
}

func NewPriorityQueue() *PriorityQueue {
	pq := &PriorityQueue{
		items: make([]*PriorityJob, 0),
	}
	heap.Init(pq)
	return pq
}

func (pq *PriorityQueue) Len() int {
	return len(pq.items)
}

func (pq *PriorityQueue) Less(i, j int) bool {
	if pq.items[i].Priority != pq.items[j].Priority {
		return pq.items[i].Priority > pq.items[j].Priority
	}
	return pq.items[i].FileSize < pq.items[j].FileSize
}

func (pq *PriorityQueue) Swap(i, j int) {
	pq.items[i], pq.items[j] = pq.items[j], pq.items[i]
	pq.items[i].Index = i
	pq.items[j].Index = j
}

func (pq *PriorityQueue) Push(x interface{}) {
	item := x.(*PriorityJob)
	item.Index = len(pq.items)
	pq.items = append(pq.items, item)
}

func (pq *PriorityQueue) Pop() interface{} {
	old := pq.items
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.Index = -1
	pq.items = old[0 : n-1]
	return item
}

func (pq *PriorityQueue) Enqueue(job *TransferJob, priority Priority) {
	pq.mu.Lock()
	defer pq.mu.Unlock()

	fileInfo, err := os.Stat(job.LocalPath)
	var fileSize int64
	if err == nil {
		fileSize = fileInfo.Size()
	}

	priorityJob := &PriorityJob{
		Job:      job,
		Priority: priority,
		FileSize: fileSize,
	}

	heap.Push(pq, priorityJob)
}

func (pq *PriorityQueue) Dequeue() *TransferJob {
	pq.mu.Lock()
	defer pq.mu.Unlock()

	if pq.Len() == 0 {
		return nil
	}

	item := heap.Pop(pq).(*PriorityJob)
	return item.Job
}

func (pq *PriorityQueue) Size() int {
	pq.mu.RLock()
	defer pq.mu.RUnlock()
	return pq.Len()
}

func (pq *PriorityQueue) IsEmpty() bool {
	pq.mu.RLock()
	defer pq.mu.RUnlock()
	return pq.Len() == 0
}

func DeterminePriority(fileSize int64) Priority {
	sizeMB := fileSize / 1024 / 1024

	if sizeMB < 1 {
		return PriorityHigh
	} else if sizeMB < 100 {
		return PriorityNormal
	} else {
		return PriorityLow
	}
}
