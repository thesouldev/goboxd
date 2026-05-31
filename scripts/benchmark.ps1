param(
    [int]$Concurrency = 25,
    [string]$Language = "py3"
)

Write-Host "`n==================================================" -ForegroundColor Cyan
Write-Host "         GOBOXD LOAD-TEST & BENCHMARK" -ForegroundColor Cyan
Write-Host "==================================================" -ForegroundColor Cyan
Write-Host "Target Concurrency : $Concurrency jobs" -ForegroundColor Yellow
Write-Host "Language           : $Language" -ForegroundColor Yellow
Write-Host "Submitting jobs concurrently..." -ForegroundColor Gray

# Define execution templates
$source = "import time; print('benchmark success')"
if ($Language -eq "node") {
    $source = "console.log('benchmark success')"
} elseif ($Language -eq "cpp") {
    $source = "#include <iostream>`nint main() { std::cout << ""benchmark success"" << std::endl; return 0; }"
}

$body = @{
    language = $Language
    source = $source
    tests = @(
        @{
            stdin = ""
            expected_stdout = "benchmark success"
        }
    )
} | ConvertTo-Json -Depth 10 -Compress

$startTime = [DateTime]::UtcNow
$jobs = @()

for ($i = 0; $i -lt $Concurrency; $i++) {
    $job = Start-Job -ScriptBlock {
        param($body)
        
        $start = [DateTime]::UtcNow
        $submit = Invoke-RestMethod `
            -Uri "http://localhost:8080/run" `
            -Method POST `
            -ContentType "application/json" `
            -Body $body
        
        $jobId = $submit.job_id
        
        # Poll job
        $finished = $false
        $pollCount = 0
        while (-not $finished -and $pollCount -lt 150) {
            Start-Sleep -Milliseconds 100
            $pollCount++
            $result = Invoke-RestMethod -Uri "http://localhost:8080/jobs/$jobId" -Method GET
            if ($result.status -ne "queued" -and $result.status -ne "running") {
                $finished = $true
                $end = [DateTime]::UtcNow
                $elapsed = ($end - $start).TotalMilliseconds
                
                return [PSCustomObject]@{
                    JobId    = $jobId
                    Status   = $result.status
                    Passed   = $result.passed
                    Duration = $elapsed
                }
            }
        }
        return [PSCustomObject]@{
            JobId    = $jobId
            Status   = "timeout"
            Passed   = $false
            Duration = 15000
        }
    } -ArgumentList $body
    
    $jobs += $job
}

Write-Host "Waiting for all jobs to complete..." -ForegroundColor Gray
$results = $jobs | Wait-Job | Receive-Job

$endTime = [DateTime]::UtcNow
$totalWallTime = ($endTime - $startTime).TotalSeconds

# Calculate stats
$durations = $results | ForEach-Object { $_.Duration } | Sort-Object
$successJobs = $results | Where-Object { $_.Status -eq "accepted" }
$failedJobs = $results | Where-Object { $_.Status -ne "accepted" }

if ($durations.Count -gt 0) {
    $min = $durations[0]
    $max = $durations[-1]
    
    # Calculate Averages
    $sum = 0
    $durations | ForEach-Object { $sum += $_ }
    $avg = $sum / $durations.Count
    
    # Percentiles
    $p50Index = [Math]::Min($durations.Count - 1, [Math]::Floor($durations.Count * 0.50))
    $p95Index = [Math]::Min($durations.Count - 1, [Math]::Floor($durations.Count * 0.95))
    $p99Index = [Math]::Min($durations.Count - 1, [Math]::Floor($durations.Count * 0.99))
    
    $p50 = $durations[$p50Index]
    $p95 = $durations[$p95Index]
    $p99 = $durations[$p99Index]
} else {
    $min = $max = $avg = $p50 = $p95 = $p99 = 0
}

$throughput = $Concurrency / $totalWallTime

Write-Host "`n==================================================" -ForegroundColor Cyan
Write-Host "                 BENCHMARK RESULTS" -ForegroundColor Cyan
Write-Host "==================================================" -ForegroundColor Cyan
Write-Host ("Total Wall Time   : {0:F2} seconds" -f $totalWallTime) -ForegroundColor Yellow
Write-Host ("Throughput        : {0:F2} jobs/sec" -f $throughput) -ForegroundColor Green
Write-Host ("Successful Jobs   : {0} / {1} ({2:F1}%)" -f $successJobs.Count, $Concurrency, (($successJobs.Count / $Concurrency) * 100)) -ForegroundColor Green
if ($failedJobs.Count -gt 0) {
    Write-Host ("Failed Jobs       : {0} / {1}" -f $failedJobs.Count, $Concurrency) -ForegroundColor Red
}
Write-Host "--------------------------------------------------"
Write-Host "Turnaround Latencies (Milliseconds):"
Write-Host ("  Min Latency     : {0:F1} ms" -f $min)
Write-Host ("  Avg Latency     : {0:F1} ms" -f $avg)
Write-Host ("  Max Latency     : {0:F1} ms" -f $max)
Write-Host ("  p50 (Median)    : {0:F1} ms" -f $p50) -ForegroundColor Green
Write-Host ("  p95 Latency     : {0:F1} ms" -f $p95) -ForegroundColor Yellow
Write-Host ("  p99 Latency     : {0:F1} ms" -f $p99) -ForegroundColor Red
Write-Host "==================================================`n"
