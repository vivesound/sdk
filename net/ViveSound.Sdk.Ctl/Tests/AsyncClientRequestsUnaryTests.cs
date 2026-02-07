// Copyright (c) ViveSound, LLC.
// All rights reserved.

using FakeItEasy;
using Google.Protobuf.WellKnownTypes;
using Grpc.Core;
using NUnit.Framework;
using System;
using System.Collections.Generic;
using System.Collections.Immutable;
using System.Linq;
using System.Threading;
using System.Threading.Tasks;
using ViveSound.Sdk.Ctl.Dto;
using ViveSound.Sdk.Rpc.V1;

namespace ViveSound.Sdk.Ctl.Tests;

[TestFixture]
public class AsyncClientRequestsUnaryTests : AsyncClientRequestsTestBase
{
    private sealed record StatusMappingCase(StatusCode Status, System.Type ExpectedType, object ExpectedError);

    #region SuccessCases
    //
    // Test case table for successful unary RPC requests.
    //
    private static IEnumerable<TestCaseData> SuccessCases()
    {
        //
        // GetLicenseAsync()
        //
        yield return new TestCaseData(new RequestCase<LicenseState>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.GetLicense(
                    new VsGetLicenseRequest
                    {
                        SessionToken = "test-token"
                    },
                    A<ServerCallContext>._))
                .Returns(new VsLicenseState
                {
                    ActivationType = VsActivationType.VsActivationKey,
                    FullActivation = new VsFullActivation
                    {
                        UsedActivations = 2,
                        AvailableActivations = 5,
                        IssueDate = new Timestamp { Seconds = 1_600_000_000 },
                        ActivationDate = new Timestamp { Seconds = 1_610_000_000 },
                        ExpirationDate = new Timestamp { Seconds = 1_620_000_000 }
                    }
                });
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.GetLicense(A<VsGetLicenseRequest>._,
                                               A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.GetLicenseAsync(ct);
            },
            CheckResponse = r =>
            {
                Assert.That(r, Is.EqualTo(new LicenseState
                {
                    Type = ActivationType.Key,
                    TrialActivation = null,
                    FullActivation = new FullActivation
                    {
                        UsedActivations = 2,
                        AvailableActivations = 5,
                        IssueDate = DateTimeOffset.FromUnixTimeSeconds(1_600_000_000),
                        ActivationDate = DateTimeOffset.FromUnixTimeSeconds(1_610_000_000),
                        ExpirationDate = DateTimeOffset.FromUnixTimeSeconds(1_620_000_000)
                    }
                }));
            },
        }).SetName(nameof(AsyncEngineClient.GetLicenseAsync));

        //
        // ActivateTrialAsync()
        //
        yield return new TestCaseData(new RequestCase<LicenseState>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ActivateLicense(
                    new VsActivateLicenseRequest
                    {
                        SessionToken = "test-token",
                        ActivationType = VsActivationType.VsActivationTrial
                    },
                    A<ServerCallContext>._))
                .Returns(new VsLicenseState
                {
                    ActivationType = VsActivationType.VsActivationTrial,
                    TrialActivation = new VsTrialActivation
                    {
                        ExpirationDate = new Timestamp { Seconds = 1_700_000_000 }
                    }
                });
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ActivateLicense(A<VsActivateLicenseRequest>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ActivateTrialAsync(ct);
            },
            CheckResponse = r =>
            {
                Assert.That(r, Is.EqualTo(new LicenseState
                {
                    Type = ActivationType.Trial,
                    FullActivation = null,
                    TrialActivation = new TrialActivation
                    {
                        ExpirationDate = DateTimeOffset.FromUnixTimeSeconds(1_700_000_000)
                    }
                }));
            },
        }).SetName(nameof(AsyncEngineClient.ActivateTrialAsync));

        //
        // ActivateWithKeyAsync()
        //
        yield return new TestCaseData(new RequestCase<LicenseState>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ActivateLicense(
                    new VsActivateLicenseRequest
                    {
                        SessionToken = "test-token",
                        ActivationType = VsActivationType.VsActivationKey,
                        LicenseKey = "test-key"
                    },
                    A<ServerCallContext>._))
                .Returns(new VsLicenseState
                {
                    ActivationType = VsActivationType.VsActivationKey,
                    FullActivation = new VsFullActivation
                    {
                        UsedActivations = 1,
                        AvailableActivations = 3,
                        IssueDate = new Timestamp { Seconds = 1_600_000_000 },
                        ActivationDate = new Timestamp { Seconds = 1_610_000_000 },
                        ExpirationDate = new Timestamp { Seconds = 1_620_000_000 }
                    }
                });
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ActivateLicense(A<VsActivateLicenseRequest>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ActivateWithKeyAsync("test-key", ct);
            },
            CheckResponse = r =>
            {
                Assert.That(r, Is.EqualTo(new LicenseState
                {
                    Type = ActivationType.Key,
                    TrialActivation = null,
                    FullActivation = new FullActivation
                    {
                        UsedActivations = 1,
                        AvailableActivations = 3,
                        IssueDate = DateTimeOffset.FromUnixTimeSeconds(1_600_000_000),
                        ActivationDate = DateTimeOffset.FromUnixTimeSeconds(1_610_000_000),
                        ExpirationDate = DateTimeOffset.FromUnixTimeSeconds(1_620_000_000)
                    }
                }));
            },
        }).SetName(nameof(AsyncEngineClient.ActivateWithKeyAsync));

        //
        // ActivateWithCredentialsAsync()
        //
        yield return new TestCaseData(new RequestCase<LicenseState>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ActivateLicense(
                    new VsActivateLicenseRequest
                    {
                        SessionToken = "test-token",
                        ActivationType = VsActivationType.VsActivationCreds,
                        Credentials = new VsCredentials
                        {
                            Email = "user@example.com",
                            Password = "password"
                        }
                    },
                    A<ServerCallContext>._))
                .Returns(new VsLicenseState
                {
                    ActivationType = VsActivationType.VsActivationCreds,
                    FullActivation = new VsFullActivation
                    {
                        UsedActivations = 3,
                        AvailableActivations = 10,
                        IssueDate = new Timestamp { Seconds = 1_600_000_000 },
                        ActivationDate = new Timestamp { Seconds = 1_610_000_000 },
                        ExpirationDate = new Timestamp { Seconds = 1_620_000_000 }
                    }
                });
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ActivateLicense(A<VsActivateLicenseRequest>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ActivateWithCredentialsAsync("user@example.com", "password", ct);
            },
            CheckResponse = r =>
            {
                Assert.That(r, Is.EqualTo(new LicenseState
                {
                    Type = ActivationType.Creds,
                    TrialActivation = null,
                    FullActivation = new FullActivation
                    {
                        UsedActivations = 3,
                        AvailableActivations = 10,
                        IssueDate = DateTimeOffset.FromUnixTimeSeconds(1_600_000_000),
                        ActivationDate = DateTimeOffset.FromUnixTimeSeconds(1_610_000_000),
                        ExpirationDate = DateTimeOffset.FromUnixTimeSeconds(1_620_000_000)
                    }
                }));
            },
        }).SetName(nameof(AsyncEngineClient.ActivateWithCredentialsAsync));

        //
        // DeactivateLicenseAsync()
        //
        yield return new TestCaseData(new RequestCase<LicenseState>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.DeactivateLicense(
                    new VsDeactivateLicenseRequest { SessionToken = "test-token" },
                    A<ServerCallContext>._))
                .Returns(new VsLicenseState
                {
                    ActivationType = VsActivationType.VsActivationNone
                });
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.DeactivateLicense(A<VsDeactivateLicenseRequest>._,
                                                      A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.DeactivateLicenseAsync(ct);
            },
            CheckResponse = r =>
            {
                Assert.That(r, Is.EqualTo(new LicenseState
                {
                    Type = ActivationType.None,
                    FullActivation = null,
                    TrialActivation = null
                }));
            },
        }).SetName(nameof(AsyncEngineClient.DeactivateLicenseAsync));

        //
        // ListPluginsAsync()
        //
        yield return new TestCaseData(new RequestCase<IReadOnlyList<Plugin>>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ListPlugins(
                    new VsListPluginsRequest { SessionToken = "test-token" },
                    A<ServerCallContext>._))
                .Returns(new VsPluginList
                {
                    Plugins =
                    {
                        new VsPlugin { Uid = "plugin-1", Type = VsPluginType.VsPluginNative, Location = "native.so", InstanceCount = 2 },
                        new VsPlugin { Uid = "plugin-2", Type = VsPluginType.VsPluginGolang, Location = "plugin.wasm", InstanceCount = 1 }
                    }
                });
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ListPlugins(A<VsListPluginsRequest>._,
                                                A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) => await client.ListPluginsAsync(ct),
            CheckResponse = r =>
            {
                Assert.That(r, Is.EqualTo(new[]
                {
                    new Plugin { Uid = "plugin-1", Type = PluginType.Native, Location = "native.so", InstanceCount = 2 },
                    new Plugin { Uid = "plugin-2", Type = PluginType.Golang, Location = "plugin.wasm", InstanceCount = 1 }
                }));
            },
        }).SetName(nameof(AsyncEngineClient.ListPluginsAsync));

        //
        // LoadPluginAsync()
        //
        yield return new TestCaseData(new RequestCase<Plugin>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.LoadPlugin(
                    new VsLoadPluginRequest
                    {
                        SessionToken = "test-token",
                        Type = VsPluginType.VsPluginNative,
                        Location = "native.so"
                    },
                    A<ServerCallContext>._))
                .Returns(new VsPlugin
                {
                    Uid = "plugin-1",
                    Type = VsPluginType.VsPluginNative,
                    Location = "native.so",
                    InstanceCount = 2
                });
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.LoadPlugin(A<VsLoadPluginRequest>._,
                                               A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) => await client.LoadPluginAsync(PluginType.Native, "native.so", ct),
            CheckResponse = r =>
            {
                Assert.That(r, Is.EqualTo(new Plugin
                {
                    Uid = "plugin-1",
                    Type = PluginType.Native,
                    Location = "native.so",
                    InstanceCount = 2
                }));
            },
        }).SetName(nameof(AsyncEngineClient.LoadPluginAsync));

        //
        // UnloadPluginAsync()
        //
        yield return new TestCaseData(new RequestCase<string>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.UnloadPlugin(
                    new VsUnloadPluginRequest
                    {
                        SessionToken = "test-token",
                        PluginUid = "plugin-1"
                    },
                    A<ServerCallContext>._))
                .Returns(new VsEmpty());
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.UnloadPlugin(A<VsUnloadPluginRequest>._,
                                                 A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                await client.UnloadPluginAsync("plugin-1", ct);
                return "ok";
            },
            CheckResponse = r => Assert.That(r, Is.EqualTo("ok")),
        }).SetName(nameof(AsyncEngineClient.UnloadPluginAsync));

        //
        // SendMessageAsync()
        //
        yield return new TestCaseData(new RequestCase<string>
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
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.SendMessage(A<VsSendMessageRequest>._,
                                                A<ServerCallContext>._))
                .MustHaveHappened(count, times);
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
            CheckResponse = r => Assert.That(r, Is.EqualTo("ok")),
        }).SetName(nameof(AsyncEngineClient.SendMessageAsync));

        //
        // BroadcastMessageAsync()
        //
        yield return new TestCaseData(new RequestCase<string>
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
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.BroadcastMessage(A<VsBroadcastMessageRequest>._,
                                                     A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                await client.BroadcastMessageAsync("plugin-1", null, ct);
                return "ok";
            },
            CheckResponse = r => Assert.That(r, Is.EqualTo("ok")),
        }).SetName(nameof(AsyncEngineClient.BroadcastMessageAsync));

        //
        // GetRunModeAsync()
        //
        yield return new TestCaseData(new RequestCase<RunMode>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.GetRunMode(
                    new VsGetModeRequest { SessionToken = "test-token" },
                    A<ServerCallContext>._))
                .Returns(new VsRunMode
                {
                    InputProcessing = new VsProcessingMode { Enabled = true },
                    OutputProcessing = new VsProcessingMode { Enabled = false }
                });
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.GetRunMode(A<VsGetModeRequest>._,
                                               A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.GetRunModeAsync(ct);
            },
            CheckResponse = r =>
            {
                Assert.That(r, Is.EqualTo(new RunMode
                {
                    InputProcessing = new ProcessingMode { Enabled = true },
                    OutputProcessing = new ProcessingMode { Enabled = false }
                }));
            },
        }).SetName(nameof(AsyncEngineClient.GetRunModeAsync));

        //
        // SetRunModeAsync()
        //
        yield return new TestCaseData(new RequestCase<RunMode>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.SetRunMode(
                    new VsSetModeRequest
                    {
                        SessionToken = "test-token",
                        InputProcessing = new VsProcessingMode { Enabled = true },
                        OutputProcessing = new VsProcessingMode { Enabled = false }
                    },
                    A<ServerCallContext>._))
                .Returns(new VsRunMode
                {
                    InputProcessing = new VsProcessingMode { Enabled = true },
                    OutputProcessing = new VsProcessingMode { Enabled = false }
                });
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.SetRunMode(A<VsSetModeRequest>._,
                                               A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.SetRunModeAsync(
                    new RunMode
                    {
                        InputProcessing = new ProcessingMode { Enabled = true },
                        OutputProcessing = new ProcessingMode { Enabled = false }
                    },
                    ct);
            },
            CheckResponse = r =>
            {
                Assert.That(r, Is.EqualTo(new RunMode
                {
                    InputProcessing = new ProcessingMode { Enabled = true },
                    OutputProcessing = new ProcessingMode { Enabled = false }
                }));
            },
        }).SetName(nameof(AsyncEngineClient.SetRunModeAsync));

        //
        // QueryFlowAsync()
        //
        yield return new TestCaseData(new RequestCase<FlowConfig>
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
                    Route = new VsRoute { DeviceUid = "test-device" },
                    EffectChain =
                    {
                        new VsEffectConfig
                        {
                            EffectKey = 1,
                            Gain = new VsGainEffect { ChannelGains = { 0.9 } }
                        }
                    }
                });
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.QueryFlow(A<VsQueryFlowRequest>._,
                                              A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.QueryFlowAsync(
                    new FlowSelector { Scope = FlowScope.Default, Direction = FlowDirection.Input },
                    ct);
            },
            CheckResponse = r =>
            {
                Assert.That(r, Is.EqualTo(new FlowConfig
                {
                    Route = new Route { DeviceUid = "test-device" },
                    EffectChain = ImmutableArray.Create(
                        new EffectConfig
                        {
                            EffectKey = 1,
                            Gain = new GainEffect { ChannelGains = ImmutableArray.Create(0.9) }
                        })
                }));
            },
        }).SetName(nameof(AsyncEngineClient.QueryFlowAsync));

        //
        // ConfigureFlowAsync()
        //
        yield return new TestCaseData(new RequestCase<FlowConfig>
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
                            Route = new VsRoute { DeviceUid = "test-device" }
                        }
                    },
                    A<ServerCallContext>._))
                .Returns(new VsFlowConfig
                {
                    Route = new VsRoute { DeviceUid = "test-device" }
                });
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ConfigureFlow(A<VsConfigureFlowRequest>._,
                                                  A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ConfigureFlowAsync(
                    new FlowSelector { Scope = FlowScope.Default, Direction = FlowDirection.Output },
                    new FlowConfig { Route = new Route { DeviceUid = "test-device" } },
                    ct);
            },
            CheckResponse = r =>
            {
                Assert.That(r, Is.EqualTo(new FlowConfig
                {
                    Route = new Route { DeviceUid = "test-device" }
                }));
            },
        }).SetName(nameof(AsyncEngineClient.ConfigureFlowAsync));

        //
        // QueryEffectAsync()
        //
        yield return new TestCaseData(new RequestCase<EffectConfig>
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
                    Gain = new VsGainEffect { ChannelGains = { 0.1, 0.2 } }
                });
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.QueryEffect(A<VsQueryEffectRequest>._,
                                                A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.QueryEffectAsync(
                    new FlowSelector { Scope = FlowScope.Default, Direction = FlowDirection.Input },
                    10,
                    ct);
            },
            CheckResponse = r =>
            {
                Assert.That(r, Is.EqualTo(new EffectConfig
                {
                    EffectKey = 10,
                    Gain = new GainEffect { ChannelGains = ImmutableArray.Create(0.1, 0.2) }
                }));
            },
        }).SetName(nameof(AsyncEngineClient.QueryEffectAsync));

        //
        // InsertEffectAsync()
        //
        yield return new TestCaseData(new RequestCase<EffectConfig>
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
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.InsertEffect(A<VsInsertEffectRequest>._,
                                                 A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.InsertEffectAsync(
                    new FlowSelector { Scope = FlowScope.Default, Direction = FlowDirection.Output },
                    new EffectConfig { EffectKey = 20, Plugin = new PluginEffect { PluginUid = "plugin-1" } },
                    2,
                    ct);
            },
            CheckResponse = r =>
            {
                Assert.That(r, Is.EqualTo(new EffectConfig
                {
                    EffectKey = 20,
                    Plugin = new PluginEffect { PluginUid = "plugin-1" }
                }));
            },
        }).SetName(nameof(AsyncEngineClient.InsertEffectAsync));

        //
        // ConfigureEffectAsync()
        //
        yield return new TestCaseData(new RequestCase<EffectConfig>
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
                            EffectKey = 11,
                            Gain = new VsGainEffect { ChannelGains = { 1.0 } }
                        }
                    },
                    A<ServerCallContext>._))
                .Returns(new VsEffectConfig
                {
                    EffectKey = 11,
                    Gain = new VsGainEffect { ChannelGains = { 1.0 } }
                });
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ConfigureEffect(A<VsConfigureEffectRequest>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ConfigureEffectAsync(
                    new FlowSelector { Scope = FlowScope.Default, Direction = FlowDirection.Output },
                    new EffectConfig
                    {
                        EffectKey = 11,
                        Gain = new GainEffect
                        {
                            ChannelGains = ImmutableArray.Create(1.0)
                        }
                    },
                    ct);
            },
            CheckResponse = r =>
            {
                Assert.That(r, Is.EqualTo(new EffectConfig
                {
                    EffectKey = 11,
                    Gain = new GainEffect { ChannelGains = ImmutableArray.Create(1.0) }
                }));
            },
        }).SetName(nameof(AsyncEngineClient.ConfigureEffectAsync));


        //
        // DeleteEffectAsync()
        //
        yield return new TestCaseData(new RequestCase<string>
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
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.DeleteEffect(A<VsDeleteEffectRequest>._,
                                                 A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                await client.DeleteEffectAsync(
                    new FlowSelector { Scope = FlowScope.Default, Direction = FlowDirection.Input },
                    21, ct);
                return "ok";
            },
            CheckResponse = r => Assert.That(r, Is.EqualTo("ok")),
        }).SetName(nameof(AsyncEngineClient.DeleteEffectAsync));

        //
        // ConfigureCaptionsAsync()
        //
        yield return new TestCaseData(new RequestCase<CaptionsConfig>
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
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ConfigureCaptions(A<VsConfigureCaptionsRequest>._,
                                                      A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) => await client.ConfigureCaptionsAsync(
                new CaptionsConfig
                {
                    Provider = CaptionsProvider.Byoc,
                    ByocAuth = new CaptionsAuth { AwsAccessKey = "access", AwsSecretKey = "secret" }
                },
                ct),
            CheckResponse = r =>
            {
                Assert.That(r, Is.EqualTo(new CaptionsConfig
                {
                    Provider = CaptionsProvider.Byoc,
                    ByocAuth = new CaptionsAuth { AwsAccessKey = "access", AwsSecretKey = "secret" }
                }));
            },
        }).SetName(nameof(AsyncEngineClient.ConfigureCaptionsAsync));

        //
        // ListDevicesAsync()
        //
        yield return new TestCaseData(new RequestCase<IReadOnlyList<DeviceInfo>>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ListDevices(
                    new VsListDevicesRequest { SessionToken = "test-token" },
                    A<ServerCallContext>._))
                .Returns(new VsDeviceList
                {
                    InputDevices =
                    {
                        new VsDevice
                        {
                            Uid = "input-1",
                            Driver = VsDeviceDriver.Coreaudio,
                            SystemName = "SysInput",
                            DisplayName = "Input Device",
                            FeatureMask = (uint)VsDeviceFeature.Input
                        }
                    },
                    OutputDevices =
                    {
                        new VsDevice
                        {
                            Uid = "output-1",
                            Driver = VsDeviceDriver.Wasapi,
                            SystemName = "SysOutput",
                            DisplayName = "Output Device",
                            FeatureMask = (uint)VsDeviceFeature.Output
                        }
                    }
                });
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ListDevices(A<VsListDevicesRequest>._,
                                                A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ListDevicesAsync(ct);
            },
            CheckResponse = r =>
            {
                Assert.That(r, Is.EqualTo(new[]
                {
                    new DeviceInfo
                    {
                        Uid = "input-1",
                        Driver = DeviceDriver.CoreAudio,
                        SystemName = "SysInput",
                        DisplayName = "Input Device",
                        Features = DeviceFeatures.Input
                    },
                    new DeviceInfo
                    {
                        Uid = "output-1",
                        Driver = DeviceDriver.WASAPI,
                        SystemName = "SysOutput",
                        DisplayName = "Output Device",
                        Features = DeviceFeatures.Output
                    }
                }));
            },
        }).SetName(nameof(AsyncEngineClient.ListDevicesAsync));
    }
    #endregion

    #region FailingCases
    //
    // Test case table for failing unary RPC requests.
    //
    private static IEnumerable<TestCaseData> FailingCases()
    {
        //
        // GetLicenseAsync()
        //
        yield return new TestCaseData(new RequestCase<LicenseState>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.GetLicense(A<VsGetLicenseRequest>._,
                                               A<ServerCallContext>._))
                .Returns(Task.FromException<VsLicenseState>(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.GetLicense(A<VsGetLicenseRequest>._,
                                               A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.GetLicenseAsync(ct);
            },
        }).SetName(nameof(AsyncEngineClient.GetLicenseAsync));

        //
        // ActivateTrialAsync()
        //
        yield return new TestCaseData(new RequestCase<LicenseState>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ActivateLicense(A<VsActivateLicenseRequest>._,
                                                    A<ServerCallContext>._))
                .Returns(Task.FromException<VsLicenseState>(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ActivateLicense(A<VsActivateLicenseRequest>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ActivateTrialAsync(ct);
            },
        }).SetName(nameof(AsyncEngineClient.ActivateTrialAsync));

        //
        // ActivateWithKeyAsync()
        //
        yield return new TestCaseData(new RequestCase<LicenseState>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ActivateLicense(A<VsActivateLicenseRequest>._,
                                                    A<ServerCallContext>._))
                .Returns(Task.FromException<VsLicenseState>(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ActivateLicense(A<VsActivateLicenseRequest>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ActivateWithKeyAsync("test-key", ct);
            },
        }).SetName(nameof(AsyncEngineClient.ActivateWithKeyAsync));

        //
        // ActivateWithCredentialsAsync()
        //
        yield return new TestCaseData(new RequestCase<LicenseState>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ActivateLicense(A<VsActivateLicenseRequest>._,
                                                    A<ServerCallContext>._))
                .Returns(Task.FromException<VsLicenseState>(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ActivateLicense(A<VsActivateLicenseRequest>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ActivateWithCredentialsAsync("user@example.com", "password", ct);
            },
        }).SetName(nameof(AsyncEngineClient.ActivateWithCredentialsAsync));

        //
        // DeactivateLicenseAsync()
        //
        yield return new TestCaseData(new RequestCase<LicenseState>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.DeactivateLicense(A<VsDeactivateLicenseRequest>._,
                                                      A<ServerCallContext>._))
                .Returns(Task.FromException<VsLicenseState>(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.DeactivateLicense(A<VsDeactivateLicenseRequest>._,
                                                      A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.DeactivateLicenseAsync(ct);
            },
        }).SetName(nameof(AsyncEngineClient.DeactivateLicenseAsync));

        //
        // ListPluginsAsync()
        //
        yield return new TestCaseData(new RequestCase<IReadOnlyList<Plugin>>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ListPlugins(A<VsListPluginsRequest>._,
                                                A<ServerCallContext>._))
                .Returns(Task.FromException<VsPluginList>(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ListPlugins(A<VsListPluginsRequest>._,
                                                A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) => await client.ListPluginsAsync(ct),
        }).SetName(nameof(AsyncEngineClient.ListPluginsAsync));

        //
        // LoadPluginAsync()
        //
        yield return new TestCaseData(new RequestCase<Plugin>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.LoadPlugin(A<VsLoadPluginRequest>._,
                                               A<ServerCallContext>._))
                .Returns(Task.FromException<VsPlugin>(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.LoadPlugin(A<VsLoadPluginRequest>._,
                                               A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) => await client.LoadPluginAsync(PluginType.Native, "native.so", ct),
        }).SetName(nameof(AsyncEngineClient.LoadPluginAsync));

        //
        // UnloadPluginAsync()
        //
        yield return new TestCaseData(new RequestCase<string>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.UnloadPlugin(A<VsUnloadPluginRequest>._,
                                                 A<ServerCallContext>._))
                .Returns(Task.FromException<VsEmpty>(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.UnloadPlugin(A<VsUnloadPluginRequest>._,
                                                 A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) => { await client.UnloadPluginAsync("plugin-1", ct); return "ok"; },
        }).SetName(nameof(AsyncEngineClient.UnloadPluginAsync));

        //
        // SendMessageAsync()
        //
        yield return new TestCaseData(new RequestCase<string>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.SendMessage(A<VsSendMessageRequest>._,
                                                A<ServerCallContext>._))
                .Returns(Task.FromException<VsEmpty>(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.SendMessage(A<VsSendMessageRequest>._,
                                                A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) => { await client.SendMessageAsync(new EffectSelector { Scope = FlowScope.Default, Direction = FlowDirection.Output, EffectKey = 9 }, null, ct); return "ok"; },
        }).SetName(nameof(AsyncEngineClient.SendMessageAsync));

        //
        // BroadcastMessageAsync()
        //
        yield return new TestCaseData(new RequestCase<string>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.BroadcastMessage(A<VsBroadcastMessageRequest>._,
                                                     A<ServerCallContext>._))
                .Returns(Task.FromException<VsEmpty>(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.BroadcastMessage(A<VsBroadcastMessageRequest>._,
                                                     A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) => { await client.BroadcastMessageAsync("plugin-1", null, ct); return "ok"; },
        }).SetName(nameof(AsyncEngineClient.BroadcastMessageAsync));

        //
        // GetRunModeAsync()
        //
        yield return new TestCaseData(new RequestCase<RunMode>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.GetRunMode(A<VsGetModeRequest>._,
                                               A<ServerCallContext>._))
                .Returns(Task.FromException<VsRunMode>(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.GetRunMode(A<VsGetModeRequest>._,
                                               A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.GetRunModeAsync(ct);
            },
        }).SetName(nameof(AsyncEngineClient.GetRunModeAsync));

        //
        // SetRunModeAsync()
        //
        yield return new TestCaseData(new RequestCase<RunMode>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.SetRunMode(A<VsSetModeRequest>._,
                                               A<ServerCallContext>._))
                .Returns(Task.FromException<VsRunMode>(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.SetRunMode(A<VsSetModeRequest>._,
                                               A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.SetRunModeAsync(new RunMode(), ct);
            },
        }).SetName(nameof(AsyncEngineClient.SetRunModeAsync));

        //
        // QueryFlowAsync()
        //
        yield return new TestCaseData(new RequestCase<FlowConfig>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.QueryFlow(A<VsQueryFlowRequest>._,
                                              A<ServerCallContext>._))
                .Returns(Task.FromException<VsFlowConfig>(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.QueryFlow(A<VsQueryFlowRequest>._,
                                              A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.QueryFlowAsync(
                    new FlowSelector { Scope = FlowScope.Default, Direction = FlowDirection.Input },
                    ct);
            },
        }).SetName(nameof(AsyncEngineClient.QueryFlowAsync));

        //
        // ConfigureFlowAsync()
        //
        yield return new TestCaseData(new RequestCase<FlowConfig>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ConfigureFlow(A<VsConfigureFlowRequest>._,
                                                  A<ServerCallContext>._))
                .Returns(Task.FromException<VsFlowConfig>(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ConfigureFlow(A<VsConfigureFlowRequest>._,
                                                  A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ConfigureFlowAsync(
                    new FlowSelector { Scope = FlowScope.Default, Direction = FlowDirection.Output },
                    new FlowConfig(),
                    ct);
            },
        }).SetName(nameof(AsyncEngineClient.ConfigureFlowAsync));

        //
        // QueryEffectAsync()
        //
        yield return new TestCaseData(new RequestCase<EffectConfig>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.QueryEffect(A<VsQueryEffectRequest>._,
                                                A<ServerCallContext>._))
                .Returns(Task.FromException<VsEffectConfig>(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.QueryEffect(A<VsQueryEffectRequest>._,
                                                A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.QueryEffectAsync(
                    new FlowSelector { Scope = FlowScope.Default, Direction = FlowDirection.Input },
                    10,
                    ct);
            },
        }).SetName(nameof(AsyncEngineClient.QueryEffectAsync));

        //
        // InsertEffectAsync()
        //
        yield return new TestCaseData(new RequestCase<EffectConfig>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.InsertEffect(A<VsInsertEffectRequest>._,
                                                 A<ServerCallContext>._))
                .Returns(Task.FromException<VsEffectConfig>(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.InsertEffect(A<VsInsertEffectRequest>._,
                                                 A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) => await client.InsertEffectAsync(new FlowSelector { Scope = FlowScope.Default, Direction = FlowDirection.Output }, new EffectConfig { EffectKey = 20 }, 2, ct),
        }).SetName(nameof(AsyncEngineClient.InsertEffectAsync));

        //
        // ConfigureEffectAsync()
        //
        yield return new TestCaseData(new RequestCase<EffectConfig>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ConfigureEffect(A<VsConfigureEffectRequest>._,
                                                    A<ServerCallContext>._))
                .Returns(Task.FromException<VsEffectConfig>(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ConfigureEffect(A<VsConfigureEffectRequest>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ConfigureEffectAsync(
                    new FlowSelector { Scope = FlowScope.Default, Direction = FlowDirection.Output },
                    new EffectConfig { EffectKey = 10 },
                    ct);
            },
        }).SetName(nameof(AsyncEngineClient.ConfigureEffectAsync));


        //
        // DeleteEffectAsync()
        //
        yield return new TestCaseData(new RequestCase<string>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.DeleteEffect(A<VsDeleteEffectRequest>._,
                                                 A<ServerCallContext>._))
                .Returns(Task.FromException<VsEmpty>(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.DeleteEffect(A<VsDeleteEffectRequest>._,
                                                 A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) => { await client.DeleteEffectAsync(new FlowSelector { Scope = FlowScope.Default, Direction = FlowDirection.Input }, 21, ct); return "ok"; },
        }).SetName(nameof(AsyncEngineClient.DeleteEffectAsync));

        //
        // ConfigureCaptionsAsync()
        //
        yield return new TestCaseData(new RequestCase<CaptionsConfig>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ConfigureCaptions(A<VsConfigureCaptionsRequest>._,
                                                      A<ServerCallContext>._))
                .Returns(Task.FromException<VsCaptionsConfig>(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ConfigureCaptions(A<VsConfigureCaptionsRequest>._,
                                                      A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) => await client.ConfigureCaptionsAsync(new CaptionsConfig { Provider = CaptionsProvider.Byoc }, ct),
        }).SetName(nameof(AsyncEngineClient.ConfigureCaptionsAsync));

        //
        // ListDevicesAsync()
        //
        yield return new TestCaseData(new RequestCase<IReadOnlyList<DeviceInfo>>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.ListDevices(A<VsListDevicesRequest>._,
                                                A<ServerCallContext>._))
                .Returns(Task.FromException<VsDeviceList>(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ListDevices(A<VsListDevicesRequest>._,
                                                A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
                SendRequest = async (client, ct) =>
            {
                return await client.ListDevicesAsync(ct);
            },
        }).SetName(nameof(AsyncEngineClient.ListDevicesAsync));
    }
    #endregion

    #region HangingCases
    //
    // Test case table for hanging unary RPC requests.
    //
    private static IEnumerable<TestCaseData> HangingCases()
    {
        //
        // GetLicenseAsync()
        //
        yield return new TestCaseData(new RequestCase<LicenseState>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.GetLicense(A<VsGetLicenseRequest>._,
                                               A<ServerCallContext>._))
                .ReturnsLazily(call => UnaryResponseAsync<VsLicenseState>(call, async ctx =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                    return new();
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.GetLicense(A<VsGetLicenseRequest>._,
                                               A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.GetLicenseAsync(ct);
            },
        }).SetName(nameof(AsyncEngineClient.GetLicenseAsync));

        //
        // ActivateTrialAsync()
        //
        yield return new TestCaseData(new RequestCase<LicenseState>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.ActivateLicense(A<VsActivateLicenseRequest>._,
                                                    A<ServerCallContext>._))
                .ReturnsLazily(call => UnaryResponseAsync<VsLicenseState>(call, async ctx =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                    return new();
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ActivateLicense(A<VsActivateLicenseRequest>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ActivateTrialAsync(ct);
            },
        }).SetName(nameof(AsyncEngineClient.ActivateTrialAsync));

        //
        // ActivateWithKeyAsync()
        //
        yield return new TestCaseData(new RequestCase<LicenseState>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.ActivateLicense(A<VsActivateLicenseRequest>._,
                                                    A<ServerCallContext>._))
                .ReturnsLazily(call => UnaryResponseAsync<VsLicenseState>(call, async ctx =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                    return new();
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ActivateLicense(A<VsActivateLicenseRequest>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ActivateWithKeyAsync("test-key", ct);
            },
        }).SetName(nameof(AsyncEngineClient.ActivateWithKeyAsync));

        //
        // ActivateWithCredentialsAsync()
        //
        yield return new TestCaseData(new RequestCase<LicenseState>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.ActivateLicense(A<VsActivateLicenseRequest>._,
                                                    A<ServerCallContext>._))
                .ReturnsLazily(call => UnaryResponseAsync<VsLicenseState>(call, async ctx =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                    return new();
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ActivateLicense(A<VsActivateLicenseRequest>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ActivateWithCredentialsAsync("user@example.com", "password", ct);
            },
        }).SetName("ActivateWithCredentialsAsync");

        //
        // DeactivateLicenseAsync()
        //
        yield return new TestCaseData(new RequestCase<LicenseState>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.DeactivateLicense(A<VsDeactivateLicenseRequest>._,
                                                      A<ServerCallContext>._))
                .ReturnsLazily(call => UnaryResponseAsync<VsLicenseState>(call, async ctx =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                    return new();
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.DeactivateLicense(A<VsDeactivateLicenseRequest>._,
                                                      A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.DeactivateLicenseAsync(ct);
            },
        }).SetName(nameof(AsyncEngineClient.DeactivateLicenseAsync));

        //
        // ListPluginsAsync()
        //
        yield return new TestCaseData(new RequestCase<IReadOnlyList<Plugin>>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.ListPlugins(A<VsListPluginsRequest>._,
                                                A<ServerCallContext>._))
                .ReturnsLazily(call => UnaryResponseAsync<VsPluginList>(call, async ctx =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                    return new();
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ListPlugins(A<VsListPluginsRequest>._,
                                                A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) => await client.ListPluginsAsync(ct),
        }).SetName(nameof(AsyncEngineClient.ListPluginsAsync));

        //
        // LoadPluginAsync()
        //
        yield return new TestCaseData(new RequestCase<Plugin>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.LoadPlugin(A<VsLoadPluginRequest>._,
                                               A<ServerCallContext>._))
                .ReturnsLazily(call => UnaryResponseAsync<VsPlugin>(call, async ctx =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                    return new();
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.LoadPlugin(A<VsLoadPluginRequest>._,
                                               A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) => await client.LoadPluginAsync(PluginType.Native, "native.so", ct),
        }).SetName(nameof(AsyncEngineClient.LoadPluginAsync));

        //
        // UnloadPluginAsync()
        //
        yield return new TestCaseData(new RequestCase<string>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.UnloadPlugin(A<VsUnloadPluginRequest>._,
                                                 A<ServerCallContext>._))
                .ReturnsLazily(call => UnaryResponseAsync<VsEmpty>(call, async ctx =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                    return new();
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.UnloadPlugin(A<VsUnloadPluginRequest>._,
                                                 A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) => { await client.UnloadPluginAsync("plugin-1", ct); return "ok"; },
        }).SetName(nameof(AsyncEngineClient.UnloadPluginAsync));

        //
        // SendMessageAsync()
        //
        yield return new TestCaseData(new RequestCase<string>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.SendMessage(A<VsSendMessageRequest>._,
                                                A<ServerCallContext>._))
                .ReturnsLazily(call => UnaryResponseAsync<VsEmpty>(call, async ctx =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                    return new();
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.SendMessage(A<VsSendMessageRequest>._,
                                                A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) => { await client.SendMessageAsync(new EffectSelector { Scope = FlowScope.Default, Direction = FlowDirection.Output, EffectKey = 9 }, null, ct); return "ok"; },
        }).SetName(nameof(AsyncEngineClient.SendMessageAsync));

        //
        // BroadcastMessageAsync()
        //
        yield return new TestCaseData(new RequestCase<string>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.BroadcastMessage(A<VsBroadcastMessageRequest>._,
                                                     A<ServerCallContext>._))
                .ReturnsLazily(call => UnaryResponseAsync<VsEmpty>(call, async ctx =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                    return new();
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.BroadcastMessage(A<VsBroadcastMessageRequest>._,
                                                     A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) => { await client.BroadcastMessageAsync("plugin-1", null, ct); return "ok"; },
        }).SetName(nameof(AsyncEngineClient.BroadcastMessageAsync));

        //
        // GetRunModeAsync()
        //
        yield return new TestCaseData(new RequestCase<RunMode>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.GetRunMode(A<VsGetModeRequest>._,
                                               A<ServerCallContext>._))
                .ReturnsLazily(call => UnaryResponseAsync<VsRunMode>(call, async ctx =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                    return new();
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.GetRunMode(A<VsGetModeRequest>._,
                                               A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.GetRunModeAsync(ct);
            },
        }).SetName(nameof(AsyncEngineClient.GetRunModeAsync));

        //
        // SetRunModeAsync()
        //
        yield return new TestCaseData(new RequestCase<RunMode>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.SetRunMode(A<VsSetModeRequest>._,
                                               A<ServerCallContext>._))
                .ReturnsLazily(call => UnaryResponseAsync<VsRunMode>(call, async ctx =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                    return new();
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.SetRunMode(A<VsSetModeRequest>._,
                                               A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.SetRunModeAsync(new RunMode(), ct);
            },
        }).SetName(nameof(AsyncEngineClient.SetRunModeAsync));

        //
        // QueryFlowAsync()
        //
        yield return new TestCaseData(new RequestCase<FlowConfig>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.QueryFlow(A<VsQueryFlowRequest>._,
                                              A<ServerCallContext>._))
                .ReturnsLazily(call => UnaryResponseAsync<VsFlowConfig>(call, async ctx =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                    return new();
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.QueryFlow(A<VsQueryFlowRequest>._,
                                              A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.QueryFlowAsync(
                    new FlowSelector { Scope = FlowScope.Default, Direction = FlowDirection.Input },
                    ct);
            },
        }).SetName(nameof(AsyncEngineClient.QueryFlowAsync));

        //
        // ConfigureFlowAsync()
        //
        yield return new TestCaseData(new RequestCase<FlowConfig>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.ConfigureFlow(A<VsConfigureFlowRequest>._,
                                                  A<ServerCallContext>._))
                .ReturnsLazily(call => UnaryResponseAsync<VsFlowConfig>(call, async ctx =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                    return new();
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ConfigureFlow(A<VsConfigureFlowRequest>._,
                                                  A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ConfigureFlowAsync(
                    new FlowSelector { Scope = FlowScope.Default, Direction = FlowDirection.Output },
                    new FlowConfig(),
                    ct);
            },
        }).SetName(nameof(AsyncEngineClient.ConfigureFlowAsync));

        //
        // QueryEffectAsync()
        //
        yield return new TestCaseData(new RequestCase<EffectConfig>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.QueryEffect(A<VsQueryEffectRequest>._,
                                                A<ServerCallContext>._))
                .ReturnsLazily(call => UnaryResponseAsync<VsEffectConfig>(call, async ctx =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                    return new();
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.QueryEffect(A<VsQueryEffectRequest>._,
                                                A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.QueryEffectAsync(
                    new FlowSelector { Scope = FlowScope.Default, Direction = FlowDirection.Input },
                    10,
                    ct);
            },
        }).SetName(nameof(AsyncEngineClient.QueryEffectAsync));

        //
        // InsertEffectAsync()
        //
        yield return new TestCaseData(new RequestCase<EffectConfig>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.InsertEffect(A<VsInsertEffectRequest>._,
                                                 A<ServerCallContext>._))
                .ReturnsLazily(call => UnaryResponseAsync<VsEffectConfig>(call, async ctx =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                    return new();
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.InsertEffect(A<VsInsertEffectRequest>._,
                                                 A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) => await client.InsertEffectAsync(new FlowSelector { Scope = FlowScope.Default, Direction = FlowDirection.Output }, new EffectConfig { EffectKey = 20 }, 2, ct),
        }).SetName(nameof(AsyncEngineClient.InsertEffectAsync));

        //
        // ConfigureEffectAsync()
        //
        yield return new TestCaseData(new RequestCase<EffectConfig>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.ConfigureEffect(A<VsConfigureEffectRequest>._,
                                                    A<ServerCallContext>._))
                .ReturnsLazily(call => UnaryResponseAsync<VsEffectConfig>(call, async ctx =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                    return new();
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ConfigureEffect(A<VsConfigureEffectRequest>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ConfigureEffectAsync(
                    new FlowSelector { Scope = FlowScope.Default, Direction = FlowDirection.Output },
                    new EffectConfig { EffectKey = 10 },
                    ct);
            },
        }).SetName(nameof(AsyncEngineClient.ConfigureEffectAsync));


        //
        // DeleteEffectAsync()
        //
        yield return new TestCaseData(new RequestCase<string>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.DeleteEffect(A<VsDeleteEffectRequest>._,
                                                 A<ServerCallContext>._))
                .ReturnsLazily(call => UnaryResponseAsync<VsEmpty>(call, async ctx =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                    return new();
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.DeleteEffect(A<VsDeleteEffectRequest>._,
                                                 A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) => { await client.DeleteEffectAsync(new FlowSelector { Scope = FlowScope.Default, Direction = FlowDirection.Input }, 21, ct); return "ok"; },
        }).SetName(nameof(AsyncEngineClient.DeleteEffectAsync));

        //
        // ConfigureCaptionsAsync()
        //
        yield return new TestCaseData(new RequestCase<CaptionsConfig>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.ConfigureCaptions(A<VsConfigureCaptionsRequest>._,
                                                      A<ServerCallContext>._))
                .ReturnsLazily(call => UnaryResponseAsync<VsCaptionsConfig>(call, async ctx =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                    return new();
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ConfigureCaptions(A<VsConfigureCaptionsRequest>._,
                                                      A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) => await client.ConfigureCaptionsAsync(new CaptionsConfig { Provider = CaptionsProvider.Byoc }, ct),
        }).SetName(nameof(AsyncEngineClient.ConfigureCaptionsAsync));

        //
        // ListDevicesAsync()
        //
        yield return new TestCaseData(new RequestCase<IReadOnlyList<DeviceInfo>>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.ListDevices(A<VsListDevicesRequest>._,
                                                A<ServerCallContext>._))
                .ReturnsLazily(call => UnaryResponseAsync<VsDeviceList>(call, async ctx =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                    return new();
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.ListDevices(A<VsListDevicesRequest>._,
                                                A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                return await client.ListDevicesAsync(ct);
            },
        }).SetName(nameof(AsyncEngineClient.ListDevicesAsync));
    }
    #endregion

    //
    // Ensure that all test case tables are consistent.
    //
    [Test]
    public void TestCaseConsistency()
    {
        var successCases = SuccessCases().ToList();
        var failingCases = FailingCases().ToList();
        var hangingCases = HangingCases().ToList();

        var successNames = successCases.Select(tc => tc.TestName).ToList();
        var failingNames = failingCases.Select(tc => tc.TestName).ToList();
        var hangingNames = hangingCases.Select(tc => tc.TestName).ToList();

        Assert.That(failingNames, Is.EqualTo(successNames));
        Assert.That(hangingNames, Is.EqualTo(successNames));
    }

    //
    // Unary RPC request succeeds.
    //
    [TestCaseSource(nameof(SuccessCases))]
    public async Task UnaryRequestSuccess(IRequestCase testCase)
    {
        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            testCase.SetupMock(MockService);

            var result = await testCase.SendRequest(client);
            testCase.CheckResponse(result);
        }

        testCase.CheckMockCalled(MockService, 1, Times.Exactly);

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustHaveHappened(1, Times.Exactly);
    }

    //
    // Unary RPC request enters server, and while server processes it, user cancels it.
    // Client throws OperationCanceledException.
    //
    [TestCaseSource(nameof(HangingCases))]
    public async Task UnaryRequestCancellation(IRequestCase testCase)
    {
        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            testCase.SetupMock(MockService);

            using var cts = new CancellationTokenSource();
            var requestTask = testCase.SendRequest(client, cts.Token);

            await testCase.WaitMockBlocked();

            cts.Cancel();

            Assert.ThrowsAsync<OperationCanceledException>(
                async () => await requestTask);
        }

        testCase.CheckMockCalled(MockService, 1, Times.Exactly);

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustHaveHappened(1, Times.Exactly);
    }

    //
    // Unary RPC request fails on server.
    // Client translates gRPC error to EngineRuntimeException.
    //
    [TestCaseSource(nameof(FailingCases))]
    public async Task UnaryRequestServerError(IRequestCase testCase)
    {
        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            testCase.SetupMock(MockService);

            var requestEx = Assert.ThrowsAsync<EngineRuntimeException>(
                () => testCase.SendRequest(client));

            Assert.That(requestEx!.RpcStatus, Is.EqualTo(StatusCode.Internal));
            Assert.That(requestEx.Error, Is.EqualTo(EngineRuntimeError.EngineFault));
        }

        testCase.CheckMockCalled(MockService, 1, Times.Exactly);

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustHaveHappened(1, Times.Exactly);
    }

    //
    // Unary RPC request enters server, and while server processes it, network failure happens.
    // Client throws EngineConnectionException.
    //
    [TestCaseSource(nameof(HangingCases))]
    public async Task UnaryRequestNetworkError(IRequestCase testCase)
    {
        await using var proxy = new TcpProxy(ServerAddress);

        var options = ClientOptions with
        {
            Address = proxy.Address
        };

        await using (var client = new AsyncEngineClient(options))
        {
            await client.ConnectAsync();

            testCase.SetupMock(MockService);

            var requestTask = testCase.SendRequest(client, CancellationToken.None);

            await testCase.WaitMockBlocked();

            proxy.DropOnAccept = true;
            proxy.DropAllConnections();

            var requestEx = Assert.ThrowsAsync<EngineConnectionException>(
                async () => await requestTask);

            Assert.That(requestEx!.RpcStatus, Is.EqualTo(StatusCode.Unavailable));
            Assert.That(requestEx!.Error, Is.EqualTo(EngineConnectionError.Unavailable));
        }

        testCase.CheckMockCalled(MockService, 1, Times.Exactly);

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustNotHaveHappened();
    }

    //
    // Unary RPC request enters server, and server processes it forever.
    // Client throws TimeoutException.
    //
    [TestCaseSource(nameof(HangingCases))]
    public async Task UnaryRequestServerTimeout(IRequestCase testCase)
    {
        var options = ClientOptions with
        {
            RequestTimeout = TimeSpan.FromMilliseconds(SmallTimeoutMs)
        };

        await using (var client = new AsyncEngineClient(options))
        {
            await client.ConnectAsync();

            testCase.SetupMock(MockService);

            // Server never replies.
            Assert.ThrowsAsync<TimeoutException>(() => testCase.SendRequest(client));
        }

        testCase.CheckMockCalled(MockService, 1, Times.Exactly);

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustHaveHappened(1, Times.Exactly);
    }

    //
    // Unary RPC request enters server, and server responds, but response is lost.
    // Client throws TimeoutException.
    //
    [TestCaseSource(nameof(HangingCases))]
    public async Task UnaryRequestNetworkTimeout(IRequestCase testCase)
    {
        await using var proxy = new TcpProxy(ServerAddress);

        var options = ClientOptions with
        {
            Address = proxy.Address,
            RequestTimeout = TimeSpan.FromMilliseconds(SmallTimeoutMs)
        };

        await using (var client = new AsyncEngineClient(options))
        {
            await client.ConnectAsync();

            testCase.SetupMock(MockService);

            var requestTask = testCase.SendRequest(client);

            // Wait until mock have recevied request.
            await testCase.WaitMockBlocked();

            // Tell proxy to discard all mock replies.
            proxy.DiscardServerReplies = true;

            // Allow mock to send reply.
            // We want to be sure that timeout expires becuase of network failure
            // (lost packets) rather than by a hang in mock.
            testCase.UnblockMock();

            Assert.ThrowsAsync<TimeoutException>(async () => await requestTask);

            // Drop connections to unblock Dispose without timeout.
            proxy.DropOnAccept = true;
            proxy.DropAllConnections();
        }

        testCase.CheckMockCalled(MockService, 1, Times.Exactly);

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustNotHaveHappened();
    }

    #region StatusMappingCases
    //
    // Test case table for gRPC status → exception mapping through a real client.
    //
    private static IEnumerable<TestCaseData> StatusMappingCases()
    {
        var cases = new[]
        {
            new StatusMappingCase(StatusCode.Unavailable,       typeof(EngineConnectionException),    EngineConnectionError.Unavailable),
            new StatusMappingCase(StatusCode.Unimplemented,     typeof(EngineCompatibilityException), EngineCompatibilityError.VersionMismatch),
            new StatusMappingCase(StatusCode.Aborted,           typeof(EngineRuntimeException),       EngineRuntimeError.EngineFault),
            new StatusMappingCase(StatusCode.Internal,          typeof(EngineRuntimeException),       EngineRuntimeError.EngineFault),
            new StatusMappingCase(StatusCode.InvalidArgument,   typeof(EngineRequestException),       EngineRequestError.InvalidRequest),
            new StatusMappingCase(StatusCode.NotFound,          typeof(EngineRequestException),       EngineRequestError.ResourceNotFound),
            new StatusMappingCase(StatusCode.AlreadyExists,     typeof(EngineRequestException),       EngineRequestError.ResourceAlreadyExists),
            new StatusMappingCase(StatusCode.ResourceExhausted, typeof(EngineRequestException),       EngineRequestError.ResourceExhausted),
            new StatusMappingCase(StatusCode.PermissionDenied,  typeof(EngineRequestException),       EngineRequestError.PermissionDenied),
            new StatusMappingCase(StatusCode.DataLoss,          typeof(EngineRuntimeException),       EngineRuntimeError.EngineFault),
        };

        foreach (var tc in cases)
            yield return new TestCaseData(tc.Status, tc.ExpectedType, tc.ExpectedError)
                .SetName(tc.Status.ToString());
    }
    #endregion

    //
    // Mock server returns a specific gRPC status. Client maps it to the correct exception type,
    // error enum, and RpcStatus. Exercises every TranslateFromRpc branch through a real client.
    //
    [TestCaseSource(nameof(StatusMappingCases))]
    public async Task UnaryRequestStatusMapping(StatusCode status, System.Type expectedType, object expectedError)
    {
        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            A.CallTo(() => MockService.GetRunMode(A<VsGetModeRequest>._, A<ServerCallContext>._))
                .Returns(Task.FromException<VsRunMode>(
                    new RpcException(new Status(status, "server error"))));

            var ex = Assert.ThrowsAsync(expectedType, () => client.GetRunModeAsync());

            var engineEx = (EngineException)ex!;
            Assert.That(engineEx.RpcStatus, Is.EqualTo(status));
            var errorValue = ex!.GetType().GetProperty("Error")!.GetValue(ex);
            Assert.That(errorValue, Is.EqualTo(expectedError));
        }

        A.CallTo(() => MockService.GetRunMode(A<VsGetModeRequest>._, A<ServerCallContext>._))
            .MustHaveHappenedOnceExactly();

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustHaveHappened(1, Times.Exactly);
    }
}
