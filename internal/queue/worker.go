package queue

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/Wastedyouth225/Task_Processing_Service/internal/model"
)

func Worker(ctx context.Context, taskQueue <-chan model.Task, wg *sync.WaitGroup, id int) {
	defer wg.Done()
	for {
		select {
		case <-ctx.Done():
			log.Printf("Worker %d stopped", id)
			return
		case task, ok := <-taskQueue:
			if !ok {
				return
			}
			processTask(task, id)
		}
	}
}

func processTask(task model.Task, workerID int) {
	log.Printf("[Worker %d] Processing task %s (%s)", workerID, task.ID, task.Type)
	time.Sleep(2 * time.Second)

	if task.Type == "fail" {
		log.Printf("[Worker %d] Task %s FAILED", workerID, task.ID)
		return
	}

	log.Printf("[Worker %d] Task %s DONE", workerID, task.ID)
}
