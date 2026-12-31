# Use the station from a phone

The [web page](UI.md) fits every screen, and a phone can do all that a computer can: watch, go live, scan, listen, read
records, change settings, [show where you are](PLACE.md), [take part as a source](MESH.md), [talk with the station](VOICE.md), and press the emergency stop. For the owner of the station. Back to the [README](../README.md).

No other device can reach a station until you open a way in. There are two. Each works without the other, and both are off at first.

| Way in | Use it for | Turn it on |
| --- | --- | --- |
| [An address in front](#tailscale), such as Tailscale's | At home and away. No warning in the browser, and nothing to change in the router or the firewall | `task phone:tailscale` |
| [A direct port](#home-wi-fi-or-a-vpn-of-your-router) | Home Wi-Fi, a VPN of your router, or any private network that leads to the computer | `task phone:direct` |

Both ask for a login, and both encrypt it on the way. Neither is for the [internet](#not-from-the-internet).

| | State |
| --- | --- |
| The page on phones and tablets, the encrypted port, its certificate, the code to scan | **Built.** Tested on Linux with a browser that behaves like a phone |
| The commands on this page | **Built.** Tested with stand-ins for Tailscale and Windows |
| [Talking with the station](VOICE.md#on-a-phone) from the phone. Tailscale is the safest choice for it, because every browser knows its certificate | **Built.** Tested over the encrypted port, with a browser that behaves like a phone |
| A real phone over Tailscale, with the station on Rancher Desktop on Windows | **Works**, as the owner reported on 2026-12-30, and speaking to the station from it on 2026-12-31 |
| Home Wi-Fi with a real phone, and a router's VPN | **Not tried yet.** The steps for them come from their makers' documents |

## Tailscale

Tailscale is a program for the computer and the phone that joins them into a private network, wherever they are. It needs an account there.

1. Install [Tailscale](https://tailscale.com/download) on the station's computer and on the phone, and sign in on both with the
   same account. On Windows, install it in Windows and not in WSL.
2. In WSL or on Linux, in the folder of the station:

   ```sh
   task phone:tailscale
   ```

   The first time, Tailscale may print a link. Open it and allow HTTPS. Tailscale then writes the name of the computer into a
   [public list of certificates](https://tailscale.com/docs/how-to/set-up-https-certificates), so give it a name that says nothing about you.
3. Scan the code that it prints with the phone's camera. The page opens, signed in.

The command tells Tailscale to pass your devices on to port 8437, which only this computer reaches
([Tailscale Serve](https://tailscale.com/docs/features/tailscale-serve)), and notes the address in `.env`. It stays on after a restart.

- If Tailscale already serves another program, the command says so and changes nothing. Then choose another port: `task phone:tailscale -- 10443`.
- Everyone in your Tailscale network can open the sign-in page. Its access rules can limit that further.
- If you do not want the name in a public list, use the direct port with the computer's Tailscale address:
  `task phone:direct -- 192.168.1.20 100.101.102.103`, with your own numbers.

## Home Wi-Fi, or a VPN of your router

The station opens port 8443, which is always encrypted.

1. In the folder of the station:

   ```sh
   task phone:direct
   ```

   It finds the address of the computer in your home network. To name it yourself, or to give several:
   `task phone:direct -- 192.168.1.20 my-pc.lan`.
2. [Let the firewall admit it](#the-firewall). The command prints the line for that.
3. Scan the code that it prints with the phone's camera.
4. The browser warns, because the station made its certificate itself. Open the details of the certificate there, and **compare its
   SHA-256 fingerprint** with the one in the terminal. Go on only if both are the same. Settings, **Phone** shows it again.

Then:

- **Keep the address.** Routers change addresses. Reserve this one for the computer in the router's settings, mostly under DHCP.
  If it did change, run the command again. The certificate is then made anew, and the browser warns once more.
- **With the VPN of your router**, connect the phone to it and open the same address. Nothing changes at the station. If the VPN gives
  the phone an address of another range than your home network, add that range to the firewall's rule.
- **A guest Wi-Fi** usually cannot reach the computer.

### The firewall

**Windows.** Open PowerShell as administrator. This admits your home network only, and only while Windows calls it a private network:

```powershell
New-NetFirewallRule -DisplayName AetherRF -Direction Inbound -Protocol TCP -LocalPort 8443 -Action Allow -Profile Private -RemoteAddress LocalSubnet
```

For a VPN of the router, name its range too, for example `-RemoteAddress LocalSubnet,10.8.0.0/24`. The router shows the range.
To remove the rule: `Remove-NetFirewallRule -DisplayName AetherRF`.

**Rancher Desktop** passes a port on to other devices only with its [Privileged
Service](https://docs.rancherdesktop.io/getting-started/installation), which is there if it was installed for all users. Without it, only
the computer itself reaches the port. Then use Tailscale, or install Rancher Desktop again for all users.

**Linux.** Docker opens the ports that it publishes by itself, also with `ufw`. Without Docker, admit your network:
`sudo ufw allow from 192.168.1.0/24 to any port 8443 proto tcp`.

## Every day

| You want to | Do |
| --- | --- |
| Sign in one more phone or tablet | `task phone:link`. If both ways are on, name one: `task phone:link -- https://192.168.1.20:8443` |
| Connect the [Android app](DEVICES.md#connect-a-phone) | **Connect a phone** in the menu, and scan the code with the app. For an app before 0.5.0: `task phone:app`, over [Tailscale](#tailscale) only |
| Let a copied login do less: ask for your fingerprint | [Turn on root](ROOT.md#turn-it-on) |
| Open it like an app | Choose **Add to Home screen** in the phone's browser |
| See what is on | Settings, **Phone** |
| End the access of a phone, for example a lost one | Settings, [**Devices**](DEVICES.md#a-lost-device): **End its access** at `phone-…`. The others stay |
| Turn one way off | `task phone:tailscale-off` or `task phone:direct-off` |
| Let other people share where they are | [See where other people are](PEOPLE.md) |
| Turn both off, and links | `task phone:off`. Then end the logins too, if nobody needs them |

- The code and its link work once, for 15 minutes. The phone then makes a secret of its own, so a picture of the code is worth nothing.
  Open it in the browser that you will use. Whoever is quicker than you controls the station, so if the phone says that the code was used
  before, [end that login](#every-day) at once. Each run makes a new login. Only the station's computer can make one, not the page.
- A live view ends 20 s after the phone's screen goes dark, because nobody watches it any more. What was measured is kept. The
  time is [a setting](CONFIGURATION.md#live-view).
- The computer has to be awake. Turn its sleep off in the energy settings if the phone should always find it.
- For someone who should only look, make a login with less than an owner's: [Connecting clients](CLIENTS.md#2-enroll-the-client).
- The phone keeps the files of the page, so later visits load much less, and an updated station still shows at once. With the direct
  port browsers may keep nothing, because they do not know its certificate. [What was measured](plans/QUICK_ON_A_PHONE.md).
- While no radio works, a page on a phone asks every 3 seconds instead of every second, which saves its battery and data.

## When it does not work

| You see | Do |
| --- | --- |
| Nothing opens, on Wi-Fi | Check the [firewall](#the-firewall), that the phone is not in the guest Wi-Fi, and that the computer still has the address |
| Nothing opens, with Tailscale | Turn Tailscale on in the phone, and run `tailscale serve status` on the computer |
| It worked, and now it does not | The address changed, or the computer sleeps. Run the command of your way in again |
| A certificate warning that you have seen before | Compare the fingerprint again. It changes only if you named other addresses, if the certificate is over, after 5 years, or if the station lost its data |
| `This port is only for private networks` | The phone came with an address of the internet. Connect it to the Wi-Fi or to the VPN |
| The page asks for a login | That login was revoked. Run `task phone:link` |
| “This code was used before, or is older than 15 minutes” | Run `task phone:link` again. If nobody of yours used it, revoke its login |
| `Port is already allocated` | Another program uses 8443. Stop it, or use Tailscale |

## Not from the internet

[Root](ROOT.md) puts your fingerprint before anything that only an owner may do. It does not change this section.

The one exception is the small page behind [links for other people](PEOPLE.md#the-public-port), which has a port of its own.

Do not forward port 8443 or 8437 in your router, and do not turn on Tailscale Funnel for these ports. Anyone in the world could then
try to sign in, and the station was not built for that: everyday work needs only the login, and nothing slows down who tries logins. The direct port refuses
senders with an address of the internet, where Docker shows the station their address. It cannot see what stands in front of the other way.

## Without Docker

Set these in the [configuration](CONFIGURATION.md#other-devices) and restart. `aetherrf sign-in --phone` prints the code.

```yaml
network:
  listen: 127.0.0.1:8437
  addresses: [https://my-pc.example.ts.net]   # what stands in front of it
  direct_listen: 0.0.0.0:8443                 # the direct port
  direct_names: [192.168.1.20, my-pc.lan]
```

The same address in front can come from another program, such as Caddy or a VPN of your own, as long as it encrypts and passes
requests on to `listen` unchanged. For a computer, an [SSH tunnel](CLIENTS.md#1-open-the-port) works without any of this.
