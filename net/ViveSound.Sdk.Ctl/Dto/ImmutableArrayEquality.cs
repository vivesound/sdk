// Copyright (c) ViveSound, LLC.
// All rights reserved.

using System;
using System.Collections.Immutable;
using System.Linq;

namespace ViveSound.Sdk.Ctl.Dto;

internal static class ImmutableArrayEquality
{
    internal static bool SeqEqual<T>(ImmutableArray<T> a, ImmutableArray<T> b) =>
        a.IsDefaultOrEmpty
            ? b.IsDefaultOrEmpty
            : !b.IsDefaultOrEmpty && a.SequenceEqual(b);

    internal static int SeqHash<T>(ImmutableArray<T> a)
    {
        if (a.IsDefaultOrEmpty) return 0;
        var hc = new HashCode();
        foreach (var item in a) hc.Add(item);
        return hc.ToHashCode();
    }
}
