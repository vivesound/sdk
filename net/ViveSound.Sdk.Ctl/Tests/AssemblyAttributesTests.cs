// Copyright (c) ViveSound, LLC.
// All rights reserved.

using System.Reflection;
using NUnit.Framework;

namespace ViveSound.Sdk.Ctl.Tests;

[TestFixture]
public class AssemblyAttributesTests
{
    private static Assembly Assembly => typeof(AsyncEngineClient).Assembly;

    // Assembly short name matches csproj AssemblyTitle.
    [Test]
    public void AssemblyName()
    {
        Assert.That(Assembly.GetName().Name, Is.EqualTo("ViveSound.Sdk.Ctl"));
    }

    // Metadata attributes match values set in csproj.
    [Test]
    public void Metadata()
    {
        Assert.That(Assembly.GetCustomAttribute<AssemblyCompanyAttribute>()?.Company,
            Is.EqualTo("ViveSound, LLC"));
        Assert.That(Assembly.GetCustomAttribute<AssemblyProductAttribute>()?.Product,
            Is.EqualTo("ViveSound SDK"));
        Assert.That(Assembly.GetCustomAttribute<AssemblyTitleAttribute>()?.Title,
            Is.EqualTo("ViveSound.Sdk.Ctl"));
    }

    // Version attribute has semver format with non-negative components.
    [Test]
    public void Version()
    {
        var attr = Assembly.GetCustomAttribute<AssemblyInformationalVersionAttribute>();
        var version = attr?.InformationalVersion?.Split('+')[0].Trim();
        Assert.That(version, Does.Match(@"^\d+\.\d+\.\d+$"));

        var parts = version!.Split('.');
        foreach (var part in parts)
        {
            Assert.That(int.Parse(part), Is.GreaterThanOrEqualTo(0));
        }
    }
}
