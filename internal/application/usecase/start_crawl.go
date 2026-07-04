package usecase

import (
	"context"
	"fmt"

	"github.com/booltools/booltools-seo-crawler/internal/application/dto"
	"github.com/booltools/booltools-seo-crawler/internal/domain/entity"
	"github.com/booltools/booltools-seo-crawler/internal/domain/repository"
	"github.com/booltools/booltools-seo-crawler/internal/infrastructure/queue"
)

type StartCrawlUseCase struct {
	crawlJobRepo repository.CrawlJobRepository
	workerPool   *queue.WorkerPool
}

func NewStartCrawlUseCase(
	crawlJobRepo repository.CrawlJobRepository,
	workerPool *queue.WorkerPool,
) *StartCrawlUseCase {
	return &StartCrawlUseCase{
		crawlJobRepo: crawlJobRepo,
		workerPool:   workerPool,
	}
}

func (uc *StartCrawlUseCase) Execute(ctx context.Context, request dto.CrawlRequest) (*dto.CrawlResponse, error) {
	if err := request.Validate(); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	job, err := entity.NewCrawlJob(entity.CrawlJobOptions{
		Domain:         request.Domain,
		MaxPages:       request.MaxPages,
		SelectedRules:  request.SelectedRules,
		ExcludeURLs:    request.ExcludeURLs,
		OnlyURLs:       request.OnlyURLs,
		ExcludeNoindex: request.ExcludeNoindex,
		URLMapper:      request.URLMapper,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create crawl job: %w", err)
	}

	if err := uc.crawlJobRepo.Create(ctx, job); err != nil {
		return nil, fmt.Errorf("failed to save crawl job: %w", err)
	}

	uc.workerPool.Enqueue(job)

	return &dto.CrawlResponse{
		ID:           job.ID,
		Domain:       job.Domain,
		Status:       string(job.Status),
		MaxPages:     job.MaxPages,
		PagesCrawled: job.PagesCrawled,
		IssuesFound:  job.IssuesFound,
		CreatedAt:    job.CreatedAt,
	}, nil
}
