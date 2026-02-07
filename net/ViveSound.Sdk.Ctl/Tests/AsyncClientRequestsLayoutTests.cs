// Copyright (c) ViveSound, LLC.
// All rights reserved.

using FakeItEasy;
using Google.Protobuf.WellKnownTypes;
using Grpc.Core;
using NUnit.Framework;
using System;
using System.Collections.Generic;
using System.Collections.Immutable;
using System.Threading;
using System.Threading.Tasks;
using ViveSound.Sdk.Ctl.Dto;
using ViveSound.Sdk.Rpc.V1;

namespace ViveSound.Sdk.Ctl.Tests;

[TestFixture]
public class AsyncClientRequestsLayoutTests : AsyncClientRequestsTestBase
{
    private static IEnumerable<TestCaseData> LayoutCases()
    {
        //
        // ListPluginsAsync
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ListPlugins(
                    new VsListPluginsRequest
                    {
                        SessionToken = "test-token"
                    },
                    A<ServerCallContext>._))
                .Returns(new VsPluginList
                {
                    Plugins = { new VsPlugin { Uid = "plugin-1", Type = VsPluginType.VsPluginNative, Location = "native.so", InstanceCount = 2 } }
                });
            },
            SendRequest = async (client, ct) => await client.ListPluginsAsync(ct),
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new[]
                {
                    new Plugin { Uid = "plugin-1", Type = PluginType.Native, Location = "native.so", InstanceCount = 2 }
                }));
            },
        }).SetName("ListPluginsAsync");

        //
        // LoadPluginAsync
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.LoadPlugin(
                    new VsLoadPluginRequest
                    {
                        SessionToken = "test-token",
                        Type = VsPluginType.VsPluginGolang,
                        Location = "plugin.wasm"
                    },
                    A<ServerCallContext>._))
                .Returns(new VsPlugin
                {
                    Uid = "plugin-2",
                    Type = VsPluginType.VsPluginGolang,
                    Location = "plugin.wasm",
                    InstanceCount = 1
                });
            },
            SendRequest = async (client, ct) => await client.LoadPluginAsync(PluginType.Golang, "plugin.wasm", ct),
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new Plugin
                {
                    Uid = "plugin-2",
                    Type = PluginType.Golang,
                    Location = "plugin.wasm",
                    InstanceCount = 1
                }));
            },
        }).SetName("LoadPluginAsync");

        //
        // UnloadPluginAsync
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.UnloadPlugin(
                    new VsUnloadPluginRequest
                    {
                        SessionToken = "test-token",
                        PluginUid = "plugin-2"
                    },
                    A<ServerCallContext>._))
                .Returns(new VsEmpty());
            },
            SendRequest = async (client, ct) =>
            {
                await client.UnloadPluginAsync("plugin-2", ct);
                return "ok";
            },
            CheckResponse = result => Assert.That(result, Is.EqualTo("ok")),
        }).SetName("UnloadPluginAsync");

        //
        // SendMessageAsync/NilPayload
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.SendMessage(
                    new VsSendMessageRequest
                    {
                        SessionToken = "test-token",
                        TargetEffect = new VsEffectSelector
                        {
                            Scope = VsScope.Default,
                            Direction = VsDirection.Output,
                            EffectKey = 9
                        }
                    },
                    A<ServerCallContext>._))
                .Returns(new VsEmpty());
            },
            SendRequest = async (client, ct) =>
            {
                await client.SendMessageAsync(
                    new EffectSelector
                    {
                        Scope = FlowScope.Default,
                        Direction = FlowDirection.Output,
                        EffectKey = 9
                    },
                    null,
                    ct);
                return "ok";
            },
            CheckResponse = result => Assert.That(result, Is.EqualTo("ok")),
        }).SetName("SendMessageAsync/NilPayload");

        //
        // BroadcastMessageAsync/NilPayload
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.BroadcastMessage(
                    new VsBroadcastMessageRequest
                    {
                        SessionToken = "test-token",
                        TargetPluginUid = "plugin-1"
                    },
                    A<ServerCallContext>._))
                .Returns(new VsEmpty());
            },
            SendRequest = async (client, ct) =>
            {
                await client.BroadcastMessageAsync("plugin-1", null, ct);
                return "ok";
            },
            CheckResponse = result => Assert.That(result, Is.EqualTo("ok")),
        }).SetName("BroadcastMessageAsync/NilPayload");

        //
        // SetRunModeAsync/NilNil
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.SetRunMode(
                    new VsSetModeRequest
                    {
                        SessionToken = "test-token",
                        InputProcessing = null,
                        OutputProcessing = null
                    },
                    A<ServerCallContext>._))
                .Returns(new VsRunMode
                {
                    InputProcessing = new VsProcessingMode { Enabled = true },
                    OutputProcessing = new VsProcessingMode { Enabled = true }
                });
            },
            SendRequest = async (client, ct) =>
            {
                return await client.SetRunModeAsync(new RunMode(), ct);
            },
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new RunMode
                {
                    InputProcessing = new ProcessingMode { Enabled = true },
                    OutputProcessing = new ProcessingMode { Enabled = true }
                }));
            },
        }).SetName("SetRunModeAsync/NilNil");

        //
        // SetRunModeAsync/InputOnly
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.SetRunMode(
                    new VsSetModeRequest
                    {
                        SessionToken = "test-token",
                        InputProcessing = new VsProcessingMode { Enabled = false },
                        OutputProcessing = null
                    },
                    A<ServerCallContext>._))
                .Returns(new VsRunMode
                {
                    InputProcessing = new VsProcessingMode { Enabled = false },
                    OutputProcessing = new VsProcessingMode { Enabled = true }
                });
            },
            SendRequest = async (client, ct) =>
            {
                return await client.SetRunModeAsync(
                    new RunMode
                    {
                        InputProcessing = new ProcessingMode { Enabled = false },
                    },
                    ct);
            },
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new RunMode
                {
                    InputProcessing = new ProcessingMode { Enabled = false },
                    OutputProcessing = new ProcessingMode { Enabled = true }
                }));
            },
        }).SetName("SetRunModeAsync/InputOnly");

        //
        // SetRunModeAsync/OutputOnly
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.SetRunMode(
                    new VsSetModeRequest
                    {
                        SessionToken = "test-token",
                        InputProcessing = null,
                        OutputProcessing = new VsProcessingMode { Enabled = false }
                    },
                    A<ServerCallContext>._))
                .Returns(new VsRunMode
                {
                    InputProcessing = new VsProcessingMode { Enabled = true },
                    OutputProcessing = new VsProcessingMode { Enabled = false }
                });
            },
            SendRequest = async (client, ct) =>
            {
                return await client.SetRunModeAsync(
                    new RunMode
                    {
                        OutputProcessing = new ProcessingMode { Enabled = false }
                    },
                    ct);
            },
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new RunMode
                {
                    InputProcessing = new ProcessingMode { Enabled = true },
                    OutputProcessing = new ProcessingMode { Enabled = false }
                }));
            },
        }).SetName("SetRunModeAsync/OutputOnly");

        //
        // QueryFlowAsync/DirectionInput/NoRoute
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.QueryFlow(
                    new VsQueryFlowRequest
                    {
                        SessionToken = "test-token",
                        FlowSelector = new VsFlowSelector
                        {
                            Scope = VsScope.Default,
                            Direction = VsDirection.Input
                        }
                    },
                    A<ServerCallContext>._))
                .Returns(new VsFlowConfig
                {
                    Route = null,
                });
            },
            SendRequest = async (client, ct) =>
            {
                return await client.QueryFlowAsync(
                    new FlowSelector
                    {
                        Scope = FlowScope.Default,
                        Direction = FlowDirection.Input
                    },
                    ct);
            },
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new FlowConfig()));
            },
        }).SetName("QueryFlowAsync/DirectionInput/NoRoute");

        //
        // QueryFlowAsync/DirectionOutput/WithRouteAndAllEffects
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.QueryFlow(
                    new VsQueryFlowRequest
                    {
                        SessionToken = "test-token",
                        FlowSelector = new VsFlowSelector
                        {
                            Scope = VsScope.Default,
                            Direction = VsDirection.Output
                        }
                    },
                    A<ServerCallContext>._))
                .Returns(new VsFlowConfig
                {
                    Route = new VsRoute { DeviceUid = "test-device-2" },
                    EffectChain =
                    {
                        new VsEffectConfig
                        {
                            EffectKey = 1,
                            Gain = new VsGainEffect { ChannelGains = { 0.9, 0.9 } }
                        },
                        new VsEffectConfig
                        {
                            EffectKey = 2,
                            Equalizer = new VsEqualizerEffect
                            {
                                BandFrequencies = { 100, 1000 },
                                BandGains = { 1.0, -1.0 }
                            }
                        },
                        new VsEffectConfig
                        {
                            EffectKey = 3,
                            NoiseReduction = new VsNoiseReductionEffect
                            {
                                Mode = VsNoiseReductionMode.VsNoiseReductionRnn
                            }
                        },
                        new VsEffectConfig
                        {
                            EffectKey = 4,
                            RangeCompression = new VsRangeCompressionEffect
                            {
                                BoostLevel = 2.0,
                                CompressionRatio = 0.5,
                                Levels = new VsRangeCompressionLevels
                                {
                                    BassTargetLevel = -8.0,
                                    MidsTargetLevel = -10.0,
                                    TrebleTargetLevel = -6.0
                                }
                            }
                        },
                        new VsEffectConfig
                        {
                            EffectKey = 5,
                            Captioning = new VsCaptioningEffect { LanguageCode = "en-US" }
                        }
                    }
                });
            },
            SendRequest = async (client, ct) =>
            {
                return await client.QueryFlowAsync(
                    new FlowSelector
                    {
                        Scope = FlowScope.Default,
                        Direction = FlowDirection.Output
                    },
                    ct);
            },
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new FlowConfig
                {
                    Route = new Route { DeviceUid = "test-device-2" },
                    EffectChain = ImmutableArray.Create(
                        new EffectConfig
                        {
                            EffectKey = 1,
                            Gain = new GainEffect
                            {
                                ChannelGains = ImmutableArray.Create(0.9, 0.9)
                            }
                        },
                        new EffectConfig
                        {
                            EffectKey = 2,
                            Equalizer = new EqualizerEffect
                            {
                                BandFrequencies = ImmutableArray.Create(100.0, 1000.0),
                                BandGains = ImmutableArray.Create(1.0, -1.0)
                            }
                        },
                        new EffectConfig
                        {
                            EffectKey = 3,
                            NoiseReduction = new NoiseReductionEffect
                            {
                                Mode = NoiseReductionMode.RNN
                            }
                        },
                        new EffectConfig
                        {
                            EffectKey = 4,
                            RangeCompression = new RangeCompressionEffect
                            {
                                BoostLevel = 2.0,
                                CompressionRatio = 0.5,
                                Levels = new RangeCompressionLevels
                                {
                                    BassTargetLevel = -8.0,
                                    MidsTargetLevel = -10.0,
                                    TrebleTargetLevel = -6.0
                                }
                            }
                        },
                        new EffectConfig
                        {
                            EffectKey = 5,
                            Captioning = new CaptioningEffect
                            {
                                LanguageCode = "en-US"
                            }
                        })
                }));
            },
        }).SetName("QueryFlowAsync/DirectionOutput/WithRouteAndAllEffects");

        //
        // ConfigureFlowAsync/DirectionOutput/NoRoute
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ConfigureFlow(
                    new VsConfigureFlowRequest
                    {
                        SessionToken = "test-token",
                        FlowSelector = new VsFlowSelector
                        {
                            Scope = VsScope.Default,
                            Direction = VsDirection.Output
                        },
                        FlowConfig = new VsFlowConfig
                        {
                            Route = null
                        }
                    },
                    A<ServerCallContext>._))
                .Returns(new VsFlowConfig
                {
                    Route = null
                });
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ConfigureFlowAsync(
                    new FlowSelector
                    {
                        Scope = FlowScope.Default,
                        Direction = FlowDirection.Output
                    },
                    new FlowConfig(),
                    ct);
            },
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new FlowConfig()));
            },
        }).SetName("ConfigureFlowAsync/DirectionOutput/NoRoute");

        //
        // ConfigureFlowAsync/DirectionInput/WithRouteAndAllEffects
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ConfigureFlow(
                    new VsConfigureFlowRequest
                    {
                        SessionToken = "test-token",
                        FlowSelector = new VsFlowSelector
                        {
                            Scope = VsScope.Default,
                            Direction = VsDirection.Input
                        },
                        FlowConfig = new VsFlowConfig
                        {
                            Route = new VsRoute { DeviceUid = "test-device-1" },
                            EffectChain =
                            {
                                new VsEffectConfig
                                {
                                    EffectKey = 1,
                                    Gain = new VsGainEffect { ChannelGains = { 1.0 } }
                                },
                                new VsEffectConfig
                                {
                                    EffectKey = 2,
                                    Equalizer = new VsEqualizerEffect
                                    {
                                        BandFrequencies = { 500, 2000 },
                                        BandGains = { 0.5, -0.5 }
                                    }
                                },
                                new VsEffectConfig
                                {
                                    EffectKey = 3,
                                    NoiseReduction = new VsNoiseReductionEffect
                                    {
                                        Mode = VsNoiseReductionMode.VsNoiseReductionDsp
                                    }
                                },
                                new VsEffectConfig
                                {
                                    EffectKey = 4,
                                    RangeCompression = new VsRangeCompressionEffect
                                    {
                                        BoostLevel = 1.5,
                                        CompressionRatio = 0.8,
                                        Levels = null
                                    }
                                },
                                new VsEffectConfig
                                {
                                    EffectKey = 5,
                                    Captioning = new VsCaptioningEffect
                                    {
                                        LanguageCode = "de-DE"
                                    }
                                }
                            }
                        }
                    },
                    A<ServerCallContext>._))
                .Returns(new VsFlowConfig
                {
                    Route = new VsRoute { DeviceUid = "test-device-1" },
                    EffectChain =
                    {
                        new VsEffectConfig
                        {
                            EffectKey = 1,
                            Gain = new VsGainEffect { ChannelGains = { 1.0 } }
                        },
                        new VsEffectConfig
                        {
                            EffectKey = 2,
                            Equalizer = new VsEqualizerEffect
                            {
                                BandFrequencies = { 500, 2000 },
                                BandGains = { 0.5, -0.5 }
                            }
                        },
                        new VsEffectConfig
                        {
                            EffectKey = 3,
                            NoiseReduction = new VsNoiseReductionEffect
                            {
                                Mode = VsNoiseReductionMode.VsNoiseReductionDsp
                            }
                        },
                        new VsEffectConfig
                        {
                            EffectKey = 4,
                            RangeCompression = new VsRangeCompressionEffect
                            {
                                BoostLevel = 1.5,
                                CompressionRatio = 0.8
                            }
                        },
                        new VsEffectConfig
                        {
                            EffectKey = 5,
                            Captioning = new VsCaptioningEffect { LanguageCode = "de-DE" }
                        }
                    }
                });
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ConfigureFlowAsync(
                    new FlowSelector
                    {
                        Scope = FlowScope.Default,
                        Direction = FlowDirection.Input,
                    },
                    new FlowConfig
                    {
                        Route = new Route { DeviceUid = "test-device-1" },
                        EffectChain = ImmutableArray.Create(
                            new EffectConfig
                            {
                                EffectKey = 1,
                                Gain = new GainEffect { ChannelGains = ImmutableArray.Create(1.0) }
                            },
                            new EffectConfig
                            {
                                EffectKey = 2,
                                Equalizer = new EqualizerEffect
                                {
                                    BandFrequencies = ImmutableArray.Create(500.0, 2000.0),
                                    BandGains = ImmutableArray.Create(0.5, -0.5)
                                }
                            },
                            new EffectConfig
                            {
                                EffectKey = 3,
                                NoiseReduction = new NoiseReductionEffect
                                {
                                    Mode = NoiseReductionMode.DSP
                                }
                            },
                            new EffectConfig
                            {
                                EffectKey = 4,
                                RangeCompression = new RangeCompressionEffect
                                {
                                    BoostLevel = 1.5,
                                    CompressionRatio = 0.8,
                                    Levels = null
                                }
                            },
                            new EffectConfig
                            {
                                EffectKey = 5,
                                Captioning = new CaptioningEffect
                                {
                                    LanguageCode = "de-DE"
                                }
                            })
                    },
                    ct);
            },
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new FlowConfig
                {
                    Route = new Route { DeviceUid = "test-device-1" },
                    EffectChain = ImmutableArray.Create(
                        new EffectConfig
                        {
                            EffectKey = 1,
                            Gain = new GainEffect { ChannelGains = ImmutableArray.Create(1.0) }
                        },
                        new EffectConfig
                        {
                            EffectKey = 2,
                            Equalizer = new EqualizerEffect
                            {
                                BandFrequencies = ImmutableArray.Create(500.0, 2000.0),
                                BandGains = ImmutableArray.Create(0.5, -0.5)
                            }
                        },
                        new EffectConfig
                        {
                            EffectKey = 3,
                            NoiseReduction = new NoiseReductionEffect
                            {
                                Mode = NoiseReductionMode.DSP
                            }
                        },
                        new EffectConfig
                        {
                            EffectKey = 4,
                            RangeCompression = new RangeCompressionEffect
                            {
                                BoostLevel = 1.5,
                                CompressionRatio = 0.8,
                                Levels = null
                            }
                        },
                        new EffectConfig
                        {
                            EffectKey = 5,
                            Captioning = new CaptioningEffect
                            {
                                LanguageCode = "de-DE"
                            }
                        })
                }));
            },
        }).SetName("ConfigureFlowAsync/DirectionInput/WithRouteAndAllEffects");

        //
        // QueryEffectAsync/Gain
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.QueryEffect(
                    new VsQueryEffectRequest
                    {
                        SessionToken = "test-token",
                        FlowSelector = new VsFlowSelector
                        {
                            Scope = VsScope.Default,
                            Direction = VsDirection.Input
                        },
                        EffectKey = 10
                    },
                    A<ServerCallContext>._))
                .Returns(new VsEffectConfig
                {
                    EffectKey = 10,
                    Gain = new VsGainEffect { ChannelGains = { 1.0, 0.5 } }
                });
            },
            SendRequest = async (client, ct) =>
            {
                return await client.QueryEffectAsync(
                    new FlowSelector
                    {
                        Scope = FlowScope.Default,
                        Direction = FlowDirection.Input
                    },
                    10, ct);
            },
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new EffectConfig
                {
                    EffectKey = 10,
                    Gain = new GainEffect { ChannelGains = ImmutableArray.Create(1.0, 0.5) }
                }));
            },
        }).SetName("QueryEffectAsync/Gain");

        //
        // QueryEffectAsync/Equalizer
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.QueryEffect(
                    new VsQueryEffectRequest
                    {
                        SessionToken = "test-token",
                        FlowSelector = new VsFlowSelector
                        {
                            Scope = VsScope.Default,
                            Direction = VsDirection.Output
                        },
                        EffectKey = 11
                    },
                    A<ServerCallContext>._))
                .Returns(new VsEffectConfig
                {
                    EffectKey = 11,
                    Equalizer = new VsEqualizerEffect
                    {
                        BandFrequencies = { 100, 500, 2000, 8000 },
                        BandGains = { 2.0, 0.0, -1.0, 3.0 }
                    }
                });
            },
            SendRequest = async (client, ct) =>
            {
                return await client.QueryEffectAsync(
                    new FlowSelector
                    {
                        Scope = FlowScope.Default,
                        Direction = FlowDirection.Output
                    },
                    11, ct);
            },
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new EffectConfig
                {
                    EffectKey = 11,
                    Equalizer = new EqualizerEffect
                    {
                        BandFrequencies = ImmutableArray.Create(100.0, 500.0, 2000.0, 8000.0),
                        BandGains = ImmutableArray.Create(2.0, 0.0, -1.0, 3.0)
                    }
                }));
            },
        }).SetName("QueryEffectAsync/Equalizer");

        //
        // QueryEffectAsync/NoiseReduction
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.QueryEffect(
                    new VsQueryEffectRequest
                    {
                        SessionToken = "test-token",
                        FlowSelector = new VsFlowSelector
                        {
                            Scope = VsScope.Default,
                            Direction = VsDirection.Input
                        },
                        EffectKey = 12
                    },
                    A<ServerCallContext>._))
                .Returns(new VsEffectConfig
                {
                    EffectKey = 12,
                    NoiseReduction = new VsNoiseReductionEffect
                    {
                        Mode = VsNoiseReductionMode.VsNoiseReductionRnn
                    }
                });
            },
            SendRequest = async (client, ct) =>
            {
                return await client.QueryEffectAsync(
                    new FlowSelector
                    {
                        Scope = FlowScope.Default,
                        Direction = FlowDirection.Input
                    },
                    12, ct);
            },
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new EffectConfig
                {
                    EffectKey = 12,
                    NoiseReduction = new NoiseReductionEffect
                    {
                        Mode = NoiseReductionMode.RNN
                    }
                }));
            },
        }).SetName("QueryEffectAsync/NoiseReduction");

        //
        // QueryEffectAsync/RangeCompression/WithLevels
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.QueryEffect(
                    new VsQueryEffectRequest
                    {
                        SessionToken = "test-token",
                        FlowSelector = new VsFlowSelector
                        {
                            Scope = VsScope.Default,
                            Direction = VsDirection.Output
                        },
                        EffectKey = 13
                    },
                    A<ServerCallContext>._))
                .Returns(new VsEffectConfig
                {
                    EffectKey = 13,
                    RangeCompression = new VsRangeCompressionEffect
                    {
                        BoostLevel = 3.0,
                        CompressionRatio = 0.5,
                        Levels = new VsRangeCompressionLevels
                        {
                            BassTargetLevel = -8.0,
                            MidsTargetLevel = -10.0,
                            TrebleTargetLevel = -6.0
                        }
                    }
                });
            },
            SendRequest = async (client, ct) =>
            {
                return await client.QueryEffectAsync(
                    new FlowSelector
                    {
                        Scope = FlowScope.Default,
                        Direction = FlowDirection.Output
                    },
                    13, ct);
            },
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new EffectConfig
                {
                    EffectKey = 13,
                    RangeCompression = new RangeCompressionEffect
                    {
                        BoostLevel = 3.0,
                        CompressionRatio = 0.5,
                        Levels = new RangeCompressionLevels
                        {
                            BassTargetLevel = -8.0,
                            MidsTargetLevel = -10.0,
                            TrebleTargetLevel = -6.0
                        }
                    }
                }));
            },
        }).SetName("QueryEffectAsync/RangeCompression/WithLevels");

        //
        // QueryEffectAsync/RangeCompression/NoLevels
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.QueryEffect(
                    new VsQueryEffectRequest
                    {
                        SessionToken = "test-token",
                        FlowSelector = new VsFlowSelector
                        {
                            Scope = VsScope.Default,
                            Direction = VsDirection.Input
                        },
                        EffectKey = 13
                    },
                    A<ServerCallContext>._))
                .Returns(new VsEffectConfig
                {
                    EffectKey = 13,
                    RangeCompression = new VsRangeCompressionEffect
                    {
                        BoostLevel = 1.5,
                        CompressionRatio = 0.8
                    }
                });
            },
            SendRequest = async (client, ct) =>
            {
                return await client.QueryEffectAsync(
                    new FlowSelector
                    {
                        Scope = FlowScope.Default,
                        Direction = FlowDirection.Input
                    }, 13, ct);
            },
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new EffectConfig
                {
                    EffectKey = 13,
                    RangeCompression = new RangeCompressionEffect
                    {
                        BoostLevel = 1.5,
                        CompressionRatio = 0.8,
                        Levels = null
                    }
                }));
            },
        }).SetName("QueryEffectAsync/RangeCompression/NoLevels");

        //
        // QueryEffectAsync/Captioning
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.QueryEffect(
                    new VsQueryEffectRequest
                    {
                        SessionToken = "test-token",
                        FlowSelector = new VsFlowSelector
                        {
                            Scope = VsScope.Default,
                            Direction = VsDirection.Input
                        },
                        EffectKey = 14
                    },
                    A<ServerCallContext>._))
                .Returns(new VsEffectConfig
                {
                    EffectKey = 14,
                    Captioning = new VsCaptioningEffect { LanguageCode = "fr-FR" }
                });
            },
            SendRequest = async (client, ct) =>
            {
                return await client.QueryEffectAsync(
                    new FlowSelector
                    {
                        Scope = FlowScope.Default,
                        Direction = FlowDirection.Input
                    },
                    14, ct);
            },
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new EffectConfig
                {
                    EffectKey = 14,
                    Captioning = new CaptioningEffect { LanguageCode = "fr-FR" }
                }));
            },
        }).SetName("QueryEffectAsync/Captioning");

        //
        // InsertEffectAsync/Plugin
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.InsertEffect(
                    new VsInsertEffectRequest
                    {
                        SessionToken = "test-token",
                        FlowSelector = new VsFlowSelector
                        {
                            Scope = VsScope.Default,
                            Direction = VsDirection.Output
                        },
                        EffectConfig = new VsEffectConfig
                        {
                            EffectKey = 20,
                            Plugin = new VsPluginEffect { PluginUid = "plugin-1" }
                        },
                        ChainPosition = 2
                    },
                    A<ServerCallContext>._))
                .Returns(new VsEffectConfig
                {
                    EffectKey = 20,
                    Plugin = new VsPluginEffect { PluginUid = "plugin-1" }
                });
            },
            SendRequest = async (client, ct) =>
            {
                return await client.InsertEffectAsync(
                    new FlowSelector
                    {
                        Scope = FlowScope.Default,
                        Direction = FlowDirection.Output
                    },
                    new EffectConfig
                    {
                        EffectKey = 20,
                        Plugin = new PluginEffect { PluginUid = "plugin-1" }
                    },
                    2,
                    ct);
            },
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new EffectConfig
                {
                    EffectKey = 20,
                    Plugin = new PluginEffect { PluginUid = "plugin-1" }
                }));
            },
        }).SetName("InsertEffectAsync/Plugin");

        //
        // ConfigureEffectAsync/Gain
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ConfigureEffect(
                    new VsConfigureEffectRequest
                    {
                        SessionToken = "test-token",
                        FlowSelector = new VsFlowSelector
                        {
                            Scope = VsScope.Default,
                            Direction = VsDirection.Output
                        },
                        EffectConfig = new VsEffectConfig
                        {
                            EffectKey = 10,
                            Gain = new VsGainEffect { ChannelGains = { 0.8, 0.8 } }
                        }
                    },
                    A<ServerCallContext>._))
                .Returns(new VsEffectConfig
                {
                    EffectKey = 10,
                    Gain = new VsGainEffect { ChannelGains = { 0.8, 0.8 } }
                });
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ConfigureEffectAsync(
                    new FlowSelector
                    {
                        Scope = FlowScope.Default,
                        Direction = FlowDirection.Output
                    },
                    new EffectConfig
                    {
                        EffectKey = 10,
                        Gain = new GainEffect { ChannelGains = ImmutableArray.Create(0.8, 0.8) }
                    },
                    ct);
            },
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new EffectConfig
                {
                    EffectKey = 10,
                    Gain = new GainEffect { ChannelGains = ImmutableArray.Create(0.8, 0.8) }
                }));
            },
        }).SetName("ConfigureEffectAsync/Gain");

        //
        // ConfigureEffectAsync/Equalizer
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ConfigureEffect(
                    new VsConfigureEffectRequest
                    {
                        SessionToken = "test-token",
                        FlowSelector = new VsFlowSelector
                        {
                            Scope = VsScope.Default,
                            Direction = VsDirection.Input
                        },
                        EffectConfig = new VsEffectConfig
                        {
                            EffectKey = 11,
                            Equalizer = new VsEqualizerEffect
                            {
                                BandFrequencies = { 200, 1000, 5000 },
                                BandGains = { 1.0, -1.0, 2.0 }
                            }
                        }
                    },
                    A<ServerCallContext>._))
                .Returns(new VsEffectConfig
                {
                    EffectKey = 11,
                    Equalizer = new VsEqualizerEffect
                    {
                        BandFrequencies = { 200, 1000, 5000 },
                        BandGains = { 1.0, -1.0, 2.0 }
                    }
                });
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ConfigureEffectAsync(
                    new FlowSelector
                    {
                        Scope = FlowScope.Default,
                        Direction = FlowDirection.Input
                    },
                    new EffectConfig
                    {
                        EffectKey = 11,
                        Equalizer = new EqualizerEffect
                        {
                            BandFrequencies = ImmutableArray.Create(200.0, 1000.0, 5000.0),
                            BandGains = ImmutableArray.Create(1.0, -1.0, 2.0)
                        }
                    },
                    ct);
            },
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new EffectConfig
                {
                    EffectKey = 11,
                    Equalizer = new EqualizerEffect
                    {
                        BandFrequencies = ImmutableArray.Create(200.0, 1000.0, 5000.0),
                        BandGains = ImmutableArray.Create(1.0, -1.0, 2.0)
                    }
                }));
            },
        }).SetName("ConfigureEffectAsync/Equalizer");

        //
        // ConfigureEffectAsync/NoiseReduction
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ConfigureEffect(
                    new VsConfigureEffectRequest
                    {
                        SessionToken = "test-token",
                        FlowSelector = new VsFlowSelector
                        {
                            Scope = VsScope.Default,
                            Direction = VsDirection.Input
                        },
                        EffectConfig = new VsEffectConfig
                        {
                            EffectKey = 12,
                            NoiseReduction = new VsNoiseReductionEffect
                            {
                                Mode = VsNoiseReductionMode.VsNoiseReductionRnn
                            }
                        }
                    },
                    A<ServerCallContext>._))
                .Returns(new VsEffectConfig
                {
                    EffectKey = 12,
                    NoiseReduction = new VsNoiseReductionEffect
                    {
                        Mode = VsNoiseReductionMode.VsNoiseReductionRnn
                    }
                });
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ConfigureEffectAsync(
                    new FlowSelector
                    {
                        Scope = FlowScope.Default,
                        Direction = FlowDirection.Input
                    },
                    new EffectConfig
                    {
                        EffectKey = 12,
                        NoiseReduction = new NoiseReductionEffect
                        {
                            Mode = NoiseReductionMode.RNN
                        }
                    },
                    ct);
            },
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new EffectConfig
                {
                    EffectKey = 12,
                    NoiseReduction = new NoiseReductionEffect
                    {
                        Mode = NoiseReductionMode.RNN
                    }
                }));
            },
        }).SetName("ConfigureEffectAsync/NoiseReduction");

        //
        // ConfigureEffectAsync/RangeCompression/WithLevels
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ConfigureEffect(
                    new VsConfigureEffectRequest
                    {
                        SessionToken = "test-token",
                        FlowSelector = new VsFlowSelector
                        {
                            Scope = VsScope.Default,
                            Direction = VsDirection.Output
                        },
                        EffectConfig = new VsEffectConfig
                        {
                            EffectKey = 13,
                            RangeCompression = new VsRangeCompressionEffect
                            {
                                BoostLevel = 2.0,
                                CompressionRatio = 0.6,
                                Levels = new VsRangeCompressionLevels
                                {
                                    BassTargetLevel = -12.0,
                                    MidsTargetLevel = -14.0,
                                    TrebleTargetLevel = -10.0
                                }
                            }
                        }
                    },
                    A<ServerCallContext>._))
                .Returns(new VsEffectConfig
                {
                    EffectKey = 13,
                    RangeCompression = new VsRangeCompressionEffect
                    {
                        BoostLevel = 2.0,
                        CompressionRatio = 0.6,
                        Levels = new VsRangeCompressionLevels
                        {
                            BassTargetLevel = -12.0,
                            MidsTargetLevel = -14.0,
                            TrebleTargetLevel = -10.0
                        }
                    }
                });
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ConfigureEffectAsync(
                    new FlowSelector
                    {
                        Scope = FlowScope.Default,
                        Direction = FlowDirection.Output
                    },
                    new EffectConfig
                    {
                        EffectKey = 13,
                        RangeCompression = new RangeCompressionEffect
                        {
                            BoostLevel = 2.0,
                            CompressionRatio = 0.6,
                            Levels = new RangeCompressionLevels
                            {
                                BassTargetLevel = -12.0,
                                MidsTargetLevel = -14.0,
                                TrebleTargetLevel = -10.0
                            }
                        }
                    },
                    ct);
            },
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new EffectConfig
                {
                    EffectKey = 13,
                    RangeCompression = new RangeCompressionEffect
                    {
                        BoostLevel = 2.0,
                        CompressionRatio = 0.6,
                        Levels = new RangeCompressionLevels
                        {
                            BassTargetLevel = -12.0,
                            MidsTargetLevel = -14.0,
                            TrebleTargetLevel = -10.0
                        }
                    }
                }));
            },
        }).SetName("ConfigureEffectAsync/RangeCompression/WithLevels");

        //
        // ConfigureEffectAsync/RangeCompression/NoLevels
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ConfigureEffect(
                    new VsConfigureEffectRequest
                    {
                        SessionToken = "test-token",
                        FlowSelector = new VsFlowSelector
                        {
                            Scope = VsScope.Default,
                            Direction = VsDirection.Input
                        },
                        EffectConfig = new VsEffectConfig
                        {
                            EffectKey = 13,
                            RangeCompression = new VsRangeCompressionEffect
                            {
                                BoostLevel = 1.0,
                                CompressionRatio = 0.9
                            }
                        }
                    },
                    A<ServerCallContext>._))
                .Returns(new VsEffectConfig
                {
                    EffectKey = 13,
                    RangeCompression = new VsRangeCompressionEffect
                    {
                        BoostLevel = 1.0,
                        CompressionRatio = 0.9
                    }
                });
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ConfigureEffectAsync(
                    new FlowSelector
                    {
                        Scope = FlowScope.Default,
                        Direction = FlowDirection.Input
                    },
                    new EffectConfig
                    {
                        EffectKey = 13,
                        RangeCompression = new RangeCompressionEffect
                        {
                            BoostLevel = 1.0,
                            CompressionRatio = 0.9,
                            Levels = null
                        }
                    },
                    ct);
            },
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new EffectConfig
                {
                    EffectKey = 13,
                    RangeCompression = new RangeCompressionEffect
                    {
                        BoostLevel = 1.0,
                        CompressionRatio = 0.9,
                        Levels = null
                    }
                }));
            },
        }).SetName("ConfigureEffectAsync/RangeCompression/NoLevels");

        //
        // ConfigureEffectAsync/Captioning
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ConfigureEffect(
                    new VsConfigureEffectRequest
                    {
                        SessionToken = "test-token",
                        FlowSelector = new VsFlowSelector
                        {
                            Scope = VsScope.Default,
                            Direction = VsDirection.Output
                        },
                        EffectConfig = new VsEffectConfig
                        {
                            EffectKey = 14,
                            Captioning = new VsCaptioningEffect { LanguageCode = "de-DE" }
                        }
                    },
                    A<ServerCallContext>._))
                .Returns(new VsEffectConfig
                {
                    EffectKey = 14,
                    Captioning = new VsCaptioningEffect { LanguageCode = "de-DE" }
                });
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ConfigureEffectAsync(
                    new FlowSelector
                    {
                        Scope = FlowScope.Default,
                        Direction = FlowDirection.Output
                    },
                    new EffectConfig
                    {
                        EffectKey = 14,
                        Captioning = new CaptioningEffect { LanguageCode = "de-DE" }
                    },
                    ct);
            },
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new EffectConfig
                {
                    EffectKey = 14,
                    Captioning = new CaptioningEffect { LanguageCode = "de-DE" }
                }));
            },
        }).SetName("ConfigureEffectAsync/Captioning");
        //
        // DeleteEffectAsync
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.DeleteEffect(
                    new VsDeleteEffectRequest
                    {
                        SessionToken = "test-token",
                        FlowSelector = new VsFlowSelector
                        {
                            Scope = VsScope.Default,
                            Direction = VsDirection.Input
                        },
                        EffectKey = 21
                    },
                    A<ServerCallContext>._))
                .Returns(new VsEmpty());
            },
            SendRequest = async (client, ct) =>
            {
                await client.DeleteEffectAsync(
                    new FlowSelector
                    {
                        Scope = FlowScope.Default,
                        Direction = FlowDirection.Input
                    },
                    21,
                    ct);
                return "ok";
            },
            CheckResponse = result => Assert.That(result, Is.EqualTo("ok")),
        }).SetName("DeleteEffectAsync");

        //
        // ConfigureCaptionsAsync/Byoc
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ConfigureCaptions(
                    new VsConfigureCaptionsRequest
                    {
                        SessionToken = "test-token",
                        Config = new VsCaptionsConfig
                        {
                            Provider = VsCaptionsProvider.Byoc,
                            ByocAuth = new VsCaptionsAuth
                            {
                                AwsAccessKey = "access",
                                AwsSecretKey = "secret"
                            }
                        }
                    },
                    A<ServerCallContext>._))
                .Returns(new VsCaptionsConfig
                {
                    Provider = VsCaptionsProvider.Byoc,
                    ByocAuth = new VsCaptionsAuth
                    {
                        AwsAccessKey = "access",
                        AwsSecretKey = "secret"
                    }
                });
            },
            SendRequest = async (client, ct) => await client.ConfigureCaptionsAsync(
                new CaptionsConfig
                {
                    Provider = CaptionsProvider.Byoc,
                    ByocAuth = new CaptionsAuth { AwsAccessKey = "access", AwsSecretKey = "secret" }
                },
                ct),
            CheckResponse = result =>
            {
                Assert.That(result, Is.EqualTo(new CaptionsConfig
                {
                    Provider = CaptionsProvider.Byoc,
                    ByocAuth = new CaptionsAuth { AwsAccessKey = "access", AwsSecretKey = "secret" }
                }));
            },
        }).SetName("ConfigureCaptionsAsync/Byoc");

    }

    [TestCaseSource(nameof(LayoutCases))]
    public async Task RequestLayout(IRequestCase testCase)
    {
        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            testCase.SetupMock(MockService);

            var result = await testCase.SendRequest(client, CancellationToken.None);
            testCase.CheckResponse(result);
        }
    }
}
