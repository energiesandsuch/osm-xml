package main

import (
	"context"
	"dagger/osm-xml/internal/dagger"
)

const (
	RustVersion   = "1.96"
	AlpineVersion = "3.24"
)

type OsmXml struct{}

// Runs the pipeline
func (m *OsmXml) Run(
	ctx context.Context,
	// +defaultPath="/"
	source *dagger.Directory,
) error {
	r := rustBuilder()

	if err := r.Check(ctx, source); err != nil {
		return err
	}

	if err := r.Lint(ctx, source); err != nil {
		return err
	}

	if err := r.Test(ctx, source); err != nil {
		return err
	}

	return nil
}

func rustBuilder() *dagger.Rust {
	return dag.Rust(dagger.RustOpts{
		RustVersion:   RustVersion,
		AlpineVersion: AlpineVersion,
		//		Packages:      RustAlpinePackages,
	})
}
