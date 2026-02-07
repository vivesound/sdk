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
	"google.golang.org/protobuf/types/known/timestamppb"

	"vivesound.com/sdk/go/cmd/vive-ctl/internal/commands"
	"vivesound.com/sdk/go/cmd/vive-ctl/internal/console"
	"vivesound.com/sdk/go/internal/vsmock"
	"vivesound.com/sdk/go/internal/vsrpc"
)

var testReceiveEvents = []*vsrpc.VsEvent{
	{
		Timestamp: timestamppb.New(time.Unix(1000, 0).UTC()),
		EventCode: vsrpc.VsEventCode_VS_EVENT_RUN_MODE_CHANGED,
	},
	{
		Timestamp: timestamppb.New(time.Unix(2000, 0).UTC()),
		EventCode: vsrpc.VsEventCode_VS_EVENT_LICENSE_STATE_CHANGED,
	},
	{
		Timestamp: timestamppb.New(time.Unix(3000, 0).UTC()),
		EventCode: vsrpc.VsEventCode_VS_EVENT_PLUGIN_LIST_CHANGED,
	},
	{
		Timestamp: timestamppb.New(time.Unix(4000, 0).UTC()),
		EventCode: vsrpc.VsEventCode_VS_EVENT_DEVICE_LIST_CHANGED,
	},
}

type EventReceiveSuite struct {
	suite.Suite
	server *vsmock.MockServer
	buf    *bytes.Buffer
}

func TestEventReceive(t *testing.T) {
	suite.Run(t, new(EventReceiveSuite))
}

func (s *EventReceiveSuite) SetupSuite() {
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

func (s *EventReceiveSuite) SetupTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *EventReceiveSuite) TearDownTest() {
	console.RestoreOutput()
}

func (s *EventReceiveSuite) SetupSubTest() {
	s.buf = &bytes.Buffer{}
	console.RedirectOutput(s.buf)
}

func (s *EventReceiveSuite) TearDownSubTest() {
	console.RestoreOutput()
}

func (s *EventReceiveSuite) runWithEvents(events []*vsrpc.VsEvent, args ...string) {
	s.server.Engine.EXPECT().
		SubscribeEvents(mock.Anything, mock.Anything).
		Return(&vsrpc.VsSubscription{SubscriptionToken: "sub-token"}, nil).
		Once()
	s.server.Engine.EXPECT().
		ReceiveEvents(mock.Anything, mock.Anything).
		RunAndReturn(func(
			_ *vsrpc.VsReceiveEventsRequest,
			stream grpc.ServerStreamingServer[vsrpc.VsEvent],
		) error {
			for _, event := range events {
				if err := stream.Send(event); err != nil {
					return err
				}
			}
			return nil
		}).
		Once()

	s.server.Engine.EXPECT().
		UnsubscribeEvents(mock.Anything, mock.Anything).
		Return(&vsrpc.VsEmpty{}, nil).
		Maybe()

	commands.Execute(commands.Config{
		Argv: append([]string{"-A", s.server.Address, "event", "receive"}, args...),
	})
}

func (s *EventReceiveSuite) TestLong() {
	s.runWithEvents(testReceiveEvents, "--long")
	s.Equal(dedent.Dedent(`
		* Code:  RunModeChanged
		  Time:  1970-01-01 00:16:40.000

		* Code:  LicenseStateChanged
		  Time:  1970-01-01 00:33:20.000

		* Code:  PluginListChanged
		  Time:  1970-01-01 00:50:00.000

		* Code:  DeviceListChanged
		  Time:  1970-01-01 01:06:40.000

	`)[1:], s.buf.String())
}

func (s *EventReceiveSuite) TestShort() {
	s.runWithEvents(testReceiveEvents)
	s.Equal(dedent.Dedent(`
		[1970-01-01 00:16:40.000] RunModeChanged
		[1970-01-01 00:33:20.000] LicenseStateChanged
		[1970-01-01 00:50:00.000] PluginListChanged
		[1970-01-01 01:06:40.000] DeviceListChanged
	`)[1:], s.buf.String())
}

func (s *EventReceiveSuite) TestJSON() {
	s.runWithEvents(testReceiveEvents, "--json")
	s.Equal(dedent.Dedent(`
		{"time":"1970-01-01T00:16:40Z","code":"run_mode_changed"}
		{"time":"1970-01-01T00:33:20Z","code":"license_state_changed"}
		{"time":"1970-01-01T00:50:00Z","code":"plugin_list_changed"}
		{"time":"1970-01-01T01:06:40Z","code":"device_list_changed"}
	`)[1:], s.buf.String())
}

func (s *EventReceiveSuite) TestJSONParse() {
	s.runWithEvents(testReceiveEvents, "--json")

	lines := strings.Split(strings.TrimRight(s.buf.String(), "\n"), "\n")
	s.Require().Len(lines, 4)

	var got0, got1, got2, got3 map[string]any
	s.Require().NoError(json.Unmarshal([]byte(lines[0]), &got0))
	s.Require().NoError(json.Unmarshal([]byte(lines[1]), &got1))
	s.Require().NoError(json.Unmarshal([]byte(lines[2]), &got2))
	s.Require().NoError(json.Unmarshal([]byte(lines[3]), &got3))

	s.Equal(map[string]any{
		"time": "1970-01-01T00:16:40Z",
		"code": "run_mode_changed",
	}, got0)
	s.Equal(map[string]any{
		"time": "1970-01-01T00:33:20Z",
		"code": "license_state_changed",
	}, got1)
	s.Equal(map[string]any{
		"time": "1970-01-01T00:50:00Z",
		"code": "plugin_list_changed",
	}, got2)
	s.Equal(map[string]any{
		"time": "1970-01-01T01:06:40Z",
		"code": "device_list_changed",
	}, got3)
}

// TestLive verifies that each event is written to output as soon as it is
// received from the server, without buffering the entire stream first.
func (s *EventReceiveSuite) TestLive() {
	pr, pw := io.Pipe()
	console.RedirectOutput(pw)
	defer console.RestoreOutput()

	eventCh := make(chan *vsrpc.VsEvent)

	s.server.Engine.EXPECT().
		SubscribeEvents(mock.Anything, mock.Anything).
		Return(&vsrpc.VsSubscription{SubscriptionToken: "sub-token"}, nil).
		Once()
	s.server.Engine.EXPECT().
		ReceiveEvents(mock.Anything, mock.Anything).
		RunAndReturn(func(
			_ *vsrpc.VsReceiveEventsRequest,
			stream grpc.ServerStreamingServer[vsrpc.VsEvent],
		) error {
			for event := range eventCh {
				if err := stream.Send(event); err != nil {
					return err
				}
			}
			return nil
		}).
		Once()

	s.server.Engine.EXPECT().
		UnsubscribeEvents(mock.Anything, mock.Anything).
		Return(&vsrpc.VsEmpty{}, nil).
		Maybe()

	done := make(chan struct{})
	go func() {
		defer close(done)
		commands.Execute(commands.Config{
			Argv: []string{"-A", s.server.Address, "event", "receive"},
		})
		_ = pw.Close()
	}()

	scanner := bufio.NewScanner(pr)

	eventCh <- testReceiveEvents[0]
	s.Require().True(scanner.Scan())
	s.Equal("[1970-01-01 00:16:40.000] RunModeChanged", scanner.Text())

	eventCh <- testReceiveEvents[1]
	s.Require().True(scanner.Scan())
	s.Equal("[1970-01-01 00:33:20.000] LicenseStateChanged", scanner.Text())

	close(eventCh)
	<-done
	_ = pr.Close()
}
