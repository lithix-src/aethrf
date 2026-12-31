# See where other people are

Send someone a link. They open it on their own phone, read who asks and for how long, and say yes or no. While they share, they are on
the [map](MAP.md) beside [us](PLACE.md), with distance and direction. For the owner of the station. Back to the [README](../README.md).

**A phone number does not say where a phone is.** The station looks up no number, and follows nobody who did not agree. The number only
fills in the message that you send.

| | State |
| --- | --- |
| Adding people, the link, the page that it opens, the map and the [local agent](DISCUSS.md) | **Built.** Tested with a browser that behaves like a phone, and a made-up location |
| `task phone:links` | **Built.** Tested with a stand-in for Tailscale |
| A real phone, its contacts and messages, and Tailscale Funnel | **Not tried yet.** What is written about them comes from their makers' documents |

## Set it up once

A phone that is not at home reaches the station over the internet. So the page for links gets a public address, and nothing else does.

1. Install [Tailscale](PHONE.md#tailscale) on the station's computer and sign in. The people whom you ask need no Tailscale.
2. In the folder of the station:

   ```sh
   task phone:links
   ```

   Tailscale may print a link the first time. Open it and allow [Funnel](https://tailscale.com/docs/features/tailscale-funnel), its way
   in from the internet. The name of the computer is then in a public list of certificates, so give it a name that says nothing about you.

`task phone:links-off` ends it.

## Ask someone

1. Open **Map** on your phone, and the tab **People** below it.
2. Press **Pick from contacts**, or **Add someone** to type a name. A number is optional.

   | Your browser | |
   | --- | --- |
   | Chrome and Samsung Internet on Android, over an encrypted address | Has the button. The phone shows your contacts, and only those you pick reach the station |
   | Safari on the iPhone, and every computer | Cannot open contacts for a page. Type the name, and choose the person later in Messages |

3. Press **Ask**. Say what your name is and for how long: 15 minutes, 1, 4 or 24 hours. Press **Make the link**.
4. **Text it** opens your phone's messages with the text in it, and you press send there. **Share** offers your other apps, and **Copy**
   works everywhere. The station sends no message, and needs no service for it.

The link is shown only this once. **New link** makes another and ends the one before.

## What they see

A page that says who asks, for how long, and who will see it. They choose how exact it is, about 1 km at first, and press **Share my
location** or **No, thanks**. Then it says **Sharing is on**, with a button **Stop sharing**.

- Their phone rounds the place before it leaves.
- It shares only while the page is in sight. With the screen off or another app in front it pauses, and the map says how old the
  last place is.
- The link works for the first phone that agrees. Whoever opens it later, or on another phone, sees that it does not work any more.
- If nobody agrees, it goes stale after 24 hours.

## What ends it

Their **Stop**, the end of the time, your **End** or **Remove**, and a new link. The place is forgotten at once.

## Who learns what

| | |
| --- | --- |
| Who sees where they are | Owners, logins with [`locate`](PLACE.md#who-may-know-it), and the local agent when one of those asks it. Their page says so |
| Who sees numbers, adds people and makes links | Only owners |
| Where it is kept | In `people.json` beside the journal, which only the station can read. Only the last place, never a track |
| What is in the events | That someone was asked, agreed, and that it ended, with an ID that says nothing. For logins with `locate` or `audit` |
| Where it never is | In the log, records or the journal: no name, number, link or place |
| What Tailscale learns | That a phone and your computer talk, and when. It passes the connection on encrypted |

### The public port

The station answers on port 8438 only while a link is in use, and closes it afterwards. There is one page behind it, and what that page
needs. There is no sign-in, no API and no name of the station, and every wrong, used or old link gets the same answer.

Tailscale's own address stays set up in between, so the name of the computer still answers there with an error. `task phone:links-off`
takes that away too. The [rest of the station](PHONE.md#not-from-the-internet) must never get such an address.

## Ask the local agent

“Where is Ana?”, “how far is Ana from us?” It answers if Ana shares it now and you shared [where we are](PLACE.md#share-it). The model
gets the name, distance, direction and age, and neither coordinates nor the number. What holds for [our own
place](PLACE.md#ask-the-local-agent) holds here too: no model that may be on the internet, and no search or [tool of your own](TOOL_SERVERS.md) afterwards.

## Over the API

With the secret of an owner's login, from `task access:enroll -- --name me --kind owner`:

<!-- login, sets OWNER_SECRET -->
```sh
task access:enroll -- --name me --kind owner
export AETHERRF=http://127.0.0.1:8437
export OWNER_SECRET=...   # the secret that it printed
```

Add someone, and make a link for an hour. It prints the start of the address:

<!-- sample, prints "/share#atl" -->
```sh
AUTH="Authorization: Bearer $OWNER_SECRET"
ID=$(curl -s -X POST -H "$AUTH" "$AETHERRF/v1/admin/people" -d '{"name":"Ana","number":"+1 555 0100"}' | jq -r .id)
curl -s -X POST -H "$AUTH" "$AETHERRF/v1/admin/people/$ID/link" -d '{"from":"Sam","minutes":60}' | jq -r '.url[:60]'
```

Who shares now? `door` is `open` while a link is in use, `closed` if none is, and `none` without an address for links:

<!-- sample, prints "asked" -->
```sh
curl -s -H "$AUTH" "$AETHERRF/v1/people" | jq -c '.door, (.people[] | [.name, .state, .ends_at, .place])'
```

End the link, and remove them with everything about them:

<!-- sample, prints "[]" -->
```sh
curl -s -X DELETE -H "$AUTH" "$AETHERRF/v1/admin/people/$ID/link"
curl -s -X DELETE -H "$AUTH" "$AETHERRF/v1/admin/people/$ID"
curl -s -H "$AUTH" "$AETHERRF/v1/people" | jq -c .people
```

`GET /v1/place/around?kind=contacts` has those who share, with distance and direction from us. What the page behind a link asks is in
[`api/guest.yaml`](../api/guest.yaml).

## As an agent

`aetherrf_read_surroundings` with `kind: contacts` says how far away someone is who shares it, for a login with `locate`. No agent can
add people, see numbers or make links. Do not pass on where someone is to anybody else, and say how old it is.

## Without Tailscale

Anything that encrypts and passes requests on unchanged can stand in front of the port. Set both, and lead the address to `guest_listen` and
to nothing else of the station:

```yaml
network:
  guest_listen: 127.0.0.1:8438
  guest_address: https://my-pc.example.net:8443
```

## When it does not work

| You see | Do |
| --- | --- |
| No button **Ask** | The station has no address for links yet: `task phone:links` |
| The link opens an error of Tailscale | No link is in use any more, or the computer sleeps. Make a new one |
| “This link does not work any more” | It was used on another phone, ended, or is old. Make a new one |
| “Your browser did not allow it” | They allow the location for the page in the browser's settings and press the button again |
| Their place gets old | Their screen is off or another app is in front. They open the page again |

Why it was built this way: [the plan](plans/WP22.md#part-2-other-peoples-phones).
