// Package register tells core what a note is.
package register

import (
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/jarrod-lowe/jmail-core/contract"
	"github.com/jarrod-lowe/jmail-core/typekit"

	"github.com/jarrod-lowe/jmail-note/internal/note"
)

// Handler is the code behind the register function.
type Handler struct {
	core     *typekit.Client
	manifest contract.Manifest
}

// New runs once per cold start. It tells core nothing yet, as that is for a run, which can fail and be tried again.
func New(ctx context.Context) (*Handler, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("load the AWS configuration: %w", err)
	}
	return with(os.Getenv("CORE_URL"), cfg)
}

func with(url string, cfg aws.Config) (*Handler, error) {
	manifest, err := note.Manifest()
	if err != nil {
		return nil, fmt.Errorf("read the manifest: %w", err)
	}
	core, err := typekit.New(url, note.Type, cfg)
	if err != nil {
		return nil, err
	}
	return &Handler{core: core, manifest: manifest}, nil
}
