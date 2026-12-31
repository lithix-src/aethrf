# Your devices

Every phone, browser and receiver of yours that has a login, in one list: what it may do, what it says about itself and when it last reported. There you
ask one to report less, or end one that is lost. For owners, and for authors of apps. Back to the [README](../README.md).

| Part | State |
| --- | --- |
| The list, asking for less, and ending one, on the page and over the API | **Built** |
| The station's own page as a device: it says what it does while it takes part, and does what it is asked | **Built.** Tested in a browser with a made-up location |
| An app that does the same | The station's side is built. The Android app does not do it yet |
| [Asking a phone for a new look, and finding one](PHONE_REQUESTS.md) | Built in the station and on the page. The Android app does not do it yet |

## Connect a phone

For the Android app, from version 0.5.0 on. As an owner:

1. Choose **Connect a phone** in the menu. If it says that no phone reaches the station yet, [turn on a way in](PHONE.md) first.
2. Give the phone a name, choose what it may do, and press **Make a code**.
3. Scan the code inside the app, not with the phone's camera, or copy the link and paste it there. It works once, for 15 minutes. The page says when the phone is connected.

A phone that shall only open this page in its browser needs no app: [sign it in](PHONE.md#every-day). A receiver or program gets its code on the
[map](MESH.md#add-a-device).

## The list

Open **Settings**, **Devices**. It has the logins of owners, and every other one that can report, can unlock [root](ROOT.md) or said something about itself.
Agents, and programs that only read, stay under **Access & agents**.

| You see | It means |
| --- | --- |
| Reports only | It can say what it finds, and read nothing |
| Everyday | It can do more, as its login allows, but nothing that is for owners only |
| Owner | That too. With root on, only after it is unlocked |
| Used, Reported | When its login was last used, and when it last [reported](MESH.md). “Not since the station started” does not mean never |
| Is, Now | What it says it is, and whether it reports, is paused or goes slower |
| Wi-Fi on, Bluetooth cannot look now | What it can find. **Off** is turned off. **Cannot look now** is on, and the phone does not allow it just then. That is never “nothing found” |
| It has 2 keys for root | Its app was installed again, or its screen lock was removed. Remove the older key under **Root** |

The station knows no number and no model of a device, only the name that you gave its login. Looking at the list changes nothing.

## Ask it for less

Open **Ask it for less** at the device. You can let it report nothing, report less often, or leave out one thing, such as Wi-Fi or its place.

- It is a request. The device learns it with its next check, and until then the list says “It does not know yet”. A device that is off never learns it. The station
  does not refuse what comes meanwhile. To be certain, [end its access](#a-lost-device).
- You can only ask for less. Nobody can turn something on from here that its person turned off, or that it never offered.
- The device says that it was asked. Once you take the request back, it does again what its own person chose.
- A device that said nothing about itself cannot be asked.

## A lost device

1. Open the page on any other device of yours. If root is on, unlock it.
2. **Settings**, **Devices**, **End its access**, and confirm.

At once its login ends, with its key for root, its open root, everything that it reported and what was asked of it. The other devices stay. It comes back only
with a new code. On the station's computer, `task access:list` and `task access:revoke -- cli_…` do the same.

This does not erase the phone. Its maker's own search can do that.

## Over the API

`GET /v1/admin/device-logins` is the list. It needs an owner, or a login with `audit`. Here a device joins, says what it is, and is then asked for less:

<!-- sample, prints "garden" -->
```sh
OWNER="Authorization: Bearer $OWNER_SECRET"
MADE=$(curl -s -X POST -H "$OWNER" "$AETHERRF/v1/admin/clients" \
  -d '{"name":"garden","kind":"standalone","scopes":["report"],"profiles":[]}')
DEVICE="Authorization: Bearer $(jq -r .secret <<<"$MADE")"
ID=$(jq -r .id <<<"$MADE")
say() { curl -s -X PUT -H "$DEVICE" "$AETHERRF/v1/me/device" -d '{"kind":"app","version":"1.2.0","pace_seconds":300,
  "senses":[{"sense":"wifi","state":"on"},{"sense":"bluetooth","state":"cannot"}]}'; }
say
curl -s -H "$OWNER" "$AETHERRF/v1/admin/device-logins" | jq -c '.devices[] | [.name, .may, .said.version]'
```

To ask, send everything that you want of it. This replaces what was asked before, and needs an owner or a login with `manage`:

<!-- sample, prints "wifi" -->
```sh
curl -s -X PUT -H "$OWNER" "$AETHERRF/v1/admin/device-logins/$ID/asked" -d '{"paused":false,"pace_seconds":1800,"off":["wifi"]}' | jq -c .asked
say
```

It knows the change once `said_at` is later than `asked_at`. An empty request takes everything back, and the last line ends the device:

<!-- sample, prints "revoked" -->
```sh
curl -s -X PUT -H "$OWNER" "$AETHERRF/v1/admin/device-logins/$ID/asked" -d '{"paused":false,"off":[]}' | jq -c .asked
curl -s -X POST -H "$OWNER" "$AETHERRF/v1/admin/clients/$ID/revoke" | jq .
```

### What an app has to do

Send `PUT /v1/me/device` when it starts, when something about it changes, and with each of its usual checks, also while it is paused. It counts against no
limit of reports beyond the usual 60 a minute.

| Field | Send |
| --- | --- |
| `kind`, `version` | `app`, and its version in numbers with dots |
| `pace_seconds`, `paused` | What it does now, after it did what it was asked |
| `senses` | One of `connection`, `cellular`, `wifi`, `bluetooth`, `signal` and `place` for each that it has, with `on`, `off` or `cannot`. Never more about the phone |

| The answer has | Then |
| --- | --- |
| `paused: true` | Report nothing, and go on sending this |
| `pace_seconds` | Report at most this often. If its own pace is slower, keep that |
| `off` | Do not use these, and leave them out of reports. For `place`, report without one, or nothing |
| None of these | Do what its own person chose |

Send it once more after a change, so that the owner sees the new state. Show the person at the phone that an owner asked for it. `403 forbidden` means that this login cannot
report, and `401` that its access was ended: stop, and say so.

| Question | Answer |
| --- | --- |
| Which logins can use the call? | Every login with `report`, also one that can only report, and an owner's |
| The person changes something after the station asked. What counts? | Whichever is less, for each thing by itself. What the person turned off stays off, and what the station asked for holds until an owner takes it back. Then the person's choice counts again, as it is by then. So keep the two apart, and never write the station's request over the person's setting |
| Which paces are there? | Any from 1 second to a day. An app with fixed ones, such as 2, 5 and 15 minutes, sends the one in use, and if asked for a slower one leaves out reports |
| A version such as 0.5.0-beta.1? | Send its numbers, `0.5.0` |
| A sense that stops for now, such as Bluetooth with the screen off? | `cannot`, with the next usual check |
| Reports from before a pause? | Keep them and send them after it, if they are less than 24 hours old then |
| Something that the app shows only on the phone, such as the magnetic field? | Leave it out. The station refuses a sense that it does not know, and learns nothing of one that never reaches it |
| Which name counts? | The login's, which the owner gave and can end. Offer it as the name of the source when joining, if the login may read it from `GET /v1/me` |

An app can also [offer to look again, to ask its person, and to be found](PHONE_REQUESTS.md#what-an-app-has-to-do).

Each change of what is asked of a device is an [event](specs/CONTRACT.md#events-and-cursors), `client.asked`. The contract is in
[`api/paths/device_logins.yaml`](../api/paths/device_logins.yaml), the reasons in the [plan](plans/WP24.md#decisions-for-part-2-the-devices).
