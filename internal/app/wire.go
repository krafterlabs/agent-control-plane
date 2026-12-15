//go:build wireinject

package app

import (
	"context"

	"github.com/google/wire"
)

func initApp(ctx context.Context, env Env, opt Options) (*App, func(), error) {
	wire.Build(
		ResolvePaths, ProvideRules, ProvideHost, ProvideStore,
		ProvideScheduler, ProvideSessions, NewApp,
	)
	return nil, nil, nil
}
