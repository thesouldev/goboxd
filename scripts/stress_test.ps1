$jobs = @()

for ($i = 0; $i -lt 25; $i++) {

    $body = @{
        language = "py3"
        source = "print('stress test')"
        tests = @(
            @{
                stdin = ""
                expected_stdout = "stress test"
            }
        )
    } | ConvertTo-Json -Depth 10

    $job = Start-Job -ScriptBlock {

        param($body)

        Invoke-RestMethod `
            -Uri "http://localhost:8080/run" `
            -Method POST `
            -ContentType "application/json" `
            -Body $body

    } -ArgumentList $body

    $jobs += $job
}

Write-Host "Waiting for jobs..."

$results = $jobs | Wait-Job | Receive-Job

$results