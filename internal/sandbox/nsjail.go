package sandbox

import (
    "context"
    "os/exec"
    "time"
)

func ExecuteWithNSJail(
    workspace string,
    cmd string,
    args []string,
    timeout time.Duration,
) ExecutionResult {

    ctx, cancel := context.WithTimeout(
        context.Background(),
        timeout,
    )
    defer cancel()

    nsArgs := []string{
        "--quiet",

        "--time_limit",
        "5",

        "--cwd",
        workspace,

        "--rlimit_as",
        "536870912",

        "--rlimit_nproc",
        "64",

        "--",

        cmd,
    }

    nsArgs = append(nsArgs, args...)

    c := exec.CommandContext(
        ctx,
        "nsjail",
        nsArgs...,
    )

    output, err := c.CombinedOutput()

    return ExecutionResult{
        Stdout: string(output),
        Err: err,
    }
}
