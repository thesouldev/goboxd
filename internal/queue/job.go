package queue

import (
        "github.com/BriefJarl/goboxd-sandbox/internal/runner"
        "github.com/BriefJarl/goboxd-sandbox/internal/sandbox"
)

type Job struct {
        ID string

        Language string
        Workspace *sandbox.Workspace
        Tests []runner.TestCase

        Result chan []runner.TestResult
}
