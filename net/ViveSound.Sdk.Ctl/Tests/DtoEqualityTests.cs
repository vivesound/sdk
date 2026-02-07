// Copyright (c) ViveSound, LLC.
// All rights reserved.

using NUnit.Framework;
using System.Collections.Generic;
using System.Collections.Immutable;
using ViveSound.Sdk.Ctl.Dto;

namespace ViveSound.Sdk.Ctl.Tests;

[TestFixture]
public class DtoEqualityTests
{
    //
    // GainEffect
    //

    private static IEnumerable<TestCaseData> GainEffectCases()
    {
        yield return new TestCaseData(
            true,
            new GainEffect { ChannelGains = ImmutableArray.Create(1.0, 0.5) },
            new GainEffect { ChannelGains = ImmutableArray.Create(1.0, 0.5) });

        yield return new TestCaseData(
            false,
            new GainEffect { ChannelGains = ImmutableArray.Create(1.0, 0.5) },
            new GainEffect { ChannelGains = ImmutableArray.Create(1.0, 0.6) });

        yield return new TestCaseData(
            true,
            new GainEffect { ChannelGains = ImmutableArray<double>.Empty },
            new GainEffect { ChannelGains = ImmutableArray<double>.Empty });

        yield return new TestCaseData(
            false,
            new GainEffect { ChannelGains = ImmutableArray.Create(1.0) },
            null);
    }

    [TestCaseSource(nameof(GainEffectCases))]
    public void GainEffect(bool expectEqual, GainEffect a, GainEffect b)
    {
        if (expectEqual)
        {
            Assert.That(a.Equals(b), Is.True);
            Assert.That(a == b, Is.True);
            Assert.That(a != b, Is.False);

            if (a != null && b != null)
            {
                Assert.That(a.GetHashCode(), Is.EqualTo(b.GetHashCode()));
            }
        }
        else
        {
            Assert.That(a.Equals(b), Is.False);
            Assert.That(a == b, Is.False);
            Assert.That(a != b, Is.True);

            if (a != null && b != null)
            {
                Assert.That(a.GetHashCode(), Is.Not.EqualTo(b.GetHashCode()));
            }
        }
    }

    //
    // EqualizerEffect
    //

    private static IEnumerable<TestCaseData> EqualizerEffectCases()
    {
        yield return new TestCaseData(
            true,
            new EqualizerEffect
            {
                BandFrequencies = ImmutableArray.Create(100.0, 1000.0),
                BandGains = ImmutableArray.Create(1.0, -1.0)
            },
            new EqualizerEffect
            {
                BandFrequencies = ImmutableArray.Create(100.0, 1000.0),
                BandGains = ImmutableArray.Create(1.0, -1.0)
            });

        yield return new TestCaseData(
            false,
            new EqualizerEffect
            {
                BandFrequencies = ImmutableArray.Create(100.0, 1000.0),
                BandGains = ImmutableArray.Create(1.0, -1.0)
            },
            new EqualizerEffect
            {
                BandFrequencies = ImmutableArray.Create(200.0, 1000.0),
                BandGains = ImmutableArray.Create(1.0, -1.0)
            });

        yield return new TestCaseData(
            false,
            new EqualizerEffect
            {
                BandFrequencies = ImmutableArray.Create(100.0, 1000.0),
                BandGains = ImmutableArray.Create(1.0, -1.0)
            },
            new EqualizerEffect
            {
                BandFrequencies = ImmutableArray.Create(100.0, 1000.0),
                BandGains = ImmutableArray.Create(1.0, -2.0)
            });

        yield return new TestCaseData(
            false,
            new EqualizerEffect
            {
                BandFrequencies = ImmutableArray.Create(100.0),
                BandGains = ImmutableArray.Create(1.0)
            },
            null);
    }

    [TestCaseSource(nameof(EqualizerEffectCases))]
    public void EqualizerEffect(bool expectEqual, EqualizerEffect a, EqualizerEffect b)
    {
        if (expectEqual)
        {
            Assert.That(a.Equals(b), Is.True);
            Assert.That(a == b, Is.True);
            Assert.That(a != b, Is.False);

            if (a != null && b != null)
            {
                Assert.That(a.GetHashCode(), Is.EqualTo(b.GetHashCode()));
            }
        }
        else
        {
            Assert.That(a.Equals(b), Is.False);
            Assert.That(a == b, Is.False);
            Assert.That(a != b, Is.True);

            if (a != null && b != null)
            {
                Assert.That(a.GetHashCode(), Is.Not.EqualTo(b.GetHashCode()));
            }
        }
    }

    //
    // FlowConfig
    //

    private static IEnumerable<TestCaseData> FlowConfigCases()
    {
        yield return new TestCaseData(
            true,
            new FlowConfig(),
            new FlowConfig());

        yield return new TestCaseData(
            true,
            new FlowConfig
            {
                Route = new Route
                {
                    DeviceUid = "uid-1"
                },
                EffectChain = ImmutableArray.Create(
                    new EffectConfig
                    {
                        EffectKey = 1,
                        Gain = new GainEffect
                        {
                            ChannelGains = ImmutableArray.Create(0.9)
                        }
                    })
            },
            new FlowConfig
            {
                Route = new Route
                {
                    DeviceUid = "uid-1"
                },
                EffectChain = ImmutableArray.Create(
                    new EffectConfig
                    {
                        EffectKey = 1,
                        Gain = new GainEffect
                        {
                            ChannelGains = ImmutableArray.Create(0.9)
                        }
                    })
            });

        yield return new TestCaseData(
            false,
            new FlowConfig
            {
                Route = new Route { DeviceUid = "uid-1" }
            },
            new FlowConfig
            {
                Route = new Route { DeviceUid = "uid-2" }
            });

        yield return new TestCaseData(
            false,
            new FlowConfig
            {
                EffectChain = ImmutableArray.Create(new EffectConfig { EffectKey = 1 })
            },
            new FlowConfig
            {
                EffectChain = ImmutableArray.Create(new EffectConfig { EffectKey = 2 })
            });

        yield return new TestCaseData(
            false,
            new FlowConfig(),
            null);
    }

    [TestCaseSource(nameof(FlowConfigCases))]
    public void FlowConfig(bool expectEqual, FlowConfig a, FlowConfig b)
    {
        if (expectEqual)
        {
            Assert.That(a.Equals(b), Is.True);
            Assert.That(a == b, Is.True);
            Assert.That(a != b, Is.False);

            if (a != null && b != null)
            {
                Assert.That(a.GetHashCode(), Is.EqualTo(b.GetHashCode()));
            }
        }
        else
        {
            Assert.That(a.Equals(b), Is.False);
            Assert.That(a == b, Is.False);
            Assert.That(a != b, Is.True);

            if (a != null && b != null)
            {
                Assert.That(a.GetHashCode(), Is.Not.EqualTo(b.GetHashCode()));
            }
        }
    }
}
