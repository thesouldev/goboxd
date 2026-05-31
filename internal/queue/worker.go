package queue

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/aditya-191005/goboxd/internal/metrics"
	"github.com/aditya-191005/goboxd/internal/models"
	"github.com/aditya-191005/goboxd/internal/sandbox"

	"github.com/rs/zerolog"
)

func StartWorker(
	id int,
	queue *Queue,
	logger zerolog.Logger,
) {

	logger.Info().
		Int("worker_id", id).
		Msg("worker started")

	for job := range queue.Jobs {

		start := time.Now()

		metrics.IncrementActiveWorkers()

		processJob(job, queue, logger)

		metrics.DecrementActiveWorkers()

		metrics.AddExecutionTime(
			time.Since(start).Milliseconds(),
		)
	}
}

func processJob(
	job models.Job,
	queue *Queue,
	logger zerolog.Logger,
) {

	result := models.JobResult{
		ID:     job.ID,
		Status: models.JobRunning,
	}

	queue.Store.Set(job.ID, result)

	metrics.IncrementLanguageJob(job.Request.Language)

	language, exists := queue.Registry[job.Request.Language]

	if !exists {

		result.Status = models.JobInternalError
		result.Error = "unsupported language"

		queue.Store.Set(job.ID, result)

		metrics.IncrementFailedJobs()
		metrics.IncrementStatus(string(models.JobInternalError))

		return
	}

	workspace, err := sandbox.CreateWorkspace()

	if err != nil {

		result.Status = models.JobInternalError
		result.Error = "failed to create workspace: " + err.Error()

		queue.Store.Set(job.ID, result)

		metrics.IncrementFailedJobs()
		metrics.IncrementStatus(string(models.JobInternalError))

		return
	}

	defer func() {
		sandbox.CleanupWorkspace(workspace)
	}()

	sourcePath, err := sandbox.WriteSourceFile(
		workspace,
		language.Filename,
		job.Request.Source,
	)
	_ = sourcePath

	if err != nil {

		result.Status = models.JobInternalError
		result.Error = "failed to write source file: " + err.Error()

		queue.Store.Set(job.ID, result)

		metrics.IncrementFailedJobs()
		metrics.IncrementStatus(string(models.JobInternalError))

		return
	}

	logger.Info().
		Str("workspace", workspace).
		Msg("workspace created")

	if files, readErr := os.ReadDir(workspace); readErr == nil {
		for _, file := range files {
			logger.Info().
				Str("file", file.Name()).
				Msg("verified file exists in workspace before container starts")
		}
	}

	langConfig := language

	if len(language.Compile) > 0 {

		compileCmd := make([]string, len(language.Compile))
		for i, arg := range language.Compile {
			val := arg
			if job.Request.SourceFilename != "" {
				val = strings.ReplaceAll(val, language.Filename, job.Request.SourceFilename)
			}
			if job.Request.ArtifactFilename != "" {
				val = strings.ReplaceAll(val, "program", job.Request.ArtifactFilename)
			}
			compileCmd[i] = val
		}

		if job.Request.Build != nil && len(job.Request.Build.Flags) > 0 {
			compileCmd = append(compileCmd, job.Request.Build.Flags...)
		}

		var compileLimits *models.Limits
		if job.Request.Build != nil {
			compileLimits = job.Request.Build.Limits
		}

		langConfig.Compile = compileCmd
		langConfig.Limits = compileLimits

		startCompile := time.Now()
		compileResult := sandbox.CompileContainerized(
			langConfig,
			workspace,
		)
		compileTime := time.Since(startCompile).Milliseconds()
		metrics.AddCompileTime(compileTime)

		if compileResult.ExitCode != 0 {

			result.Status = models.JobBuildFailed
			result.ExitCode = compileResult.ExitCode
			result.Stderr = compileResult.Stderr
			result.Stdout = compileResult.Stdout
			result.Error = "compilation failed"

			queue.Store.Set(job.ID, result)

			metrics.IncrementFailedJobs()
			metrics.IncrementStatus(string(models.JobBuildFailed))

			return
		}

		// Apply execution permissions to the compiled binary!
		artifactFilename := job.Request.ArtifactFilename
		if artifactFilename == "" {
			artifactFilename = "program"
		}
		binaryPath := filepath.Join(workspace, artifactFilename)
		_ = os.Chmod(binaryPath, 0755)
		if info, err := os.Stat(binaryPath); err == nil {
			logger.Info().Str("binary", binaryPath).Str("mode", info.Mode().String()).Msg("compiled artifact permissions")
		}
	}

	allPassed := true
	var finalStatus models.JobStatus = models.JobAccepted

	runCmd := make([]string, len(language.Run))
	for i, arg := range language.Run {
		val := arg
		if job.Request.SourceFilename != "" {
			val = strings.ReplaceAll(val, language.Filename, job.Request.SourceFilename)
		}
		if job.Request.ArtifactFilename != "" {
			val = strings.ReplaceAll(val, "program", job.Request.ArtifactFilename)
		}
		runCmd[i] = val
	}

	if job.Request.Run != nil && len(job.Request.Run.Flags) > 0 {
		runCmd = append(runCmd, job.Request.Run.Flags...)
	}

	var runLimits *models.Limits
	if job.Request.Run != nil {
		runLimits = job.Request.Run.Limits
	}

	langConfig.Run = runCmd
	langConfig.Limits = runLimits

	for index, test := range job.Request.Tests {

		execResult := sandbox.ExecuteContainerized(
			langConfig,
			workspace,
			test.Stdin,
		)

		testStatus := models.JobAccepted
		testPassed := true

		if execResult.ExitCode == -1 || strings.Contains(execResult.Error, "timed out") || strings.Contains(execResult.Error, "deadline exceeded") {
			testStatus = models.JobTimeExceeded
			testPassed = false
		} else if execResult.ExitCode == -2 || strings.Contains(execResult.Error, "output limit exceeded") {
			testStatus = models.JobRuntimeError
			testPassed = false
			execResult.Error = "output limit exceeded"
		} else if execResult.ExitCode != 0 {
			testStatus = models.JobRuntimeError
			testPassed = false
		} else {
			expectedStr := strings.TrimSpace(test.ExpectedStdout)
			actualStr := strings.TrimSpace(execResult.Stdout)
			if expectedStr != actualStr {
				testStatus = models.JobWrongOutput
				testPassed = false
			}
		}

		testResult := models.TestCaseResult{
			TestIndex: index,
			Passed:    testPassed,
			Status:    testStatus,
			Expected:  strings.TrimSpace(test.ExpectedStdout),
			Actual:    strings.TrimSpace(execResult.Stdout),
			Stderr:    execResult.Stderr,
			Error:     execResult.Error,
			ExitCode:  execResult.ExitCode,
			TimeMS:    execResult.TimeMS,
		}

		if !testPassed {
			allPassed = false
			finalStatus = testStatus
			result.Error = execResult.Error
		}

		result.TestCases = append(
			result.TestCases,
			testResult,
		)

		result.Stdout = execResult.Stdout
		result.Stderr = execResult.Stderr
		result.ExitCode = execResult.ExitCode
		result.Result = execResult

		if !allPassed {
			break
		}
	}

	result.Passed = allPassed
	result.Status = finalStatus

	if allPassed {
		metrics.IncrementCompletedJobs()
	} else {
		metrics.IncrementFailedJobs()
	}

	metrics.IncrementStatus(string(finalStatus))

	queue.Store.Set(job.ID, result)

	logger.Info().
		Str("job_id", job.ID).
		Bool("passed", allPassed).
		Str("status", string(finalStatus)).
		Msg("job completed")
}
