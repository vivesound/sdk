// Copyright (c) ViveSound, LLC.
// All rights reserved.

package vsctl_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/anypb"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	"vivesound.com/sdk/go/internal/vsmock"
	"vivesound.com/sdk/go/internal/vsrpc"
	"vivesound.com/sdk/go/vsapi"
	"vivesound.com/sdk/go/vsctl"
)

var (
	testFullActivationIssueDate       = time.Unix(1700000000, 0).UTC()
	testFullActivationActivationDate  = time.Unix(1700100000, 0).UTC()
	testFullActivationExpirationDate  = time.Unix(1800000000, 0).UTC()
	testTrialActivationExpirationDate = time.Unix(1900000000, 0).UTC()
)

func unaryResponse[Req, Resp any](
	mockResultCh <-chan any, mockEnteredCh chan<- struct{}, ctx context.Context, req Req,
) (*Resp, error) {
	if mockEnteredCh != nil {
		close(mockEnteredCh)
	}
	select {
	case item, ok := <-mockResultCh:
		if !ok {
			<-ctx.Done()
			return nil, ctx.Err()
		}
		switch v := item.(type) {
		case error:
			return nil, v
		default:
			return v.(*Resp), nil
		}
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

type unaryRequest struct {
	name string

	setupEngineResponse func(
		server *vsmock.MockServer, mockResultCh <-chan any, mockEnteredCh chan<- struct{},
	)

	sendRequest     func(ctx context.Context, cl *vsctl.EngineClient) (any, error)
	rpcResponse     any
	decodedResponse any
}

var unaryCases = []unaryRequest{
	{
		name: "GetLicense",
		setupEngineResponse: func(
			server *vsmock.MockServer, mockResultCh <-chan any, mockEnteredCh chan<- struct{},
		) {
			server.Engine.EXPECT().
				GetLicense(mock.Anything, &vsrpc.VsGetLicenseRequest{
					SessionToken: "test-token",
				}).
				RunAndReturn(func(
					ctx context.Context, req *vsrpc.VsGetLicenseRequest,
				) (*vsrpc.VsLicenseState, error) {
					return unaryResponse[*vsrpc.VsGetLicenseRequest, vsrpc.VsLicenseState](
						mockResultCh, mockEnteredCh, ctx, req)
				}).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.GetLicense(ctx)
		},
		rpcResponse: &vsrpc.VsLicenseState{
			ActivationType: vsrpc.VsActivationType_VS_ACTIVATION_KEY,
			Details: &vsrpc.VsLicenseState_FullActivation{
				FullActivation: &vsrpc.VsFullActivation{
					UsedActivations:      3,
					AvailableActivations: 5,
					IssueDate:            timestamppb.New(testFullActivationIssueDate),
					ActivationDate:       timestamppb.New(testFullActivationActivationDate),
					ExpirationDate:       timestamppb.New(testFullActivationExpirationDate),
				},
			},
		},
		decodedResponse: &vsapi.LicenseState{
			Type: vsapi.ActivationKey,
			FullActivation: &vsapi.FullActivation{
				UsedActivations:      3,
				AvailableActivations: 5,
				IssueDate:            testFullActivationIssueDate,
				ActivationDate:       testFullActivationActivationDate,
				ExpirationDate:       testFullActivationExpirationDate,
			},
			TrialActivation: nil,
		},
	},
	{
		name: "ActivateTrial",
		setupEngineResponse: func(
			server *vsmock.MockServer, mockResultCh <-chan any, mockEnteredCh chan<- struct{},
		) {
			server.Engine.EXPECT().
				ActivateLicense(mock.Anything, &vsrpc.VsActivateLicenseRequest{
					SessionToken:   "test-token",
					ActivationType: vsrpc.VsActivationType_VS_ACTIVATION_TRIAL,
					Authentication: nil,
				}).
				RunAndReturn(func(
					ctx context.Context, req *vsrpc.VsActivateLicenseRequest,
				) (*vsrpc.VsLicenseState, error) {
					return unaryResponse[*vsrpc.VsActivateLicenseRequest, vsrpc.VsLicenseState](
						mockResultCh, mockEnteredCh, ctx, req)
				}).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.ActivateTrial(ctx)
		},
		rpcResponse: &vsrpc.VsLicenseState{
			ActivationType: vsrpc.VsActivationType_VS_ACTIVATION_TRIAL,
			Details: &vsrpc.VsLicenseState_TrialActivation{
				TrialActivation: &vsrpc.VsTrialActivation{
					ExpirationDate: timestamppb.New(testTrialActivationExpirationDate),
				},
			},
		},
		decodedResponse: &vsapi.LicenseState{
			Type:           vsapi.ActivationTrial,
			FullActivation: nil,
			TrialActivation: &vsapi.TrialActivation{
				ExpirationDate: testTrialActivationExpirationDate,
			},
		},
	},
	{
		name: "ActivateWithKey",
		setupEngineResponse: func(
			server *vsmock.MockServer, mockResultCh <-chan any, mockEnteredCh chan<- struct{},
		) {
			server.Engine.EXPECT().
				ActivateLicense(mock.Anything, &vsrpc.VsActivateLicenseRequest{
					SessionToken:   "test-token",
					ActivationType: vsrpc.VsActivationType_VS_ACTIVATION_KEY,
					Authentication: &vsrpc.VsActivateLicenseRequest_LicenseKey{
						LicenseKey: "test-key",
					},
				}).
				RunAndReturn(func(
					ctx context.Context, req *vsrpc.VsActivateLicenseRequest,
				) (*vsrpc.VsLicenseState, error) {
					return unaryResponse[*vsrpc.VsActivateLicenseRequest, vsrpc.VsLicenseState](
						mockResultCh, mockEnteredCh, ctx, req)
				}).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.ActivateWithKey(ctx, "test-key")
		},
		rpcResponse: &vsrpc.VsLicenseState{
			ActivationType: vsrpc.VsActivationType_VS_ACTIVATION_KEY,
			Details: &vsrpc.VsLicenseState_FullActivation{
				FullActivation: &vsrpc.VsFullActivation{
					UsedActivations:      1,
					AvailableActivations: 10,
					IssueDate:            timestamppb.New(testFullActivationIssueDate),
					ActivationDate:       timestamppb.New(testFullActivationActivationDate),
					ExpirationDate:       timestamppb.New(testFullActivationExpirationDate),
				},
			},
		},
		decodedResponse: &vsapi.LicenseState{
			Type: vsapi.ActivationKey,
			FullActivation: &vsapi.FullActivation{
				UsedActivations:      1,
				AvailableActivations: 10,
				IssueDate:            testFullActivationIssueDate,
				ActivationDate:       testFullActivationActivationDate,
				ExpirationDate:       testFullActivationExpirationDate,
			},
			TrialActivation: nil,
		},
	},
	{
		name: "ActivateWithCreds",
		setupEngineResponse: func(
			server *vsmock.MockServer, mockResultCh <-chan any, mockEnteredCh chan<- struct{},
		) {
			server.Engine.EXPECT().
				ActivateLicense(mock.Anything, &vsrpc.VsActivateLicenseRequest{
					SessionToken:   "test-token",
					ActivationType: vsrpc.VsActivationType_VS_ACTIVATION_CREDS,
					Authentication: &vsrpc.VsActivateLicenseRequest_Credentials{
						Credentials: &vsrpc.VsCredentials{
							Email:    "test@example.com",
							Password: "password",
						},
					},
				}).
				RunAndReturn(func(
					ctx context.Context, req *vsrpc.VsActivateLicenseRequest,
				) (*vsrpc.VsLicenseState, error) {
					return unaryResponse[*vsrpc.VsActivateLicenseRequest, vsrpc.VsLicenseState](
						mockResultCh, mockEnteredCh, ctx, req)
				}).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.ActivateWithCreds(ctx, "test@example.com", "password")
		},
		rpcResponse: &vsrpc.VsLicenseState{
			ActivationType: vsrpc.VsActivationType_VS_ACTIVATION_CREDS,
			Details: &vsrpc.VsLicenseState_FullActivation{
				FullActivation: &vsrpc.VsFullActivation{
					UsedActivations:      2,
					AvailableActivations: 8,
					IssueDate:            timestamppb.New(testFullActivationIssueDate),
					ActivationDate:       timestamppb.New(testFullActivationActivationDate),
					ExpirationDate:       timestamppb.New(testFullActivationExpirationDate),
				},
			},
		},
		decodedResponse: &vsapi.LicenseState{
			Type: vsapi.ActivationCreds,
			FullActivation: &vsapi.FullActivation{
				UsedActivations:      2,
				AvailableActivations: 8,
				IssueDate:            testFullActivationIssueDate,
				ActivationDate:       testFullActivationActivationDate,
				ExpirationDate:       testFullActivationExpirationDate,
			},
			TrialActivation: nil,
		},
	},
	{
		name: "DeactivateLicense",
		setupEngineResponse: func(
			server *vsmock.MockServer, mockResultCh <-chan any, mockEnteredCh chan<- struct{},
		) {
			server.Engine.EXPECT().
				DeactivateLicense(mock.Anything, &vsrpc.VsDeactivateLicenseRequest{
					SessionToken: "test-token",
				}).
				RunAndReturn(func(
					ctx context.Context, req *vsrpc.VsDeactivateLicenseRequest,
				) (*vsrpc.VsLicenseState, error) {
					return unaryResponse[*vsrpc.VsDeactivateLicenseRequest, vsrpc.VsLicenseState](
						mockResultCh, mockEnteredCh, ctx, req)
				}).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.DeactivateLicense(ctx)
		},
		rpcResponse: &vsrpc.VsLicenseState{
			ActivationType: vsrpc.VsActivationType_VS_ACTIVATION_NONE,
			Details:        nil,
		},
		decodedResponse: &vsapi.LicenseState{
			Type:            vsapi.ActivationNone,
			FullActivation:  nil,
			TrialActivation: nil,
		},
	},
	{
		name: "GetRunMode",
		setupEngineResponse: func(
			server *vsmock.MockServer, mockResultCh <-chan any, mockEnteredCh chan<- struct{},
		) {
			server.Engine.EXPECT().
				GetRunMode(mock.Anything, &vsrpc.VsGetModeRequest{
					SessionToken: "test-token",
				}).
				RunAndReturn(func(
					ctx context.Context, req *vsrpc.VsGetModeRequest,
				) (*vsrpc.VsRunMode, error) {
					return unaryResponse[*vsrpc.VsGetModeRequest, vsrpc.VsRunMode](
						mockResultCh, mockEnteredCh, ctx, req)
				}).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.GetRunMode(ctx)
		},
		rpcResponse: &vsrpc.VsRunMode{
			InputProcessing:  &vsrpc.VsProcessingMode{Enabled: true},
			OutputProcessing: &vsrpc.VsProcessingMode{Enabled: false},
		},
		decodedResponse: &vsapi.RunMode{
			InputProcessing:  vsapi.ProcessingMode{Enabled: true},
			OutputProcessing: vsapi.ProcessingMode{Enabled: false},
		},
	},
	{
		name: "SetRunMode",
		setupEngineResponse: func(
			server *vsmock.MockServer, mockResultCh <-chan any, mockEnteredCh chan<- struct{},
		) {
			server.Engine.EXPECT().
				SetRunMode(mock.Anything, &vsrpc.VsSetModeRequest{
					SessionToken:     "test-token",
					InputProcessing:  &vsrpc.VsProcessingMode{Enabled: true},
					OutputProcessing: &vsrpc.VsProcessingMode{Enabled: false},
				}).
				RunAndReturn(func(
					ctx context.Context, req *vsrpc.VsSetModeRequest,
				) (*vsrpc.VsRunMode, error) {
					return unaryResponse[*vsrpc.VsSetModeRequest, vsrpc.VsRunMode](
						mockResultCh, mockEnteredCh, ctx, req)
				}).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.SetRunMode(ctx,
				&vsapi.ProcessingMode{Enabled: true},
				&vsapi.ProcessingMode{Enabled: false},
			)
		},
		rpcResponse: &vsrpc.VsRunMode{
			InputProcessing:  &vsrpc.VsProcessingMode{Enabled: true},
			OutputProcessing: &vsrpc.VsProcessingMode{Enabled: false},
		},
		decodedResponse: &vsapi.RunMode{
			InputProcessing:  vsapi.ProcessingMode{Enabled: true},
			OutputProcessing: vsapi.ProcessingMode{Enabled: false},
		},
	},
	{
		name: "QueryFlow",
		setupEngineResponse: func(
			server *vsmock.MockServer, mockResultCh <-chan any, mockEnteredCh chan<- struct{},
		) {
			server.Engine.EXPECT().
				QueryFlow(mock.Anything, &vsrpc.VsQueryFlowRequest{
					SessionToken: "test-token",
					FlowSelector: &vsrpc.VsFlowSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_INPUT,
					},
				}).
				RunAndReturn(func(
					ctx context.Context, req *vsrpc.VsQueryFlowRequest,
				) (*vsrpc.VsFlowConfig, error) {
					return unaryResponse[*vsrpc.VsQueryFlowRequest, vsrpc.VsFlowConfig](
						mockResultCh, mockEnteredCh, ctx, req)
				}).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.QueryFlow(ctx, vsapi.FlowSelector{
				Scope:     vsapi.FlowScopeDefault,
				Direction: vsapi.FlowDirectionInput,
			})
		},
		rpcResponse: &vsrpc.VsFlowConfig{
			Route: &vsrpc.VsRoute{DeviceUid: "mic1"},
			EffectChain: []*vsrpc.VsEffectConfig{
				{
					EffectKey: 1,
					Effect: &vsrpc.VsEffectConfig_NoiseReduction{
						NoiseReduction: &vsrpc.VsNoiseReductionEffect{
							Mode: vsrpc.VsNoiseReductionMode_VS_NOISE_REDUCTION_RNN,
						},
					},
				},
			},
		},
		decodedResponse: &vsapi.FlowConfig{
			Route: &vsapi.Route{DeviceUID: "mic1"},
			EffectChain: []vsapi.EffectConfig{
				{
					EffectKey:        1,
					Gain:             nil,
					Equalizer:        nil,
					NoiseReduction:   &vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionRNN},
					RangeCompression: nil,
					Captioning:       nil,
					Plugin:           nil,
				},
			},
		},
	},
	{
		name: "ConfigureFlow",
		setupEngineResponse: func(
			server *vsmock.MockServer, mockResultCh <-chan any, mockEnteredCh chan<- struct{},
		) {
			server.Engine.EXPECT().
				ConfigureFlow(mock.Anything, &vsrpc.VsConfigureFlowRequest{
					SessionToken: "test-token",
					FlowSelector: &vsrpc.VsFlowSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_OUTPUT,
					},
					FlowConfig: &vsrpc.VsFlowConfig{
						Route: &vsrpc.VsRoute{DeviceUid: "spk1"},
						EffectChain: []*vsrpc.VsEffectConfig{
							{
								EffectKey: 2,
								Effect: &vsrpc.VsEffectConfig_Gain{
									Gain: &vsrpc.VsGainEffect{
										ChannelGains: []float64{1.0, 0.8},
									},
								},
							},
						},
					},
				}).
				RunAndReturn(func(
					ctx context.Context, req *vsrpc.VsConfigureFlowRequest,
				) (*vsrpc.VsFlowConfig, error) {
					return unaryResponse[*vsrpc.VsConfigureFlowRequest, vsrpc.VsFlowConfig](
						mockResultCh, mockEnteredCh, ctx, req)
				}).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.ConfigureFlow(ctx,
				vsapi.FlowSelector{
					Scope:     vsapi.FlowScopeDefault,
					Direction: vsapi.FlowDirectionOutput,
				},
				vsapi.FlowConfig{
					Route: &vsapi.Route{DeviceUID: "spk1"},
					EffectChain: []vsapi.EffectConfig{
						{
							EffectKey:        2,
							Gain:             &vsapi.GainEffect{ChannelGains: []float64{1.0, 0.8}},
							Equalizer:        nil,
							NoiseReduction:   nil,
							RangeCompression: nil,
							Captioning:       nil,
							Plugin:           nil,
						},
					},
				},
			)
		},
		rpcResponse: &vsrpc.VsFlowConfig{
			Route: &vsrpc.VsRoute{DeviceUid: "spk1"},
			EffectChain: []*vsrpc.VsEffectConfig{
				{
					EffectKey: 2,
					Effect: &vsrpc.VsEffectConfig_Gain{
						Gain: &vsrpc.VsGainEffect{
							ChannelGains: []float64{1.0, 0.8},
						},
					},
				},
			},
		},
		decodedResponse: &vsapi.FlowConfig{
			Route: &vsapi.Route{DeviceUID: "spk1"},
			EffectChain: []vsapi.EffectConfig{
				{
					EffectKey:        2,
					Gain:             &vsapi.GainEffect{ChannelGains: []float64{1.0, 0.8}},
					Equalizer:        nil,
					NoiseReduction:   nil,
					RangeCompression: nil,
					Captioning:       nil,
					Plugin:           nil,
				},
			},
		},
	},
	{
		name: "QueryEffect",
		setupEngineResponse: func(
			server *vsmock.MockServer, mockResultCh <-chan any, mockEnteredCh chan<- struct{},
		) {
			server.Engine.EXPECT().
				QueryEffect(mock.Anything, &vsrpc.VsQueryEffectRequest{
					SessionToken: "test-token",
					FlowSelector: &vsrpc.VsFlowSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_INPUT,
					},
					EffectKey: 3,
				}).
				RunAndReturn(func(
					ctx context.Context, req *vsrpc.VsQueryEffectRequest,
				) (*vsrpc.VsEffectConfig, error) {
					return unaryResponse[*vsrpc.VsQueryEffectRequest, vsrpc.VsEffectConfig](
						mockResultCh, mockEnteredCh, ctx, req)
				}).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.QueryEffect(ctx, vsapi.FlowSelector{
				Scope:     vsapi.FlowScopeDefault,
				Direction: vsapi.FlowDirectionInput,
			}, 3)
		},
		rpcResponse: &vsrpc.VsEffectConfig{
			EffectKey: 3,
			Disabled:  false,
			Effect: &vsrpc.VsEffectConfig_RangeCompression{
				RangeCompression: &vsrpc.VsRangeCompressionEffect{
					BoostLevel:       2.5,
					CompressionRatio: 0.7,
					Levels: &vsrpc.VsRangeCompressionLevels{
						BassTargetLevel:   -10.0,
						MidsTargetLevel:   -12.0,
						TrebleTargetLevel: -8.0,
					},
				},
			},
		},
		decodedResponse: &vsapi.EffectConfig{
			EffectKey:      3,
			Gain:           nil,
			Equalizer:      nil,
			NoiseReduction: nil,
			RangeCompression: &vsapi.RangeCompressionEffect{
				BoostLevel:       2.5,
				CompressionRatio: 0.7,
				Levels: &vsapi.RangeCompressionLevels{
					BassTargetLevel:   -10.0,
					MidsTargetLevel:   -12.0,
					TrebleTargetLevel: -8.0,
				},
			},
			Captioning: nil,
			Plugin:     nil,
		},
	},
	{
		name: "ConfigureEffect",
		setupEngineResponse: func(
			server *vsmock.MockServer, mockResultCh <-chan any, mockEnteredCh chan<- struct{},
		) {
			server.Engine.EXPECT().
				ConfigureEffect(mock.Anything, &vsrpc.VsConfigureEffectRequest{
					SessionToken: "test-token",
					FlowSelector: &vsrpc.VsFlowSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_OUTPUT,
					},
					EffectConfig: &vsrpc.VsEffectConfig{
						EffectKey: 4,
						Disabled:  false,
						Effect: &vsrpc.VsEffectConfig_Equalizer{
							Equalizer: &vsrpc.VsEqualizerEffect{
								BandFrequencies: []float64{100, 1000, 10000},
								BandGains:       []float64{3.0, 0.0, -2.0},
							},
						},
					},
				}).
				RunAndReturn(func(
					ctx context.Context, req *vsrpc.VsConfigureEffectRequest,
				) (*vsrpc.VsEffectConfig, error) {
					return unaryResponse[*vsrpc.VsConfigureEffectRequest, vsrpc.VsEffectConfig](
						mockResultCh, mockEnteredCh, ctx, req)
				}).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.ConfigureEffect(ctx,
				vsapi.FlowSelector{
					Scope:     vsapi.FlowScopeDefault,
					Direction: vsapi.FlowDirectionOutput,
				},
				vsapi.EffectConfig{
					EffectKey: 4,
					Gain:      nil,
					Equalizer: &vsapi.EqualizerEffect{
						BandFrequencies: []float64{100, 1000, 10000},
						BandGains:       []float64{3.0, 0.0, -2.0},
					},
					NoiseReduction:   nil,
					RangeCompression: nil,
					Captioning:       nil,
					Plugin:           nil,
				},
			)
		},
		rpcResponse: &vsrpc.VsEffectConfig{
			EffectKey: 4,
			Disabled:  false,
			Effect: &vsrpc.VsEffectConfig_Equalizer{
				Equalizer: &vsrpc.VsEqualizerEffect{
					BandFrequencies: []float64{100, 1000, 10000},
					BandGains:       []float64{3.0, 0.0, -2.0},
				},
			},
		},
		decodedResponse: &vsapi.EffectConfig{
			EffectKey: 4,
			Gain:      nil,
			Equalizer: &vsapi.EqualizerEffect{
				BandFrequencies: []float64{100, 1000, 10000},
				BandGains:       []float64{3.0, 0.0, -2.0},
			},
			NoiseReduction:   nil,
			RangeCompression: nil,
			Captioning:       nil,
			Plugin:           nil,
		},
	},
	{
		name: "ListDevices",
		setupEngineResponse: func(
			server *vsmock.MockServer, mockResultCh <-chan any, mockEnteredCh chan<- struct{},
		) {
			server.Engine.EXPECT().
				ListDevices(mock.Anything, &vsrpc.VsListDevicesRequest{
					SessionToken: "test-token",
				}).
				RunAndReturn(func(
					ctx context.Context, req *vsrpc.VsListDevicesRequest,
				) (*vsrpc.VsDeviceList, error) {
					return unaryResponse[*vsrpc.VsListDevicesRequest, vsrpc.VsDeviceList](
						mockResultCh, mockEnteredCh, ctx, req)
				}).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.ListDevices(ctx)
		},
		rpcResponse: &vsrpc.VsDeviceList{
			InputDevices: []*vsrpc.VsDevice{
				{
					Uid:         "in1",
					Driver:      vsrpc.VsDeviceDriver_VS_DEVICE_DRIVER_COREAUDIO,
					SystemName:  "Microphone 1",
					DisplayName: "Built-in Microphone",
					FeatureMask: uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_INPUT) |
						uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_DEFAULT) |
						uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_BUILTIN),
				},
				{
					Uid:         "in2",
					Driver:      vsrpc.VsDeviceDriver_VS_DEVICE_DRIVER_WASAPI,
					SystemName:  "Microphone 2",
					DisplayName: "Bluetooth Microphone",
					FeatureMask: uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_INPUT) |
						uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_BLUETOOTH),
				},
			},
			OutputDevices: []*vsrpc.VsDevice{
				{
					Uid:         "out1",
					Driver:      vsrpc.VsDeviceDriver_VS_DEVICE_DRIVER_COREAUDIO,
					SystemName:  "Speaker 1",
					DisplayName: "Built-in Speaker",
					FeatureMask: uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_OUTPUT) |
						uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_DEFAULT) |
						uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_BUILTIN),
				},
				{
					Uid:         "out2",
					Driver:      vsrpc.VsDeviceDriver_VS_DEVICE_DRIVER_WASAPI,
					SystemName:  "Speaker 2",
					DisplayName: "Headset Speaker",
					FeatureMask: uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_OUTPUT) |
						uint64(vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_HEADSET),
				},
			},
		},
		decodedResponse: []vsapi.Device{
			{
				UID:         "in1",
				Driver:      vsapi.DeviceDriverCoreAudio,
				SystemName:  "Microphone 1",
				DisplayName: "Built-in Microphone",
				FeatureMask: vsapi.DeviceFeatureInput |
					vsapi.DeviceFeatureDefault | vsapi.DeviceFeatureBuiltin,
			},
			{
				UID:         "in2",
				Driver:      vsapi.DeviceDriverWASAPI,
				SystemName:  "Microphone 2",
				DisplayName: "Bluetooth Microphone",
				FeatureMask: vsapi.DeviceFeatureInput | vsapi.DeviceFeatureBluetooth,
			},
			{
				UID:         "out1",
				Driver:      vsapi.DeviceDriverCoreAudio,
				SystemName:  "Speaker 1",
				DisplayName: "Built-in Speaker",
				FeatureMask: vsapi.DeviceFeatureOutput |
					vsapi.DeviceFeatureDefault | vsapi.DeviceFeatureBuiltin,
			},
			{
				UID:         "out2",
				Driver:      vsapi.DeviceDriverWASAPI,
				SystemName:  "Speaker 2",
				DisplayName: "Headset Speaker",
				FeatureMask: vsapi.DeviceFeatureOutput | vsapi.DeviceFeatureHeadset,
			},
		},
	},
}

type serializationCase struct {
	name                string
	setupEngineResponse func(server *vsmock.MockServer)
	sendRequest         func(ctx context.Context, cl *vsctl.EngineClient) (any, error)
	checkResponse       func(t *testing.T, result any)
}

var serializationCases = []serializationCase{
	{
		name: "SetRunMode/NilNil",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				SetRunMode(mock.Anything, &vsrpc.VsSetModeRequest{
					SessionToken:     "test-token",
					InputProcessing:  nil,
					OutputProcessing: nil,
				}).
				Return(&vsrpc.VsRunMode{
					InputProcessing:  &vsrpc.VsProcessingMode{Enabled: true},
					OutputProcessing: &vsrpc.VsProcessingMode{Enabled: true},
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.SetRunMode(ctx, nil, nil)
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, &vsapi.RunMode{
				InputProcessing:  vsapi.ProcessingMode{Enabled: true},
				OutputProcessing: vsapi.ProcessingMode{Enabled: true},
			}, result)
		},
	},
	{
		name: "SetRunMode/InputOnly",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				SetRunMode(mock.Anything, &vsrpc.VsSetModeRequest{
					SessionToken:     "test-token",
					InputProcessing:  &vsrpc.VsProcessingMode{Enabled: false},
					OutputProcessing: nil,
				}).
				Return(&vsrpc.VsRunMode{
					InputProcessing:  &vsrpc.VsProcessingMode{Enabled: false},
					OutputProcessing: &vsrpc.VsProcessingMode{Enabled: true},
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.SetRunMode(ctx, &vsapi.ProcessingMode{Enabled: false}, nil)
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, &vsapi.RunMode{
				InputProcessing:  vsapi.ProcessingMode{Enabled: false},
				OutputProcessing: vsapi.ProcessingMode{Enabled: true},
			}, result)
		},
	},
	{
		name: "SetRunMode/OutputOnly",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				SetRunMode(mock.Anything, &vsrpc.VsSetModeRequest{
					SessionToken:     "test-token",
					InputProcessing:  nil,
					OutputProcessing: &vsrpc.VsProcessingMode{Enabled: false},
				}).
				Return(&vsrpc.VsRunMode{
					InputProcessing:  &vsrpc.VsProcessingMode{Enabled: true},
					OutputProcessing: &vsrpc.VsProcessingMode{Enabled: false},
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.SetRunMode(ctx, nil, &vsapi.ProcessingMode{Enabled: false})
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, &vsapi.RunMode{
				InputProcessing:  vsapi.ProcessingMode{Enabled: true},
				OutputProcessing: vsapi.ProcessingMode{Enabled: false},
			}, result)
		},
	},
	{
		name: "QueryFlow/DirectionInput/NoRoute",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				QueryFlow(mock.Anything, &vsrpc.VsQueryFlowRequest{
					SessionToken: "test-token",
					FlowSelector: &vsrpc.VsFlowSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_INPUT,
					},
				}).
				Return(&vsrpc.VsFlowConfig{
					Route:       nil,
					EffectChain: nil,
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.QueryFlow(ctx, vsapi.FlowSelector{
				Scope:     vsapi.FlowScopeDefault,
				Direction: vsapi.FlowDirectionInput,
			})
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, &vsapi.FlowConfig{
				Route:       nil,
				EffectChain: []vsapi.EffectConfig{},
			}, result)
		},
	},
	{
		name: "QueryFlow/DirectionOutput/WithRouteAndAllEffects",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				QueryFlow(mock.Anything, &vsrpc.VsQueryFlowRequest{
					SessionToken: "test-token",
					FlowSelector: &vsrpc.VsFlowSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_OUTPUT,
					},
				}).
				Return(&vsrpc.VsFlowConfig{
					Route: &vsrpc.VsRoute{DeviceUid: "spk1"},
					EffectChain: []*vsrpc.VsEffectConfig{
						{
							EffectKey: 1,
							Effect: &vsrpc.VsEffectConfig_Gain{
								Gain: &vsrpc.VsGainEffect{
									ChannelGains: []float64{0.9, 0.9},
								},
							},
						},
						{
							EffectKey: 2,
							Effect: &vsrpc.VsEffectConfig_Equalizer{
								Equalizer: &vsrpc.VsEqualizerEffect{
									BandFrequencies: []float64{100, 1000},
									BandGains:       []float64{1.0, -1.0},
								},
							},
						},
						{
							EffectKey: 3,
							Effect: &vsrpc.VsEffectConfig_NoiseReduction{
								NoiseReduction: &vsrpc.VsNoiseReductionEffect{
									Mode: vsrpc.VsNoiseReductionMode_VS_NOISE_REDUCTION_RNN,
								},
							},
						},
						{
							EffectKey: 4,
							Effect: &vsrpc.VsEffectConfig_RangeCompression{
								RangeCompression: &vsrpc.VsRangeCompressionEffect{
									BoostLevel:       2.0,
									CompressionRatio: 0.5,
									Levels: &vsrpc.VsRangeCompressionLevels{
										BassTargetLevel:   -8.0,
										MidsTargetLevel:   -10.0,
										TrebleTargetLevel: -6.0,
									},
								},
							},
						},
						{
							EffectKey: 5,
							Effect: &vsrpc.VsEffectConfig_Captioning{
								Captioning: &vsrpc.VsCaptioningEffect{
									LanguageCode: "en-US",
								},
							},
						},
					},
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.QueryFlow(ctx, vsapi.FlowSelector{
				Scope:     vsapi.FlowScopeDefault,
				Direction: vsapi.FlowDirectionOutput,
			})
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, &vsapi.FlowConfig{
				Route: &vsapi.Route{DeviceUID: "spk1"},
				EffectChain: []vsapi.EffectConfig{
					{
						EffectKey:        1,
						Gain:             &vsapi.GainEffect{ChannelGains: []float64{0.9, 0.9}},
						Equalizer:        nil,
						NoiseReduction:   nil,
						RangeCompression: nil,
						Captioning:       nil,
						Plugin:           nil,
					},
					{
						EffectKey: 2,
						Gain:      nil,
						Equalizer: &vsapi.EqualizerEffect{
							BandFrequencies: []float64{100, 1000},
							BandGains:       []float64{1.0, -1.0},
						},
						NoiseReduction:   nil,
						RangeCompression: nil,
						Captioning:       nil,
						Plugin:           nil,
					},
					{
						EffectKey:        3,
						Gain:             nil,
						Equalizer:        nil,
						NoiseReduction:   &vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionRNN},
						RangeCompression: nil,
						Captioning:       nil,
						Plugin:           nil,
					},
					{
						EffectKey:      4,
						Gain:           nil,
						Equalizer:      nil,
						NoiseReduction: nil,
						RangeCompression: &vsapi.RangeCompressionEffect{
							BoostLevel:       2.0,
							CompressionRatio: 0.5,
							Levels: &vsapi.RangeCompressionLevels{
								BassTargetLevel:   -8.0,
								MidsTargetLevel:   -10.0,
								TrebleTargetLevel: -6.0,
							},
						},
						Captioning: nil,
						Plugin:     nil,
					},
					{
						EffectKey:        5,
						Gain:             nil,
						Equalizer:        nil,
						NoiseReduction:   nil,
						RangeCompression: nil,
						Captioning:       &vsapi.CaptioningEffect{LanguageCode: "en-US"},
					},
				},
			}, result)
		},
	},
	{
		name: "ConfigureFlow/DirectionOutput/NoRoute",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				ConfigureFlow(mock.Anything, &vsrpc.VsConfigureFlowRequest{
					SessionToken: "test-token",
					FlowSelector: &vsrpc.VsFlowSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_OUTPUT,
					},
					FlowConfig: &vsrpc.VsFlowConfig{
						Route:       nil,
						EffectChain: nil,
					},
				}).
				Return(&vsrpc.VsFlowConfig{
					Route:       nil,
					EffectChain: nil,
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.ConfigureFlow(ctx,
				vsapi.FlowSelector{
					Scope:     vsapi.FlowScopeDefault,
					Direction: vsapi.FlowDirectionOutput,
				},
				vsapi.FlowConfig{
					Route:       nil,
					EffectChain: nil,
				},
			)
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, &vsapi.FlowConfig{
				Route:       nil,
				EffectChain: []vsapi.EffectConfig{},
			}, result)
		},
	},
	{
		name: "ConfigureFlow/DirectionInput/WithRouteAndAllEffects",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				ConfigureFlow(mock.Anything, &vsrpc.VsConfigureFlowRequest{
					SessionToken: "test-token",
					FlowSelector: &vsrpc.VsFlowSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_INPUT,
					},
					FlowConfig: &vsrpc.VsFlowConfig{
						Route: &vsrpc.VsRoute{DeviceUid: "mic1"},
						EffectChain: []*vsrpc.VsEffectConfig{
							{
								EffectKey: 1,
								Effect: &vsrpc.VsEffectConfig_Gain{
									Gain: &vsrpc.VsGainEffect{
										ChannelGains: []float64{1.0},
									},
								},
							},
							{
								EffectKey: 2,
								Effect: &vsrpc.VsEffectConfig_Equalizer{
									Equalizer: &vsrpc.VsEqualizerEffect{
										BandFrequencies: []float64{500, 2000},
										BandGains:       []float64{0.5, -0.5},
									},
								},
							},
							{
								EffectKey: 3,
								Effect: &vsrpc.VsEffectConfig_NoiseReduction{
									NoiseReduction: &vsrpc.VsNoiseReductionEffect{
										Mode: vsrpc.VsNoiseReductionMode_VS_NOISE_REDUCTION_DSP,
									},
								},
							},
							{
								EffectKey: 4,
								Effect: &vsrpc.VsEffectConfig_RangeCompression{
									RangeCompression: &vsrpc.VsRangeCompressionEffect{
										BoostLevel:       1.5,
										CompressionRatio: 0.8,
										Levels:           nil,
									},
								},
							},
							{
								EffectKey: 5,
								Effect: &vsrpc.VsEffectConfig_Captioning{
									Captioning: &vsrpc.VsCaptioningEffect{
										LanguageCode: "de-DE",
									},
								},
							},
						},
					},
				}).
				Return(&vsrpc.VsFlowConfig{
					Route: &vsrpc.VsRoute{DeviceUid: "mic1"},
					EffectChain: []*vsrpc.VsEffectConfig{
						{
							EffectKey: 1,
							Effect: &vsrpc.VsEffectConfig_Gain{
								Gain: &vsrpc.VsGainEffect{
									ChannelGains: []float64{1.0},
								},
							},
						},
						{
							EffectKey: 2,
							Effect: &vsrpc.VsEffectConfig_Equalizer{
								Equalizer: &vsrpc.VsEqualizerEffect{
									BandFrequencies: []float64{500, 2000},
									BandGains:       []float64{0.5, -0.5},
								},
							},
						},
						{
							EffectKey: 3,
							Effect: &vsrpc.VsEffectConfig_NoiseReduction{
								NoiseReduction: &vsrpc.VsNoiseReductionEffect{
									Mode: vsrpc.VsNoiseReductionMode_VS_NOISE_REDUCTION_DSP,
								},
							},
						},
						{
							EffectKey: 4,
							Effect: &vsrpc.VsEffectConfig_RangeCompression{
								RangeCompression: &vsrpc.VsRangeCompressionEffect{
									BoostLevel:       1.5,
									CompressionRatio: 0.8,
									Levels:           nil,
								},
							},
						},
						{
							EffectKey: 5,
							Effect: &vsrpc.VsEffectConfig_Captioning{
								Captioning: &vsrpc.VsCaptioningEffect{
									LanguageCode: "de-DE",
								},
							},
						},
					},
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.ConfigureFlow(ctx,
				vsapi.FlowSelector{
					Scope:     vsapi.FlowScopeDefault,
					Direction: vsapi.FlowDirectionInput,
				},
				vsapi.FlowConfig{
					Route: &vsapi.Route{DeviceUID: "mic1"},
					EffectChain: []vsapi.EffectConfig{
						{
							EffectKey:        1,
							Gain:             &vsapi.GainEffect{ChannelGains: []float64{1.0}},
							Equalizer:        nil,
							NoiseReduction:   nil,
							RangeCompression: nil,
							Captioning:       nil,
							Plugin:           nil,
						},
						{
							EffectKey: 2,
							Gain:      nil,
							Equalizer: &vsapi.EqualizerEffect{
								BandFrequencies: []float64{500, 2000},
								BandGains:       []float64{0.5, -0.5},
							},
							NoiseReduction:   nil,
							RangeCompression: nil,
							Captioning:       nil,
							Plugin:           nil,
						},
						{
							EffectKey:        3,
							Gain:             nil,
							Equalizer:        nil,
							NoiseReduction:   &vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionDSP},
							RangeCompression: nil,
							Captioning:       nil,
							Plugin:           nil,
						},
						{
							EffectKey:      4,
							Gain:           nil,
							Equalizer:      nil,
							NoiseReduction: nil,
							RangeCompression: &vsapi.RangeCompressionEffect{
								BoostLevel:       1.5,
								CompressionRatio: 0.8,
								Levels:           nil,
							},
							Captioning: nil,
							Plugin:     nil,
						},
						{
							EffectKey:        5,
							Gain:             nil,
							Equalizer:        nil,
							NoiseReduction:   nil,
							RangeCompression: nil,
							Captioning:       &vsapi.CaptioningEffect{LanguageCode: "de-DE"},
						},
					},
				},
			)
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, &vsapi.FlowConfig{
				Route: &vsapi.Route{DeviceUID: "mic1"},
				EffectChain: []vsapi.EffectConfig{
					{
						EffectKey:        1,
						Gain:             &vsapi.GainEffect{ChannelGains: []float64{1.0}},
						Equalizer:        nil,
						NoiseReduction:   nil,
						RangeCompression: nil,
						Captioning:       nil,
						Plugin:           nil,
					},
					{
						EffectKey: 2,
						Gain:      nil,
						Equalizer: &vsapi.EqualizerEffect{
							BandFrequencies: []float64{500, 2000},
							BandGains:       []float64{0.5, -0.5},
						},
						NoiseReduction:   nil,
						RangeCompression: nil,
						Captioning:       nil,
						Plugin:           nil,
					},
					{
						EffectKey:        3,
						Gain:             nil,
						Equalizer:        nil,
						NoiseReduction:   &vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionDSP},
						RangeCompression: nil,
						Captioning:       nil,
						Plugin:           nil,
					},
					{
						EffectKey:      4,
						Gain:           nil,
						Equalizer:      nil,
						NoiseReduction: nil,
						RangeCompression: &vsapi.RangeCompressionEffect{
							BoostLevel:       1.5,
							CompressionRatio: 0.8,
							Levels:           nil,
						},
						Captioning: nil,
						Plugin:     nil,
					},
					{
						EffectKey:        5,
						Gain:             nil,
						Equalizer:        nil,
						NoiseReduction:   nil,
						RangeCompression: nil,
						Captioning:       &vsapi.CaptioningEffect{LanguageCode: "de-DE"},
					},
				},
			}, result)
		},
	},
	{
		name: "QueryEffect/Gain",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				QueryEffect(mock.Anything, &vsrpc.VsQueryEffectRequest{
					SessionToken: "test-token",
					FlowSelector: &vsrpc.VsFlowSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_INPUT,
					},
					EffectKey: 10,
				}).
				Return(&vsrpc.VsEffectConfig{
					EffectKey: 10,
					Disabled:  false,
					Effect: &vsrpc.VsEffectConfig_Gain{
						Gain: &vsrpc.VsGainEffect{
							ChannelGains: []float64{1.0, 0.5},
						},
					},
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.QueryEffect(ctx, vsapi.FlowSelector{
				Scope:     vsapi.FlowScopeDefault,
				Direction: vsapi.FlowDirectionInput,
			}, 10)
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, &vsapi.EffectConfig{
				EffectKey:        10,
				Gain:             &vsapi.GainEffect{ChannelGains: []float64{1.0, 0.5}},
				Equalizer:        nil,
				NoiseReduction:   nil,
				RangeCompression: nil,
				Captioning:       nil,
				Plugin:           nil,
			}, result)
		},
	},
	{
		name: "QueryEffect/Equalizer",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				QueryEffect(mock.Anything, &vsrpc.VsQueryEffectRequest{
					SessionToken: "test-token",
					FlowSelector: &vsrpc.VsFlowSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_OUTPUT,
					},
					EffectKey: 11,
				}).
				Return(&vsrpc.VsEffectConfig{
					EffectKey: 11,
					Disabled:  false,
					Effect: &vsrpc.VsEffectConfig_Equalizer{
						Equalizer: &vsrpc.VsEqualizerEffect{
							BandFrequencies: []float64{100, 500, 2000, 8000},
							BandGains:       []float64{2.0, 0.0, -1.0, 3.0},
						},
					},
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.QueryEffect(ctx, vsapi.FlowSelector{
				Scope:     vsapi.FlowScopeDefault,
				Direction: vsapi.FlowDirectionOutput,
			}, 11)
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, &vsapi.EffectConfig{
				EffectKey: 11,
				Gain:      nil,
				Equalizer: &vsapi.EqualizerEffect{
					BandFrequencies: []float64{100, 500, 2000, 8000},
					BandGains:       []float64{2.0, 0.0, -1.0, 3.0},
				},
				NoiseReduction:   nil,
				RangeCompression: nil,
				Captioning:       nil,
				Plugin:           nil,
			}, result)
		},
	},
	{
		name: "QueryEffect/NoiseReduction",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				QueryEffect(mock.Anything, &vsrpc.VsQueryEffectRequest{
					SessionToken: "test-token",
					FlowSelector: &vsrpc.VsFlowSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_INPUT,
					},
					EffectKey: 12,
				}).
				Return(&vsrpc.VsEffectConfig{
					EffectKey: 12,
					Disabled:  false,
					Effect: &vsrpc.VsEffectConfig_NoiseReduction{
						NoiseReduction: &vsrpc.VsNoiseReductionEffect{
							Mode: vsrpc.VsNoiseReductionMode_VS_NOISE_REDUCTION_RNN,
						},
					},
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.QueryEffect(ctx, vsapi.FlowSelector{
				Scope:     vsapi.FlowScopeDefault,
				Direction: vsapi.FlowDirectionInput,
			}, 12)
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, &vsapi.EffectConfig{
				EffectKey:        12,
				Gain:             nil,
				Equalizer:        nil,
				NoiseReduction:   &vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionRNN},
				RangeCompression: nil,
				Captioning:       nil,
				Plugin:           nil,
			}, result)
		},
	},
	{
		name: "QueryEffect/RangeCompression/WithLevels",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				QueryEffect(mock.Anything, &vsrpc.VsQueryEffectRequest{
					SessionToken: "test-token",
					FlowSelector: &vsrpc.VsFlowSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_OUTPUT,
					},
					EffectKey: 13,
				}).
				Return(&vsrpc.VsEffectConfig{
					Disabled:  false,
					EffectKey: 13,
					Effect: &vsrpc.VsEffectConfig_RangeCompression{
						RangeCompression: &vsrpc.VsRangeCompressionEffect{
							BoostLevel:       3.0,
							CompressionRatio: 0.5,
							Levels: &vsrpc.VsRangeCompressionLevels{
								BassTargetLevel:   -8.0,
								MidsTargetLevel:   -10.0,
								TrebleTargetLevel: -6.0,
							},
						},
					},
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.QueryEffect(ctx, vsapi.FlowSelector{
				Scope:     vsapi.FlowScopeDefault,
				Direction: vsapi.FlowDirectionOutput,
			}, 13)
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, &vsapi.EffectConfig{
				EffectKey:      13,
				Gain:           nil,
				Equalizer:      nil,
				NoiseReduction: nil,
				RangeCompression: &vsapi.RangeCompressionEffect{
					BoostLevel:       3.0,
					CompressionRatio: 0.5,
					Levels: &vsapi.RangeCompressionLevels{
						BassTargetLevel:   -8.0,
						MidsTargetLevel:   -10.0,
						TrebleTargetLevel: -6.0,
					},
				},
				Captioning: nil,
				Plugin:     nil,
			}, result)
		},
	},
	{
		name: "QueryEffect/RangeCompression/NoLevels",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				QueryEffect(mock.Anything, &vsrpc.VsQueryEffectRequest{
					SessionToken: "test-token",
					FlowSelector: &vsrpc.VsFlowSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_INPUT,
					},
					EffectKey: 13,
				}).
				Return(&vsrpc.VsEffectConfig{
					Disabled:  false,
					EffectKey: 13,
					Effect: &vsrpc.VsEffectConfig_RangeCompression{
						RangeCompression: &vsrpc.VsRangeCompressionEffect{
							BoostLevel:       1.5,
							CompressionRatio: 0.8,
							Levels:           nil,
						},
					},
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.QueryEffect(ctx, vsapi.FlowSelector{
				Scope:     vsapi.FlowScopeDefault,
				Direction: vsapi.FlowDirectionInput,
			}, 13)
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, &vsapi.EffectConfig{
				EffectKey:      13,
				Gain:           nil,
				Equalizer:      nil,
				NoiseReduction: nil,
				RangeCompression: &vsapi.RangeCompressionEffect{
					BoostLevel:       1.5,
					CompressionRatio: 0.8,
					Levels:           nil,
				},
				Captioning: nil,
				Plugin:     nil,
			}, result)
		},
	},
	{
		name: "QueryEffect/Captioning",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				QueryEffect(mock.Anything, &vsrpc.VsQueryEffectRequest{
					SessionToken: "test-token",
					FlowSelector: &vsrpc.VsFlowSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_INPUT,
					},
					EffectKey: 14,
				}).
				Return(&vsrpc.VsEffectConfig{
					Disabled:  false,
					EffectKey: 14,
					Effect: &vsrpc.VsEffectConfig_Captioning{
						Captioning: &vsrpc.VsCaptioningEffect{
							LanguageCode: "fr-FR",
						},
					},
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.QueryEffect(ctx, vsapi.FlowSelector{
				Scope:     vsapi.FlowScopeDefault,
				Direction: vsapi.FlowDirectionInput,
			}, 14)
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, &vsapi.EffectConfig{
				EffectKey:        14,
				Gain:             nil,
				Equalizer:        nil,
				NoiseReduction:   nil,
				RangeCompression: nil,
				Captioning:       &vsapi.CaptioningEffect{LanguageCode: "fr-FR"},
			}, result)
		},
	},
	{
		name: "ConfigureEffect/Gain",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				ConfigureEffect(mock.Anything, &vsrpc.VsConfigureEffectRequest{
					SessionToken: "test-token",
					FlowSelector: &vsrpc.VsFlowSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_OUTPUT,
					},
					EffectConfig: &vsrpc.VsEffectConfig{
						Disabled:  false,
						EffectKey: 10,
						Effect: &vsrpc.VsEffectConfig_Gain{
							Gain: &vsrpc.VsGainEffect{
								ChannelGains: []float64{0.8, 0.8},
							},
						},
					},
				}).
				Return(&vsrpc.VsEffectConfig{
					Disabled:  false,
					EffectKey: 10,
					Effect: &vsrpc.VsEffectConfig_Gain{
						Gain: &vsrpc.VsGainEffect{
							ChannelGains: []float64{0.8, 0.8},
						},
					},
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.ConfigureEffect(ctx,
				vsapi.FlowSelector{
					Scope:     vsapi.FlowScopeDefault,
					Direction: vsapi.FlowDirectionOutput,
				},
				vsapi.EffectConfig{
					EffectKey:        10,
					Gain:             &vsapi.GainEffect{ChannelGains: []float64{0.8, 0.8}},
					Equalizer:        nil,
					NoiseReduction:   nil,
					RangeCompression: nil,
					Captioning:       nil,
					Plugin:           nil,
				},
			)
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, &vsapi.EffectConfig{
				EffectKey:        10,
				Gain:             &vsapi.GainEffect{ChannelGains: []float64{0.8, 0.8}},
				Equalizer:        nil,
				NoiseReduction:   nil,
				RangeCompression: nil,
				Captioning:       nil,
				Plugin:           nil,
			}, result)
		},
	},
	{
		name: "ConfigureEffect/Equalizer",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				ConfigureEffect(mock.Anything, &vsrpc.VsConfigureEffectRequest{
					SessionToken: "test-token",
					FlowSelector: &vsrpc.VsFlowSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_INPUT,
					},
					EffectConfig: &vsrpc.VsEffectConfig{
						Disabled:  false,
						EffectKey: 11,
						Effect: &vsrpc.VsEffectConfig_Equalizer{
							Equalizer: &vsrpc.VsEqualizerEffect{
								BandFrequencies: []float64{200, 1000, 5000},
								BandGains:       []float64{1.0, -1.0, 2.0},
							},
						},
					},
				}).
				Return(&vsrpc.VsEffectConfig{
					Disabled:  false,
					EffectKey: 11,
					Effect: &vsrpc.VsEffectConfig_Equalizer{
						Equalizer: &vsrpc.VsEqualizerEffect{
							BandFrequencies: []float64{200, 1000, 5000},
							BandGains:       []float64{1.0, -1.0, 2.0},
						},
					},
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.ConfigureEffect(ctx,
				vsapi.FlowSelector{
					Scope:     vsapi.FlowScopeDefault,
					Direction: vsapi.FlowDirectionInput,
				},
				vsapi.EffectConfig{
					EffectKey: 11,
					Gain:      nil,
					Equalizer: &vsapi.EqualizerEffect{
						BandFrequencies: []float64{200, 1000, 5000},
						BandGains:       []float64{1.0, -1.0, 2.0},
					},
					NoiseReduction:   nil,
					RangeCompression: nil,
					Captioning:       nil,
					Plugin:           nil,
				},
			)
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, &vsapi.EffectConfig{
				EffectKey: 11,
				Gain:      nil,
				Equalizer: &vsapi.EqualizerEffect{
					BandFrequencies: []float64{200, 1000, 5000},
					BandGains:       []float64{1.0, -1.0, 2.0},
				},
				NoiseReduction:   nil,
				RangeCompression: nil,
				Captioning:       nil,
				Plugin:           nil,
			}, result)
		},
	},
	{
		name: "ConfigureEffect/NoiseReduction",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				ConfigureEffect(mock.Anything, &vsrpc.VsConfigureEffectRequest{
					SessionToken: "test-token",
					FlowSelector: &vsrpc.VsFlowSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_INPUT,
					},
					EffectConfig: &vsrpc.VsEffectConfig{
						Disabled:  false,
						EffectKey: 12,
						Effect: &vsrpc.VsEffectConfig_NoiseReduction{
							NoiseReduction: &vsrpc.VsNoiseReductionEffect{
								Mode: vsrpc.VsNoiseReductionMode_VS_NOISE_REDUCTION_RNN,
							},
						},
					},
				}).
				Return(&vsrpc.VsEffectConfig{
					Disabled:  false,
					EffectKey: 12,
					Effect: &vsrpc.VsEffectConfig_NoiseReduction{
						NoiseReduction: &vsrpc.VsNoiseReductionEffect{
							Mode: vsrpc.VsNoiseReductionMode_VS_NOISE_REDUCTION_RNN,
						},
					},
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.ConfigureEffect(ctx,
				vsapi.FlowSelector{
					Scope:     vsapi.FlowScopeDefault,
					Direction: vsapi.FlowDirectionInput,
				},
				vsapi.EffectConfig{
					EffectKey:        12,
					Gain:             nil,
					Equalizer:        nil,
					NoiseReduction:   &vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionRNN},
					RangeCompression: nil,
					Captioning:       nil,
					Plugin:           nil,
				},
			)
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, &vsapi.EffectConfig{
				EffectKey:        12,
				Gain:             nil,
				Equalizer:        nil,
				NoiseReduction:   &vsapi.NoiseReductionEffect{Mode: vsapi.NoiseReductionRNN},
				RangeCompression: nil,
				Captioning:       nil,
				Plugin:           nil,
			}, result)
		},
	},
	{
		name: "ConfigureEffect/RangeCompression/WithLevels",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				ConfigureEffect(mock.Anything, &vsrpc.VsConfigureEffectRequest{
					SessionToken: "test-token",
					FlowSelector: &vsrpc.VsFlowSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_OUTPUT,
					},
					EffectConfig: &vsrpc.VsEffectConfig{
						Disabled:  false,
						EffectKey: 13,
						Effect: &vsrpc.VsEffectConfig_RangeCompression{
							RangeCompression: &vsrpc.VsRangeCompressionEffect{
								BoostLevel:       2.0,
								CompressionRatio: 0.6,
								Levels: &vsrpc.VsRangeCompressionLevels{
									BassTargetLevel:   -12.0,
									MidsTargetLevel:   -14.0,
									TrebleTargetLevel: -10.0,
								},
							},
						},
					},
				}).
				Return(&vsrpc.VsEffectConfig{
					Disabled:  false,
					EffectKey: 13,
					Effect: &vsrpc.VsEffectConfig_RangeCompression{
						RangeCompression: &vsrpc.VsRangeCompressionEffect{
							BoostLevel:       2.0,
							CompressionRatio: 0.6,
							Levels: &vsrpc.VsRangeCompressionLevels{
								BassTargetLevel:   -12.0,
								MidsTargetLevel:   -14.0,
								TrebleTargetLevel: -10.0,
							},
						},
					},
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.ConfigureEffect(ctx,
				vsapi.FlowSelector{
					Scope:     vsapi.FlowScopeDefault,
					Direction: vsapi.FlowDirectionOutput,
				},
				vsapi.EffectConfig{
					EffectKey:      13,
					Gain:           nil,
					Equalizer:      nil,
					NoiseReduction: nil,
					RangeCompression: &vsapi.RangeCompressionEffect{
						BoostLevel:       2.0,
						CompressionRatio: 0.6,
						Levels: &vsapi.RangeCompressionLevels{
							BassTargetLevel:   -12.0,
							MidsTargetLevel:   -14.0,
							TrebleTargetLevel: -10.0,
						},
					},
					Captioning: nil,
					Plugin:     nil,
				},
			)
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, &vsapi.EffectConfig{
				EffectKey:      13,
				Gain:           nil,
				Equalizer:      nil,
				NoiseReduction: nil,
				RangeCompression: &vsapi.RangeCompressionEffect{
					BoostLevel:       2.0,
					CompressionRatio: 0.6,
					Levels: &vsapi.RangeCompressionLevels{
						BassTargetLevel:   -12.0,
						MidsTargetLevel:   -14.0,
						TrebleTargetLevel: -10.0,
					},
				},
				Captioning: nil,
				Plugin:     nil,
			}, result)
		},
	},
	{
		name: "ConfigureEffect/RangeCompression/NoLevels",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				ConfigureEffect(mock.Anything, &vsrpc.VsConfigureEffectRequest{
					SessionToken: "test-token",
					FlowSelector: &vsrpc.VsFlowSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_INPUT,
					},
					EffectConfig: &vsrpc.VsEffectConfig{
						Disabled:  false,
						EffectKey: 13,
						Effect: &vsrpc.VsEffectConfig_RangeCompression{
							RangeCompression: &vsrpc.VsRangeCompressionEffect{
								BoostLevel:       1.0,
								CompressionRatio: 0.9,
								Levels:           nil,
							},
						},
					},
				}).
				Return(&vsrpc.VsEffectConfig{
					Disabled:  false,
					EffectKey: 13,
					Effect: &vsrpc.VsEffectConfig_RangeCompression{
						RangeCompression: &vsrpc.VsRangeCompressionEffect{
							BoostLevel:       1.0,
							CompressionRatio: 0.9,
							Levels:           nil,
						},
					},
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.ConfigureEffect(ctx,
				vsapi.FlowSelector{
					Scope:     vsapi.FlowScopeDefault,
					Direction: vsapi.FlowDirectionInput,
				},
				vsapi.EffectConfig{
					EffectKey:      13,
					Gain:           nil,
					Equalizer:      nil,
					NoiseReduction: nil,
					RangeCompression: &vsapi.RangeCompressionEffect{
						BoostLevel:       1.0,
						CompressionRatio: 0.9,
						Levels:           nil,
					},
					Captioning: nil,
					Plugin:     nil,
				},
			)
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, &vsapi.EffectConfig{
				EffectKey:      13,
				Gain:           nil,
				Equalizer:      nil,
				NoiseReduction: nil,
				RangeCompression: &vsapi.RangeCompressionEffect{
					BoostLevel:       1.0,
					CompressionRatio: 0.9,
					Levels:           nil,
				},
				Captioning: nil,
				Plugin:     nil,
			}, result)
		},
	},
	{
		name: "ConfigureEffect/Captioning",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				ConfigureEffect(mock.Anything, &vsrpc.VsConfigureEffectRequest{
					SessionToken: "test-token",
					FlowSelector: &vsrpc.VsFlowSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_OUTPUT,
					},
					EffectConfig: &vsrpc.VsEffectConfig{
						Disabled:  false,
						EffectKey: 14,
						Effect: &vsrpc.VsEffectConfig_Captioning{
							Captioning: &vsrpc.VsCaptioningEffect{
								LanguageCode: "de-DE",
							},
						},
					},
				}).
				Return(&vsrpc.VsEffectConfig{
					Disabled:  false,
					EffectKey: 14,
					Effect: &vsrpc.VsEffectConfig_Captioning{
						Captioning: &vsrpc.VsCaptioningEffect{
							LanguageCode: "de-DE",
						},
					},
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.ConfigureEffect(ctx,
				vsapi.FlowSelector{
					Scope:     vsapi.FlowScopeDefault,
					Direction: vsapi.FlowDirectionOutput,
				},
				vsapi.EffectConfig{
					EffectKey:        14,
					Gain:             nil,
					Equalizer:        nil,
					NoiseReduction:   nil,
					RangeCompression: nil,
					Captioning:       &vsapi.CaptioningEffect{LanguageCode: "de-DE"},
				},
			)
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, &vsapi.EffectConfig{
				EffectKey:        14,
				Gain:             nil,
				Equalizer:        nil,
				NoiseReduction:   nil,
				RangeCompression: nil,
				Captioning:       &vsapi.CaptioningEffect{LanguageCode: "de-DE"},
			}, result)
		},
	},
	{
		name: "InsertEffect",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				InsertEffect(mock.Anything, &vsrpc.VsInsertEffectRequest{
					SessionToken: "test-token",
					FlowSelector: &vsrpc.VsFlowSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_OUTPUT,
					},
					EffectConfig: &vsrpc.VsEffectConfig{
						Disabled:  false,
						EffectKey: 20,
						Effect: &vsrpc.VsEffectConfig_Plugin{
							Plugin: &vsrpc.VsPluginEffect{
								PluginUid:    "plugin-1",
								CustomConfig: nil,
							},
						},
					},
					ChainPosition: 2,
				}).
				Return(&vsrpc.VsEffectConfig{
					Disabled:  false,
					EffectKey: 20,
					Effect: &vsrpc.VsEffectConfig_Plugin{
						Plugin: &vsrpc.VsPluginEffect{
							PluginUid:    "plugin-1",
							CustomConfig: nil,
						},
					},
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.InsertEffect(ctx,
				vsapi.FlowSelector{
					Scope:     vsapi.FlowScopeDefault,
					Direction: vsapi.FlowDirectionOutput,
				},
				vsapi.EffectConfig{
					EffectKey:        20,
					Gain:             nil,
					Equalizer:        nil,
					NoiseReduction:   nil,
					RangeCompression: nil,
					Captioning:       nil,
					Plugin: &vsapi.PluginEffect{
						PluginUID:    "plugin-1",
						CustomConfig: nil,
					},
				},
				2,
			)
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, &vsapi.EffectConfig{
				EffectKey:        20,
				Gain:             nil,
				Equalizer:        nil,
				NoiseReduction:   nil,
				RangeCompression: nil,
				Captioning:       nil,
				Plugin: &vsapi.PluginEffect{
					PluginUID:    "plugin-1",
					CustomConfig: nil,
				},
			}, result)
		},
	},
	{
		name: "DeleteEffect",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				DeleteEffect(mock.Anything, &vsrpc.VsDeleteEffectRequest{
					SessionToken: "test-token",
					FlowSelector: &vsrpc.VsFlowSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_INPUT,
					},
					EffectKey: 21,
				}).
				Return(&vsrpc.VsEmpty{}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return nil, cl.DeleteEffect(ctx, vsapi.FlowSelector{
				Scope:     vsapi.FlowScopeDefault,
				Direction: vsapi.FlowDirectionInput,
			}, 21)
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Nil(t, result)
		},
	},
	{
		name: "ListPlugins",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				ListPlugins(mock.Anything, &vsrpc.VsListPluginsRequest{
					SessionToken: "test-token",
				}).
				Return(&vsrpc.VsPluginList{
					Plugins: []*vsrpc.VsPlugin{
						{
							Uid:           "plugin-1",
							Type:          vsrpc.VsPluginType_VS_PLUGIN_NATIVE,
							Location:      "native.so",
							InstanceCount: 3,
						},
						{
							Uid:           "plugin-2",
							Type:          vsrpc.VsPluginType_VS_PLUGIN_GOLANG,
							Location:      "plugin.wasm",
							InstanceCount: 1,
						},
					},
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.ListPlugins(ctx)
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, []vsapi.Plugin{
				{UID: "plugin-1", Type: vsapi.PluginTypeNative, Location: "native.so", InstanceCount: 3},
				{UID: "plugin-2", Type: vsapi.PluginTypeGolang, Location: "plugin.wasm", InstanceCount: 1},
			}, result)
		},
	},
	{
		name: "LoadPlugin",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				LoadPlugin(mock.Anything, &vsrpc.VsLoadPluginRequest{
					SessionToken: "test-token",
					Type:         vsrpc.VsPluginType_VS_PLUGIN_NATIVE,
					Location:     "native.so",
				}).
				Return(&vsrpc.VsPlugin{
					Uid:           "plugin-1",
					Type:          vsrpc.VsPluginType_VS_PLUGIN_NATIVE,
					Location:      "native.so",
					InstanceCount: 2,
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.LoadPlugin(ctx, vsapi.PluginTypeNative, "native.so")
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, &vsapi.Plugin{UID: "plugin-1", Type: vsapi.PluginTypeNative, Location: "native.so", InstanceCount: 2}, result)
		},
	},
	{
		name: "UnloadPlugin",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				UnloadPlugin(mock.Anything, &vsrpc.VsUnloadPluginRequest{
					SessionToken: "test-token",
					PluginUid:    "plugin-1",
				}).
				Return(&vsrpc.VsEmpty{}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return nil, cl.UnloadPlugin(ctx, "plugin-1")
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Nil(t, result)
		},
	},
	{
		name: "SendMessage",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				SendMessage(mock.Anything, &vsrpc.VsSendMessageRequest{
					SessionToken: "test-token",
					TargetEffect: &vsrpc.VsEffectSelector{
						Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
						Direction: vsrpc.VsDirection_VS_DIRECTION_OUTPUT,
						EffectKey: 9,
					},
					MessagePayload: nil,
				}).
				Return(&vsrpc.VsEmpty{}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return nil, cl.SendMessage(ctx, vsapi.EffectSelector{
				Scope:     vsapi.FlowScopeDefault,
				Direction: vsapi.FlowDirectionOutput,
				EffectKey: 9,
			}, nil)
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Nil(t, result)
		},
	},
	{
		name: "BroadcastMessage",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				BroadcastMessage(mock.Anything, &vsrpc.VsBroadcastMessageRequest{
					SessionToken:    "test-token",
					TargetPluginUid: "plugin-1",
					MessagePayload:  nil,
				}).
				Return(&vsrpc.VsEmpty{}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return nil, cl.BroadcastMessage(ctx, "plugin-1", nil)
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Nil(t, result)
		},
	},
	{
		name: "ConfigureCaptions",
		setupEngineResponse: func(server *vsmock.MockServer) {
			server.Engine.EXPECT().
				ConfigureCaptions(mock.Anything, &vsrpc.VsConfigureCaptionsRequest{
					SessionToken: "test-token",
					Config: &vsrpc.VsCaptionsConfig{
						Provider: vsrpc.VsCaptionsProvider_VS_CAPTIONS_PROVIDER_BYOC,
						ByocAuth: &vsrpc.VsCaptionsAuth{
							AwsAccessKey: "access",
							AwsSecretKey: "secret",
						},
					},
				}).
				Return(&vsrpc.VsCaptionsConfig{
					Provider: vsrpc.VsCaptionsProvider_VS_CAPTIONS_PROVIDER_BYOC,
					ByocAuth: &vsrpc.VsCaptionsAuth{
						AwsAccessKey: "access",
						AwsSecretKey: "secret",
					},
				}, nil).
				Once()
		},
		sendRequest: func(ctx context.Context, cl *vsctl.EngineClient) (any, error) {
			return cl.ConfigureCaptions(ctx, vsapi.CaptionsConfig{
				Provider: vsapi.CaptionsProviderBYOC,
				ByocAuth: &vsapi.CaptionsAuth{
					AWSAccessKey: "access",
					AWSSecretKey: "secret",
				},
			})
		},
		checkResponse: func(t *testing.T, result any) {
			assert.Equal(t, &vsapi.CaptionsConfig{
				Provider: vsapi.CaptionsProviderBYOC,
				ByocAuth: &vsapi.CaptionsAuth{
					AWSAccessKey: "access",
					AWSSecretKey: "secret",
				},
			}, result)
		},
	},
}

func streamResponse[Req, Msg any](
	stream grpc.ServerStreamingServer[Msg],
	mockResultCh <-chan any,
	ctx context.Context,
	req Req,
) error {
	for {
		select {
		case item, ok := <-mockResultCh:
			if !ok {
				return nil
			}
			switch v := item.(type) {
			case error:
				return v
			default:
				_ = stream.Send(v.(*Msg))
			}
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func receiveStreamResponse[M any](
	cl *vsctl.EngineClient,
	msgChan <-chan M,
	errChan <-chan error,
) (<-chan any, <-chan error) {
	anyChan := make(chan any, cap(msgChan))
	go func() {
		defer close(anyChan)
		for m := range msgChan {
			anyChan <- m
		}
	}()
	return anyChan, errChan
}

type streamRequest struct {
	name string

	setupEngineResponse func(
		server *vsmock.MockServer,
		mockResultCh <-chan any,
	)

	startStreamRequest func(
		ctx context.Context, cl *vsctl.EngineClient,
	) (<-chan any, <-chan error)

	rpcMessages     []any
	decodedMessages []any
}

var streamCases = []streamRequest{
	{
		name: "ReceiveEvents",
		setupEngineResponse: func(
			server *vsmock.MockServer,
			mockResultCh <-chan any,
		) {
			server.Engine.EXPECT().
				SubscribeEvents(mock.Anything, &vsrpc.VsSubscribeEventsRequest{
					SessionToken: "test-token",
				}).
				Return(&vsrpc.VsSubscription{SubscriptionToken: "sub-token"}, nil).
				Once()
			server.Engine.EXPECT().
				ReceiveEvents(mock.Anything, mock.Anything).
				RunAndReturn(func(
					req *vsrpc.VsReceiveEventsRequest,
					stream grpc.ServerStreamingServer[vsrpc.VsEvent],
				) error {
					return streamResponse[*vsrpc.VsReceiveEventsRequest, vsrpc.VsEvent](
						stream, mockResultCh, stream.Context(), req)
				}).
				Once()
			server.Engine.EXPECT().
				UnsubscribeEvents(mock.Anything, &vsrpc.VsUnsubscribeEventsRequest{
					SessionToken:      "test-token",
					SubscriptionToken: "sub-token",
				}).
				Return(&vsrpc.VsEmpty{}, nil).
				Maybe()
		},
		startStreamRequest: func(
			ctx context.Context, cl *vsctl.EngineClient,
		) (<-chan any, <-chan error) {
			msgChan, errChan := cl.ReceiveEvents(ctx)
			return receiveStreamResponse[vsapi.Event](cl, msgChan, errChan)
		},
		rpcMessages: []any{
			&vsrpc.VsEvent{
				Timestamp: timestamppb.New(time.Unix(1000, 0).UTC()),
				EventCode: vsrpc.VsEventCode_VS_EVENT_LICENSE_STATE_CHANGED,
			},
			&vsrpc.VsEvent{
				Timestamp: timestamppb.New(time.Unix(2000, 0).UTC()),
				EventCode: vsrpc.VsEventCode_VS_EVENT_RUN_MODE_CHANGED,
			},
		},
		decodedMessages: []any{
			vsapi.Event{
				Time: time.Unix(1000, 0).UTC(),
				Code: vsapi.EventLicenseStateChanged,
			},
			vsapi.Event{
				Time: time.Unix(2000, 0).UTC(),
				Code: vsapi.EventRunModeChanged,
			},
		},
	},
	{
		name: "ReceiveMessages",
		setupEngineResponse: func(
			server *vsmock.MockServer,
			mockResultCh <-chan any,
		) {
			server.Engine.EXPECT().
				SubscribeMessages(mock.Anything, &vsrpc.VsSubscribeMessagesRequest{
					SessionToken:    "test-token",
					SourcePluginUid: "plugin-1",
					SourceEffects: []*vsrpc.VsEffectSelector{
						{
							Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
							Direction: vsrpc.VsDirection_VS_DIRECTION_INPUT,
							EffectKey: 1,
						},
					},
				}).
				Return(&vsrpc.VsSubscription{SubscriptionToken: "sub-token"}, nil).
				Once()
			server.Engine.EXPECT().
				ReceiveMessages(mock.Anything, mock.Anything).
				RunAndReturn(func(
					req *vsrpc.VsReceiveMessagesRequest,
					stream grpc.ServerStreamingServer[vsrpc.VsMessage],
				) error {
					return streamResponse[*vsrpc.VsReceiveMessagesRequest, vsrpc.VsMessage](
						stream, mockResultCh, stream.Context(), req)
				}).
				Once()
			server.Engine.EXPECT().
				UnsubscribeMessages(mock.Anything, &vsrpc.VsUnsubscribeMessagesRequest{
					SessionToken:      "test-token",
					SubscriptionToken: "sub-token",
				}).
				Return(&vsrpc.VsEmpty{}, nil).
				Maybe()
		},
		startStreamRequest: func(
			ctx context.Context, cl *vsctl.EngineClient,
		) (<-chan any, <-chan error) {
			msgChan, errChan := cl.ReceiveMessages(ctx, "plugin-1", []vsapi.EffectSelector{
				{
					Scope:     vsapi.FlowScopeDefault,
					Direction: vsapi.FlowDirectionInput,
					EffectKey: 1,
				},
			})
			return receiveStreamResponse[vsapi.PluginMessage](cl, msgChan, errChan)
		},
		rpcMessages: []any{
			&vsrpc.VsMessage{
				SourcePluginUid: "plugin-1",
				SourceEffect: &vsrpc.VsEffectSelector{
					Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
					Direction: vsrpc.VsDirection_VS_DIRECTION_INPUT,
					EffectKey: 1,
				},
				MessagePayload: nil,
			},
			&vsrpc.VsMessage{
				SourcePluginUid: "plugin-2",
				SourceEffect:    nil,
				MessagePayload: &anypb.Any{
					TypeUrl: "type.googleapis.com/test.Payload",
					Value:   nil,
				},
			},
		},
		decodedMessages: []any{
			vsapi.PluginMessage{
				SourcePluginUID: "plugin-1",
				SourceEffect: &vsapi.EffectSelector{
					Scope:     vsapi.FlowScopeDefault,
					Direction: vsapi.FlowDirectionInput,
					EffectKey: 1,
				},
				MessagePayload: nil,
			},
			vsapi.PluginMessage{
				SourcePluginUID: "plugin-2",
				SourceEffect:    nil,
				MessagePayload: &anypb.Any{
					TypeUrl: "type.googleapis.com/test.Payload",
					Value:   nil,
				},
			},
		},
	},

	{
		name: "ReceiveCaptions",
		setupEngineResponse: func(
			server *vsmock.MockServer,
			mockResultCh <-chan any,
		) {
			server.Engine.EXPECT().
				SubscribeCaptions(mock.Anything, &vsrpc.VsSubscribeCaptionsRequest{
					SessionToken: "test-token",
				}).
				Return(&vsrpc.VsSubscription{SubscriptionToken: "sub-token"}, nil).
				Once()
			server.Engine.EXPECT().
				ReceiveCaptions(mock.Anything, mock.Anything).
				RunAndReturn(func(
					req *vsrpc.VsReceiveCaptionsRequest,
					stream grpc.ServerStreamingServer[vsrpc.VsCaption],
				) error {
					return streamResponse[*vsrpc.VsReceiveCaptionsRequest, vsrpc.VsCaption](
						stream, mockResultCh, stream.Context(), req)
				}).
				Once()
			server.Engine.EXPECT().
				UnsubscribeCaptions(mock.Anything, &vsrpc.VsUnsubscribeCaptionsRequest{
					SessionToken:      "test-token",
					SubscriptionToken: "sub-token",
				}).
				Return(&vsrpc.VsEmpty{}, nil).
				Maybe()
		},
		startStreamRequest: func(
			ctx context.Context, cl *vsctl.EngineClient,
		) (<-chan any, <-chan error) {
			msgChan, errChan := cl.ReceiveCaptions(ctx)
			return receiveStreamResponse[vsapi.Caption](cl, msgChan, errChan)
		},
		rpcMessages: []any{
			&vsrpc.VsCaption{
				DeviceUid: "dev1",
				Timecode:  durationpb.New(5 * time.Second),
				Speaker:   "Alice",
				IsPartial: false,
				Text:      "hello",
			},
			&vsrpc.VsCaption{
				DeviceUid: "dev2",
				Timecode:  durationpb.New(10 * time.Second),
				Speaker:   "Bob",
				IsPartial: true,
				Text:      "world",
			},
		},
		decodedMessages: []any{
			vsapi.Caption{
				DeviceUID: "dev1",
				Timecode:  5 * time.Second,
				Speaker:   "Alice",
				IsPartial: false,
				Text:      "hello",
			},
			vsapi.Caption{
				DeviceUID: "dev2",
				Timecode:  10 * time.Second,
				Speaker:   "Bob",
				IsPartial: true,
				Text:      "world",
			},
		},
	},
}

type RequestsSuite struct {
	suite.Suite
	server          *vsmock.MockServer
	client          *vsctl.EngineClient
	openSessionCall *mock.Call
}

func (s *RequestsSuite) SetupSubTest() {
	s.server = vsmock.StartServer(s.T())

	s.openSessionCall = s.server.Engine.EXPECT().
		OpenSession(mock.Anything, &vsrpc.VsOpenSessionRequest{
			OpenMode: vsrpc.VsOpenMode_VS_OPEN_MODE_WAIT_USER,
			UserName: "test-user",
		}).
		Return(&vsrpc.VsSessionState{
			SessionToken:    "test-token",
			RenewalInterval: durationpb.New(hugeRenewInterval),
			ExpiresAt:       nil,
		}, nil).
		Maybe()

	s.server.Engine.EXPECT().
		CloseSession(mock.Anything, &vsrpc.VsCloseSessionRequest{
			SessionToken: "test-token",
		}).
		Return(&vsrpc.VsEmpty{}, nil).
		Maybe()

	rpcConn := newGrpcConn(s.server.Address)
	var err error
	s.client, err = vsctl.NewEngineClient(rpcConn, vsctl.EngineConfig{
		UserName: "test-user",
	})
	s.Require().NoError(err)
}

func (s *RequestsSuite) TearDownSubTest() {
	_ = s.client.Close()
	s.server.Stop()
}

func TestRequestsSuite(t *testing.T) {
	suite.Run(t, new(RequestsSuite))
}

// Call each unary RPC method.
// Check that server receives correct request and response is decoded.
func (s *RequestsSuite) TestUnaryRequest() {
	for _, tc := range unaryCases {
		s.Run(tc.name, func() {
			mockResultCh := make(chan any, 1)
			mockResultCh <- tc.rpcResponse
			tc.setupEngineResponse(s.server, mockResultCh, nil)

			result, err := tc.sendRequest(context.Background(), s.client)
			s.Require().NoError(err)
			s.Assert().Equal(tc.decodedResponse, result)
		})
	}
}

// Send each request with various valid response shapes covering all proto message variants.
// Check that server receives the expected request and the response is decoded.
func (s *RequestsSuite) TestSerialization() {
	for _, tc := range serializationCases {
		s.Run(tc.name, func() {
			tc.setupEngineResponse(s.server)
			result, err := tc.sendRequest(context.Background(), s.client)
			s.Require().NoError(err)
			tc.checkResponse(s.T(), result)
		})
	}
}

// Call each unary RPC method when server returns an error.
// Check that client receives the error translated to appropriate vsctl error type.
func (s *RequestsSuite) TestUnaryRequestError() {
	tests := []struct {
		name          string
		code          codes.Code
		expectedError error
	}{
		{
			name:          "Unavailable",
			code:          codes.Unavailable,
			expectedError: vsctl.ErrEngineUnavailable,
		},
		{
			name:          "Unimplemented",
			code:          codes.Unimplemented,
			expectedError: vsctl.ErrEngineVersionMismatch,
		},
		{
			name:          "Aborted",
			code:          codes.Aborted,
			expectedError: vsctl.ErrEngineFault,
		},
		{
			name:          "Internal",
			code:          codes.Internal,
			expectedError: vsctl.ErrEngineFault,
		},
		{
			name:          "DeadlineExceeded",
			code:          codes.DeadlineExceeded,
			expectedError: vsctl.ErrRequestTimeout,
		},
		{
			name:          "InvalidArgument",
			code:          codes.InvalidArgument,
			expectedError: vsctl.ErrRequestInvalid,
		},
		{
			name:          "NotFound",
			code:          codes.NotFound,
			expectedError: vsctl.ErrResourceNotFound,
		},
		{
			name:          "AlreadyExists",
			code:          codes.AlreadyExists,
			expectedError: vsctl.ErrResourceAlreadyExists,
		},
		{
			name:          "ResourceExhausted",
			code:          codes.ResourceExhausted,
			expectedError: vsctl.ErrResourceExhausted,
		},
		{
			name:          "PermissionDenied",
			code:          codes.PermissionDenied,
			expectedError: vsctl.ErrPermissionDenied,
		},
		{
			name:          "Unmapped",
			code:          codes.DataLoss,
			expectedError: vsctl.ErrEngineFault,
		},
	}

	for _, tc := range unaryCases {
		s.Run(tc.name, func() {
			for _, tt := range tests {
				s.Run(tt.name, func() {
					mockResultCh := make(chan any, 1)
					mockResultCh <- status.Error(tt.code, "error")
					tc.setupEngineResponse(s.server, mockResultCh, nil)

					_, err := tc.sendRequest(context.Background(), s.client)
					s.Require().Error(err)
					s.Assert().ErrorIs(err, tt.expectedError)
				})
			}
		})
	}
}

// Call each unary RPC method with a timeout when server hangs.
// Check that client receives ErrRequestTimeout.
func (s *RequestsSuite) TestUnaryRequestTimeout() {
	for _, tc := range unaryCases {
		s.Run(tc.name, func() {
			mockResultCh := make(chan any)
			defer close(mockResultCh)
			tc.setupEngineResponse(s.server, mockResultCh, nil)

			rpcConn := newGrpcConn(s.server.Address)
			client, err := vsctl.NewEngineClient(rpcConn, vsctl.EngineConfig{
				UserName:       "test-user",
				RequestTimeout: 50 * time.Millisecond,
			})
			s.Require().NoError(err)
			defer func() { _ = client.Close() }()

			_, err = tc.sendRequest(context.Background(), client)
			s.Require().Error(err)
			s.Assert().ErrorIs(err, vsctl.ErrRequestTimeout)
		})
	}
}

// Call each unary RPC method with a pre-canceled or mid-request canceled context.
// Check that client receives ErrRequestCanceled.
func (s *RequestsSuite) TestUnaryRequestCancel() {
	for _, tc := range unaryCases {
		s.Run(tc.name, func() {
			s.Run("Before", func() {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()

				_, err := tc.sendRequest(ctx, s.client)
				s.Require().Error(err)
				s.Assert().ErrorIs(err, vsctl.ErrRequestCanceled)
			})

			s.Run("DuringWithCause", func() {
				mockResultCh := make(chan any)
				defer close(mockResultCh)
				mockEnteredCh := make(chan struct{})
				tc.setupEngineResponse(s.server, mockResultCh, mockEnteredCh)

				cause := errors.New("test cause")
				ctx, cancel := context.WithCancelCause(context.Background())
				defer cancel(nil)

				errResult := make(chan error, 1)
				go func() {
					_, err := tc.sendRequest(ctx, s.client)
					errResult <- err
				}()

				<-mockEnteredCh
				cancel(cause)

				err := <-errResult
				s.Require().Error(err)
				s.Assert().ErrorIs(err, vsctl.ErrRequestCanceled)
				s.Assert().ErrorIs(err, cause)
			})

			s.Run("During", func() {
				mockResultCh := make(chan any)
				defer close(mockResultCh)
				mockEnteredCh := make(chan struct{})
				tc.setupEngineResponse(s.server, mockResultCh, mockEnteredCh)

				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()

				errResult := make(chan error, 1)
				go func() {
					_, err := tc.sendRequest(ctx, s.client)
					errResult <- err
				}()

				<-mockEnteredCh
				cancel()

				err := <-errResult
				s.Require().Error(err)
				s.Assert().ErrorIs(err, vsctl.ErrRequestCanceled)
			})
		})
	}
}

// Close the client while each unary RPC is in flight.
// Check that the in-flight request returns ErrClientClosed.
func (s *RequestsSuite) TestUnaryRequestClose() {
	for _, tc := range unaryCases {
		s.Run(tc.name, func() {
			// Blocking mockResultCh causes the RPC to hang until the context is canceled.
			mockResultCh := make(chan any)
			defer close(mockResultCh)
			mockEnteredCh := make(chan struct{})
			tc.setupEngineResponse(s.server, mockResultCh, mockEnteredCh)

			reqDone := make(chan error, 1)
			go func() {
				_, err := tc.sendRequest(context.Background(), s.client)
				reqDone <- err
			}()

			// Wait until the request has reached the mock before closing.
			<-mockEnteredCh

			// Close the client; this should abort the in-flight request.
			_ = s.client.Close()

			err := <-reqDone
			s.Require().Error(err)
			s.Assert().ErrorIs(err, vsctl.ErrClientClosed)
		})
	}
}

// Call each unary RPC method on a closed client.
// Check that client receives ErrClientClosed.
func (s *RequestsSuite) TestUnaryRequestClosedClient() {
	for _, tc := range unaryCases {
		s.Run(tc.name, func() {
			err := s.client.Close()
			s.Require().NoError(err)

			_, err = tc.sendRequest(context.Background(), s.client)
			s.Require().Error(err)
			s.Assert().ErrorIs(err, vsctl.ErrClientClosed)
		})
	}
}

// Call each unary RPC method after session renewal fails.
// Check that client receives ErrEngineUnavailable.
func (s *RequestsSuite) TestUnaryRequestRenewalFailed() {
	for _, tc := range unaryCases {
		s.Run(tc.name, func() {
			s.openSessionCall.Unset()

			s.server.Engine.EXPECT().
				OpenSession(mock.Anything, &vsrpc.VsOpenSessionRequest{
					OpenMode: vsrpc.VsOpenMode_VS_OPEN_MODE_WAIT_USER,
					UserName: "test-user",
				}).
				Return(&vsrpc.VsSessionState{
					SessionToken:    "test-token",
					RenewalInterval: durationpb.New(testRenewInterval),
					ExpiresAt:       nil,
				}, nil).
				Once()

			s.server.Engine.EXPECT().
				RenewSession(mock.Anything, &vsrpc.VsRenewSessionRequest{
					SessionToken: "test-token",
				}).
				Return(nil, status.Error(codes.Unavailable, "unavailable")).
				Once()

			// Trigger connect so session is opened and renewal begins.
			mockResultCh := make(chan any, 1)
			mockResultCh <- tc.rpcResponse
			tc.setupEngineResponse(s.server, mockResultCh, nil)
			_, _ = tc.sendRequest(context.Background(), s.client)

			<-s.client.Context().Done()

			_, err := tc.sendRequest(context.Background(), s.client)
			s.Require().Error(err)
			s.Assert().ErrorIs(err, vsctl.ErrEngineUnavailable)
		})
	}
}

// Call each streaming RPC method.
// Check that server receives correct request and messages are decoded.
func (s *RequestsSuite) TestStreamRequest() {
	for _, sc := range streamCases {
		s.Run(sc.name, func() {
			mockResultCh := make(chan any, len(sc.rpcMessages))
			for _, m := range sc.rpcMessages {
				mockResultCh <- m
			}
			close(mockResultCh)
			sc.setupEngineResponse(s.server, mockResultCh)

			recvCh, errChan := sc.startStreamRequest(context.Background(), s.client)

			var received []any
			for m := range recvCh {
				received = append(received, m)
			}

			streamErr := <-errChan
			s.Require().NoError(streamErr)
			s.Assert().Equal(sc.decodedMessages, received)
		})
	}
}

// Call each streaming RPC method when server fails to start, hangs, or fails mid-stream.
// Check that client receives the error translated to appropriate vsctl error type.
func (s *RequestsSuite) TestStreamRequestError() {
	tests := []struct {
		name          string
		code          codes.Code
		expectedError error
	}{
		{
			name:          "Unavailable",
			code:          codes.Unavailable,
			expectedError: vsctl.ErrEngineUnavailable,
		},
		{
			name:          "Unimplemented",
			code:          codes.Unimplemented,
			expectedError: vsctl.ErrEngineVersionMismatch,
		},
		{
			name:          "Aborted",
			code:          codes.Aborted,
			expectedError: vsctl.ErrEngineFault,
		},
		{
			name:          "Internal",
			code:          codes.Internal,
			expectedError: vsctl.ErrEngineFault,
		},
		{
			name:          "DeadlineExceeded",
			code:          codes.DeadlineExceeded,
			expectedError: vsctl.ErrRequestTimeout,
		},
		{
			name:          "InvalidArgument",
			code:          codes.InvalidArgument,
			expectedError: vsctl.ErrRequestInvalid,
		},
		{
			name:          "NotFound",
			code:          codes.NotFound,
			expectedError: vsctl.ErrResourceNotFound,
		},
		{
			name:          "AlreadyExists",
			code:          codes.AlreadyExists,
			expectedError: vsctl.ErrResourceAlreadyExists,
		},
		{
			name:          "ResourceExhausted",
			code:          codes.ResourceExhausted,
			expectedError: vsctl.ErrResourceExhausted,
		},
		{
			name:          "PermissionDenied",
			code:          codes.PermissionDenied,
			expectedError: vsctl.ErrPermissionDenied,
		},
		{
			name:          "Unmapped",
			code:          codes.DataLoss,
			expectedError: vsctl.ErrEngineFault,
		},
	}

	s.Run("FailsToStart", func() {
		for _, sc := range streamCases {
			s.Run(sc.name, func() {
				for _, tt := range tests {
					s.Run(tt.name, func() {
						mockResultCh := make(chan any, 1)
						mockResultCh <- status.Error(tt.code, "error")
						sc.setupEngineResponse(s.server, mockResultCh)

						_, errChan := sc.startStreamRequest(context.Background(), s.client)

						streamErr, ok := <-errChan
						s.Require().True(ok)
						s.Require().Error(streamErr)
						s.Assert().ErrorIs(streamErr, tt.expectedError)
					})
				}
			})
		}
	})

	s.Run("Timeout", func() {
		for _, sc := range streamCases {
			s.Run(sc.name, func() {
				mockResultCh := make(chan any)
				sc.setupEngineResponse(s.server, mockResultCh)
				defer close(mockResultCh)

				ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
				defer cancel()

				_, errChan := sc.startStreamRequest(ctx, s.client)

				streamErr, ok := <-errChan
				s.Require().True(ok)
				s.Require().Error(streamErr)
				s.Assert().ErrorIs(streamErr, vsctl.ErrRequestTimeout)
			})
		}
	})

	s.Run("FailsMidStream", func() {
		for _, sc := range streamCases {
			s.Run(sc.name, func() {
				for _, tt := range tests {
					s.Run(tt.name, func() {
						mockResultCh := make(chan any, 2)
						mockResultCh <- sc.rpcMessages[0]
						mockResultCh <- status.Error(tt.code, "mid-stream failure")
						close(mockResultCh)
						sc.setupEngineResponse(s.server, mockResultCh)

						recvCh, errChan := sc.startStreamRequest(context.Background(), s.client)
						for range recvCh {
						}

						streamErr, ok := <-errChan
						s.Require().True(ok)
						s.Require().Error(streamErr)
						s.Assert().ErrorIs(streamErr, tt.expectedError)
					})
				}
			})
		}
	})
}

// Call each streaming RPC method with a pre-canceled or mid-stream canceled context.
// Check that client receives ErrRequestCanceled.
func (s *RequestsSuite) TestStreamRequestCancel() {
	for _, sc := range streamCases {
		s.Run(sc.name, func() {
			s.Run("Before", func() {
				ctx, cancel := context.WithCancel(context.Background())
				cancel()

				_, errChan := sc.startStreamRequest(ctx, s.client)

				streamErr, ok := <-errChan
				s.Require().True(ok)
				s.Require().Error(streamErr)
				s.Assert().ErrorIs(streamErr, vsctl.ErrRequestCanceled)
			})

			s.Run("DuringWithCause", func() {
				mockResultCh := make(chan any)
				sc.setupEngineResponse(s.server, mockResultCh)
				defer close(mockResultCh)

				cause := errors.New("test cause")
				ctx, cancel := context.WithCancelCause(context.Background())
				defer cancel(nil)

				_, errChan := sc.startStreamRequest(ctx, s.client)

				time.Sleep(50 * time.Millisecond)
				cancel(cause)

				streamErr, ok := <-errChan
				s.Require().True(ok)
				s.Require().Error(streamErr)
				s.Assert().ErrorIs(streamErr, vsctl.ErrRequestCanceled)
				s.Assert().ErrorIs(streamErr, cause)
			})

			s.Run("During", func() {
				mockResultCh := make(chan any)
				sc.setupEngineResponse(s.server, mockResultCh)
				defer close(mockResultCh)

				ctx, cancel := context.WithCancel(context.Background())
				defer cancel()

				_, errChan := sc.startStreamRequest(ctx, s.client)

				time.Sleep(50 * time.Millisecond)
				cancel()

				streamErr, ok := <-errChan
				s.Require().True(ok)
				s.Require().Error(streamErr)
				s.Assert().ErrorIs(streamErr, vsctl.ErrRequestCanceled)
			})
		})
	}
}

// Cancel the context of a streaming RPC that supports unsubscribe-on-cancel.
// Check that the client sends the matching UnsubscribeXxx request to release the
// subscription on the engine.
func (s *RequestsSuite) TestStreamRequestCancelUnsubscribe() {
	cases := []struct {
		name        string
		setupMock   func(server *vsmock.MockServer, unsubscribed chan<- struct{})
		startStream func(
			ctx context.Context, cl *vsctl.EngineClient,
		) (<-chan any, <-chan error)
	}{
		{
			name: "ReceiveMessages",
			setupMock: func(server *vsmock.MockServer, unsubscribed chan<- struct{}) {
				server.Engine.EXPECT().
					SubscribeMessages(mock.Anything, mock.Anything).
					Return(&vsrpc.VsSubscription{SubscriptionToken: "sub-token"}, nil).
					Once()
				server.Engine.EXPECT().
					ReceiveMessages(mock.Anything, mock.Anything).
					RunAndReturn(func(
						_ *vsrpc.VsReceiveMessagesRequest,
						stream grpc.ServerStreamingServer[vsrpc.VsMessage],
					) error {
						<-stream.Context().Done()
						return stream.Context().Err()
					}).
					Once()
				server.Engine.EXPECT().
					UnsubscribeMessages(mock.Anything, &vsrpc.VsUnsubscribeMessagesRequest{
						SessionToken:      "test-token",
						SubscriptionToken: "sub-token",
					}).
					RunAndReturn(func(
						_ context.Context, _ *vsrpc.VsUnsubscribeMessagesRequest,
					) (*vsrpc.VsEmpty, error) {
						close(unsubscribed)
						return &vsrpc.VsEmpty{}, nil
					}).
					Once()
			},
			startStream: func(
				ctx context.Context, cl *vsctl.EngineClient,
			) (<-chan any, <-chan error) {
				msgChan, errChan := cl.ReceiveMessages(ctx, "plugin-1", nil)
				return receiveStreamResponse[vsapi.PluginMessage](cl, msgChan, errChan)
			},
		},
		{
			name: "ReceiveEvents",
			setupMock: func(server *vsmock.MockServer, unsubscribed chan<- struct{}) {
				server.Engine.EXPECT().
					SubscribeEvents(mock.Anything, mock.Anything).
					Return(&vsrpc.VsSubscription{SubscriptionToken: "sub-token"}, nil).
					Once()
				server.Engine.EXPECT().
					ReceiveEvents(mock.Anything, mock.Anything).
					RunAndReturn(func(
						_ *vsrpc.VsReceiveEventsRequest,
						stream grpc.ServerStreamingServer[vsrpc.VsEvent],
					) error {
						<-stream.Context().Done()
						return stream.Context().Err()
					}).
					Once()
				server.Engine.EXPECT().
					UnsubscribeEvents(mock.Anything, &vsrpc.VsUnsubscribeEventsRequest{
						SessionToken:      "test-token",
						SubscriptionToken: "sub-token",
					}).
					RunAndReturn(func(
						_ context.Context, _ *vsrpc.VsUnsubscribeEventsRequest,
					) (*vsrpc.VsEmpty, error) {
						close(unsubscribed)
						return &vsrpc.VsEmpty{}, nil
					}).
					Once()
			},
			startStream: func(
				ctx context.Context, cl *vsctl.EngineClient,
			) (<-chan any, <-chan error) {
				msgChan, errChan := cl.ReceiveEvents(ctx)
				return receiveStreamResponse[vsapi.Event](cl, msgChan, errChan)
			},
		},
		{
			name: "ReceiveCaptions",
			setupMock: func(server *vsmock.MockServer, unsubscribed chan<- struct{}) {
				server.Engine.EXPECT().
					SubscribeCaptions(mock.Anything, mock.Anything).
					Return(&vsrpc.VsSubscription{SubscriptionToken: "sub-token"}, nil).
					Once()
				server.Engine.EXPECT().
					ReceiveCaptions(mock.Anything, mock.Anything).
					RunAndReturn(func(
						_ *vsrpc.VsReceiveCaptionsRequest,
						stream grpc.ServerStreamingServer[vsrpc.VsCaption],
					) error {
						<-stream.Context().Done()
						return stream.Context().Err()
					}).
					Once()
				server.Engine.EXPECT().
					UnsubscribeCaptions(mock.Anything, &vsrpc.VsUnsubscribeCaptionsRequest{
						SessionToken:      "test-token",
						SubscriptionToken: "sub-token",
					}).
					RunAndReturn(func(
						_ context.Context, _ *vsrpc.VsUnsubscribeCaptionsRequest,
					) (*vsrpc.VsEmpty, error) {
						close(unsubscribed)
						return &vsrpc.VsEmpty{}, nil
					}).
					Once()
			},
			startStream: func(
				ctx context.Context, cl *vsctl.EngineClient,
			) (<-chan any, <-chan error) {
				msgChan, errChan := cl.ReceiveCaptions(ctx)
				return receiveStreamResponse[vsapi.Caption](cl, msgChan, errChan)
			},
		},
	}

	for _, tc := range cases {
		s.Run(tc.name, func() {
			unsubscribed := make(chan struct{})
			tc.setupMock(s.server, unsubscribed)

			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			_, errChan := tc.startStream(ctx, s.client)

			// Give the stream time to be established on the server side.
			time.Sleep(50 * time.Millisecond)
			cancel()

			streamErr, ok := <-errChan
			s.Require().True(ok)
			s.Require().Error(streamErr)
			s.Assert().ErrorIs(streamErr, vsctl.ErrRequestCanceled)

			select {
			case <-unsubscribed:
			case <-time.After(time.Second):
				s.Fail("client did not send Unsubscribe request after cancellation")
			}
		})
	}
}

// Close the client while each streaming RPC is active.
// Check that the active stream returns ErrClientClosed on errChan, and that
// the message channel is also closed.
func (s *RequestsSuite) TestStreamRequestClose() {
	for _, sc := range streamCases {
		s.Run(sc.name, func() {
			// Blocking mockResultCh causes the stream to hang until the context is canceled.
			mockResultCh := make(chan any)
			defer close(mockResultCh)
			sc.setupEngineResponse(s.server, mockResultCh)

			recvCh, errChan := sc.startStreamRequest(context.Background(), s.client)

			// Give the stream time to be established on the server side.
			time.Sleep(50 * time.Millisecond)

			// Close the client; this should abort the active stream.
			_ = s.client.Close()

			for range recvCh {
			}

			streamErr, ok := <-errChan
			s.Require().True(ok)
			s.Require().Error(streamErr)
			s.Assert().ErrorIs(streamErr, vsctl.ErrClientClosed)
		})
	}
}

// Call each streaming RPC method on a closed client.
// Check that client receives ErrClientClosed.
func (s *RequestsSuite) TestStreamRequestClosedClient() {
	for _, sc := range streamCases {
		s.Run(sc.name, func() {
			err := s.client.Close()
			s.Require().NoError(err)

			_, errChan := sc.startStreamRequest(context.Background(), s.client)

			streamErr, ok := <-errChan
			s.Require().True(ok)
			s.Require().Error(streamErr)
			s.Assert().ErrorIs(streamErr, vsctl.ErrClientClosed)
		})
	}
}

// Call each streaming RPC method after session renewal fails.
// Check that client receives ErrEngineUnavailable on errChan.
func (s *RequestsSuite) TestStreamRequestRenewalFailed() {
	for _, sc := range streamCases {
		s.Run(sc.name, func() {
			s.openSessionCall.Unset()

			s.server.Engine.EXPECT().
				OpenSession(mock.Anything, &vsrpc.VsOpenSessionRequest{
					OpenMode: vsrpc.VsOpenMode_VS_OPEN_MODE_WAIT_USER,
					UserName: "test-user",
				}).
				Return(&vsrpc.VsSessionState{
					SessionToken:    "test-token",
					RenewalInterval: durationpb.New(testRenewInterval),
					ExpiresAt:       nil,
				}, nil).
				Once()

			s.server.Engine.EXPECT().
				RenewSession(mock.Anything, &vsrpc.VsRenewSessionRequest{
					SessionToken: "test-token",
				}).
				Return(nil, status.Error(codes.Unavailable, "unavailable")).
				Once()

			// Trigger connect so session is opened and renewal begins.
			mockResultCh := make(chan any)
			close(mockResultCh)
			sc.setupEngineResponse(s.server, mockResultCh)
			recvCh, _ := sc.startStreamRequest(context.Background(), s.client)
			for range recvCh {
			}

			<-s.client.Context().Done()

			_, errChan := sc.startStreamRequest(context.Background(), s.client)

			streamErr, ok := <-errChan
			s.Require().True(ok)
			s.Require().Error(streamErr)
			s.Assert().ErrorIs(streamErr, vsctl.ErrEngineUnavailable)
		})
	}
}
