// Copyright (c) ViveSound, LLC.
// All rights reserved.

using System;
using NUnit.Framework;

namespace ViveSound.Sdk.Ctl.Tests;

[TestFixture]
public class AsyncClientOptionsTests
{
    [Test]
    public void ExplicitUserName()
    {
        var options = new EngineClientOptions
        {
            UserName = "test-user"
        };

        options.ResolveUserName();

        Assert.That(options.UserName, Is.EqualTo("test-user"));
    }

    [Test]
    public void ResolveUserName()
    {
        var options = new EngineClientOptions();

        options.ResolveUserName();

        Assert.That(options.UserName, Is.Not.Empty);

        if (OperatingSystem.IsWindows())
        {
            Assert.That(options.UserName, Does.Contain(@"\"));
        }
    }
}
