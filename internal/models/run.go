package models

type RunRequest struct {
	Language         string       `json:"language"`
	Source           string       `json:"source"`
	SourceFilename   string       `json:"source_filename"`
	ArtifactFilename string       `json:"artifact_filename"`
	Build            *PhaseConfig `json:"build"`
	Run              *PhaseConfig `json:"run"`
	Tests            []TestCase   `json:"tests"`
}

type PhaseConfig struct {
	Limits *Limits  `json:"limits"`
	Flags  []string `json:"flags"`
}

type Limits struct {
	WallTimeS    int `json:"wall_time_s"`
	MemoryKB     int `json:"memory_kb"`
	MaxProcesses int `json:"max_processes"`
}

type TestCase struct {
	Stdin          string `json:"stdin"`
	ExpectedStdout string `json:"expected_stdout"`
}
