// Copyright (c) ViveSound, LLC.
// All rights reserved.

package commands_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/lithammer/dedent"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/durationpb"

	"vivesound.com/sdk/go/cmd/vive-ctl/internal/commands"
	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
	"vivesound.com/sdk/go/internal/vsmock"
	"vivesound.com/sdk/go/internal/vsrpc"
)

var testCaptions = []*vsrpc.VsCaption{
	{
		DeviceUid: "di:a3f2c:1b8e4:00000:7e91b",
		Timecode:  durationpb.New(5 * time.Second),
		Speaker:   "Alice",
		IsPartial: false,
		Text:      "Hello world",
	},
	{
		DeviceUid: "di:7b904:2c5f1:00000:c5d38",
		Timecode:  durationpb.New(10 * time.Second),
		Speaker:   "Bob",
		IsPartial: true,
		Text:      "How are you",
	},
}

type CaptionReceiveSuite struct {
	suite.Suite
	server *vsmock.MockServer
	buf    *bytes.Buffer
}

func TestCaptionReceive(t *testing.T) {
	suite.Run(t, new(CaptionReceiveSuite))
}

func (s *CaptionReceiveSuite) SetupSuite() {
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
		ListDevices(mock.Anything, &vsrpc.VsListDevicesRequest{
			SessionToken: "test-token",
		}).
		Return(testListDevicesResponse, nil).
		Maybe()
}

func (s *CaptionReceiveSuite) SetupTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *CaptionReceiveSuite) TearDownTest() {
	console.RestoreOutput()
}

func (s *CaptionReceiveSuite) SetupSubTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *CaptionReceiveSuite) TearDownSubTest() {
	console.RestoreOutput()
}

func (s *CaptionReceiveSuite) runWithCaptions(
	subcommand string, captions []*vsrpc.VsCaption, args ...string,
) {
	s.server.Engine.EXPECT().
		SubscribeCaptions(mock.Anything, mock.Anything).
		Return(&vsrpc.VsSubscription{SubscriptionToken: "sub-token"}, nil).
		Once()
	s.server.Engine.EXPECT().
		ReceiveCaptions(mock.Anything, mock.Anything).
		RunAndReturn(func(
			_ *vsrpc.VsReceiveCaptionsRequest,
			stream grpc.ServerStreamingServer[vsrpc.VsCaption],
		) error {
			for _, c := range captions {
				if err := stream.Send(c); err != nil {
					return err
				}
			}
			return nil
		}).
		Once()

	s.server.Engine.EXPECT().
		UnsubscribeCaptions(mock.Anything, mock.Anything).
		Return(&vsrpc.VsEmpty{}, nil).
		Maybe()

	commands.Execute(commands.Config{
		Argv: append([]string{"-A", s.server.Address, "caption", subcommand}, args...),
	})
}

func (s *CaptionReceiveSuite) TestLong() {
	s.runWithCaptions("receive", testCaptions, "--long")
	s.Equal(dedent.Dedent(`
		* Timecode:  00:00:05
		  Device:    di:a3f2c:1b8e4:00000:7e91b (Built-in Microphone)
		  Speaker:   Alice
		  Partial:   false
		  Text:      Hello world

		* Timecode:  00:00:10
		  Device:    di:7b904:2c5f1:00000:c5d38 (Headset Microphone)
		  Speaker:   Bob
		  Partial:   true
		  Text:      How are you

	`)[1:], s.buf.String())
}

func (s *CaptionReceiveSuite) TestShort() {
	s.runWithCaptions("receive", testCaptions)
	s.Equal(dedent.Dedent(`
		[00:00:05] Alice: Hello world
		[00:00:10] Bob: How are you [...]
	`)[1:], s.buf.String())
}

func (s *CaptionReceiveSuite) TestAliasRecv() {
	s.runWithCaptions("recv", testCaptions)
	s.Equal(dedent.Dedent(`
		[00:00:05] Alice: Hello world
		[00:00:10] Bob: How are you [...]
	`)[1:], s.buf.String())
}

func (s *CaptionReceiveSuite) TestAliasR() {
	s.runWithCaptions("r", testCaptions)
	s.Equal(dedent.Dedent(`
		[00:00:05] Alice: Hello world
		[00:00:10] Bob: How are you [...]
	`)[1:], s.buf.String())
}

func (s *CaptionReceiveSuite) TestJSON() {
	s.runWithCaptions("receive", testCaptions, "--json")
	s.Equal(dedent.Dedent(`
		{"device_uid":"di:a3f2c:1b8e4:00000:7e91b","timecode":5000000000,"speaker":"Alice","is_partial":false,"text":"Hello world"}
		{"device_uid":"di:7b904:2c5f1:00000:c5d38","timecode":10000000000,"speaker":"Bob","is_partial":true,"text":"How are you"}
	`)[1:], s.buf.String())
}

func (s *CaptionReceiveSuite) TestJSONParse() {
	s.runWithCaptions("receive", testCaptions, "--json")

	lines := strings.Split(strings.TrimRight(s.buf.String(), "\n"), "\n")
	s.Require().Len(lines, 2)

	var got0, got1 map[string]any
	s.Require().NoError(json.Unmarshal([]byte(lines[0]), &got0))
	s.Require().NoError(json.Unmarshal([]byte(lines[1]), &got1))

	s.Equal(map[string]any{
		"device_uid": "di:a3f2c:1b8e4:00000:7e91b",
		"timecode":   float64(5_000_000_000),
		"speaker":    "Alice",
		"is_partial": false,
		"text":       "Hello world",
	}, got0)
	s.Equal(map[string]any{
		"device_uid": "di:7b904:2c5f1:00000:c5d38",
		"timecode":   float64(10_000_000_000),
		"speaker":    "Bob",
		"is_partial": true,
		"text":       "How are you",
	}, got1)
}

func (s *CaptionReceiveSuite) TestFilterDevice() {
	s.runWithCaptions("receive", testCaptions, "--long", "--device", "di:a3f2c:1b8e4:00000:7e91b")
	s.Equal(dedent.Dedent(`
		* Timecode:  00:00:05
		  Device:    di:a3f2c:1b8e4:00000:7e91b (Built-in Microphone)
		  Speaker:   Alice
		  Partial:   false
		  Text:      Hello world

	`)[1:], s.buf.String())
}

// TestLive verifies that each caption is written to output as soon as it is
// received from the server, without buffering the entire stream first.
func (s *CaptionReceiveSuite) TestLive() {
	pr, pw := io.Pipe()
	console.RedirectOutput(pw)
	defer console.RestoreOutput()

	captionCh := make(chan *vsrpc.VsCaption)

	s.server.Engine.EXPECT().
		SubscribeCaptions(mock.Anything, mock.Anything).
		Return(&vsrpc.VsSubscription{SubscriptionToken: "sub-token"}, nil).
		Once()
	s.server.Engine.EXPECT().
		ReceiveCaptions(mock.Anything, mock.Anything).
		RunAndReturn(func(
			_ *vsrpc.VsReceiveCaptionsRequest,
			stream grpc.ServerStreamingServer[vsrpc.VsCaption],
		) error {
			for c := range captionCh {
				if err := stream.Send(c); err != nil {
					return err
				}
			}
			return nil
		}).
		Once()

	s.server.Engine.EXPECT().
		UnsubscribeCaptions(mock.Anything, mock.Anything).
		Return(&vsrpc.VsEmpty{}, nil).
		Maybe()

	done := make(chan struct{})
	go func() {
		defer close(done)
		commands.Execute(commands.Config{
			Argv: []string{"-A", s.server.Address, "caption", "receive"},
		})
		_ = pw.Close()
	}()

	scanner := bufio.NewScanner(pr)

	captionCh <- testCaptions[0]
	s.Require().True(scanner.Scan())
	s.Equal("[00:00:05] Alice: Hello world", scanner.Text())

	captionCh <- testCaptions[1]
	s.Require().True(scanner.Scan())
	s.Equal("[00:00:10] Bob: How are you [...]", scanner.Text())

	close(captionCh)
	<-done
	_ = pr.Close()
}
