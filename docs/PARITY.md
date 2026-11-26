# Windows and Android, feature by feature

The two apps share no code: Windows is Python with an HTML window (`app/`,
`core/`), Android is Kotlin with a Go core (`android/`, `mobile/core`). So a
feature lands twice, in two pull requests, and this table is how neither app
falls behind without anybody noticing. Every pull request that adds or
changes a feature updates its row.

`yes` has it · `part` has some of it · `no` does not

| Feature | Windows | Android | Notes |
|---|---|---|---|
| Provider accounts (Surfshark, Windscribe) | yes | yes | |
| Fetch servers and pin them to real addresses | yes | yes | |
| Automatic fetch and pin right after sign-in | yes | yes | |
| Pin from the account cards | part | yes | Windows: on the provider cards only |
| Race the provider's exits, first to answer wins | yes | yes | |
| Own server, and server + exit | yes | yes | by IP (self-signed: the first Test shows its sha256 and trusts nothing, a second Test that sees the same certificate keeps it; a mirage:// key carries the pin) or domain; one install command from Settings with the app's own passwords; server + exit sends the picked location and its provider's account |
| Exit check for server + exit, per server, with Iran notices | yes | yes | on by default; the server sends the exit's real name and checks its certificate (from Iran this is what keeps upload fast - without it about 10 KB/s); turning it off asks first. Server in Iran: "keep it on", plus a Surfshark-is-blocked-from-Iran notice when a Surfshark account is in use, and that reason in a failed server + exit through Surfshark |
| Direct exits: Windscribe dialled with its real name (SNI), Surfshark without | yes | yes | certificate checked by hand against the pinned name either way; Windows core/ovpn-proxy.py sni_for, Android mobile/core/exit.go sniFor |
| Every program through it, not only proxy-aware ones (TUN) | yes | yes | Windows: Settings → Connection → Tunnel, sing-box + UAC; Android: always, VpnService |
| Own server set up from one pasted key (mirage://…; an older relay://… key is still accepted) | yes | yes | printed by install-server.sh, kept in /etc/mirage/key; carries the pin, both passwords, Shadowsocks and the TLS port when it is not 443 (--port) |
| Shadowsocks straight to your own server's address | yes | yes | the server's port exits there, the next port goes through the exit-chain (server + exit); Windows via gost, Android in the Go core |
| Way out chosen from a dropdown, not a three-way strip | yes | yes | three labels side by side did not fit narrow phones |
| Split tunnel: all except a list, or only a list | yes | yes | sites, addresses and ranges; Windows: sing-box rules with the adapter, the worker with the proxy setting; Android: the Go core, UDP included for what goes around |
| Per-app routing | yes | yes | Windows by exe name (with the proxy setting, only programs that use it); Android by package, through VpnService |
| Iran preset: sites, address ranges, apps | yes | yes | lists/ - ranges from RIPE NCC via lists/update.py, the rest by hand; apps on Android only |
| Configs for other devices (VLESS / VMess links, QR, several locations) | yes | yes | your own server only, installer from this version (--slots); each location pinned to the exit that uploads best, saved on the server |
| Configs section: servers bought or given from anywhere (vless / vmess / trojan / ss / hysteria2 / tuic links, subscriptions) | yes | part | a section of its own, not a provider way out; one connection at a time across the app; both read links against tests/links-fixtures.json. Windows: sing-box (Xray in front for xhttp), proxy or Tunnel mode, kill switch, split lists, live switch, auto (urltest), UDP, TLS fragment. Android: sing-box as a library inside the Go core's own tun (mobile/core/configs_box.go) - split, per-app, DNS and the watchdog unchanged, UDP through the config, live switch, auto, fragment; no xhttp yet (needs Xray). Windows since this branch: an app of its own inside Mirage (its own home, Connect and settings, entered through the eye), settings of its own apart from Mirage's (mode, kill switch, split; fragment by sing-box or Xray with sizes; DoH remote/direct, IPv6; subscriptions on a timer and on opening; test kind, page, timeout, order; connect on opening, reconnect on drop; Mux; adapter stack/MTU/strict route). Android: still the sheet, Mirage's switches, no Mux. Not yet on either: QR; Share on Wi-Fi while a config is up on Windows; noise, mixed-case SNI, WARP, ad blocking |
| Share this connection on Wi-Fi / hotspot (HTTP + SOCKS5 proxy for other devices) | yes | yes | private addresses only; Windows adds a Private-profile firewall rule (UAC), Android serves it from the Go core while connected |
| Locations in Windscribe's own order (countries and cities), Surfshark-only ones slotted into their region | yes | no | Windows: countries.listing_order + windscribe-order.json; Android still by continent |
| Locations grouped by continent, Fastest available / Test all removed | no | yes | continent comes from the catalogue (countries.py / countries.go) |
| Connected country's flag dimmed behind the home screen | yes | yes | |
| Three themes: Graphite, White, Black | yes | yes | older theme names map onto these |
| Traffic meter, counted as bytes flow | yes | yes | |
| What-is-using-the-connection list | yes | yes | |
| Welcome page when nothing is set up | yes | yes | |
| No way in without an account or server | part | yes | Windows opens Settings |
| First-run intro slides, logo drawn in | yes | yes | |
| Orb logo (disc, open ring, bead) | yes | yes | |
| Name in the header, no always-on PRIVATE badge | yes | yes | |
| DISCONNECTED in red | yes | yes | |
| Traffic-light orb colours, with a setting | yes | yes | |
| Click the orb to connect, hold to reconnect | yes | yes | |
| PRESS TO CONNECT label | yes | yes | |
| Colour themes, including a light one | yes | yes | nine on both |
| (i) buttons instead of inline help | yes | yes | |
| Long addresses shrink to fit | yes | yes | |
| Live connection timer | yes | yes | Android: in the notification too |
| Version in About | yes | yes | Windows: Settings → About this copy |
| Check for a newer version, only when pressed | yes | yes | Windows: About this copy → Check (desktop-v* releases); Android: Settings → About → Check for a newer version (android-v* releases) |
| Kill switch holds when the tunnel program itself dies | yes | n/a | Windows: Windows Firewall blocks all but Mirage, sing-box, gost and the LAN until reconnect, Disconnect or reopening Mirage (the firewall alone for now, so a program with its own allow rule is not held; the lock's filters under the firewall are not placed by the kill switch yet); Android: Android's own always-on VPN / block-without-VPN settings |
| "Internet only through Mirage": offline whenever not connected, from Windows starting (opt-in lock) | yes | n/a | Windows: the same hold kept in place, lifted only by turning the lock off, with filters of Mirage's own under the firewall (WFP); those filters are what hold programs with their own allow rules, and where they cannot be placed it says so and names those programs; Android: Android's own always-on VPN / block-without-VPN settings |
| Note before the Windscribe sign-in (extension-style login, account risk) | yes | yes | once per run on Windows, once ever on Android |
| Neutral flag for Iran as a setting | no | yes | Android: Settings; the Lion and Sun stays the default |
| Setup after sign-in picks its lookup route and logs failures | yes | n/a | Windows: direct DoH, else a local proxy that answers; `.state/setup.log` |
| Tray / quick-settings tile, one-press connect | part | yes | Windows: tray menu |
| Accounts screen, one card per provider, one account each | yes | yes | |
| Quick timing: one exit per country, on its own every 6 h | no | yes | Windows took it out: a test runs only on the country, city or server pressed. Android still has it |
| Untimed countries listed apart under Fastest first | yes | yes | |
| Failed exit: red mark, reason on hover / tap | yes | yes | |
| Connection-type strip only when more than one works | yes | yes | |
| City rows: time on the right, star and test of their own | yes | yes | |
| Exit list as cards: time and place under the name, badges line, cities inside | yes | yes | |
| Sort chips with words, source chip, Fastest available card | part | yes | Windows: the chosen sort says its name, the others are icons; no Fastest group |
| Narrow screens: rows fold to two lines instead of cutting text | yes | yes | Android also for a large font |
| Wide screens: content in a centred column | yes | yes | Windows from 720px, Android tablets |
| Window size, single instance | yes | n/a | |

## Linux

The Linux command (`linux/`) is a third product, and deliberately a smaller
one: OpenVPN with pinned configs, for Surfshark or any provider's `.ovpn`
files. It has pinning, server timing, the owner lookup, DNS through the
tunnel and an `nftables` kill switch (both on by default), a systemd service,
and the local proxy with your own tunnel (`linux/README.md`). It has no
Windscribe sign-in, no automatic setup after sign-in, no split tunnelling, no
exit check and no window. A feature added to both apps is not owed to Linux
unless this section says so.

## Releases

Each app has its own tags, so releasing one never releases the other:

- `desktop-v0.3.0` → `.github/workflows/desktop-release.yml` → `Mirage-windows-x64-….zip`
- `android-v0.2.0` → `.github/workflows/release.yml` → `mirage-android-v0.2.0.apk`;
  the tag must match `versionName` in `android/app/build.gradle.kts`

## Working on either app

- Branch from `main`, one change per branch: `desktop-<topic>` or
  `android-<topic>` (a dash, not a slash: a branch named `android` already
  exists, and git cannot have both `android` and `android/…`).
- Open a pull request into `main`. Its app's workflow builds and tests it;
  Windows also runs the built `Mirage.exe --selftest`.
- Try it on a real window or phone before merging.
