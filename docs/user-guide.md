# BanditBox user guide

BanditBox is a fast, ad-free home screen for Android TV and Google TV, with an optional server you run at home (Docker or Unraid) that keeps every TV in sync and lets you edit them from a phone or computer.

This guide covers both halves:

1. [The TV launcher](#part-1-the-tv-launcher): installing it, the home screen, rows and folders, themes, profiles, kids mode, remote buttons and more.
2. [The server and web UI](#part-2-the-server-and-web-ui): setting up the server, pairing TVs, editing home screens from a browser, installing apps, integrations and backups.

You don't need the server. The launcher works fully on its own, and the server only adds syncing and remote editing.

![The BanditBox home screen on an Nvidia Shield](images/tv-home.jpg)

---

## Part 1: The TV launcher

### Install it

Download the latest APK from [GitHub Releases](https://github.com/Spacegoose02/BanditBox/releases) and install it on the TV, with a file manager app or from a computer:

```sh
adb connect <tv-ip>
adb install -r banditbox-<version>.apk
```

BanditBox runs on Android TV 11 and later. It is tested on the Nvidia Shield and the onn 4K / 4K Pro.

### Make the Home button open BanditBox

Open BanditBox, then **Settings → Home button**. The screen tells you whether the Home button already opens BanditBox, and what to do if it doesn't:

- **Nvidia Shield and stock Android TV:** press Home and choose BanditBox, or open **Home app settings** from that screen and pick it.
- **Google TV (onn 4K and others):** Google TV doesn't let you change the Home app, so BanditBox has a small accessibility service, the **BanditBox Home button** service, that catches the Home button for it. Open **Accessibility settings** from that screen and turn the service on.
- If the switch is greyed out or won't turn on (Android 13 and later block this for apps installed outside the Play Store), open **BanditBox app info**, choose ⋮, then **Allow restricted settings**, and try again.

The same screen lists optional ADB commands for power users. The Home button service is also what makes remote button shortcuts, the sleep timer's screen-off and kids mode's rules work while another app is open, so it is worth turning on even on a Shield.

### The home screen

![The home screen on an onn 4K Pro, with the network button and a Continue watching row](images/tv-home-onn.jpg)

From top to bottom:

- **The top bar.** The clock and date on the left (plus the weather, if you set it up with the server). On the right: **Search**, **All apps**, **Inputs** (on TVs with HDMI inputs) or the **Network** status, **Quick settings**, **Settings**, and your **profile**. Each button shows its name when you land on it. A bell appears when there is a notification, such as an app the server installed or a server BanditBox can't reach.
- **The banner.** The app or card you're on, shown large with its name. Press **OK** to open it, hold **OK** for more. You can turn the banner off per profile to fit more rows on screen.
- **Rows.** Your apps and things to watch. Move with the D-pad; each row scrolls on its own.

The screenshots in this guide were taken on BanditBox 0.2, before the Quick settings button was added next to Settings.

### Rows

A profile's home screen is a list of rows. There are five kinds:

| Row | What it shows |
| --- | --- |
| **Apps** | App tiles you pick, and folders. Tiles can be small, medium or large; banner or icon style; with rounded, square or circle corners |
| **Continue watching** | Shows you started and next episodes, from the Android TV Watch Next list. Can also include new episodes and watchlists, and can be limited to one app (for example "Up next in Plex") |
| **App channel** | One app's own channel, such as YouTube's Recommended |
| **Recently used** | The apps you opened last on this TV, newest first |
| **Widget** | Live cards from the server's integrations: scores, BingeBandit's Continue Watching, photos (see [Integrations](#integrations)) |

Edit them on the TV in **Settings → Edit rows**: add a row, rename it, move it up or down, change its size and style, or delete it. From the same screen you can choose where rows sit when they all fit (**Rows: Top**, **Center** or **Bottom**) and turn the **Banner** on or off. With the server, the [web layout editor](#edit-a-home-screen) does all of this from a browser.

**Continue watching and app channels need permission** to read your apps' rows. The first such row shows a card, **Show what you're watching**; press it and allow. If no prompt appears, run this from a computer:

```sh
adb shell pm grant com.spacegoose.banditbox android.permission.READ_TV_LISTINGS
```

On Google TV some apps send Continue watching only to Google's own home screen, so they can't appear in any other launcher. YouTube, Plex and Jellyfin channels usually do. Details are in [content-rows.md](content-rows.md).

### Apps, folders and the long-press menu

**All apps** (the grid button in the top bar) lists every app on the TV. Hold **OK** on any app, on the home screen or in All apps, for its menu:

- **Open**, **Move** (then use ◀ ▶ and press OK), **Add to row…**, **Add to folder…**, **Remove from row** or **Remove from folder**
- **Hide**, which takes it out of All apps on this profile. **Settings → Hidden apps** brings it back.
- **App settings**, **App info**, **Force close** and **Uninstall**

**New row…** and **New folder…** in Add to row and Add to folder make one on the spot. A folder sits in a row like an app; open it to see its apps, and hold OK on it to rename or delete it. Deleting a row or folder never uninstalls anything.

### Search

**Search** in the top bar looks through your apps, the shows in your rows, and widget cards as you type, or press **🎤 Speak**. If nothing on the home screen matches, **Search in an app** passes the words to an app's own search, or **Search everywhere on this TV**.

### Themes

**Settings → Theme** styles the current profile:

![The retro theme with a vector wallpaper](images/tv-theme-retro.jpg)

- **Theme:** 14 presets in 7 styles: nuclear, laser, dark, kids dark, neon, cinematic and futuristic.
- **Wallpaper:** the theme's own, a built-in pack (space, nature, ocean, future, sports, kids, cinema), or your own picture from a file or an https link. **Darken** dims it so tiles stay readable. With a server, your own pictures reach the other TVs that use the profile.
- **Accent color:** the theme's own, a fixed color, or **Match the wallpaper**.
- **Icons:** each app's own, **BanditBox uniform** (every icon on the same plate), **BanditBox mono** (tinted with the accent), or an ADW or Nova icon pack app you installed from the Play Store.
- **Screensaver:** Android's own, an OLED-safe one (drifting clock, star field, or plain black, none of which can burn in), or **Photos** from Immich or Plex through the server (ambient mode). Choose how many minutes without a button press start it.

The built-in wallpapers are drawn as vector art, so they cost almost no memory.

### Profiles

Each profile has its own rows, folders, hidden apps, theme and button shortcuts. The profile button at the end of the top bar opens **Who's watching?**, where you pick a profile or **Add profile**. If there is a kids profile and nobody has picked a profile since the TV started, **Add profile** asks for the parent PIN first.

**Settings → Profile: \<name\>** has the rest: **Switch profile**, **Rename profile**, **Set PIN** (a 4-digit PIN to open the profile), **Sign in at boot**, **Add profile**, **Add kids profile** and **Delete profile**. With more than one profile and none set to sign in at boot, the TV starts on **Who's watching?**.

### Kids profiles

A kids profile shows only the apps a parent approved, and can limit screen time. Add one from an adult profile with **Settings → Profile: \<name\> → Add kids profile**. The parent PIN is that adult profile's PIN; if it doesn't have one yet, you choose it now, and it locks the adult profile too so a kid can't just switch to it. On a kids profile, **Settings** asks for the parent PIN, then **Kids settings** offers:

- **Approved apps:** select apps to allow or remove. Rows and search only show approved apps, and widget feeds that aren't marked kids-safe are hidden.
- **Daily limit:** total screen time per day, with a **warning** a few minutes before it runs out.
- **Bedtime:** a start and end time when the TV is locked.
- **Parent unlock lasts:** how long the parent PIN unlocks the TV past a limit.
- **Change parent PIN** and **Turn off kids mode**.

After 5 wrong tries in a row, a PIN can't be tried again for 30 seconds. Each further wrong try doubles the wait, up to 15 minutes.

When time is up the TV shows **TV time is up for today** (or **It's bedtime**) with **Parent unlock** and **Switch profile**. Two things make the rules hold while another app is open: **usage access** for BanditBox (Kids settings links to it), and the BanditBox Home button service from [the Home button setup](#make-the-home-button-open-banditbox). Without the service the rules are checked only when BanditBox is on screen.

### Quick settings and the sleep timer

**Quick settings** (next to Settings) has the things you reach for most: **Picture and display**, **Sound**, **Sleep timer**, **Inputs**, **Network & Internet**, **Switch profile** and **Start screensaver**.

The **Sleep timer** pauses playback when time runs out and, with the Home button service on, puts the TV to sleep. While it runs, the time left shows next to the clock. Turning the TV off yourself also ends the timer.

### Remote button shortcuts

**Settings → Remote buttons** gives buttons new jobs. Choose **Add a shortcut**, press the button on your remote (or pick it from the list: Home, Back, Menu, the red, green, yellow and blue buttons, Bookmark, Guide, Input, Settings), choose **short**, **long** or **double press**, then what it should do:

- Open an app, or switch to an HDMI input
- BanditBox home, All apps, BanditBox settings or Android settings
- The sleep timer (each press adds time)
- Do nothing

For example: long-press Home to switch to HDMI 2, or press the red button for All apps. Shortcuts need the BanditBox Home button service. If you only set a long or double press on a button, its normal short press stops working, so set a short press too if you want to keep it.

### Backup and restore

**Settings → Backup and restore** saves every profile on the TV to a file (in Downloads/BanditBox, or a file you choose) and restores one. Restoring saves a copy of what's there first. A TV backup can also be restored on the server, and the other way round.

### Other settings

The rest of the Settings menu: **Hidden apps**, **Android settings**, **Network & Internet**, **Install unknown apps** (needed once before the server can install apps on this TV) and **Sync with a server** (next part).

---

## Part 2: The server and web UI

The BanditBox server is a small Docker container (about 23 MB, about 7 MB of memory at idle) that holds the master copy of every profile. With it you can:

- keep home screens the same on every TV, and change them from a browser
- choose which profiles each TV can use
- install apps and BanditBox updates on your TVs from the browser
- show live widgets (weather, scores, BingeBandit, photos) and send TV activity to Home Assistant
- keep daily backups

The TVs never wait on the server. Each TV shows what it has and catches up in the background, so it keeps working with the server off.

### Install the server

**Unraid:** until BanditBox is in Community Apps, add the template from the Unraid terminal:

```sh
wget -O /boot/config/plugins/dockerMan/templates-user/my-BanditBox.xml \
  https://raw.githubusercontent.com/Spacegoose02/BanditBox/main/deploy/unraid/banditbox.xml
```

Then **Docker → Add Container → Template: BanditBox → Apply**.

**Docker Compose:** use [`deploy/docker-compose.yml`](../deploy/docker-compose.yml). The image is `ghcr.io/spacegoose02/banditbox:latest`.

Keep **host networking** (the template's default) so TVs find the server on their own. With bridge networking TVs still connect, but you type the server's address on the TV. The web UI is on port **8686**. Environment variables and building from source are in the [README](../README.md#server).

### First sign-in

![Creating the admin account](images/web-setup.png)

Open `http://<server>:8686`. The first time, the web UI asks for a **setup code** and the admin's username and password. The code is printed in the server's log: on Unraid click the BanditBox icon and choose **Logs**, or run `docker logs banditbox`. Only someone who can read the log can claim the server.

Sessions last 30 days from last use. Five wrong passwords in 15 minutes pause sign-in from that address for a while.

### Pair a TV

1. On the TV, open **Settings → Sync with a server**. BanditBox looks for servers on your network; pick yours, or choose **Enter the server address** and type it, like `192.168.1.20:8686`.
2. The TV shows a 6-digit code and a QR code. In the web UI, open **Devices**. The code appears under **Pair a TV** (or scan the QR code with your phone).

   ![A TV waiting to be paired, and a paired TV](images/web-devices.png)

3. Select **Pair**, give the TV a name, and choose which profiles it can use: all of them, or only some (for example, only Kids on the playroom TV).

   ![Approving a TV](images/web-devices-approve.png)

The first TV to pair with a new server copies its home screens to the server. Any later TV saves a backup of its own home screens (under **Settings → Backup and restore**) and switches to the server's.

After that, every change, on any TV or in the web UI, reaches the other TVs within a couple of seconds while they're on the home screen. **Paired TVs** shows when each TV was last seen and which BanditBox version it runs. **Edit** changes its name or profiles; **Unpair** removes it. On the TV, **Sync with a server** shows the sync status, **Sync now** and **Stop syncing**.

### Profiles

![The Profiles page](images/web-profiles.png)

**Profiles** lists every profile with its version and when it last changed. From here you can:

- **Edit** a profile's home screen (next section)
- **Push to all TVs**: make every TV take the server's copy, dropping changes a TV made but hasn't sent yet
- **Delete** a profile (the last one can't be deleted)
- Create a **New profile**, empty or copied from an existing one

### Edit a home screen

The layout editor changes a profile's home screen from a browser. Press **Save** to send it to the TVs, or **Undo changes**.

![The layout editor: profile, row position and rows](images/web-editor-rows.png)

- **Profile:** the name, and **Open this profile when the TV starts**.
- **Rows:** where rows sit on screen, whether to show the banner, and each row's title and options. Apps rows take a tile size, style and corner shape, and a list of apps you can reorder with ← → or remove with ×. **Add an app…** lists the apps installed on your paired TVs. Use ↑ ↓ to move rows and **Remove** to delete one. New rows: **Add an apps row**, **Add a Continue watching row** or **Add a widget row**.

![Top bar, folders and hidden apps](images/web-editor-extras.png)

- **Top bar:** the weather next to the clock, from a Weather Scout or weather feed integration.
- **Folders:** name a folder and fill it with apps. Add the folder to an apps row like an app.
- **Hidden apps:** apps that don't show in All apps on this profile.

**Design with AI**, at the top of the editor, builds the home screen from a description such as "streaming apps in one big row, continue watching under it, and a dark blue space look". It shows a preview; ask for changes until it looks right, then **Save to TVs**, **Edit it first** or **Discard**. Nothing reaches a TV before you save. It arranges rows, folders, hidden apps, the theme, the wallpaper and the weather, using only apps installed on your TVs. On a kids profile it uses only approved apps.

It needs your own Claude API key from the [Claude Console](https://platform.claude.com/), added under **Settings → AI home screen builder**. Anthropic bills that account for each request, and its organization must allow 30-day data retention, which the model (Claude Opus 5.6) requires. A request sends your description, the names of installed apps and widget feeds, and the profile's rows, folders and theme. The profile's name, PINs and kids rules stay on your server.

If someone changed the same profile on a TV while you were editing, the editor tells you rather than overwriting their change.

### Install apps and BanditBox updates

![The Apps page](images/web-apps.png)

**Apps → Upload an APK** takes an Android app file, then sends it to every TV or the ones you pick. Each upload lists every TV's progress: waiting, confirm on the TV, installed, already up to date, or failed.

Uploading a BanditBox APK updates the launcher itself, so this is the easy way to roll out a new release to every TV.

Before the first install, allow BanditBox to install apps on each TV: **Settings → Install unknown apps** in BanditBox (or Android's Apps → Special app access → Install unknown apps). Android may ask you to confirm the install on the TV screen; updates to apps BanditBox installed usually go through without asking.

### Integrations

![The Integrations page with two connectors](images/web-integrations.png)

**Integrations** connects BanditBox to your other apps. The server fetches them on a schedule and sends the cards to every TV, so keys never leave the server. Each connector shows when it last fetched and what it got, with **Fetch now**, **Turn off**, **Edit** and **Remove**.

| Connector | What it adds |
| --- | --- |
| **Weather Scout** | The weather next to the clock |
| **StatScraps** | Live scores for your teams |
| **BingeBandit** | Continue Watching and Recently added rows (hidden on kids profiles) |
| **Immich photos** / **Plex photos** | Photos for the Photos screensaver, or as a row |
| **Widget feed (JSON)** | Anything that serves BanditBox's widget feed format |

To show a connector's feed on a TV, add a **widget row** to a profile in the layout editor (or pick the weather under **Top bar**). The feed format and fetch intervals are in [widgets.md](widgets.md).

**Home Assistant** (at the bottom of the page) sends each TV's state over MQTT or a webhook: the app in front, whether something is playing, and whether the screen is on. With MQTT discovery each TV shows up as a device, ready for automations such as dimming the lights when a movie starts. See [homeassistant.md](homeassistant.md).

### Backups and your password

![The Settings page](images/web-settings.png)

The server saves every profile once a day when something changed, and keeps the newest 30. **Settings** lists them, with **Back up now**, **Download** and **Restore**. **Restore from a file…** also takes a backup made on a TV. Restoring saves a backup of the current state first, then sends the restored profiles to every TV.

**Change password** is on the same page; changing it signs out your other sessions.

---

## Troubleshooting

| Problem | What to do |
| --- | --- |
| Home still opens the stock launcher | **Settings → Home button** on the TV. On Google TV turn on the BanditBox Home button service; if it's greyed out, allow restricted settings first |
| Continue watching is empty | Allow **Show what you're watching**, or grant `READ_TV_LISTINGS` over ADB. On Google TV some apps only publish to Google's own home screen |
| The TV doesn't find the server | Type its address in **Sync with a server**. Automatic discovery needs host networking (or `br0` on Unraid) |
| "Can't reach the server" on the TV | Nothing is lost: the TV keeps your changes and sends them when the server is back |
| The TV says it was removed from the server | It was unpaired under **Devices**. Choose **Pair again** in Sync with a server |
| An app sent from the server doesn't install | Allow **Install unknown apps** for BanditBox on that TV, and check the TV screen for a confirmation |
| Kids limits don't stop an app that's already open | Turn on usage access and the BanditBox Home button service |

## More documentation

- [README](../README.md): building from source, server environment variables, RAM budget
- [content-rows.md](content-rows.md): how Continue watching and app channels work
- [widgets.md](widgets.md): widget feeds, connectors and the plugin SDK
- [homeassistant.md](homeassistant.md): Home Assistant setup and example automations
- [api.md](api.md): the server API
- [releasing.md](releasing.md): publishing a release
