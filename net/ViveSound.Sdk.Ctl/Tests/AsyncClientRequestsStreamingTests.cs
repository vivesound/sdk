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
public class AsyncClientRequestsStreamingTests : AsyncClientRequestsTestBase
{
    private sealed record StatusMappingCase(StatusCode Status, System.Type ExpectedType, object ExpectedError);

    #region SuccessCases
    //
    // Test case table for successful streaming RPC requests.
    //
    private static IEnumerable<TestCaseData> SuccessCases()
    {
        //
        // ReceiveMessagesAsync()
        //
        yield return new TestCaseData(new RequestCase<List<PluginMessage>>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.SubscribeMessages(
                    new VsSubscribeMessagesRequest
                    {
                        SessionToken = "test-token",
                        SourcePluginUid = "plugin-1",
                        SourceEffects = { new VsEffectSelector { Scope = VsScope.Default, Direction = VsDirection.Input, EffectKey = 1 } }
                    },
                    A<ServerCallContext>._))
                .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

                A.CallTo(() => mock.ReceiveMessages(
                    new VsReceiveMessagesRequest
                    {
                        SessionToken = "test-token",
                        SubscriptionToken = "sub-token"
                    },
                    A<IServerStreamWriter<VsMessage>>._,
                    A<ServerCallContext>._))
                .ReturnsLazily(call => StreamResponseAsync<VsMessage>(call, async (stream, ctx) =>
                {
                    await stream.WriteAsync(
                        new VsMessage
                        {
                            SourcePluginUid = "plugin-1",
                            SourceEffect = new VsEffectSelector
                            {
                                Scope = VsScope.Default,
                                Direction = VsDirection.Input,
                                EffectKey = 1
                            }
                        },
                        ctx.CancellationToken);
                    await stream.WriteAsync(
                        new VsMessage
                        {
                            SourcePluginUid = "plugin-2",
                            MessagePayload = new Any { TypeUrl = "type.googleapis.com/test.Payload" }
                        },
                        ctx.CancellationToken);
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.SubscribeMessages(A<VsSubscribeMessagesRequest>._,
                                                      A<ServerCallContext>._))
                .MustHaveHappened(count, times);
                A.CallTo(() => mock.ReceiveMessages(A<VsReceiveMessagesRequest>._,
                                                    A<IServerStreamWriter<VsMessage>>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                var items = new List<PluginMessage>();
                await foreach (var msg in await client.ReceiveMessagesAsync(
                                   "plugin-1",
                                   new[] { new EffectSelector { Scope = FlowScope.Default, Direction = FlowDirection.Input, EffectKey = 1 } },
                                   ct))
                {
                    items.Add(msg);
                }
                return items;
            },
            CheckResponse = items =>
            {
                Assert.That(items, Is.EqualTo(new List<PluginMessage>
                {
                    new PluginMessage
                    {
                        SourcePluginUid = "plugin-1",
                        SourceEffect = new EffectSelector { Scope = FlowScope.Default, Direction = FlowDirection.Input, EffectKey = 1 },
                        MessagePayload = null
                    },
                    new PluginMessage
                    {
                        SourcePluginUid = "plugin-2",
                        SourceEffect = null,
                        MessagePayload = new Any { TypeUrl = "type.googleapis.com/test.Payload" }
                    }
                }));
            },
        }).SetName(nameof(AsyncEngineClient.ReceiveMessagesAsync));

        //
        // ReceiveCaptionsAsync()
        //
        yield return new TestCaseData(new RequestCase<List<CaptionMessage>>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.SubscribeCaptions(
                    new VsSubscribeCaptionsRequest { SessionToken = "test-token" },
                    A<ServerCallContext>._))
                .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

                A.CallTo(() => mock.ReceiveCaptions(
                    new VsReceiveCaptionsRequest
                    {
                        SessionToken = "test-token",
                        SubscriptionToken = "sub-token"
                    },
                    A<IServerStreamWriter<VsCaption>>._,
                    A<ServerCallContext>._))
                .ReturnsLazily(call => StreamResponseAsync<VsCaption>(call, async (stream, ctx) =>
                {
                    await stream.WriteAsync(
                        new VsCaption
                        {
                            DeviceUid = "device-1",
                            Timecode = new Duration
                            {
                                Seconds = 5,
                                Nanos = 500_000_000
                            },
                            Speaker = "Alice",
                            IsPartial = false,
                            Text = "hello"
                        },
                        ctx.CancellationToken);
                    await stream.WriteAsync(
                        new VsCaption
                        {
                            DeviceUid = "device-2",
                            Timecode = new Duration { Seconds = 10 },
                            Speaker = "Bob",
                            IsPartial = true,
                            Text = "world"
                        },
                        ctx.CancellationToken);
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.SubscribeCaptions(A<VsSubscribeCaptionsRequest>._,
                                                      A<ServerCallContext>._))
                .MustHaveHappened(count, times);
                A.CallTo(() => mock.ReceiveCaptions(A<VsReceiveCaptionsRequest>._,
                                                    A<IServerStreamWriter<VsCaption>>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                var items = new List<CaptionMessage>();
                await foreach (var msg in await client.ReceiveCaptionsAsync(ct))
                {
                    items.Add(msg);
                }
                return items;
            },
            CheckResponse = items =>
            {
                Assert.That(items, Is.EqualTo(new List<CaptionMessage>
                {
                    new CaptionMessage
                    {
                        DeviceUid = "device-1",
                        Timecode = TimeSpan.FromTicks(
                            5 * TimeSpan.TicksPerSecond + 500_000_000 / 100L),
                        Speaker = "Alice",
                        IsPartial = false,
                        Text = "hello"
                    },
                    new CaptionMessage
                    {
                        DeviceUid = "device-2",
                        Timecode = TimeSpan.FromTicks(10 * TimeSpan.TicksPerSecond),
                        Speaker = "Bob",
                        IsPartial = true,
                        Text = "world"
                    }
                }));
            },
        }).SetName(nameof(AsyncEngineClient.ReceiveCaptionsAsync));
        //
        // ReceiveEventsAsync()
        //
        yield return new TestCaseData(new RequestCase<List<EventMessage>>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.SubscribeEvents(
                    new VsSubscribeEventsRequest { SessionToken = "test-token" },
                    A<ServerCallContext>._))
                .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

                A.CallTo(() => mock.ReceiveEvents(
                    new VsReceiveEventsRequest
                    {
                        SessionToken = "test-token",
                        SubscriptionToken = "sub-token"
                    },
                    A<IServerStreamWriter<VsEvent>>._,
                    A<ServerCallContext>._))
                .ReturnsLazily(call => StreamResponseAsync<VsEvent>(call, async (stream, ctx) =>
                {
                    await stream.WriteAsync(
                        new VsEvent
                        {
                            Timestamp = new Timestamp { Seconds = 1_700_000_000 },
                            EventCode = VsEventCode.VsEventLicenseStateChanged
                        },
                        ctx.CancellationToken);
                    await stream.WriteAsync(
                        new VsEvent
                        {
                            Timestamp = new Timestamp { Seconds = 1_700_000_001 },
                            EventCode = VsEventCode.VsEventDeviceListChanged
                        },
                        ctx.CancellationToken);
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.SubscribeEvents(A<VsSubscribeEventsRequest>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
                A.CallTo(() => mock.ReceiveEvents(A<VsReceiveEventsRequest>._,
                                                  A<IServerStreamWriter<VsEvent>>._,
                                                  A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                var items = new List<EventMessage>();
                await foreach (var msg in await client.ReceiveEventsAsync(ct))
                {
                    items.Add(msg);
                }
                return items;
            },
            CheckResponse = items =>
            {
                Assert.That(items, Is.EqualTo(new List<EventMessage>
                {
                    new EventMessage
                    {
                        Time = DateTimeOffset.FromUnixTimeSeconds(1_700_000_000).UtcDateTime,
                        Code = EventCode.LicenseStateChanged
                    },
                    new EventMessage
                    {
                        Time = DateTimeOffset.FromUnixTimeSeconds(1_700_000_001).UtcDateTime,
                        Code = EventCode.DeviceListChanged
                    }
                }));
            },
        }).SetName(nameof(AsyncEngineClient.ReceiveEventsAsync));


    }
    #endregion

    #region LongrunCases
    //
    // Test case table for long-running streaming RPC requests.
    //
    private static IEnumerable<TestCaseData> LongrunCases()
    {
        //
        // ReceiveMessagesAsync()
        //
        yield return new TestCaseData(new RequestCase<List<PluginMessage>>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.SubscribeMessages(
                    new VsSubscribeMessagesRequest
                    {
                        SessionToken = "test-token",
                        SourcePluginUid = "plugin-1",
                        SourceEffects = { new VsEffectSelector { Scope = VsScope.Default, Direction = VsDirection.Input, EffectKey = 1 } }
                    },
                    A<ServerCallContext>._))
                .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

                A.CallTo(() => mock.ReceiveMessages(
                    new VsReceiveMessagesRequest
                    {
                        SessionToken = "test-token",
                        SubscriptionToken = "sub-token"
                    },
                    A<IServerStreamWriter<VsMessage>>._,
                    A<ServerCallContext>._))
                .ReturnsLazily(call => StreamResponseAsync<VsMessage>(call, async (stream, ctx) =>
                {
                    await Task.Delay(SmallTimeoutMs);

                    await stream.WriteAsync(
                        new VsMessage
                        {
                            SourcePluginUid = "plugin-1",
                            SourceEffect = new VsEffectSelector
                            {
                                Scope = VsScope.Default,
                                Direction = VsDirection.Input,
                                EffectKey = 1
                            }
                        },
                        ctx.CancellationToken);

                    await Task.Delay(SmallTimeoutMs);

                    await stream.WriteAsync(
                        new VsMessage
                        {
                            SourcePluginUid = "plugin-2",
                            MessagePayload = new Any { TypeUrl = "type.googleapis.com/test.Payload" }
                        },
                        ctx.CancellationToken);

                    await Task.Delay(SmallTimeoutMs);

                    await stream.WriteAsync(
                        new VsMessage
                        {
                            SourcePluginUid = "plugin-3"
                        },
                        ctx.CancellationToken);
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.SubscribeMessages(A<VsSubscribeMessagesRequest>._,
                                                      A<ServerCallContext>._))
                .MustHaveHappened(count, times);
                A.CallTo(() => mock.ReceiveMessages(A<VsReceiveMessagesRequest>._,
                                                    A<IServerStreamWriter<VsMessage>>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                var items = new List<PluginMessage>();
                await foreach (var msg in await client.ReceiveMessagesAsync(
                                   "plugin-1",
                                   new[] { new EffectSelector { Scope = FlowScope.Default, Direction = FlowDirection.Input, EffectKey = 1 } },
                                   ct))
                {
                    items.Add(msg);
                }
                return items;
            },
            CheckResponse = items =>
            {
                Assert.That(items, Is.EqualTo(new List<PluginMessage>
                {
                    new PluginMessage
                    {
                        SourcePluginUid = "plugin-1",
                        SourceEffect = new EffectSelector { Scope = FlowScope.Default, Direction = FlowDirection.Input, EffectKey = 1 },
                        MessagePayload = null
                    },
                    new PluginMessage
                    {
                        SourcePluginUid = "plugin-2",
                        SourceEffect = null,
                        MessagePayload = new Any { TypeUrl = "type.googleapis.com/test.Payload" }
                    },
                    new PluginMessage
                    {
                        SourcePluginUid = "plugin-3",
                        SourceEffect = null,
                        MessagePayload = null
                    }
                }));
            },
        }).SetName(nameof(AsyncEngineClient.ReceiveMessagesAsync));

        //
        // ReceiveCaptionsAsync()
        //
        yield return new TestCaseData(new RequestCase<List<CaptionMessage>>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.SubscribeCaptions(
                    new VsSubscribeCaptionsRequest { SessionToken = "test-token" },
                    A<ServerCallContext>._))
                .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

                A.CallTo(() => mock.ReceiveCaptions(
                    new VsReceiveCaptionsRequest
                    {
                        SessionToken = "test-token",
                        SubscriptionToken = "sub-token"
                    },
                    A<IServerStreamWriter<VsCaption>>._,
                    A<ServerCallContext>._))
                .ReturnsLazily(call => StreamResponseAsync<VsCaption>(call, async (stream, ctx) =>
                {
                    await Task.Delay(SmallTimeoutMs);

                    await stream.WriteAsync(
                        new VsCaption
                        {
                            DeviceUid = "device-1",
                            Timecode = new Duration { Seconds = 5 },
                            Speaker = "Alice",
                            IsPartial = false,
                            Text = "hello"
                        },
                        ctx.CancellationToken);

                    await Task.Delay(SmallTimeoutMs);

                    await stream.WriteAsync(
                        new VsCaption
                        {
                            DeviceUid = "device-2",
                            Timecode = new Duration { Seconds = 10 },
                            Speaker = "Bob",
                            IsPartial = true,
                            Text = "world"
                        },
                        ctx.CancellationToken);

                    await Task.Delay(SmallTimeoutMs);

                    await stream.WriteAsync(
                        new VsCaption
                        {
                            DeviceUid = "device-3",
                            Timecode = new Duration { Seconds = 15 },
                            Speaker = "Carol",
                            IsPartial = false,
                            Text = "done"
                        },
                        ctx.CancellationToken);
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.SubscribeCaptions(A<VsSubscribeCaptionsRequest>._,
                                                      A<ServerCallContext>._))
                .MustHaveHappened(count, times);
                A.CallTo(() => mock.ReceiveCaptions(A<VsReceiveCaptionsRequest>._,
                                                    A<IServerStreamWriter<VsCaption>>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                var items = new List<CaptionMessage>();
                await foreach (var msg in await client.ReceiveCaptionsAsync(ct))
                {
                    items.Add(msg);
                }
                return items;
            },
            CheckResponse = items =>
            {
                Assert.That(items, Is.EqualTo(new List<CaptionMessage>
                {
                    new CaptionMessage
                    {
                        DeviceUid = "device-1",
                        Timecode = TimeSpan.FromTicks(5 * TimeSpan.TicksPerSecond),
                        Speaker = "Alice",
                        IsPartial = false,
                        Text = "hello"
                    },
                    new CaptionMessage
                    {
                        DeviceUid = "device-2",
                        Timecode = TimeSpan.FromTicks(10 * TimeSpan.TicksPerSecond),
                        Speaker = "Bob",
                        IsPartial = true,
                        Text = "world"
                    },
                    new CaptionMessage
                    {
                        DeviceUid = "device-3",
                        Timecode = TimeSpan.FromTicks(15 * TimeSpan.TicksPerSecond),
                        Speaker = "Carol",
                        IsPartial = false,
                        Text = "done"
                    }
                }));
            },
        }).SetName(nameof(AsyncEngineClient.ReceiveCaptionsAsync));
        //
        // ReceiveEventsAsync()
        //
        yield return new TestCaseData(new RequestCase<List<EventMessage>>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.SubscribeEvents(
                    new VsSubscribeEventsRequest { SessionToken = "test-token" },
                    A<ServerCallContext>._))
                .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

                A.CallTo(() => mock.ReceiveEvents(
                    new VsReceiveEventsRequest
                    {
                        SessionToken = "test-token",
                        SubscriptionToken = "sub-token"
                    },
                    A<IServerStreamWriter<VsEvent>>._,
                    A<ServerCallContext>._))
                .ReturnsLazily(call => StreamResponseAsync<VsEvent>(call, async (stream, ctx) =>
                {
                    await Task.Delay(SmallTimeoutMs);

                    await stream.WriteAsync(
                        new VsEvent
                        {
                            Timestamp = new Timestamp { Seconds = 1_700_000_000 },
                            EventCode = VsEventCode.VsEventLicenseStateChanged
                        },
                        ctx.CancellationToken);

                    await Task.Delay(SmallTimeoutMs);

                    await stream.WriteAsync(
                        new VsEvent
                        {
                            Timestamp = new Timestamp { Seconds = 1_700_000_001 },
                            EventCode = VsEventCode.VsEventRunModeChanged
                        },
                        ctx.CancellationToken);

                    await Task.Delay(SmallTimeoutMs);

                    await stream.WriteAsync(
                        new VsEvent
                        {
                            Timestamp = new Timestamp { Seconds = 1_700_000_002 },
                            EventCode = VsEventCode.VsEventDeviceListChanged
                        },
                        ctx.CancellationToken);
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.SubscribeEvents(A<VsSubscribeEventsRequest>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
                A.CallTo(() => mock.ReceiveEvents(A<VsReceiveEventsRequest>._,
                                                  A<IServerStreamWriter<VsEvent>>._,
                                                  A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                var items = new List<EventMessage>();
                await foreach (var msg in await client.ReceiveEventsAsync(ct))
                {
                    items.Add(msg);
                }
                return items;
            },
            CheckResponse = items =>
            {
                Assert.That(items, Is.EqualTo(new List<EventMessage>
                {
                    new EventMessage
                    {
                        Time = DateTimeOffset.FromUnixTimeSeconds(1_700_000_000).UtcDateTime,
                        Code = EventCode.LicenseStateChanged
                    },
                    new EventMessage
                    {
                        Time = DateTimeOffset.FromUnixTimeSeconds(1_700_000_001).UtcDateTime,
                        Code = EventCode.RunModeChanged
                    },
                    new EventMessage
                    {
                        Time = DateTimeOffset.FromUnixTimeSeconds(1_700_000_002).UtcDateTime,
                        Code = EventCode.DeviceListChanged
                    }
                }));
            },
        }).SetName(nameof(AsyncEngineClient.ReceiveEventsAsync));


    }
    #endregion

    #region FailingCases
    //
    // Test case table for failing streaming RPC requests.
    //
    private static IEnumerable<TestCaseData> FailingCases()
    {
        //
        // ReceiveMessagesAsync()
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.SubscribeMessages(A<VsSubscribeMessagesRequest>._,
                                                      A<ServerCallContext>._))
                .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

                A.CallTo(() => mock.ReceiveMessages(A<VsReceiveMessagesRequest>._,
                                                    A<IServerStreamWriter<VsMessage>>._,
                                                    A<ServerCallContext>._))
                .Returns(Task.FromException(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.SubscribeMessages(A<VsSubscribeMessagesRequest>._,
                                                      A<ServerCallContext>._))
                .MustHaveHappened(count, times);
                A.CallTo(() => mock.ReceiveMessages(A<VsReceiveMessagesRequest>._,
                                                    A<IServerStreamWriter<VsMessage>>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                await foreach (var _ in await client.ReceiveMessagesAsync(
                                   "plugin-1",
                                   new[] { new EffectSelector { Scope = FlowScope.Default, Direction = FlowDirection.Input, EffectKey = 1 } },
                                   ct))
                {
                }
                return new object();
            },
        }).SetName(nameof(AsyncEngineClient.ReceiveMessagesAsync));

        //
        // ReceiveCaptionsAsync()
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.SubscribeCaptions(A<VsSubscribeCaptionsRequest>._,
                                                      A<ServerCallContext>._))
                .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

                A.CallTo(() => mock.ReceiveCaptions(A<VsReceiveCaptionsRequest>._,
                                                    A<IServerStreamWriter<VsCaption>>._,
                                                    A<ServerCallContext>._))
                .Returns(Task.FromException(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.SubscribeCaptions(A<VsSubscribeCaptionsRequest>._,
                                                      A<ServerCallContext>._))
                .MustHaveHappened(count, times);
                A.CallTo(() => mock.ReceiveCaptions(A<VsReceiveCaptionsRequest>._,
                                                    A<IServerStreamWriter<VsCaption>>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                await foreach (var _ in await client.ReceiveCaptionsAsync(ct))
                {
                }
                return new object();
            },
        }).SetName(nameof(AsyncEngineClient.ReceiveCaptionsAsync));
        //
        // ReceiveEventsAsync()
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, _, _) =>
            {
                A.CallTo(() => mock.SubscribeEvents(A<VsSubscribeEventsRequest>._,
                                                    A<ServerCallContext>._))
                .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

                A.CallTo(() => mock.ReceiveEvents(A<VsReceiveEventsRequest>._,
                                                  A<IServerStreamWriter<VsEvent>>._,
                                                  A<ServerCallContext>._))
                .Returns(Task.FromException(InternalServerError));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.SubscribeEvents(A<VsSubscribeEventsRequest>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
                A.CallTo(() => mock.ReceiveEvents(A<VsReceiveEventsRequest>._,
                                                  A<IServerStreamWriter<VsEvent>>._,
                                                  A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                await foreach (var _ in await client.ReceiveEventsAsync(ct))
                {
                }
                return new object();
            },
        }).SetName(nameof(AsyncEngineClient.ReceiveEventsAsync));


    }
    #endregion

    #region HangingCases
    //
    // Test case table for hanging streaming RPC requests.
    //
    private static IEnumerable<TestCaseData> HangingCases()
    {
        //
        // ReceiveMessagesAsync()
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.SubscribeMessages(A<VsSubscribeMessagesRequest>._,
                                                      A<ServerCallContext>._))
                .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

                A.CallTo(() => mock.ReceiveMessages(A<VsReceiveMessagesRequest>._,
                                                    A<IServerStreamWriter<VsMessage>>._,
                                                    A<ServerCallContext>._))
                .ReturnsLazily(call => StreamResponseAsync<VsMessage>(call, async (stream, ctx) =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.SubscribeMessages(A<VsSubscribeMessagesRequest>._,
                                                      A<ServerCallContext>._))
                .MustHaveHappened(count, times);
                A.CallTo(() => mock.ReceiveMessages(A<VsReceiveMessagesRequest>._,
                                                    A<IServerStreamWriter<VsMessage>>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                await foreach (var _ in await client.ReceiveMessagesAsync(
                                   "plugin-1",
                                   new[] { new EffectSelector { Scope = FlowScope.Default, Direction = FlowDirection.Input, EffectKey = 1 } },
                                   ct))
                {
                }
                return new object();
            },
        }).SetName(nameof(AsyncEngineClient.ReceiveMessagesAsync));

        //
        // ReceiveCaptionsAsync()
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.SubscribeCaptions(A<VsSubscribeCaptionsRequest>._,
                                                      A<ServerCallContext>._))
                .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

                A.CallTo(() => mock.ReceiveCaptions(A<VsReceiveCaptionsRequest>._,
                                                    A<IServerStreamWriter<VsCaption>>._,
                                                    A<ServerCallContext>._))
                .ReturnsLazily(call => StreamResponseAsync<VsCaption>(call, async (stream, ctx) =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.SubscribeCaptions(A<VsSubscribeCaptionsRequest>._,
                                                      A<ServerCallContext>._))
                .MustHaveHappened(count, times);
                A.CallTo(() => mock.ReceiveCaptions(A<VsReceiveCaptionsRequest>._,
                                                    A<IServerStreamWriter<VsCaption>>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                await foreach (var _ in await client.ReceiveCaptionsAsync(ct))
                {
                }
                return new object();
            },
        }).SetName(nameof(AsyncEngineClient.ReceiveCaptionsAsync));
        //
        // ReceiveEventsAsync()
        //
        yield return new TestCaseData(new RequestCase<object>
        {
            SetupMock = (mock, mockBlocked, mockUnblock) =>
            {
                A.CallTo(() => mock.SubscribeEvents(A<VsSubscribeEventsRequest>._,
                                                    A<ServerCallContext>._))
                .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

                A.CallTo(() => mock.ReceiveEvents(A<VsReceiveEventsRequest>._,
                                                  A<IServerStreamWriter<VsEvent>>._,
                                                  A<ServerCallContext>._))
                .ReturnsLazily(call => StreamResponseAsync<VsEvent>(call, async (stream, ctx) =>
                {
                    mockBlocked.Release();
                    await mockUnblock.WaitAsync(ctx.CancellationToken);
                }));
            },
            CheckMockCalled = (mock, count, times) =>
            {
                A.CallTo(() => mock.SubscribeEvents(A<VsSubscribeEventsRequest>._,
                                                    A<ServerCallContext>._))
                .MustHaveHappened(count, times);
                A.CallTo(() => mock.ReceiveEvents(A<VsReceiveEventsRequest>._,
                                                  A<IServerStreamWriter<VsEvent>>._,
                                                  A<ServerCallContext>._))
                .MustHaveHappened(count, times);
            },
            SendRequest = async (client, ct) =>
            {
                await foreach (var _ in await client.ReceiveEventsAsync(ct))
                {
                }
                return new object();
            },
        }).SetName(nameof(AsyncEngineClient.ReceiveEventsAsync));


    }
    #endregion

    //
    // Ensure that all test case tables are consistent.
    //
    [Test]
    public void TestCaseConsistency()
    {
        var successCases = SuccessCases().ToList();
        var longrunCases = LongrunCases().ToList();
        var failingCases = FailingCases().ToList();
        var hangingCases = HangingCases().ToList();

        var successNames = successCases.Select(tc => tc.TestName).ToList();
        var longrunNames = longrunCases.Select(tc => tc.TestName).ToList();
        var failingNames = failingCases.Select(tc => tc.TestName).ToList();
        var hangingNames = hangingCases.Select(tc => tc.TestName).ToList();

        Assert.That(longrunNames, Is.EqualTo(successNames));
        Assert.That(failingNames, Is.EqualTo(successNames));
        Assert.That(hangingNames, Is.EqualTo(successNames));
    }

    //
    // Streaming RPC request returns few messages and stream ends.
    //
    [TestCaseSource(nameof(SuccessCases))]
    public async Task StreamingRequestSuccess(IRequestCase testCase)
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
    // Streaming RPC request runs few times longer than connection and request timeouts.
    // Ensure that these timeouts don't limit overall stream duration.
    //
    [TestCaseSource(nameof(LongrunCases))]
    public async Task StreamingRequestLongRun(IRequestCase testCase)
    {
        var options = ClientOptions with
        {
            ConnectTimeout = TimeSpan.FromMilliseconds(SmallTimeoutMs),
            RequestTimeout = TimeSpan.FromMilliseconds(SmallTimeoutMs)
        };

        await using (var client = new AsyncEngineClient(options))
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
    // Streaming RPC request enters server, and while server processes it, user cancels it.
    // Client throws OperationCanceledException.
    //
    [TestCaseSource(nameof(HangingCases))]
    public async Task StreamingRequestCancellation(IRequestCase testCase)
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
    // Cancel a hanging ReceiveMessagesAsync stream. Client sends UnsubscribeMessages
    // to release the subscription on the engine.
    //
    [Test]
    public async Task ReceiveMessagesUnsubscribesOnCancel()
    {
        var mockBlocked = new SemaphoreSlim(0);
        var unsubscribed = new SemaphoreSlim(0);

        A.CallTo(() => MockService.SubscribeMessages(A<VsSubscribeMessagesRequest>._,
                                                     A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

        A.CallTo(() => MockService.ReceiveMessages(A<VsReceiveMessagesRequest>._,
                                                   A<IServerStreamWriter<VsMessage>>._,
                                                   A<ServerCallContext>._))
            .ReturnsLazily(call => StreamResponseAsync<VsMessage>(call, async (_, ctx) =>
            {
                mockBlocked.Release();
                try
                {
                    await Task.Delay(Timeout.Infinite, ctx.CancellationToken);
                }
                catch (OperationCanceledException)
                {
                }
            }));

        A.CallTo(() => MockService.UnsubscribeMessages(
                     new VsUnsubscribeMessagesRequest
                     {
                         SessionToken = "test-token",
                         SubscriptionToken = "sub-token"
                     },
                     A<ServerCallContext>._))
            .ReturnsLazily(() =>
            {
                unsubscribed.Release();
                return Task.FromResult(new VsEmpty());
            });

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            using var cts = new CancellationTokenSource();
            var requestTask = Task.Run(async () =>
            {
                await foreach (var _ in await client.ReceiveMessagesAsync(
                                   "plugin-1", Array.Empty<EffectSelector>(), cts.Token))
                {
                }
            });

            await mockBlocked.WaitAsync();
            cts.Cancel();

            Assert.ThrowsAsync<OperationCanceledException>(async () => await requestTask);

            Assert.That(await unsubscribed.WaitAsync(TimeSpan.FromSeconds(5)), Is.True);
        }

        A.CallTo(() => MockService.UnsubscribeMessages(A<VsUnsubscribeMessagesRequest>._,
                                                       A<ServerCallContext>._))
            .MustHaveHappenedOnceExactly();

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustHaveHappened(1, Times.Exactly);
    }

    //
    // Cancel a hanging ReceiveEventsAsync stream. Client sends UnsubscribeEvents
    // to release the subscription on the engine.
    //
    [Test]
    public async Task ReceiveEventsUnsubscribesOnCancel()
    {
        var mockBlocked = new SemaphoreSlim(0);
        var unsubscribed = new SemaphoreSlim(0);

        A.CallTo(() => MockService.SubscribeEvents(A<VsSubscribeEventsRequest>._,
                                                   A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

        A.CallTo(() => MockService.ReceiveEvents(A<VsReceiveEventsRequest>._,
                                                 A<IServerStreamWriter<VsEvent>>._,
                                                 A<ServerCallContext>._))
            .ReturnsLazily(call => StreamResponseAsync<VsEvent>(call, async (_, ctx) =>
            {
                mockBlocked.Release();
                try
                {
                    await Task.Delay(Timeout.Infinite, ctx.CancellationToken);
                }
                catch (OperationCanceledException)
                {
                }
            }));

        A.CallTo(() => MockService.UnsubscribeEvents(
                     new VsUnsubscribeEventsRequest
                     {
                         SessionToken = "test-token",
                         SubscriptionToken = "sub-token"
                     },
                     A<ServerCallContext>._))
            .ReturnsLazily(() =>
            {
                unsubscribed.Release();
                return Task.FromResult(new VsEmpty());
            });

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            using var cts = new CancellationTokenSource();
            var requestTask = Task.Run(async () =>
            {
                await foreach (var _ in await client.ReceiveEventsAsync(cts.Token))
                {
                }
            });

            await mockBlocked.WaitAsync();
            cts.Cancel();

            Assert.ThrowsAsync<OperationCanceledException>(async () => await requestTask);

            Assert.That(await unsubscribed.WaitAsync(TimeSpan.FromSeconds(5)), Is.True);
        }

        A.CallTo(() => MockService.UnsubscribeEvents(A<VsUnsubscribeEventsRequest>._,
                                                     A<ServerCallContext>._))
            .MustHaveHappenedOnceExactly();

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustHaveHappened(1, Times.Exactly);
    }

    //
    // Cancel a hanging ReceiveCaptionsAsync stream. Client sends UnsubscribeCaptions
    // to release the subscription on the engine.
    //
    [Test]
    public async Task ReceiveCaptionsUnsubscribesOnCancel()
    {
        var mockBlocked = new SemaphoreSlim(0);
        var unsubscribed = new SemaphoreSlim(0);

        A.CallTo(() => MockService.SubscribeCaptions(A<VsSubscribeCaptionsRequest>._,
                                                     A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

        A.CallTo(() => MockService.ReceiveCaptions(A<VsReceiveCaptionsRequest>._,
                                                   A<IServerStreamWriter<VsCaption>>._,
                                                   A<ServerCallContext>._))
            .ReturnsLazily(call => StreamResponseAsync<VsCaption>(call, async (_, ctx) =>
            {
                mockBlocked.Release();
                try
                {
                    await Task.Delay(Timeout.Infinite, ctx.CancellationToken);
                }
                catch (OperationCanceledException)
                {
                }
            }));

        A.CallTo(() => MockService.UnsubscribeCaptions(
                     new VsUnsubscribeCaptionsRequest
                     {
                         SessionToken = "test-token",
                         SubscriptionToken = "sub-token"
                     },
                     A<ServerCallContext>._))
            .ReturnsLazily(() =>
            {
                unsubscribed.Release();
                return Task.FromResult(new VsEmpty());
            });

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            using var cts = new CancellationTokenSource();
            var requestTask = Task.Run(async () =>
            {
                await foreach (var _ in await client.ReceiveCaptionsAsync(cts.Token))
                {
                }
            });

            await mockBlocked.WaitAsync();
            cts.Cancel();

            Assert.ThrowsAsync<OperationCanceledException>(async () => await requestTask);

            Assert.That(await unsubscribed.WaitAsync(TimeSpan.FromSeconds(5)), Is.True);
        }

        A.CallTo(() => MockService.UnsubscribeCaptions(A<VsUnsubscribeCaptionsRequest>._,
                                                       A<ServerCallContext>._))
            .MustHaveHappenedOnceExactly();

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustHaveHappened(1, Times.Exactly);
    }

    //
    // ReceiveMessagesAsync stream ends normally. Client still sends
    // UnsubscribeMessages to release the subscription on the engine.
    //
    [Test]
    public async Task ReceiveMessagesUnsubscribesOnCompletion()
    {
        A.CallTo(() => MockService.SubscribeMessages(A<VsSubscribeMessagesRequest>._,
                                                     A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

        A.CallTo(() => MockService.ReceiveMessages(A<VsReceiveMessagesRequest>._,
                                                   A<IServerStreamWriter<VsMessage>>._,
                                                   A<ServerCallContext>._))
            .ReturnsLazily(call => StreamResponseAsync<VsMessage>(call, (_, _) => Task.CompletedTask));

        A.CallTo(() => MockService.UnsubscribeMessages(
                     new VsUnsubscribeMessagesRequest
                     {
                         SessionToken = "test-token",
                         SubscriptionToken = "sub-token"
                     },
                     A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsEmpty()));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            await foreach (var _ in await client.ReceiveMessagesAsync(
                               "plugin-1", Array.Empty<EffectSelector>()))
            {
            }
        }

        A.CallTo(() => MockService.UnsubscribeMessages(A<VsUnsubscribeMessagesRequest>._,
                                                       A<ServerCallContext>._))
            .MustHaveHappenedOnceExactly();

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustHaveHappened(1, Times.Exactly);
    }

    //
    // ReceiveMessagesAsync stream fails on the server. Client still sends
    // UnsubscribeMessages to release the subscription on the engine.
    //
    [Test]
    public async Task ReceiveMessagesUnsubscribesOnError()
    {
        A.CallTo(() => MockService.SubscribeMessages(A<VsSubscribeMessagesRequest>._,
                                                     A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

        A.CallTo(() => MockService.ReceiveMessages(A<VsReceiveMessagesRequest>._,
                                                   A<IServerStreamWriter<VsMessage>>._,
                                                   A<ServerCallContext>._))
            .Returns(Task.FromException(InternalServerError));

        A.CallTo(() => MockService.UnsubscribeMessages(
                     new VsUnsubscribeMessagesRequest
                     {
                         SessionToken = "test-token",
                         SubscriptionToken = "sub-token"
                     },
                     A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsEmpty()));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            Assert.ThrowsAsync<EngineRuntimeException>(async () =>
            {
                await foreach (var _ in await client.ReceiveMessagesAsync(
                                   "plugin-1", Array.Empty<EffectSelector>()))
                {
                }
            });
        }

        A.CallTo(() => MockService.UnsubscribeMessages(A<VsUnsubscribeMessagesRequest>._,
                                                       A<ServerCallContext>._))
            .MustHaveHappenedOnceExactly();

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustHaveHappened(1, Times.Exactly);
    }

    //
    // ReceiveEventsAsync stream ends normally. Client still sends
    // UnsubscribeEvents to release the subscription on the engine.
    //
    [Test]
    public async Task ReceiveEventsUnsubscribesOnCompletion()
    {
        A.CallTo(() => MockService.SubscribeEvents(A<VsSubscribeEventsRequest>._,
                                                   A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

        A.CallTo(() => MockService.ReceiveEvents(A<VsReceiveEventsRequest>._,
                                                 A<IServerStreamWriter<VsEvent>>._,
                                                 A<ServerCallContext>._))
            .ReturnsLazily(call => StreamResponseAsync<VsEvent>(call, (_, _) => Task.CompletedTask));

        A.CallTo(() => MockService.UnsubscribeEvents(
                     new VsUnsubscribeEventsRequest
                     {
                         SessionToken = "test-token",
                         SubscriptionToken = "sub-token"
                     },
                     A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsEmpty()));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            await foreach (var _ in await client.ReceiveEventsAsync())
            {
            }
        }

        A.CallTo(() => MockService.UnsubscribeEvents(A<VsUnsubscribeEventsRequest>._,
                                                     A<ServerCallContext>._))
            .MustHaveHappenedOnceExactly();

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustHaveHappened(1, Times.Exactly);
    }

    //
    // ReceiveEventsAsync stream fails on the server. Client still sends
    // UnsubscribeEvents to release the subscription on the engine.
    //
    [Test]
    public async Task ReceiveEventsUnsubscribesOnError()
    {
        A.CallTo(() => MockService.SubscribeEvents(A<VsSubscribeEventsRequest>._,
                                                   A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

        A.CallTo(() => MockService.ReceiveEvents(A<VsReceiveEventsRequest>._,
                                                 A<IServerStreamWriter<VsEvent>>._,
                                                 A<ServerCallContext>._))
            .Returns(Task.FromException(InternalServerError));

        A.CallTo(() => MockService.UnsubscribeEvents(
                     new VsUnsubscribeEventsRequest
                     {
                         SessionToken = "test-token",
                         SubscriptionToken = "sub-token"
                     },
                     A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsEmpty()));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            Assert.ThrowsAsync<EngineRuntimeException>(async () =>
            {
                await foreach (var _ in await client.ReceiveEventsAsync())
                {
                }
            });
        }

        A.CallTo(() => MockService.UnsubscribeEvents(A<VsUnsubscribeEventsRequest>._,
                                                     A<ServerCallContext>._))
            .MustHaveHappenedOnceExactly();

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustHaveHappened(1, Times.Exactly);
    }

    //
    // ReceiveCaptionsAsync stream ends normally. Client still sends
    // UnsubscribeCaptions to release the subscription on the engine.
    //
    [Test]
    public async Task ReceiveCaptionsUnsubscribesOnCompletion()
    {
        A.CallTo(() => MockService.SubscribeCaptions(A<VsSubscribeCaptionsRequest>._,
                                                     A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

        A.CallTo(() => MockService.ReceiveCaptions(A<VsReceiveCaptionsRequest>._,
                                                   A<IServerStreamWriter<VsCaption>>._,
                                                   A<ServerCallContext>._))
            .ReturnsLazily(call => StreamResponseAsync<VsCaption>(call, (_, _) => Task.CompletedTask));

        A.CallTo(() => MockService.UnsubscribeCaptions(
                     new VsUnsubscribeCaptionsRequest
                     {
                         SessionToken = "test-token",
                         SubscriptionToken = "sub-token"
                     },
                     A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsEmpty()));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            await foreach (var _ in await client.ReceiveCaptionsAsync())
            {
            }
        }

        A.CallTo(() => MockService.UnsubscribeCaptions(A<VsUnsubscribeCaptionsRequest>._,
                                                       A<ServerCallContext>._))
            .MustHaveHappenedOnceExactly();

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustHaveHappened(1, Times.Exactly);
    }

    //
    // ReceiveCaptionsAsync stream fails on the server. Client still sends
    // UnsubscribeCaptions to release the subscription on the engine.
    //
    [Test]
    public async Task ReceiveCaptionsUnsubscribesOnError()
    {
        A.CallTo(() => MockService.SubscribeCaptions(A<VsSubscribeCaptionsRequest>._,
                                                     A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

        A.CallTo(() => MockService.ReceiveCaptions(A<VsReceiveCaptionsRequest>._,
                                                   A<IServerStreamWriter<VsCaption>>._,
                                                   A<ServerCallContext>._))
            .Returns(Task.FromException(InternalServerError));

        A.CallTo(() => MockService.UnsubscribeCaptions(
                     new VsUnsubscribeCaptionsRequest
                     {
                         SessionToken = "test-token",
                         SubscriptionToken = "sub-token"
                     },
                     A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsEmpty()));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            Assert.ThrowsAsync<EngineRuntimeException>(async () =>
            {
                await foreach (var _ in await client.ReceiveCaptionsAsync())
                {
                }
            });
        }

        A.CallTo(() => MockService.UnsubscribeCaptions(A<VsUnsubscribeCaptionsRequest>._,
                                                       A<ServerCallContext>._))
            .MustHaveHappenedOnceExactly();

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustHaveHappened(1, Times.Exactly);
    }

    //
    // Await the task returned by ReceiveMessagesAsync. The subscription is
    // established once the task completes, before the sequence is enumerated.
    //
    [Test]
    public async Task ReceiveMessagesSubscribesWhenTaskAwaited()
    {
        A.CallTo(() => MockService.SubscribeMessages(A<VsSubscribeMessagesRequest>._,
                                                     A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

        A.CallTo(() => MockService.ReceiveMessages(A<VsReceiveMessagesRequest>._,
                                                   A<IServerStreamWriter<VsMessage>>._,
                                                   A<ServerCallContext>._))
            .ReturnsLazily(call => StreamResponseAsync<VsMessage>(call, (_, _) => Task.CompletedTask));

        A.CallTo(() => MockService.UnsubscribeMessages(A<VsUnsubscribeMessagesRequest>._,
                                                       A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsEmpty()));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            var stream = await client.ReceiveMessagesAsync(
                "plugin-1", Array.Empty<EffectSelector>());

            A.CallTo(() => MockService.SubscribeMessages(A<VsSubscribeMessagesRequest>._,
                                                         A<ServerCallContext>._))
                .MustHaveHappenedOnceExactly();

            await foreach (var _ in stream)
            {
            }
        }

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustHaveHappened(1, Times.Exactly);
    }

    //
    // Await the task returned by ReceiveEventsAsync. The subscription is
    // established once the task completes, before the sequence is enumerated.
    //
    [Test]
    public async Task ReceiveEventsSubscribesWhenTaskAwaited()
    {
        A.CallTo(() => MockService.SubscribeEvents(A<VsSubscribeEventsRequest>._,
                                                   A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

        A.CallTo(() => MockService.ReceiveEvents(A<VsReceiveEventsRequest>._,
                                                 A<IServerStreamWriter<VsEvent>>._,
                                                 A<ServerCallContext>._))
            .ReturnsLazily(call => StreamResponseAsync<VsEvent>(call, (_, _) => Task.CompletedTask));

        A.CallTo(() => MockService.UnsubscribeEvents(A<VsUnsubscribeEventsRequest>._,
                                                     A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsEmpty()));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            var stream = await client.ReceiveEventsAsync();

            A.CallTo(() => MockService.SubscribeEvents(A<VsSubscribeEventsRequest>._,
                                                       A<ServerCallContext>._))
                .MustHaveHappenedOnceExactly();

            await foreach (var _ in stream)
            {
            }
        }

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustHaveHappened(1, Times.Exactly);
    }

    //
    // Await the task returned by ReceiveCaptionsAsync. The subscription is
    // established once the task completes, before the sequence is enumerated.
    //
    [Test]
    public async Task ReceiveCaptionsSubscribesWhenTaskAwaited()
    {
        A.CallTo(() => MockService.SubscribeCaptions(A<VsSubscribeCaptionsRequest>._,
                                                     A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

        A.CallTo(() => MockService.ReceiveCaptions(A<VsReceiveCaptionsRequest>._,
                                                   A<IServerStreamWriter<VsCaption>>._,
                                                   A<ServerCallContext>._))
            .ReturnsLazily(call => StreamResponseAsync<VsCaption>(call, (_, _) => Task.CompletedTask));

        A.CallTo(() => MockService.UnsubscribeCaptions(A<VsUnsubscribeCaptionsRequest>._,
                                                       A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsEmpty()));

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            var stream = await client.ReceiveCaptionsAsync();

            A.CallTo(() => MockService.SubscribeCaptions(A<VsSubscribeCaptionsRequest>._,
                                                         A<ServerCallContext>._))
                .MustHaveHappenedOnceExactly();

            await foreach (var _ in stream)
            {
            }
        }

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustHaveHappened(1, Times.Exactly);
    }

    //
    // Dispose a ReceiveMessagesAsync enumerator mid-stream. Client sends
    // UnsubscribeMessages to release the subscription on the engine.
    //
    [Test]
    public async Task ReceiveMessagesUnsubscribesOnDispose()
    {
        var unsubscribed = new SemaphoreSlim(0);

        A.CallTo(() => MockService.SubscribeMessages(A<VsSubscribeMessagesRequest>._,
                                                     A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

        A.CallTo(() => MockService.ReceiveMessages(A<VsReceiveMessagesRequest>._,
                                                   A<IServerStreamWriter<VsMessage>>._,
                                                   A<ServerCallContext>._))
            .ReturnsLazily(call => StreamResponseAsync<VsMessage>(call, async (stream, ctx) =>
            {
                await stream.WriteAsync(new VsMessage { SourcePluginUid = "plugin-1" },
                                        ctx.CancellationToken);
                try
                {
                    await Task.Delay(Timeout.Infinite, ctx.CancellationToken);
                }
                catch (OperationCanceledException)
                {
                }
            }));

        A.CallTo(() => MockService.UnsubscribeMessages(
                     new VsUnsubscribeMessagesRequest
                     {
                         SessionToken = "test-token",
                         SubscriptionToken = "sub-token"
                     },
                     A<ServerCallContext>._))
            .ReturnsLazily(() =>
            {
                unsubscribed.Release();
                return Task.FromResult(new VsEmpty());
            });

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            var enumerator = (await client.ReceiveMessagesAsync(
                "plugin-1", Array.Empty<EffectSelector>())).GetAsyncEnumerator();

            Assert.That(await enumerator.MoveNextAsync(), Is.True);

            await enumerator.DisposeAsync();

            Assert.That(await unsubscribed.WaitAsync(TimeSpan.FromSeconds(5)), Is.True);
        }

        A.CallTo(() => MockService.UnsubscribeMessages(A<VsUnsubscribeMessagesRequest>._,
                                                       A<ServerCallContext>._))
            .MustHaveHappenedOnceExactly();

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustHaveHappened(1, Times.Exactly);
    }

    //
    // Dispose a ReceiveEventsAsync enumerator mid-stream. Client sends
    // UnsubscribeEvents to release the subscription on the engine.
    //
    [Test]
    public async Task ReceiveEventsUnsubscribesOnDispose()
    {
        var unsubscribed = new SemaphoreSlim(0);

        A.CallTo(() => MockService.SubscribeEvents(A<VsSubscribeEventsRequest>._,
                                                   A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

        A.CallTo(() => MockService.ReceiveEvents(A<VsReceiveEventsRequest>._,
                                                 A<IServerStreamWriter<VsEvent>>._,
                                                 A<ServerCallContext>._))
            .ReturnsLazily(call => StreamResponseAsync<VsEvent>(call, async (stream, ctx) =>
            {
                await stream.WriteAsync(new VsEvent(), ctx.CancellationToken);
                try
                {
                    await Task.Delay(Timeout.Infinite, ctx.CancellationToken);
                }
                catch (OperationCanceledException)
                {
                }
            }));

        A.CallTo(() => MockService.UnsubscribeEvents(
                     new VsUnsubscribeEventsRequest
                     {
                         SessionToken = "test-token",
                         SubscriptionToken = "sub-token"
                     },
                     A<ServerCallContext>._))
            .ReturnsLazily(() =>
            {
                unsubscribed.Release();
                return Task.FromResult(new VsEmpty());
            });

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            var enumerator = (await client.ReceiveEventsAsync()).GetAsyncEnumerator();

            Assert.That(await enumerator.MoveNextAsync(), Is.True);

            await enumerator.DisposeAsync();

            Assert.That(await unsubscribed.WaitAsync(TimeSpan.FromSeconds(5)), Is.True);
        }

        A.CallTo(() => MockService.UnsubscribeEvents(A<VsUnsubscribeEventsRequest>._,
                                                     A<ServerCallContext>._))
            .MustHaveHappenedOnceExactly();

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustHaveHappened(1, Times.Exactly);
    }

    //
    // Dispose a ReceiveCaptionsAsync enumerator mid-stream. Client sends
    // UnsubscribeCaptions to release the subscription on the engine.
    //
    [Test]
    public async Task ReceiveCaptionsUnsubscribesOnDispose()
    {
        var unsubscribed = new SemaphoreSlim(0);

        A.CallTo(() => MockService.SubscribeCaptions(A<VsSubscribeCaptionsRequest>._,
                                                     A<ServerCallContext>._))
            .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

        A.CallTo(() => MockService.ReceiveCaptions(A<VsReceiveCaptionsRequest>._,
                                                   A<IServerStreamWriter<VsCaption>>._,
                                                   A<ServerCallContext>._))
            .ReturnsLazily(call => StreamResponseAsync<VsCaption>(call, async (stream, ctx) =>
            {
                await stream.WriteAsync(new VsCaption { DeviceUid = "device-1" },
                                        ctx.CancellationToken);
                try
                {
                    await Task.Delay(Timeout.Infinite, ctx.CancellationToken);
                }
                catch (OperationCanceledException)
                {
                }
            }));

        A.CallTo(() => MockService.UnsubscribeCaptions(
                     new VsUnsubscribeCaptionsRequest
                     {
                         SessionToken = "test-token",
                         SubscriptionToken = "sub-token"
                     },
                     A<ServerCallContext>._))
            .ReturnsLazily(() =>
            {
                unsubscribed.Release();
                return Task.FromResult(new VsEmpty());
            });

        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            var enumerator = (await client.ReceiveCaptionsAsync()).GetAsyncEnumerator();

            Assert.That(await enumerator.MoveNextAsync(), Is.True);

            await enumerator.DisposeAsync();

            Assert.That(await unsubscribed.WaitAsync(TimeSpan.FromSeconds(5)), Is.True);
        }

        A.CallTo(() => MockService.UnsubscribeCaptions(A<VsUnsubscribeCaptionsRequest>._,
                                                       A<ServerCallContext>._))
            .MustHaveHappenedOnceExactly();

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustHaveHappened(1, Times.Exactly);
    }

    //
    // Streaming RPC request fails on server.
    // Client translates gRPC error to EngineRuntimeException.
    //
    [TestCaseSource(nameof(FailingCases))]
    public async Task StreamingRequestServerError(IRequestCase testCase)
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
    public async Task StreamingRequestNetworkError(IRequestCase testCase)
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

    #region StatusMappingCases
    //
    // Test case table for gRPC status → exception mapping through a real streaming client.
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
    // Mock server returns a specific gRPC status on the streaming RPC. Client maps it to the
    // correct exception type, error enum, and RpcStatus. Exercises every TranslateFromRpc
    // branch through a real client on the streaming path.
    //
    [TestCaseSource(nameof(StatusMappingCases))]
    public async Task StreamingRequestStatusMapping(StatusCode status, System.Type expectedType, object expectedError)
    {
        await using (var client = new AsyncEngineClient(ClientOptions))
        {
            await client.ConnectAsync();

            A.CallTo(() => MockService.SubscribeEvents(A<VsSubscribeEventsRequest>._,
                                                        A<ServerCallContext>._))
                .Returns(Task.FromResult(new VsSubscription { SubscriptionToken = "sub-token" }));

            A.CallTo(() => MockService.ReceiveEvents(A<VsReceiveEventsRequest>._,
                                                      A<IServerStreamWriter<VsEvent>>._,
                                                      A<ServerCallContext>._))
                .Returns(Task.FromException(
                    new RpcException(new Status(status, "server error"))));

            var ex = Assert.ThrowsAsync(expectedType, async () =>
            {
                await foreach (var _ in await client.ReceiveEventsAsync())
                {
                }
            });

            var engineEx = (EngineException)ex!;
            Assert.That(engineEx.RpcStatus, Is.EqualTo(status));
            var errorValue = ex!.GetType().GetProperty("Error")!.GetValue(ex);
            Assert.That(errorValue, Is.EqualTo(expectedError));
        }

        OpenSessionCall.MustHaveHappened(1, Times.Exactly);
        CloseSessionCall.MustHaveHappened(1, Times.Exactly);
    }
}
