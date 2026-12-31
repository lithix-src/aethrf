# Root: prove that it is you

With root on, a login alone does everyday work. Whatever only an owner may do waits until you prove with your fingerprint, face or screen
lock that you hold the login, and then works for 15 minutes. So somebody who copies the login of your phone cannot take over the station. For
owners, and for authors of apps. Back to the [README](../README.md).

| Part | State |
| --- | --- |
| Unlocking on the page and over the API, recovery codes, the commands | **Built.** Tested with a browser's made-up fingerprint reader and made-up keys, and never with a real finger |
| A key in the Android app | The station's side is built. The app does not have it yet |
| [One list of your devices](DEVICES.md), to ask one for less or to end a lost one | **Built**, not tried with an app |
| What a phone offers the agent | [Planned](plans/WP24.md) |

It is off until you turn it on. Until then every owner's login has all rights, wherever it is used.

## What needs it

| With the login alone | Only with root |
| --- | --- |
| Watch, scan, listen, go live, ask the local agent, change the schedule, the recipes and the antenna, and **press the emergency stop** | Logins and their rights, agent access, where models are, tool servers, searching the internet, limits, how long records are kept, deleting recordings, remotes, links for people, **ending the emergency stop**, and root itself |

[Every operation](specs/AUTH_MATRIX.md#operations). Agents, brokers, MCP and the local agent never have root, also while you do. The station's own
computer always has it, through its [local socket](specs/CONTRACT.md#transports).

## Turn it on

You need the station's computer once, so that nobody with a copied login can do it before you.

1. For a phone, let it [reach the station](PHONE.md) and sign it in. A fingerprint in a browser works only at an encrypted address with a name. That is
   [Tailscale's](PHONE.md#tailscale), and not an address in numbers. There you can use codes.
2. On the station's computer:

   ```sh
   task root:phone    # a code to scan with the phone that is signed in
   task root:setup    # or a link for the browser of this computer
   ```

   The code works once, for 15 minutes. It opens Settings, **Root**.
3. **Add this browser**, and touch the reader.
4. **Make recovery codes**, and write them down somewhere that is not this phone. They are shown only now.
5. **Turn root on**.

It then holds for every owner's login on every network port. Other phones have to be added too, or need a code each time: **One more device** shows a code
for them.

## Every day

- When something needs root, the page asks, and then goes on with what you were doing.
- While it is unlocked, a line at the top says for how long, with **Lock now**. A reload of the page locks it too.
- On the station's computer, the link of `task ui` is unlocked for 12 hours, and a reload keeps that.
- Settings, **Root** shows which devices can unlock it and who has now, and ends both.
- Each unlock, each change and each 5 wrong attempts in a row are in the [events](specs/CONTRACT.md#events-and-cursors), without an address or a place.

| You see | Do |
| --- | --- |
| No button for the fingerprint | This browser was not added at this address. Use a code, then **Add this browser** |
| “A browser can use a fingerprint only at an encrypted address with a name” | Open the page at Tailscale's address, or go on with codes |
| It asks to wait | There were 5 wrong codes in a row. The wait doubles from 1 second to 15 minutes. Fingerprints, and codes from the station's computer, go on working |
| You used most of your recovery codes | **Make new codes**. The older ones stop working |
| Your phone is lost | From another device: Settings, [**Devices**](DEVICES.md#a-lost-device), **End its access**. That ends its key and root too. Or `task access:revoke -- cli_…` |
| Two keys for one app | It was installed again, or the phone's screen lock was removed. Either destroys the old key on the phone. Remove the older one in Settings, **Root** |
| Everything is lost | `task root:reset` on the station's computer turns root off and forgets every key and code. Then begin again |

`task root:status` shows the state in the terminal. Without Docker the commands are `aetherrf root-setup`, `root-setup --phone`, `root` and
`root-reset`.

## What it does not do

- **Your screen lock opens it too.** Who has your phone and knows its PIN has root. A browser does not say which of the two was used.
- While root is unlocked, a program that controls your browser can use it.
- Who controls the station's computer, or may open its socket, is the owner.
- It does not make the station fit for the open internet. [Do not open its ports there](PHONE.md#not-from-the-internet).

## Over the API

`ROOT_CODE` is what stands behind `root=` in the link of `task root:setup`. Prove root with it, make recovery codes, and turn root on. The token comes
as `AetherRF-Root` beside the login. Keep it in memory and never store it.

<!-- sample, prints "true" -->
```sh
AUTH="Authorization: Bearer $OWNER_SECRET"
TOKEN_ROOT=$(curl -s -X POST -H "$AUTH" "$AETHERRF/v1/root/unlock" -d "{\"way\":\"code\",\"code\":\"$ROOT_CODE\"}" | jq -r .token)
ROOT="AetherRF-Root: $TOKEN_ROOT"
CODES=$(curl -s -X POST -H "$AUTH" -H "$ROOT" "$AETHERRF/v1/admin/root/recovery-codes" -d '{"replace":true}')
curl -s -X POST -H "$AUTH" -H "$ROOT" "$AETHERRF/v1/admin/root" | jq .on
```

From now on the login alone is refused. Nothing was done, so send the same request again once it is unlocked:

<!-- sample, prints "root_needed" -->
```sh
curl -s -X DELETE -H "$AUTH" "$AETHERRF/v1/admin/emergency-stop" | jq -r .code || true
```

### A key of an app

An app makes a P-256 key that needs the fingerprint for each signature, as the [Android
Keystore](https://developer.android.com/privacy-and-security/keystore) does. The station gets the public half. Here `openssl` is the app. It signs the text in
`sign` exactly as it came, with ECDSA and SHA-256:

<!-- sample, prints "My phone" -->
```sh
openssl ecparam -name prime256v1 -genkey -noout -out key.pem
PUBLIC=$(openssl ec -in key.pem -pubout -outform DER 2>/dev/null | base64 | tr -d '\n')
sign() { jq -j .sign <<<"$1" | openssl dgst -sha256 -sign key.pem | base64 | tr -d '\n'; }

ASKED=$(curl -s -X POST -H "$AUTH" "$AETHERRF/v1/root/challenge" -d '{"purpose":"enroll"}')
KEY=$(jq -n --arg id "$(jq -r .challenge_id <<<"$ASKED")" --arg public "$PUBLIC" --arg signature "$(sign "$ASKED")" \
  '{kind: "device_key", name: "My phone", challenge_id: $id, public_key: $public, signature: $signature}' |
  curl -s -X POST -H "$AUTH" -H "$ROOT" "$AETHERRF/v1/admin/root/keys" -d @-)
jq -r .name <<<"$KEY"
```

Then it unlocks root by itself. A question is good once and for a minute:

<!-- sample, prints "until" -->
```sh
curl -s -X POST -H "$AUTH" "$AETHERRF/v1/root/lock"
ASKED=$(curl -s -X POST -H "$AUTH" "$AETHERRF/v1/root/challenge" -d '{"purpose":"unlock"}')
OPEN=$(jq -n --arg id "$(jq -r .challenge_id <<<"$ASKED")" --arg key "$(jq -r .id <<<"$KEY")" --arg signature "$(sign "$ASKED")" \
  '{way: "device_key", challenge_id: $id, key_id: $key, signature: $signature}' |
  curl -s -X POST -H "$AUTH" "$AETHERRF/v1/root/unlock" -d @-)
ROOT="AetherRF-Root: $(jq -r .token <<<"$OPEN")"
jq -c 'del(.token)' <<<"$OPEN"
```

Any kind of login but brokers and agents can have such a key. A phone that may only view and control becomes an owner while it is unlocked.

`GET /v1/admin/root` has the keys, the sessions and how many recovery codes are left, and never a code. `DELETE` on it turns root off:

<!-- sample, prints "false" -->
```sh
curl -s -H "$AUTH" -H "$ROOT" "$AETHERRF/v1/admin/root" | jq -c '[.on, .codes_left, (.keys[] | .name)]'
curl -s -X DELETE -H "$AUTH" -H "$ROOT" "$AETHERRF/v1/admin/root"
curl -s -H "$AUTH" "$AETHERRF/v1/root" | jq .on
```

`DELETE /v1/admin/root/keys/{key_id}` removes one key and ends what keys of that kind have unlocked for its login, `DELETE /v1/admin/root/sessions/{session_id}` ends one session, and
`POST /v1/admin/root/setup-code` makes a code for one more device.

| Answer | Means |
| --- | --- |
| `403 root_needed` | This login may do it once it is unlocked. `403 forbidden` means never |
| `403 forbidden` at `/v1/root/unlock` | The code or signature is wrong, or the code was used or is over. It does not say which |
| `409 invalid_state` there | The question was used, is over or was for something else. Ask for a new one, and sign that |
| `429 too_many_attempts` | Too many wrong codes. Wait |

The contract is in [`api/paths/root.yaml`](../api/paths/root.yaml), the reasons in the [plan](plans/WP24.md#decisions-for-part-1-root).
