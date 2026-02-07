// Copyright (c) ViveSound, LLC.
// All rights reserved.

package vsctl

import (
	"math"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	"vivesound.com/sdk/go/internal/vsrpc"
	"vivesound.com/sdk/go/vsapi"
)

func pbToActivationType(pb vsrpc.VsActivationType) vsapi.ActivationType {
	switch pb {
	case vsrpc.VsActivationType_VS_ACTIVATION_NONE:
		return vsapi.ActivationNone
	case vsrpc.VsActivationType_VS_ACTIVATION_TRIAL:
		return vsapi.ActivationTrial
	case vsrpc.VsActivationType_VS_ACTIVATION_KEY:
		return vsapi.ActivationKey
	case vsrpc.VsActivationType_VS_ACTIVATION_CREDS:
		return vsapi.ActivationCreds
	default:
		return vsapi.ActivationNone
	}
}

func pbToTrialActivation(pb *vsrpc.VsTrialActivation) *vsapi.TrialActivation {
	if pb == nil {
		return nil
	}
	return &vsapi.TrialActivation{
		ExpirationDate: pbTimestampToTime(pb.GetExpirationDate()),
	}
}

func pbToFullActivation(pb *vsrpc.VsFullActivation) *vsapi.FullActivation {
	if pb == nil {
		return nil
	}
	return &vsapi.FullActivation{
		UsedActivations:      uint64ToInt(pb.GetUsedActivations()),
		AvailableActivations: uint64ToInt(pb.GetAvailableActivations()),
		IssueDate:            pbTimestampToTime(pb.GetIssueDate()),
		ActivationDate:       pbTimestampToTime(pb.GetActivationDate()),
		ExpirationDate:       pbTimestampToTime(pb.GetExpirationDate()),
	}
}

func pbToLicenseState(pb *vsrpc.VsLicenseState) *vsapi.LicenseState {
	if pb == nil {
		return nil
	}

	state := &vsapi.LicenseState{
		Type:            pbToActivationType(pb.GetActivationType()),
		FullActivation:  nil,
		TrialActivation: nil,
	}

	switch activation := pb.GetDetails().(type) {
	case *vsrpc.VsLicenseState_FullActivation:
		state.FullActivation = pbToFullActivation(activation.FullActivation)
	case *vsrpc.VsLicenseState_TrialActivation:
		state.TrialActivation = pbToTrialActivation(activation.TrialActivation)
	}

	return state
}

func pbToPlugin(pb *vsrpc.VsPlugin) vsapi.Plugin {
	if pb == nil {
		return vsapi.Plugin{}
	}
	plugin := vsapi.Plugin{
		UID:           pb.GetUid(),
		Type:          vsapi.PluginTypeUnspecified,
		Location:      pb.GetLocation(),
		InstanceCount: pb.GetInstanceCount(),
	}
	switch pb.GetType() {
	case vsrpc.VsPluginType_VS_PLUGIN_UNSPECIFIED:
		plugin.Type = vsapi.PluginTypeUnspecified
	case vsrpc.VsPluginType_VS_PLUGIN_NATIVE:
		plugin.Type = vsapi.PluginTypeNative
	case vsrpc.VsPluginType_VS_PLUGIN_GOLANG:
		plugin.Type = vsapi.PluginTypeGolang
	default:
		plugin.Type = vsapi.PluginTypeUnspecified
	}
	return plugin
}

func pbToPluginMessage(pb *vsrpc.VsMessage) vsapi.PluginMessage {
	if pb == nil {
		return vsapi.PluginMessage{}
	}
	return vsapi.PluginMessage{
		SourcePluginUID: pb.GetSourcePluginUid(),
		SourceEffect:    pbToEffectSelector(pb.GetSourceEffect()),
		MessagePayload:  pb.GetMessagePayload(),
	}
}

func pbToRunMode(pb *vsrpc.VsRunMode) *vsapi.RunMode {
	if pb == nil {
		return nil
	}
	return &vsapi.RunMode{
		InputProcessing:  pbToProcessingMode(pb.GetInputProcessing()),
		OutputProcessing: pbToProcessingMode(pb.GetOutputProcessing()),
	}
}

func pbToProcessingMode(pb *vsrpc.VsProcessingMode) vsapi.ProcessingMode {
	if pb == nil {
		return vsapi.ProcessingMode{}
	}
	return vsapi.ProcessingMode{
		Enabled: pb.GetEnabled(),
	}
}

func processingModeToPb(pm *vsapi.ProcessingMode) *vsrpc.VsProcessingMode {
	if pm == nil {
		return nil
	}
	return &vsrpc.VsProcessingMode{
		Enabled: pm.Enabled,
	}
}

func flowSelectorToPb(fs vsapi.FlowSelector) *vsrpc.VsFlowSelector {
	pb := &vsrpc.VsFlowSelector{}
	switch fs.Scope {
	case vsapi.FlowScopeDefault:
		pb.Scope = vsrpc.VsScope_VS_SCOPE_DEFAULT
	default:
		pb.Scope = vsrpc.VsScope_VS_SCOPE_DEFAULT
	}
	switch fs.Direction {
	case vsapi.FlowDirectionInput:
		pb.Direction = vsrpc.VsDirection_VS_DIRECTION_INPUT
	case vsapi.FlowDirectionOutput:
		pb.Direction = vsrpc.VsDirection_VS_DIRECTION_OUTPUT
	default:
		pb.Direction = vsrpc.VsDirection_VS_DIRECTION_INPUT
	}
	return pb
}

func effectSelectorToPb(es vsapi.EffectSelector) *vsrpc.VsEffectSelector {
	pb := &vsrpc.VsEffectSelector{
		Scope:     vsrpc.VsScope_VS_SCOPE_DEFAULT,
		Direction: vsrpc.VsDirection_VS_DIRECTION_INPUT,
		EffectKey: es.EffectKey,
	}
	switch es.Scope {
	case vsapi.FlowScopeDefault:
		pb.Scope = vsrpc.VsScope_VS_SCOPE_DEFAULT
	default:
		pb.Scope = vsrpc.VsScope_VS_SCOPE_DEFAULT
	}
	switch es.Direction {
	case vsapi.FlowDirectionInput:
		pb.Direction = vsrpc.VsDirection_VS_DIRECTION_INPUT
	case vsapi.FlowDirectionOutput:
		pb.Direction = vsrpc.VsDirection_VS_DIRECTION_OUTPUT
	default:
		pb.Direction = vsrpc.VsDirection_VS_DIRECTION_INPUT
	}
	return pb
}

func pbToEffectSelector(pb *vsrpc.VsEffectSelector) *vsapi.EffectSelector {
	if pb == nil {
		return nil
	}
	es := &vsapi.EffectSelector{
		Scope:     vsapi.FlowScopeDefault,
		Direction: vsapi.FlowDirectionInput,
		EffectKey: pb.GetEffectKey(),
	}
	switch pb.GetScope() {
	case vsrpc.VsScope_VS_SCOPE_DEFAULT:
		es.Scope = vsapi.FlowScopeDefault
	default:
		es.Scope = vsapi.FlowScopeDefault
	}
	switch pb.GetDirection() {
	case vsrpc.VsDirection_VS_DIRECTION_INPUT:
		es.Direction = vsapi.FlowDirectionInput
	case vsrpc.VsDirection_VS_DIRECTION_OUTPUT:
		es.Direction = vsapi.FlowDirectionOutput
	default:
		es.Direction = vsapi.FlowDirectionInput
	}
	return es
}

func pbToFlowConfig(pb *vsrpc.VsFlowConfig) *vsapi.FlowConfig {
	if pb == nil {
		return nil
	}
	chain := make([]vsapi.EffectConfig, 0, len(pb.GetEffectChain()))
	for _, e := range pb.GetEffectChain() {
		chain = append(chain, pbToEffectConfig(e))
	}
	return &vsapi.FlowConfig{
		Route:       pbToRoute(pb.GetRoute()),
		EffectChain: chain,
	}
}

func flowConfigToPb(fc *vsapi.FlowConfig) *vsrpc.VsFlowConfig {
	if fc == nil {
		return nil
	}
	chain := make([]*vsrpc.VsEffectConfig, 0, len(fc.EffectChain))
	for i := range fc.EffectChain {
		chain = append(chain, effectConfigToPb(&fc.EffectChain[i]))
	}
	return &vsrpc.VsFlowConfig{
		Route:       routeToPb(fc.Route),
		EffectChain: chain,
	}
}

func pbToRoute(pb *vsrpc.VsRoute) *vsapi.Route {
	if pb == nil {
		return nil
	}
	return &vsapi.Route{
		DeviceUID: pb.GetDeviceUid(),
	}
}

func routeToPb(r *vsapi.Route) *vsrpc.VsRoute {
	if r == nil {
		return nil
	}
	return &vsrpc.VsRoute{
		DeviceUid: r.DeviceUID,
	}
}

func pbToEffectConfig(pb *vsrpc.VsEffectConfig) vsapi.EffectConfig {
	if pb == nil {
		return vsapi.EffectConfig{}
	}
	ec := vsapi.EffectConfig{
		EffectKey:        pb.GetEffectKey(),
		Disabled:         pb.GetDisabled(),
		Gain:             nil,
		Equalizer:        nil,
		NoiseReduction:   nil,
		RangeCompression: nil,
		Captioning:       nil,
		Plugin:           nil,
	}
	switch e := pb.GetEffect().(type) {
	case *vsrpc.VsEffectConfig_Gain:
		ec.Gain = pbToGainEffect(e.Gain)
	case *vsrpc.VsEffectConfig_Equalizer:
		ec.Equalizer = pbToEqualizerEffect(e.Equalizer)
	case *vsrpc.VsEffectConfig_RangeCompression:
		ec.RangeCompression = pbToRangeCompressionEffect(e.RangeCompression)
	case *vsrpc.VsEffectConfig_NoiseReduction:
		ec.NoiseReduction = pbToNoiseReductionEffect(e.NoiseReduction)
	case *vsrpc.VsEffectConfig_Captioning:
		ec.Captioning = pbToCaptioningEffect(e.Captioning)
	case *vsrpc.VsEffectConfig_Plugin:
		ec.Plugin = pbToPluginEffect(e.Plugin)
	}
	return ec
}

func effectConfigToPb(ec *vsapi.EffectConfig) *vsrpc.VsEffectConfig {
	if ec == nil {
		return nil
	}
	pb := &vsrpc.VsEffectConfig{
		EffectKey: ec.EffectKey,
		Disabled:  ec.Disabled,
		Effect:    nil,
	}
	switch {
	case ec.Gain != nil:
		pb.Effect = &vsrpc.VsEffectConfig_Gain{
			Gain: gainEffectToPb(ec.Gain),
		}
	case ec.Equalizer != nil:
		pb.Effect = &vsrpc.VsEffectConfig_Equalizer{
			Equalizer: equalizerEffectToPb(ec.Equalizer),
		}
	case ec.RangeCompression != nil:
		pb.Effect = &vsrpc.VsEffectConfig_RangeCompression{
			RangeCompression: rangeCompressionEffectToPb(ec.RangeCompression),
		}
	case ec.NoiseReduction != nil:
		pb.Effect = &vsrpc.VsEffectConfig_NoiseReduction{
			NoiseReduction: noiseReductionEffectToPb(ec.NoiseReduction),
		}
	case ec.Captioning != nil:
		pb.Effect = &vsrpc.VsEffectConfig_Captioning{
			Captioning: captioningEffectToPb(ec.Captioning),
		}
	case ec.Plugin != nil:
		pb.Effect = &vsrpc.VsEffectConfig_Plugin{
			Plugin: pluginEffectToPb(ec.Plugin),
		}
	}
	return pb
}

func pbToGainEffect(pb *vsrpc.VsGainEffect) *vsapi.GainEffect {
	if pb == nil {
		return nil
	}
	return &vsapi.GainEffect{
		ChannelGains: pb.GetChannelGains(),
	}
}

func gainEffectToPb(g *vsapi.GainEffect) *vsrpc.VsGainEffect {
	if g == nil {
		return nil
	}
	return &vsrpc.VsGainEffect{
		ChannelGains: g.ChannelGains,
	}
}

func pbToEqualizerEffect(pb *vsrpc.VsEqualizerEffect) *vsapi.EqualizerEffect {
	if pb == nil {
		return nil
	}
	return &vsapi.EqualizerEffect{
		BandFrequencies: pb.GetBandFrequencies(),
		BandGains:       pb.GetBandGains(),
	}
}

func equalizerEffectToPb(eq *vsapi.EqualizerEffect) *vsrpc.VsEqualizerEffect {
	if eq == nil {
		return nil
	}
	return &vsrpc.VsEqualizerEffect{
		BandFrequencies: eq.BandFrequencies,
		BandGains:       eq.BandGains,
	}
}

func pbToRangeCompressionEffect(
	pb *vsrpc.VsRangeCompressionEffect,
) *vsapi.RangeCompressionEffect {
	if pb == nil {
		return nil
	}
	return &vsapi.RangeCompressionEffect{
		BoostLevel:       pb.GetBoostLevel(),
		CompressionRatio: pb.GetCompressionRatio(),
		Levels:           pbToRangeCompressionLevels(pb.GetLevels()),
	}
}

func rangeCompressionEffectToPb(
	rc *vsapi.RangeCompressionEffect,
) *vsrpc.VsRangeCompressionEffect {
	if rc == nil {
		return nil
	}
	return &vsrpc.VsRangeCompressionEffect{
		BoostLevel:       rc.BoostLevel,
		CompressionRatio: rc.CompressionRatio,
		Levels:           rangeCompressionLevelsToPb(rc.Levels),
	}
}

func pbToRangeCompressionLevels(
	pb *vsrpc.VsRangeCompressionLevels,
) *vsapi.RangeCompressionLevels {
	if pb == nil {
		return nil
	}
	return &vsapi.RangeCompressionLevels{
		BassTargetLevel:   pb.GetBassTargetLevel(),
		MidsTargetLevel:   pb.GetMidsTargetLevel(),
		TrebleTargetLevel: pb.GetTrebleTargetLevel(),
	}
}

func rangeCompressionLevelsToPb(
	levels *vsapi.RangeCompressionLevels,
) *vsrpc.VsRangeCompressionLevels {
	if levels == nil {
		return nil
	}
	return &vsrpc.VsRangeCompressionLevels{
		BassTargetLevel:   levels.BassTargetLevel,
		MidsTargetLevel:   levels.MidsTargetLevel,
		TrebleTargetLevel: levels.TrebleTargetLevel,
	}
}

func pbToNoiseReductionEffect(pb *vsrpc.VsNoiseReductionEffect) *vsapi.NoiseReductionEffect {
	if pb == nil {
		return nil
	}

	nr := &vsapi.NoiseReductionEffect{}
	switch pb.GetMode() {
	case vsrpc.VsNoiseReductionMode_VS_NOISE_REDUCTION_DSP:
		nr.Mode = vsapi.NoiseReductionDSP
	case vsrpc.VsNoiseReductionMode_VS_NOISE_REDUCTION_RNN:
		nr.Mode = vsapi.NoiseReductionRNN
	default:
		nr.Mode = vsapi.NoiseReductionDSP
	}

	return nr
}

func noiseReductionEffectToPb(nr *vsapi.NoiseReductionEffect) *vsrpc.VsNoiseReductionEffect {
	if nr == nil {
		return nil
	}

	pb := &vsrpc.VsNoiseReductionEffect{}
	switch nr.Mode {
	case vsapi.NoiseReductionDSP:
		pb.Mode = vsrpc.VsNoiseReductionMode_VS_NOISE_REDUCTION_DSP
	case vsapi.NoiseReductionRNN:
		pb.Mode = vsrpc.VsNoiseReductionMode_VS_NOISE_REDUCTION_RNN
	default:
		pb.Mode = vsrpc.VsNoiseReductionMode_VS_NOISE_REDUCTION_DSP
	}

	return pb
}

func pbToCaptioningEffect(pb *vsrpc.VsCaptioningEffect) *vsapi.CaptioningEffect {
	if pb == nil {
		return nil
	}
	return &vsapi.CaptioningEffect{
		LanguageCode: pb.GetLanguageCode(),
	}
}

func captioningEffectToPb(ce *vsapi.CaptioningEffect) *vsrpc.VsCaptioningEffect {
	if ce == nil {
		return nil
	}
	return &vsrpc.VsCaptioningEffect{
		LanguageCode: ce.LanguageCode,
	}
}

func pbToPluginEffect(pb *vsrpc.VsPluginEffect) *vsapi.PluginEffect {
	if pb == nil {
		return nil
	}
	return &vsapi.PluginEffect{
		PluginUID:    pb.GetPluginUid(),
		CustomConfig: pb.GetCustomConfig(),
	}
}

func pluginEffectToPb(pe *vsapi.PluginEffect) *vsrpc.VsPluginEffect {
	if pe == nil {
		return nil
	}
	return &vsrpc.VsPluginEffect{
		PluginUid:    pe.PluginUID,
		CustomConfig: pe.CustomConfig,
	}
}

func pbToCaption(pb *vsrpc.VsCaption) vsapi.Caption {
	if pb == nil {
		return vsapi.Caption{}
	}

	var timecode time.Duration
	if tc := pb.GetTimecode(); tc != nil {
		timecode = tc.AsDuration()
	}

	return vsapi.Caption{
		DeviceUID: pb.GetDeviceUid(),
		Timecode:  timecode,
		Speaker:   pb.GetSpeaker(),
		IsPartial: pb.GetIsPartial(),
		Text:      pb.GetText(),
	}
}

func pbToCaptionsConfig(pb *vsrpc.VsCaptionsConfig) *vsapi.CaptionsConfig {
	if pb == nil {
		return nil
	}
	config := &vsapi.CaptionsConfig{
		Provider: vsapi.CaptionsProviderBilled,
		ByocAuth: nil,
	}
	switch pb.GetProvider() {
	case vsrpc.VsCaptionsProvider_VS_CAPTIONS_PROVIDER_BILLED:
		config.Provider = vsapi.CaptionsProviderBilled
	case vsrpc.VsCaptionsProvider_VS_CAPTIONS_PROVIDER_BYOC:
		config.Provider = vsapi.CaptionsProviderBYOC
	default:
		config.Provider = vsapi.CaptionsProviderBilled
	}
	if auth := pb.GetByocAuth(); auth != nil {
		config.ByocAuth = &vsapi.CaptionsAuth{
			AWSAccessKey: auth.GetAwsAccessKey(),
			AWSSecretKey: auth.GetAwsSecretKey(),
		}
	}
	return config
}

func captionsConfigToPb(cc *vsapi.CaptionsConfig) *vsrpc.VsCaptionsConfig {
	if cc == nil {
		return nil
	}
	pb := &vsrpc.VsCaptionsConfig{
		Provider: vsrpc.VsCaptionsProvider_VS_CAPTIONS_PROVIDER_BILLED,
		ByocAuth: nil,
	}
	switch cc.Provider {
	case vsapi.CaptionsProviderBilled:
		pb.Provider = vsrpc.VsCaptionsProvider_VS_CAPTIONS_PROVIDER_BILLED
	case vsapi.CaptionsProviderBYOC:
		pb.Provider = vsrpc.VsCaptionsProvider_VS_CAPTIONS_PROVIDER_BYOC
	default:
		pb.Provider = vsrpc.VsCaptionsProvider_VS_CAPTIONS_PROVIDER_BILLED
	}
	if cc.ByocAuth != nil {
		pb.ByocAuth = &vsrpc.VsCaptionsAuth{
			AwsAccessKey: cc.ByocAuth.AWSAccessKey,
			AwsSecretKey: cc.ByocAuth.AWSSecretKey,
		}
	}
	return pb
}

func pbToDevice(pb *vsrpc.VsDevice) vsapi.Device {
	if pb == nil {
		return vsapi.Device{}
	}
	return vsapi.Device{
		UID:         pb.GetUid(),
		Driver:      pbToDeviceDriver(pb.GetDriver()),
		SystemName:  pb.GetSystemName(),
		DisplayName: pb.GetDisplayName(),
		FeatureMask: pbToDeviceFeature(pb.GetFeatureMask()),
	}
}

func pbToDeviceList(pb *vsrpc.VsDeviceList) []vsapi.Device {
	if pb == nil {
		return nil
	}

	devices := make([]vsapi.Device, 0, len(pb.GetInputDevices())+len(pb.GetOutputDevices()))

	for _, d := range pb.GetInputDevices() {
		devices = append(devices, pbToDevice(d))
	}

	for _, d := range pb.GetOutputDevices() {
		devices = append(devices, pbToDevice(d))
	}

	return devices
}

func pbToDeviceDriver(pb vsrpc.VsDeviceDriver) vsapi.DeviceDriver {
	switch pb {
	case vsrpc.VsDeviceDriver_VS_DEVICE_DRIVER_UNSPECIFIED:
		return vsapi.DeviceDriverUnspecified
	case vsrpc.VsDeviceDriver_VS_DEVICE_DRIVER_COREAUDIO:
		return vsapi.DeviceDriverCoreAudio
	case vsrpc.VsDeviceDriver_VS_DEVICE_DRIVER_WASAPI:
		return vsapi.DeviceDriverWASAPI
	default:
		return vsapi.DeviceDriverUnspecified
	}
}

var deviceFeatureMapping = map[vsrpc.VsDeviceFeature]vsapi.DeviceFeature{
	vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_UNSPECIFIED: 0,
	vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_INPUT:       vsapi.DeviceFeatureInput,
	vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_OUTPUT:      vsapi.DeviceFeatureOutput,
	vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_DEFAULT:     vsapi.DeviceFeatureDefault,
	vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_VIRTUAL:     vsapi.DeviceFeatureVirtual,
	vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_BUILTIN:     vsapi.DeviceFeatureBuiltin,
	vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_HEADSET:     vsapi.DeviceFeatureHeadset,
	vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_BLUETOOTH:   vsapi.DeviceFeatureBluetooth,
	vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_AIRPLAY:     vsapi.DeviceFeatureAirplay,
	vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_USB:         vsapi.DeviceFeatureUSB,
	vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_THUNDERBOLT: vsapi.DeviceFeatureThunderbolt,
	vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_HDMI:        vsapi.DeviceFeatureHDMI,
	vsrpc.VsDeviceFeature_VS_DEVICE_FEATURE_DISPLAYPORT: vsapi.DeviceFeatureDisplayPort,
}

func pbToDeviceFeature(pb uint64) vsapi.DeviceFeature {
	var features vsapi.DeviceFeature
	for pbFeature, localFeature := range deviceFeatureMapping {
		if pb&uint64(pbFeature) != 0 {
			features |= localFeature
		}
	}
	return features
}

func pbToEvent(pb *vsrpc.VsEvent) vsapi.Event {
	if pb == nil {
		return vsapi.Event{}
	}

	var code vsapi.EventCode
	switch pb.GetEventCode() {
	case vsrpc.VsEventCode_VS_EVENT_RUN_MODE_CHANGED:
		code = vsapi.EventRunModeChanged
	case vsrpc.VsEventCode_VS_EVENT_LICENSE_STATE_CHANGED:
		code = vsapi.EventLicenseStateChanged
	case vsrpc.VsEventCode_VS_EVENT_PLUGIN_LIST_CHANGED:
		code = vsapi.EventPluginListChanged
	case vsrpc.VsEventCode_VS_EVENT_DEVICE_LIST_CHANGED:
		code = vsapi.EventDeviceListChanged
	}

	return vsapi.Event{
		Time: pbTimestampToTime(pb.GetTimestamp()),
		Code: code,
	}
}

func pbTimestampToTime(ts *timestamppb.Timestamp) time.Time {
	if ts == nil {
		return time.Time{}
	}
	return ts.AsTime()
}

func uint64ToInt(val uint64) int {
	if val > math.MaxInt {
		return math.MaxInt
	}
	return int(val)
}
