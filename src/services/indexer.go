package services

import (
	"database/sql"
	"fmt"
	"log/slog"
	"md-index/src/models"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

// IndexerConfig contains configuration for the indexer
type IndexerConfig struct {
	WorkerCount    int           `json:"worker_count"`
	BatchSize      int           `json:"batch_size"`
	MaxFileSize    int64         `json:"max_file_size"`   // Maximum file size to process (bytes)
	ProgressReport int           `json:"progress_report"` // Report progress every N files
	Timeout        time.Duration `json:"timeout"`         // Timeout for individual file operations
	ForceRebuild   bool          `json:"force_rebuild"`   // Rebuild index from scratch
	DryRun         bool          `json:"dry_run"`         // Don't make actual changes
}

// DefaultIndexerConfig returns default configuration
func DefaultIndexerConfig() *IndexerConfig {
	return &IndexerConfig{
		WorkerCount:    runtime.NumCPU(),
		BatchSize:      100,
		MaxFileSize:    10 * 1024 * 1024, // 10MB
		ProgressReport: 100,
		Timeout:        5 * time.Second,
		ForceRebuild:   false,
		DryRun:         false,
	}
}

// Indexer handles file system scanning and indexing
type Indexer struct {
	db           *sql.DB
	parser       *Parser
	fileRepo     *models.FileRepository
	metadataRepo *models.MetadataRepository
	config       *IndexerConfig
	logger       *slog.Logger
}

// NewIndexer creates a new Indexer instance
func NewIndexer(db *sql.DB, config *IndexerConfig, logger *slog.Logger) *Indexer {
	if config == nil {
		config = DefaultIndexerConfig()
	}
	if logger == nil {
		logger = slog.Default()
	}

	return &Indexer{
		db:           db,
		parser:       NewParser(),
		fileRepo:     models.NewFileRepository(db),
		metadataRepo: models.NewMetadataRepository(db),
		config:       config,
		logger:       logger,
	}
}

// IndexResult contains the results of an indexing operation
type IndexResult struct {
	StartTime            time.Time     `json:"start_time"`
	EndTime              time.Time     `json:"end_time"`
	Duration             time.Duration `json:"duration"`
	TotalFiles           int           `json:"total_files"`
	ProcessedFiles       int           `json:"processed_files"`
	FilesWithFrontmatter int           `json:"files_with_frontmatter"`
	SkippedFiles         int           `json:"skipped_files"`
	ErrorCount           int           `json:"error_count"`
	Errors               []string      `json:"errors,omitempty"`
}

// FileJob represents a file to be processed
type fileJob struct {
	Path         string
	IsUpdate     bool
	ExistingFile *models.File
}

// IndexDirectory recursively indexes all supported files in a directory
func (i *Indexer) IndexDirectory(rootPath string) (*IndexResult, error) {
	result := &IndexResult{
		StartTime: time.Now(),
	}

	// Validate directory path
	if _, err := os.Stat(rootPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("directory does not exist: %s", rootPath)
	}

	i.logger.Info("Starting directory indexing",
		"path", rootPath,
		"workers", i.config.WorkerCount,
		"dry_run", i.config.DryRun,
		"force_rebuild", i.config.ForceRebuild,
	)

	// Find all files to process
	files, err := i.findFiles(rootPath)
	if err != nil {
		return nil, fmt.Errorf("failed to find files: %w", err)
	}

	result.TotalFiles = len(files)
	i.logger.Info("Found files to process", "count", result.TotalFiles)

	if len(files) == 0 {
		result.EndTime = time.Now()
		result.Duration = result.EndTime.Sub(result.StartTime)
		return result, nil
	}

	// Create jobs for processing
	jobs, err := i.createJobs(files)
	if err != nil {
		return nil, fmt.Errorf("failed to create processing jobs: %w", err)
	}

	// Process files concurrently
	processResult := i.processFiles(jobs)

	// Merge results
	result.ProcessedFiles = processResult.ProcessedFiles
	result.FilesWithFrontmatter = processResult.FilesWithFrontmatter
	result.SkippedFiles = processResult.SkippedFiles
	result.ErrorCount = len(processResult.Errors)
	result.Errors = processResult.Errors
	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)

	i.logger.Info("Directory indexing completed",
		"total_files", result.TotalFiles,
		"processed", result.ProcessedFiles,
		"with_frontmatter", result.FilesWithFrontmatter,
		"skipped", result.SkippedFiles,
		"errors", result.ErrorCount,
		"duration", result.Duration,
	)

	return result, nil
}

// findFiles recursively finds all supported files in a directory
func (i *Indexer) findFiles(rootPath string) ([]string, error) {
	var files []string

	err := filepath.Walk(rootPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			i.logger.Warn("Error accessing path", "path", path, "error", err)
			return nil // Continue with other files
		}

		// Skip directories
		if info.IsDir() {
			return nil
		}

		// Skip files that are too large
		if i.config.MaxFileSize > 0 && info.Size() > i.config.MaxFileSize {
			i.logger.Debug("Skipping large file", "path", path, "size", info.Size())
			return nil
		}

		// Only process supported file types
		if !i.parser.IsFileSupported(path) {
			return nil
		}

		// Convert to absolute path
		absPath, err := filepath.Abs(path)
		if err != nil {
			i.logger.Warn("Failed to get absolute path", "path", path, "error", err)
			return nil
		}

		files = append(files, absPath)
		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("failed to walk directory: %w", err)
	}

	return files, nil
}

// createJobs creates processing jobs for files
func (i *Indexer) createJobs(filePaths []string) ([]*fileJob, error) {
	var jobs []*fileJob

	for _, path := range filePaths {
		job := &fileJob{Path: path}

		if !i.config.ForceRebuild {
			// Check if file already exists in database
			existingFile, err := i.fileRepo.GetByPath(path)
			if err != nil {
				return nil, fmt.Errorf("failed to check existing file %s: %w", path, err)
			}

			if existingFile != nil {
				// Check if file needs reindexing
				if !existingFile.NeedsReindexing() {
					i.logger.Debug("File up to date, skipping", "path", path)
					continue
				}
				job.IsUpdate = true
				job.ExistingFile = existingFile
			}
		}

		jobs = append(jobs, job)
	}

	return jobs, nil
}

// processFiles processes files concurrently
func (i *Indexer) processFiles(jobs []*fileJob) *IndexResult {
	result := &IndexResult{}

	// Create channels
	jobChan := make(chan *fileJob, i.config.BatchSize)
	resultChan := make(chan *fileProcessResult, len(jobs))

	// Start workers
	var wg sync.WaitGroup
	for w := 0; w < i.config.WorkerCount; w++ {
		wg.Add(1)
		go i.worker(jobChan, resultChan, &wg)
	}

	// Send jobs
	go func() {
		defer close(jobChan)
		for _, job := range jobs {
			jobChan <- job
		}
	}()

	// Wait for workers to complete
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect results
	var errors []string
	progressCount := 0

	for fileResult := range resultChan {
		result.ProcessedFiles++

		if fileResult.Error != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", fileResult.Path, fileResult.Error))
		} else {
			if fileResult.HasFrontmatter {
				result.FilesWithFrontmatter++
			}
		}

		// Report progress
		progressCount++
		if progressCount%i.config.ProgressReport == 0 {
			i.logger.Info("Processing progress",
				"completed", progressCount,
				"total", len(jobs),
				"with_frontmatter", result.FilesWithFrontmatter,
			)
		}
	}

	result.SkippedFiles = len(jobs) - result.ProcessedFiles
	result.Errors = errors

	return result
}

// fileProcessResult contains the result of processing a single file
type fileProcessResult struct {
	Path           string
	HasFrontmatter bool
	Error          error
}

// worker processes files from the job channel
func (i *Indexer) worker(jobs <-chan *fileJob, results chan<- *fileProcessResult, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		result := i.processFile(job)
		results <- result
	}
}

// processFile processes a single file
func (i *Indexer) processFile(job *fileJob) *fileProcessResult {
	result := &fileProcessResult{Path: job.Path}

	// Parse file for frontmatter
	parseResult := i.parser.ParseFile(job.Path)
	if parseResult.Error != nil {
		result.Error = fmt.Errorf("parse error: %w", parseResult.Error)
		return result
	}

	result.HasFrontmatter = parseResult.HasFrontmatter

	// Skip if no frontmatter and not updating existing record
	if !parseResult.HasFrontmatter && !job.IsUpdate {
		return result
	}

	if i.config.DryRun {
		i.logger.Debug("Dry run - would process file",
			"path", job.Path,
			"has_frontmatter", parseResult.HasFrontmatter,
			"metadata_keys", len(parseResult.Metadata),
		)
		return result
	}

	// Create or update file record
	file, err := models.NewFile(job.Path)
	if err != nil {
		result.Error = fmt.Errorf("failed to create file model: %w", err)
		return result
	}

	file.HasFrontmatter = parseResult.HasFrontmatter

	// Upsert file record
	if err := i.fileRepo.Upsert(file); err != nil {
		result.Error = fmt.Errorf("failed to save file record: %w", err)
		return result
	}

	// Update metadata if file has frontmatter
	if parseResult.HasFrontmatter && parseResult.Metadata != nil {
		// Clean metadata values
		cleanedMetadata := make(map[string]any)
		for key, value := range parseResult.Metadata {
			if cleaned := CleanMetadataValue(value); cleaned != nil {
				cleanedMetadata[key] = cleaned
			}
		}

		if len(cleanedMetadata) > 0 {
			if err := i.metadataRepo.UpsertForFile(file.ID, cleanedMetadata); err != nil {
				result.Error = fmt.Errorf("failed to save metadata: %w", err)
				return result
			}
		}
	}

	// Log at INFO level for verbose mode compatibility - this will show "Processed file" in verbose output
	i.logger.Info("Processed file",
		"path", job.Path,
		"has_frontmatter", parseResult.HasFrontmatter,
		"metadata_keys", len(parseResult.Metadata),
		"is_update", job.IsUpdate,
	)

	return result
}

// CleanupStaleRecords removes database records for files that no longer exist
func (i *Indexer) CleanupStaleRecords() (*CleanupResult, error) {
	result := &CleanupResult{StartTime: time.Now()}

	i.logger.Info("Starting cleanup of stale records")

	// Get all files from database
	files, err := i.fileRepo.List(10000, 0) // Get up to 10k files at a time
	if err != nil {
		return nil, fmt.Errorf("failed to get files from database: %w", err)
	}

	var staleFiles []string
	for _, file := range files {
		if file.IsStale() {
			staleFiles = append(staleFiles, file.Path)
			if !i.config.DryRun {
				if err := i.fileRepo.Delete(file.Path); err != nil {
					result.Errors = append(result.Errors, fmt.Sprintf("failed to delete %s: %v", file.Path, err))
				} else {
					result.DeletedFiles++
				}
			}
		}
	}

	result.StaleFiles = len(staleFiles)
	result.EndTime = time.Now()
	result.Duration = result.EndTime.Sub(result.StartTime)

	i.logger.Info("Cleanup completed",
		"stale_files", result.StaleFiles,
		"deleted", result.DeletedFiles,
		"errors", len(result.Errors),
		"duration", result.Duration,
	)

	return result, nil
}

// CleanupResult contains the results of a cleanup operation
type CleanupResult struct {
	StartTime    time.Time     `json:"start_time"`
	EndTime      time.Time     `json:"end_time"`
	Duration     time.Duration `json:"duration"`
	StaleFiles   int           `json:"stale_files"`
	DeletedFiles int           `json:"deleted_files"`
	Errors       []string      `json:"errors,omitempty"`
}
