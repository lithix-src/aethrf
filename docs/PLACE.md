# Show where we are

Tell the station where you are, and the map and the local agent say how far away things are and in which direction: the next town,
an airport, a port, an aircraft or a ship. Back to the [README](../README.md).

| | State |
| --- | --- |
| [See yourself and the station on the map](#you-and-the-station), with distance and direction | **Built.** Tested in a browser that behaves like a phone, **not yet** with a real one |
| Share your own place from the map, once or while the page is open | **Built.** Tested in a browser with a made-up location, **not yet** with a real phone |
| Ask the [local agent](DISCUSS.md) “where are we?” or “how far is it to the airport?” | **Built.** Tested with a scripted model, **not yet** with a real one |
| Other people share where they are, from a link that you send them | **Built**, off until it is set up: [See where other people are](PEOPLE.md) |
| [After a move](#did-the-station-come-along), one question: did the station come along? | **Built.** Tested in the same way |
| Roads without the internet | [Not planned yet](plans/WP22.md#parts) |

**Nothing is shared until someone presses a button.** A HackRF cannot tell where it is, and the station never looks it up.

## You and the station

The line above the **Map** says where you are, seen from the station: “You are 2.4 km (1.5 miles) northeast of the station”. Both are
on the map with a line between them, and it keeps up while you move. It is made for a phone first.

1. Open **Map** and press **Show where I am**. Allow the location when the browser asks. The blue dot is you.
2. The first time it asks **Where is the station?** Press **It is here with me** if you stand beside it, or **Point at it on the map**,
   move the map until the cross is right, and press **It is here**. You do this once, for every device.

| | You | The station |
| --- | --- | --- |
| Where it is known | Only in the page that you look at. It is never sent, not even to the station | In the file `station-place.json` beside the journal, which only the station can read |
| How exact | As exact as your device can | As you choose under **How exact**, at first to about 100 m. The page rounds before it sends |
| How long | While the map is open. The next time it is there by itself, on this device | Until someone changes or removes it, or says that [the station moved](REFRESH.md#if-the-station-moves). Then it asks again |
| Who sees it | You | Owners, and logins with [`locate`](#who-may-know-it) |
| How to end it | Click the blue dot, **Stop showing me** | Click the station, **Change it** or **Remove it** |

- The map stays on the two of you until you move it. The button with the pin, **Show both**, goes back.
- Closer than both are exact, it says “within” and gives no direction. Outside of towns the map is empty at this size: it has
  [no streets](MAP.md#what-you-see).
- After **Not now** it does not ask again on this device, and **Where is the station?** waits in the line.
- Seeing yourself tells nobody anything. To let the local agent use where you are, [share it](#share-it).

## Share it

1. Open **Map**, and the tab **Us** beside it. It is there for the owner and for logins that [may know it](#who-may-know-it).
2. Choose **How exact**. The browser rounds before it sends anything, so the station never gets more than you chose.
3. Press **Use my location**, and allow it when the browser asks.

| Button | Does |
| --- | --- |
| **Use my location** | Shares it once. **Update it** does it again |
| **Keep sharing** | Shares again after a move, on every screen, until you press **Stop** or close the page. It pauses while the page is out of sight, because browsers give no location then. The bar on top says that it is on |
| **Point at it on the map** | For a computer that does not know where it is. Move the map until the cross is right, and press **We are here** |
| **Forget it** | Removes it from the station at once |

On a phone the page has to come encrypted, or the browser gives no location. Both [ways in for a phone](PHONE.md) do that, and so
does the station's own computer at `localhost`.

## What you see

- **We are here** on the map. The circle around it says how far off it may be.
- What is near, with distance and direction. A click shows it on the map. **How far is it to** finds others by name.
- For an aircraft or ship that you click, how far away it was when it said where it is.
- **Directions** opens Google Maps with the destination. Google learns the destination and not where the station thinks you are. Its
  app then uses the phone's own location. Nothing is opened before you press it.

Distances are in a straight line. The names are those of the [built-in map](MAP.md), exact to about 1 km. It knows larger towns only,
so a smaller one may be nearer. If something is closer than the two positions are exact, no direction is given.

## Did the station come along?

If you are more than about 10 km from where the station was, the card asks. While you keep sharing, it waits until you have been at one
place for 10 minutes.

| You press | Then |
| --- | --- |
| **Yes, look anew here** | The lists of channels and stations start empty, and the station [looks at everything](REFRESH.md#if-the-station-moves), about 3 minutes |
| **No, it stayed** | Nothing changes, and it does not ask again at this place |

Where you are is not where the station is, so nothing looks anew without a yes. Owners are asked, and logins with `manage` that may scan. Where
the station was is remembered on your own device only, to about 10 km, and **Forget it** or signing out removes it. So a second device may ask too.

## Ask the local agent

“Where are we?”, “which way is it to Dover?”, “what is the nearest airport?”, “which plane is closest to us?” The answer comes from
the station's own map and records, without the internet. If it cannot know, it says why.

- The model gets names, distances and directions, how exact and how old they are, and no coordinates.
- It gets nothing if its [connection](MODELS.md) may leave your network, which only an owner can allow.
- After that, nothing in the same discussion is [searched for on the internet](DISCUSS.md#let-it-search-the-internet), and no answer
  of it can be [kept with a record](INTERPRETATIONS.md), where others would read it. Nor is a [tool of your own](TOOL_SERVERS.md) used there. Start a new discussion for these.

It knows no roads. Use **Directions** for the way there.

## Who may know it

Owners, and logins with the scope `locate`. No [level](specs/AUTH_MATRIX.md#permission-levels) has it, so name it, or tick the box when
you add a login. Agents and systems of agents can be allowed to know where we are, and never to say it: that takes a person.

| | |
| --- | --- |
| Where it is kept | In the file `place.json` beside the journal, which only the station can read. Only the last place, never a track |
| How long | Until someone forgets it, and at most 24 hours after it was shared last |
| What is in the events | That sharing began or ended, and who did it, for logins with `locate` or `audit`. Never where |
| Where it never is | In the log, records, the journal, the [first page's panels](DASHBOARD.md) for others, or on the internet |

## Over the API

<!-- login, sets TOKEN -->
```sh
task access:enroll -- --name family --kind standalone --scopes observe,locate --profiles finder
export AETHERRF=http://127.0.0.1:8437
export TOKEN=...   # the secret that it printed
```

Say where we are, here at the observatory of Greenwich. `accuracy_m` is how far off that may be, with what you rounded away:

<!-- sample, prints "forgotten_at" -->
```sh
AUTH="Authorization: Bearer $TOKEN"
curl -s -X PUT -H "$AUTH" "$AETHERRF/v1/place" \
  -d '{"latitude":51.48,"longitude":0,"accuracy_m":800,"source":"device"}' | jq .
```

What is around us?

<!-- sample, prints "London" -->
```sh
curl -s -H "$AUTH" "$AETHERRF/v1/place/around?limit=1" |
  jq -c '.around[] | [.kind, .name, .distance_m, .direction]'
```

And how far is it to Dover?

<!-- sample, prints "southeast" -->
```sh
curl -s -H "$AUTH" "$AETHERRF/v1/place/around?name=dover" | jq '.around[0]'
```

| Parameter | Default | |
| --- | --- | --- |
| `kind` | All | `station`, if someone said where it is, `towns`, `airports`, `ports`, `contacts`, which are [people who share it](PEOPLE.md), `aircraft` or `ships` |
| `name` | All | A part of the name |
| `limit` | 3 | Of each kind, 1 to 50, the nearest first |
| `hours` | 1 | How far to look back for aircraft and ships, up to 168. `looked` says how many records there were |

`known: false` means that nobody shared it, or that it was forgotten. Forget it:

<!-- sample, prints "false" -->
```sh
curl -s -X DELETE -H "$AUTH" "$AETHERRF/v1/place"
curl -s -H "$AUTH" "$AETHERRF/v1/place" | jq .known
```

### Where the station is

The same login may say it, and read it to work out distance and direction by itself, without sending where it is. Here is the pier of
Brighton:

<!-- sample, prints "set_at" -->
```sh
curl -s -X PUT -H "$AUTH" "$AETHERRF/v1/station/place" \
  -d '{"latitude":50.817,"longitude":-0.137,"accuracy_m":90,"source":"map"}' | jq .
curl -s -H "$AUTH" "$AETHERRF/v1/station/place" | jq .place
```

`known: false` is a normal answer: nobody said it, or the station moved since. It does not get too old. `DELETE` forgets it:

<!-- sample, prints "false" -->
```sh
curl -s -X DELETE -H "$AUTH" "$AETHERRF/v1/station/place"
curl -s -H "$AUTH" "$AETHERRF/v1/station/place" | jq .known
```

## As an agent

`aetherrf_read_surroundings` answers the same for an agent whose login has `locate`. Say distances as “about”, say how old an aircraft's
or ship's position is, and pass on no guess about roads or travel times. Do not put what it says into an interpretation, a search or
another service: it tells where people are.

Why it was built this way: [the plan](plans/WP22.md).
