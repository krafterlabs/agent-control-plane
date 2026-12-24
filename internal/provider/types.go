package provider

import (
	"acp/internal/config"
	"context"
)

type Spec struct {
	Model, Effort, Access, Prompt, Primer, Session string
	Resume                                         bool
}

type CanaryResult struct {
	Adapter   string
	Installed bool
	Version   string
	Missing   []string
}

type CLIVersion struct {
	Name      string
	Binary    string
	Version   string
	Installed bool
}

type Runner func(ctx context.Context, name string, args ...string) (string, error)

type resolved struct {
	prov     config.Provider
	prof     config.Profile
	model    string
	modelErr string
}
