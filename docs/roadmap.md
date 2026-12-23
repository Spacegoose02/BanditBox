# BanditBox Roadmap

BanditBox is an Android TV launcher built to replace Projectivy and the stock Google TV / Fire TV home screens. A Docker server on Unraid is the master sync, and the launcher can still be customized in every detail. The work is split into five phases. Phase 1 on its own is enough to replace Projectivy, and each later phase builds on the one before it.

Each phase ends at a **gate**: one check you can do yourself. The next phase starts once that check is true. No dates are set yet.

**Status (14 December 2026, release 0.3.1):** most of the code for all five phases has shipped, ahead of the gates. No gate is closed yet, because BanditBox isn't installed on the TVs in the house. The next step is Gate 1: install 0.3.1 on the onn 4K and the Shield and retire Projectivy.

| Phase | Name | Gate (exit check) |
| --- | --- | --- |
| 1 | Daily driver | BanditBox replaces Projectivy on every TV in the house |
| 2 | Master sync | A change in the web UI shows up on the TV, and the TV still works with the server off |
| 3 | Integrations | Your apps (BingeBandit, Wavelength, StatScraps, Weather Scout) feed the home screen |
| 4 | Looks and kids | A kids profile runs for a full week with no workarounds needed |
| 5 | Extras | Ongoing, no gate |

---

## Phase 1: Daily driver (TV app only, no server)

The aim is a fast, ad-free launcher you'd actually use every day.

- [x] Kotlin + Compose for TV app shell: the BanditBox name, the raccoon icon and banner
- [x] Lightweight: under 80 MB of RAM at idle on a 2 GB device, no WebView (checked on every push to `main` on a 2 GB TV emulator)
- [x] Zero ads, no promoted rows, no autoplay trailers
- [x] Home button override: an accessibility service for Google TV (onn 4K), plus ADB instructions
- [ ] Target devices: onn 4K and Nvidia Shield (minSdk 30); RAM target measured on the onn 4K (minSdk 30 is set; the measurement on a real onn 4K is still to do)
- [x] Rows of apps with adjustable tiles (size, shape, banner or icon)
- [x] Folders, categories and hidden apps, set per profile
- [x] Menu button that opens All Apps
- [x] Long-press on an app: Open, App Settings, App Info, Force Close, Uninstall, Launch on Boot (Force Close opens App Info on its Force Stop button, since Android has no other way)
- [x] Profiles, profiles locked with a PIN, and a profile that signs in automatically at boot
- [x] Settings buttons for Android settings, launcher settings, editing channels, installing third-party apps, and Network & Internet
- [x] Clock/date widget and HDMI/AV input shortcuts
- [x] Remote button remapping: long-press Home, double-press, and spare keys
- [x] Local backup and restore to a file (the layout document as JSON)
- [x] Basic wallpaper (a single image)
- Also shipped in 0.3.0: a Recently used row, Quick settings, notifications, and rows that sit at the top, center or bottom

**Gate 1:** BanditBox replaces Projectivy on every TV in the house (onn 4K and Shield).
*Status: open. The features are done; installing 0.3.1 on the onn 4K and the Shield is still pending.*

## Phase 2: Master sync (Docker server + web UI)

- [x] One Docker container: Go API, static SvelteKit web UI, SQLite in `/config`
- [x] Web UI login: a local admin
- [ ] Optional OIDC sign-in (Authentik or Authelia)
- [x] Unraid template (`deploy/unraid/banditbox.xml`)
- [ ] Listed in Community Apps
- [x] Discovery on the LAN through mDNS (`_banditbox._tcp`)
- [x] Pairing with a 6-digit code; each TV gets its own token, which can be revoked (a QR code on the TV is still to do)
- [x] "Sign in to sync" in the launcher's settings
- [x] Offline-first sync: a local cache, a queue of offline changes, and conflict rules (see handoff.md)
- [x] Web layout editor for each profile
- [ ] A live preview in the editor (the AI builder has a sketch; the editor itself is still to do)
- [x] AI home screen builder: describe it, preview it, save it (needs your own Claude API key)
- [x] Push a profile to all TVs, and choose which profiles each TV gets
- Per-device overrides: deferred (decided 2026-11-18), since choosing profiles per TV covers it for now
- [x] Server-side backups: daily snapshots and restore
- [x] Self-update: the launcher installs new versions from the server
- [x] Push an APK from the browser to chosen TVs
- [ ] Import from Projectivy

**Gate 2:** A change in the web UI shows up on the TV, and the TV still works with the server off.
*Status: open. Sync is built end to end; check it on a real TV once Gate 1 is done. Still to do: Import from Projectivy, OIDC, the QR code, a live preview, and the Community Apps listing.*

## Phase 3: Integrations

- [x] Plugin/widget API: an on-device provider contract, server connectors, and a JSON schema for the widget feed
- [x] `banditbox-plugin-sdk` Android library (published on `sdk-v*` tags)
- [x] BingeBandit: Continue Watching row, plus sports and show cards
- [ ] Wavelength widget and row (the plugin SDK is ready; Wavelength itself still needs to publish a feed)
- [x] StatScraps scores and scoreboard tile (server connector)
- [x] Weather Scout weather widget next to the clock (server connector)
- [ ] Cinemask (scope to be decided)
- [x] Watch Next and preview channels from other apps (Plex, YouTube and others), with guided ADB permission setup (Google TV hides some apps' Continue watching, see [content-rows.md](content-rows.md))

**Gate 3:** Your apps feed the home screen.
*Status: open. BingeBandit, StatScraps and Weather Scout feed it through server connectors. Wavelength is the one left.*

## Phase 4: Looks and kids

- [x] Theme categories: nuclear, laser, dark, kids, neon, cinematic, futuristic (14 presets, picked on the TV)
- [ ] Theme editor in the web UI, with a live preview on a chosen TV
- [ ] Theme files to import, export and share (themes travel only inside a full backup today)
- [x] Icon packs (uniform icons for BingeBandit, Wavelength, Plex, Jellyfin, YouTube, Twitch and others): BanditBox uniform and mono, plus installed ADW/Nova icon packs
- [x] Wallpaper packs, plus easy upload from a file or URL
- [x] Accent colors that adapt to the wallpaper
- [x] OLED-safe animated screensavers that prevent burn-in
- [x] Kids profiles: approved apps only, with Wavelength and BingeBandit as the defaults
- [ ] Approve apps from a long-press on the TV (PIN needed) or from the web UI (done on the TV; the web UI is still to do)
- [x] Parental locks, daily screen-time limits, bedtime lock

**Gate 4:** A kids profile runs for a full week with no workarounds needed.
*Status: open. Kids mode is built on the TV; the week-long trial starts once it's installed.*

## Phase 5: Extras

- [x] Home Assistant/MQTT hooks (for example, dim the lights when a movie starts): MQTT discovery and webhooks, see [homeassistant.md](homeassistant.md). Commands from Home Assistant to the TV are still to do
- [x] One search across apps and integrations (apps, Continue watching and channel cards, widget cards, then an app's own search or the TV's)
- [x] Sleep timer (screen-off still to be checked on the onn 4K and the Shield)
- [x] Ambient mode with photos from Immich or Plex (the launcher's photo screensaver; a system-wide Android screensaver is still to do)

---

## Risks

- **Google TV updates may change the Home override** on the onn 4K. Retest after each update, and keep remote remapping as a fallback. Fire TV support comes later and is riskier, since Amazon has blocked overrides before.
- **Rows from other apps need an ADB permission grant** on many devices. Your own apps don't need it.
- **The kids lock is a soft lock** unless the TV runs in device-owner mode.
- **Google Play policy** may reject an accessibility service that isn't used for accessibility. Distribute through your own server and GitHub releases first.
