// Copyright (c) ViveSound, LLC.
// All rights reserved.

package commands_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/lithammer/dedent"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/durationpb"

	"vivesound.com/sdk/go/cmd/vive-ctl/internal/commands"
	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
	"vivesound.com/sdk/go/internal/vsmock"
	"vivesound.com/sdk/go/internal/vsrpc"
)

type CaptionConfigureSuite struct {
	suite.Suite
	server *vsmock.MockServer
	buf    *bytes.Buffer
}

func TestCaptionConfigure(t *testing.T) {
	suite.Run(t, new(CaptionConfigureSuite))
}

func (s *CaptionConfigureSuite) SetupSuite() {
	s.server = vsmock.StartServer(s.T())

	s.server.Engine.EXPECT().
		OpenSession(mock.Anything, mock.MatchedBy(func(req *vsrpc.VsOpenSessionRequest) bool {
			return req.GetOpenMode() == vsrpc.VsOpenMode_VS_OPEN_MODE_WAIT_USER
		})).
		Return(&vsrpc.VsSessionState{
			SessionToken:    "test-token",
			RenewalInterval: durationpb.New(time.Hour),
			ExpiresAt:       nil,
		}, nil).
		Maybe()

	s.server.Engine.EXPECT().
		CloseSession(mock.Anything, &vsrpc.VsCloseSessionRequest{
			SessionToken: "test-token",
		}).
		Return(&vsrpc.VsEmpty{}, nil).
		Maybe()
}

func (s *CaptionConfigureSuite) SetupTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *CaptionConfigureSuite) TearDownTest() {
	console.RestoreOutput()
}

func (s *CaptionConfigureSuite) runConfigure(
	response *vsrpc.VsCaptionsConfig, args ...string,
) {
	s.server.Engine.EXPECT().
		ConfigureCaptions(mock.Anything, mock.Anything).
		Return(response, nil).
		Once()

	commands.Execute(commands.Config{
		Argv: append([]string{"-A", s.server.Address, "caption", "configure"}, args...),
	})
}

func (s *CaptionConfigureSuite) TestBilled() {
	s.runConfigure(
		&vsrpc.VsCaptionsConfig{
			Provider: vsrpc.VsCaptionsProvider_VS_CAPTIONS_PROVIDER_BILLED,
			ByocAuth: nil,
		},
		"--provider", "billed",
	)
	s.Equal(dedent.Dedent(`
		Provider: billed
		BYOC:     (none)
	`)[1:], s.buf.String())
}

func (s *CaptionConfigureSuite) TestBilledJSON() {
	s.runConfigure(
		&vsrpc.VsCaptionsConfig{
			Provider: vsrpc.VsCaptionsProvider_VS_CAPTIONS_PROVIDER_BILLED,
			ByocAuth: nil,
		},
		"--provider", "billed", "--json",
	)
	s.Equal(dedent.Dedent(`
		{
		  "provider": "billed"
		}
	`)[1:], s.buf.String())
}

func (s *CaptionConfigureSuite) TestByoc() {
	s.runConfigure(
		&vsrpc.VsCaptionsConfig{
			Provider: vsrpc.VsCaptionsProvider_VS_CAPTIONS_PROVIDER_BYOC,
			ByocAuth: &vsrpc.VsCaptionsAuth{AwsAccessKey: "AKID", AwsSecretKey: "SECRET"},
		},
		"--provider", "byoc", "--aws-access-key", "AKID", "--aws-secret-key", "SECRET",
	)
	s.Equal(dedent.Dedent(`
		Provider: byoc
		BYOC:     configured
	`)[1:], s.buf.String())
}

func (s *CaptionConfigureSuite) TestByocNoSecretInOutput() {
	s.runConfigure(
		&vsrpc.VsCaptionsConfig{
			Provider: vsrpc.VsCaptionsProvider_VS_CAPTIONS_PROVIDER_BYOC,
			ByocAuth: &vsrpc.VsCaptionsAuth{AwsAccessKey: "AKID", AwsSecretKey: "SECRETVALUE"},
		},
		"--provider", "byoc", "--aws-access-key", "AKID", "--aws-secret-key", "SECRETVALUE",
	)
	s.Equal(dedent.Dedent(`
		Provider: byoc
		BYOC:     configured
	`)[1:], s.buf.String())
}

func (s *CaptionConfigureSuite) TestByocMissingAccessKey() {
	commands.Execute(commands.Config{
		Argv: []string{"-A", s.server.Address, "caption", "configure",
			"--provider", "byoc", "--aws-secret-key", "SECRET"},
	})
	s.Equal(dedent.Dedent(`
		ERRO --aws-access-key is required for byoc provider
	`)[1:], s.buf.String())
}

func (s *CaptionConfigureSuite) TestByocMissingSecretKey() {
	commands.Execute(commands.Config{
		Argv: []string{"-A", s.server.Address, "caption", "configure",
			"--provider", "byoc", "--aws-access-key", "AKID"},
	})
	s.Equal(dedent.Dedent(`
		ERRO --aws-secret-key is required for byoc provider
	`)[1:], s.buf.String())
}

func (s *CaptionConfigureSuite) TestBilledWithAWSKeys() {
	commands.Execute(commands.Config{
		Argv: []string{"-A", s.server.Address, "caption", "configure",
			"--provider", "billed", "--aws-access-key", "AKID", "--aws-secret-key", "SECRET"},
	})
	s.Equal(dedent.Dedent(`
		ERRO --aws-access-key cannot be used with billed provider
	`)[1:], s.buf.String())
}

func (s *CaptionConfigureSuite) TestInvalidProvider() {
	commands.Execute(commands.Config{
		Argv: []string{"-A", s.server.Address, "caption", "configure",
			"--provider", "unknown"},
	})
	s.Equal(dedent.Dedent(`
		ERRO invalid --provider "unknown": must be billed or byoc
	`)[1:], s.buf.String())
}

func (s *CaptionConfigureSuite) TestEmptyProvider() {
	commands.Execute(commands.Config{
		Argv: []string{"-A", s.server.Address, "caption", "configure"},
	})
	s.Equal(dedent.Dedent(`
		ERRO invalid --provider "": must be billed or byoc
	`)[1:], s.buf.String())
}

func (s *CaptionConfigureSuite) TestServerError() {
	s.server.Engine.EXPECT().
		ConfigureCaptions(mock.Anything, mock.Anything).
		Return(nil, status.Error(codes.InvalidArgument, "unsupported provider")).
		Once()

	commands.Execute(commands.Config{
		Argv: []string{"-A", s.server.Address, "caption", "configure", "--provider", "billed"},
	})
	s.Equal(dedent.Dedent(`
		ERRO ConfigureCaptions: invalid request
		failed to configure captions: rpc error: code = InvalidArgument desc = unsupported provider
	`)[1:], s.buf.String())
}
