// Copyright (c) ViveSound, LLC.
// All rights reserved.

using System;
using System.Threading;

namespace ViveSound.Sdk.Ctl;

/// <summary>
/// Configures an <see cref="AsyncEngineClient"/>. Every field is optional and
/// falls back to the default documented on it.
/// </summary>
public sealed record EngineClientOptions
{
    /// <summary>
    /// Selects how connecting behaves when <see cref="UserName"/> is not the
    /// currently active OS user.
    /// </summary>
    public enum ConnectMode
    {
        /// <summary>
        /// Block connecting until the requested user becomes the active user.
        /// This is the default.
        /// </summary>
        WaitUser,

        /// <summary>
        /// Fail connecting immediately when the requested user is not the active
        /// user.
        /// </summary>
        FailFast
    }

    /// <summary>
    /// gRPC address of the engine, e.g. <c>http://127.0.0.1:52731</c>. When
    /// <c>null</c> (the default), the engine is auto-detected via
    /// <see cref="EngineDiscovery.GetDefaultEngine"/>.
    /// </summary>
    public Uri? Address { get; set; }

    /// <summary>
    /// Behavior when <see cref="UserName"/> is not the active OS user. Defaults
    /// to <see cref="ConnectMode.WaitUser"/>.
    /// </summary>
    public ConnectMode Mode { get; set; } = ConnectMode.WaitUser;

    /// <summary>
    /// OS user the session is opened for. When <c>null</c> or empty (the
    /// default), the current process user is used.
    /// </summary>
    public string? UserName { get; set; }

    /// <summary>
    /// Bounds establishing the connection and opening the session. Defaults to
    /// <see cref="Timeout.InfiniteTimeSpan"/>; any value less than or equal to
    /// zero waits indefinitely.
    /// </summary>
    public TimeSpan ConnectTimeout { get; set; } = Timeout.InfiniteTimeSpan;

    /// <summary>
    /// Bounds a single request to the engine. Defaults to one minute; any value
    /// less than or equal to zero waits indefinitely.
    /// </summary>
    public TimeSpan RequestTimeout { get; set; } = TimeSpan.FromMinutes(1);

    /// <summary>
    /// Bounds disconnecting the client and closing its session. Defaults to ten
    /// seconds; any value less than or equal to zero waits indefinitely.
    /// </summary>
    public TimeSpan DisconnectTimeout { get; set; } = TimeSpan.FromSeconds(10);

    internal void ResolveUserName()
    {
        if (!string.IsNullOrEmpty(UserName))
            return;

        if (OperatingSystem.IsWindows() && !string.IsNullOrEmpty(Environment.UserDomainName))
        {
            UserName = $@"{Environment.UserDomainName}\{Environment.UserName}";
        }
        else
        {
            UserName = Environment.UserName;
        }
    }
}
