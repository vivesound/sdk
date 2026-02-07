// Copyright (c) ViveSound, LLC.
// All rights reserved.

package commands_test

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"

	"github.com/lithammer/dedent"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"vivesound.com/sdk/go/cmd/vive-ctl/internal/commands"
	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
	"vivesound.com/sdk/go/internal/vsmock"
	"vivesound.com/sdk/go/internal/vsrpc"
)

var (
	testLicenseIssueDate      = time.Unix(1700000000, 0).UTC()
	testLicenseActivationDate = time.Unix(1700100000, 0).UTC()
	testLicenseExpirationDate = time.Unix(1800000000, 0).UTC()
	testTrialExpirationDate   = time.Unix(1900000000, 0).UTC()
	testKeyIssueDate          = time.Unix(1710000000, 0).UTC()
	testKeyActivationDate     = time.Unix(1710100000, 0).UTC()
	testKeyExpirationDate     = time.Unix(1810000000, 0).UTC()
)

var testGetLicenseResponse = &vsrpc.VsLicenseState{
	ActivationType: vsrpc.VsActivationType_VS_ACTIVATION_KEY,
	Details: &vsrpc.VsLicenseState_FullActivation{
		FullActivation: &vsrpc.VsFullActivation{
			UsedActivations:      2,
			AvailableActivations: 5,
			IssueDate:            timestamppb.New(testLicenseIssueDate),
			ActivationDate:       timestamppb.New(testLicenseActivationDate),
			ExpirationDate:       timestamppb.New(testLicenseExpirationDate),
		},
	},
}

var testActivateTrialResponse = &vsrpc.VsLicenseState{
	ActivationType: vsrpc.VsActivationType_VS_ACTIVATION_TRIAL,
	Details: &vsrpc.VsLicenseState_TrialActivation{
		TrialActivation: &vsrpc.VsTrialActivation{
			ExpirationDate: timestamppb.New(testTrialExpirationDate),
		},
	},
}

var testActivateKeyResponse = &vsrpc.VsLicenseState{
	ActivationType: vsrpc.VsActivationType_VS_ACTIVATION_KEY,
	Details: &vsrpc.VsLicenseState_FullActivation{
		FullActivation: &vsrpc.VsFullActivation{
			UsedActivations:      1,
			AvailableActivations: 10,
			IssueDate:            timestamppb.New(testKeyIssueDate),
			ActivationDate:       timestamppb.New(testKeyActivationDate),
			ExpirationDate:       timestamppb.New(testKeyExpirationDate),
		},
	},
}

var testDeactivateLicenseResponse = &vsrpc.VsLicenseState{
	ActivationType: vsrpc.VsActivationType_VS_ACTIVATION_NONE,
	Details:        nil,
}

type LicenseSuite struct {
	suite.Suite
	server *vsmock.MockServer
	buf    *bytes.Buffer
}

func TestLicense(t *testing.T) {
	suite.Run(t, new(LicenseSuite))
}

func (s *LicenseSuite) SetupSuite() {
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

	s.server.Engine.EXPECT().
		GetLicense(mock.Anything, &vsrpc.VsGetLicenseRequest{
			SessionToken: "test-token",
		}).
		Return(testGetLicenseResponse, nil).
		Maybe()

	s.server.Engine.EXPECT().
		ActivateLicense(mock.Anything, &vsrpc.VsActivateLicenseRequest{
			SessionToken:   "test-token",
			ActivationType: vsrpc.VsActivationType_VS_ACTIVATION_TRIAL,
			Authentication: nil,
		}).
		Return(testActivateTrialResponse, nil).
		Maybe()

	s.server.Engine.EXPECT().
		ActivateLicense(mock.Anything, &vsrpc.VsActivateLicenseRequest{
			SessionToken:   "test-token",
			ActivationType: vsrpc.VsActivationType_VS_ACTIVATION_KEY,
			Authentication: &vsrpc.VsActivateLicenseRequest_LicenseKey{
				LicenseKey: "MY-LICENSE-KEY",
			},
		}).
		Return(testActivateKeyResponse, nil).
		Maybe()

	s.server.Engine.EXPECT().
		DeactivateLicense(mock.Anything, &vsrpc.VsDeactivateLicenseRequest{
			SessionToken: "test-token",
		}).
		Return(testDeactivateLicenseResponse, nil).
		Maybe()
}

func (s *LicenseSuite) SetupTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *LicenseSuite) TearDownTest() {
	console.RestoreOutput()
}

func (s *LicenseSuite) SetupSubTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *LicenseSuite) TearDownSubTest() {
	console.RestoreOutput()
}

func (s *LicenseSuite) run(args ...string) {
	commands.Execute(commands.Config{
		Argv: append([]string{"-A", s.server.Address, "license"}, args...),
	})
}

func (s *LicenseSuite) TestStatus() {
	s.Run("Text", func() {
		s.run("status")
		s.Equal(dedent.Dedent(`
			* Activation state:
			    Type:   Key
			    Usage:  2 used, 5 available

			* Activation times:
			    Issue:       Tue, 14 Nov 2023 22:13:20 +0000
			    Activation:  Thu, 16 Nov 2023 02:00:00 +0000
			    Expiration:  Fri, 15 Jan 2027 08:00:00 +0000
		`)[1:], s.buf.String())
	})

	s.Run("JSON", func() {
		s.run("status", "--json")
		s.Equal(dedent.Dedent(`
			{
			  "type": "key",
			  "full_activation": {
			    "used_activations": 2,
			    "available_activations": 5,
			    "issue_date": "2023-11-14T22:13:20Z",
			    "activation_date": "2023-11-16T02:00:00Z",
			    "expiration_date": "2027-01-15T08:00:00Z"
			  }
			}
		`)[1:], s.buf.String())
	})

	s.Run("JSONParse", func() {
		s.run("status", "--json")

		var got map[string]interface{}
		s.Require().NoError(json.Unmarshal([]byte(s.buf.String()), &got))

		expected := map[string]interface{}{
			"type": "key",
			"full_activation": map[string]interface{}{
				"used_activations":      float64(2),
				"available_activations": float64(5),
				"issue_date":            "2023-11-14T22:13:20Z",
				"activation_date":       "2023-11-16T02:00:00Z",
				"expiration_date":       "2027-01-15T08:00:00Z",
			},
		}
		s.Equal(expected, got)
	})
}

func (s *LicenseSuite) TestActivateTrial() {
	s.Run("Text", func() {
		s.run("activate", "--trial")
		s.Equal(dedent.Dedent(`
			* Activation state:
			    Type:   Trial

			* Activation times:
			    Expiration:  Sun, 17 Mar 2030 17:46:40 +0000
		`)[1:], s.buf.String())
	})

	s.Run("JSON", func() {
		s.run("activate", "--trial", "--json")
		s.Equal(dedent.Dedent(`
			{
			  "type": "trial",
			  "trial_activation": {
			    "expiration_date": "2030-03-17T17:46:40Z"
			  }
			}
		`)[1:], s.buf.String())
	})

	s.Run("JSONParse", func() {
		s.run("activate", "--trial", "--json")

		var got map[string]interface{}
		s.Require().NoError(json.Unmarshal([]byte(s.buf.String()), &got))

		expected := map[string]interface{}{
			"type": "trial",
			"trial_activation": map[string]interface{}{
				"expiration_date": "2030-03-17T17:46:40Z",
			},
		}
		s.Equal(expected, got)
	})
}

func (s *LicenseSuite) TestActivateKey() {
	s.Run("Text", func() {
		s.run("activate", "--key=MY-LICENSE-KEY")
		s.Equal(dedent.Dedent(`
			* Activation state:
			    Type:   Key
			    Usage:  1 used, 10 available

			* Activation times:
			    Issue:       Sat, 09 Mar 2024 16:00:00 +0000
			    Activation:  Sun, 10 Mar 2024 19:46:40 +0000
			    Expiration:  Tue, 11 May 2027 01:46:40 +0000
		`)[1:], s.buf.String())
	})

	s.Run("JSON", func() {
		s.run("activate", "--key=MY-LICENSE-KEY", "--json")
		s.Equal(dedent.Dedent(`
			{
			  "type": "key",
			  "full_activation": {
			    "used_activations": 1,
			    "available_activations": 10,
			    "issue_date": "2024-03-09T16:00:00Z",
			    "activation_date": "2024-03-10T19:46:40Z",
			    "expiration_date": "2027-05-11T01:46:40Z"
			  }
			}
		`)[1:], s.buf.String())
	})

	s.Run("JSONParse", func() {
		s.run("activate", "--key=MY-LICENSE-KEY", "--json")

		var got map[string]interface{}
		s.Require().NoError(json.Unmarshal([]byte(s.buf.String()), &got))

		expected := map[string]interface{}{
			"type": "key",
			"full_activation": map[string]interface{}{
				"used_activations":      float64(1),
				"available_activations": float64(10),
				"issue_date":            "2024-03-09T16:00:00Z",
				"activation_date":       "2024-03-10T19:46:40Z",
				"expiration_date":       "2027-05-11T01:46:40Z",
			},
		}
		s.Equal(expected, got)
	})
}

func (s *LicenseSuite) TestDeactivate() {
	s.Run("Text", func() {
		s.run("deactivate")
		s.Equal(dedent.Dedent(`
			* Activation state:
			    Type:   None
		`)[1:], s.buf.String())
	})

	s.Run("JSON", func() {
		s.run("deactivate", "--json")
		s.Equal(dedent.Dedent(`
			{
			  "type": "none"
			}
		`)[1:], s.buf.String())
	})

	s.Run("JSONParse", func() {
		s.run("deactivate", "--json")

		var got map[string]interface{}
		s.Require().NoError(json.Unmarshal([]byte(s.buf.String()), &got))

		expected := map[string]interface{}{
			"type": "none",
		}
		s.Equal(expected, got)
	})
}
