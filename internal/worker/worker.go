package worker

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"path/filepath"
	"sync"
	"time"

	"go-crawl/internal/image"
	"go-crawl/internal/model"
	"go-crawl/internal/news"
	"go-crawl/internal/storage"

	"github.com/google/uuid"
)

type ImageJob struct {
	NewsID      uint64
	ThumbnailURL string
}

type Worker struct {
	repo      *news.Repository
	storage   storage.Storage
	downloader *image.Downloader
	processor *image.Processor
	bucket    string
	jobQueue  chan ImageJob
	wg        sync.WaitGroup
	ctx       context.Context
	cancel    context.CancelFunc
}

func NewWorker(repo *news.Repository, store storage.Storage, dl *image.Downloader, proc *image.Processor, bucket string, workerCount int) *Worker {
	ctx, cancel := context.WithCancel(context.Background())
	w := &Worker{
		repo:       repo,
		storage:    store,
		downloader: dl,
		processor:  proc,
		bucket:     bucket,
		jobQueue:   make(chan ImageJob, 100),
		ctx:        ctx,
		cancel:     cancel,
	}

	for i := 0; i < workerCount; i++ {
		w.wg.Add(1)
		go w.run(i)
	}

	return w
}

func (w *Worker) run(id int) {
	defer w.wg.Done()
	for {
		select {
		case <-w.ctx.Done():
			return
		case job, ok := <-w.jobQueue:
			if !ok {
				return
			}
			w.processJob(job)
		}
	}
}

func (w *Worker) processJob(job ImageJob) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	data, contentType, err := w.downloader.DownloadBytes(job.ThumbnailURL)
	if err != nil {
		log.Printf("[worker] download failed for news %d: %v", job.NewsID, err)
		w.repo.UpdateImageStatus(ctx, job.NewsID, model.ImageStatusFailed, "")
		return
	}

	resized, err := w.processor.Resize(data, contentType)
	if err != nil {
		log.Printf("[worker] resize failed for news %d: %v", job.NewsID, err)
		resized = data
	}

	key := fmt.Sprintf("news/%d/thumb.jpg", job.NewsID)
	contentType = "image/jpeg"

	err = w.storage.Upload(ctx, key, bytes.NewReader(resized), int64(len(resized)), contentType)
	if err != nil {
		log.Printf("[worker] upload failed for news %d: %v", job.NewsID, err)
		w.repo.UpdateImageStatus(ctx, job.NewsID, model.ImageStatusFailed, "")
		return
	}

	err = w.repo.UpdateImageStatus(ctx, job.NewsID, model.ImageStatusUploaded, key)
	if err != nil {
		log.Printf("[worker] DB update failed for news %d: %v", job.NewsID, err)
		return
	}

	log.Printf("[worker] successfully processed news %d, uploaded to %s", job.NewsID, key)
}

func (w *Worker) Enqueue(job ImageJob) {
	select {
	case w.jobQueue <- job:
	default:
		log.Printf("[worker] job queue full, dropping job for news %d", job.NewsID)
	}
}

func (w *Worker) Shutdown() {
	w.cancel()
	close(w.jobQueue)
	w.wg.Wait()
}

func (w *Worker) QueueSize() int {
	return len(w.jobQueue)
}

func GenerateKey(newsID uint64, originalFilename string) string {
	ext := filepath.Ext(originalFilename)
	if ext == "" {
		ext = ".jpg"
	}
	return fmt.Sprintf("news/%d/%s%s", newsID, uuid.New().String()[:8], ext)
}
