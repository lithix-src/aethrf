# Methods in the scan library

How each task is done well with the station. Back to the [README](../README.md). This page is
written by `task docs:bands` from `internal/library/methods`, the same files that `GET /v1/library` and the
agents' tool `aetherrf_read_library` use. Do not edit it here.
[The scan library](LIBRARY.md) shows how to use it and how to add methods of your own.

## Read messages

| Task | ID | Tried with a radio |
| --- | --- | --- |
| [Read which aircraft are near](methods/messages.md#read-which-aircraft-are-near) | `read-aircraft` | yes |
| [Read which ships are near](methods/messages.md#read-which-ships-are-near) | `read-ships` | no |
| [Read wireless sensors, and which remotes were pressed](methods/messages.md#read-wireless-sensors-and-which-remotes-were-pressed) | `read-sensors` | no |

## Look for signals

| Task | ID | Tried with a radio |
| --- | --- | --- |
| [Survey everything that is on the air, and look closer where it is interesting](methods/signals.md#survey-everything-that-is-on-the-air-and-look-closer-where-it-is-interesting) | `survey-the-air` | no |
| [Look for one kind of signal](methods/signals.md#look-for-one-kind-of-signal) | `look-for-a-kind` | partly |
| [Catch something that comes and goes](methods/signals.md#catch-something-that-comes-and-goes) | `catch-short-bursts` | no |
| [Work out what a signal probably is](methods/signals.md#work-out-what-a-signal-probably-is) | `name-a-signal` | no |
| [Find out what is on a frequency](methods/signals.md#find-out-what-is-on-a-frequency) | `look-at-a-frequency` | partly |
| [Tell television channels and phone towers apart](methods/signals.md#tell-television-channels-and-phone-towers-apart) | `measure-wide-blocks` | no |

## Broadcasts and reception

| Task | ID | Tried with a radio |
| --- | --- | --- |
| [Check that reception works at all](methods/broadcasts.md#check-that-reception-works-at-all) | `check-reception` | partly |
| [List the FM stations that arrive](methods/broadcasts.md#list-the-fm-stations-that-arrive) | `list-fm-stations` | partly |
| [Check whether a broadcast can be heard](methods/broadcasts.md#check-whether-a-broadcast-can-be-heard) | `hear-a-broadcast` | partly |
| [Receive a television channel for a person to watch](methods/broadcasts.md#receive-a-television-channel-for-a-person-to-watch) | `watch-television` | no |
| [Receive the pictures that the space station sends](methods/broadcasts.md#receive-the-pictures-that-the-space-station-sends) | `receive-space-pictures` | no |

## Answer questions, and work well

| Task | ID | Tried with a radio |
| --- | --- | --- |
| [Find out why a signal became weaker](methods/questions.md#find-out-why-a-signal-became-weaker) | `explain-a-drop` | partly |
| [Find out what is new or missing](methods/questions.md#find-out-what-is-new-or-missing) | `find-what-changed` | no |
| [Watch a band until it is known what is usual](methods/questions.md#watch-a-band-until-it-is-known-what-is-usual) | `learn-what-is-usual` | partly |
| [Say what happened at an earlier time](methods/questions.md#say-what-happened-at-an-earlier-time) | `answer-about-the-past` | no |
| [Find out whether the gain is too high or too low](methods/questions.md#find-out-whether-the-gain-is-too-high-or-too-low) | `adjust-the-gain` | partly |
| [Work with few scans and little waiting](methods/questions.md#work-with-few-scans-and-little-waiting) | `spend-few-scans` | no |
| [Find out why something failed](methods/questions.md#find-out-why-something-failed) | `why-something-failed` | no |
