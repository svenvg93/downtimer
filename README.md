# Downtimer

**Find out whether your public IP address changes every day, and how long your
connection is down when it does.**

Many mobile internet connections, such as 4G/5G fixed wireless access (FWA)
and mobile routers, are disconnected by the provider about once every 24 hours.
The connection comes back after a moment, usually with a new public IP address
(the address the internet sees your connection as). You rarely notice it, but
video calls, games, downloads and VPNs drop.

Downtimer shows exactly when that happens. It checks your connection every
second, and for every outage it notes when it started, when it ended, how long
it lasted, and whether your public IP address changed. You get a live overview
in your browser, and everything is saved in a plain text file, for example to
show your internet provider.

It works just as well on any other connection (fiber, cable, DSL) to find out
when, and for how long, your internet drops.

- Works on Windows, Mac and Linux
- No installation and no administrator rights needed
- Everything stays on your computer; the dashboard is only visible to you
  (unless you choose to open it to your home network)

## Made for one job, on your own computer

Downtimer is a purpose-built tool with one job: timing how long your connection
is down and noting when your public (WAN) IP address changes. It is not a
general network monitoring system.

The dashboard is meant for local access. Normally it is reachable only from the
computer Downtimer runs on (`localhost`), not from other devices on your
network or from the internet. Because of that it has **no login, passwords or
other access control**: anyone who can use your computer can open the
dashboard, change the settings and stop the app.

If you want to look at it from another computer or phone on your own home
network, you can turn that on with `-lan` (see
[Opening the dashboard from another device](#opening-the-dashboard-from-another-device)).
Then the same goes for everyone on that network.

Don't make it reachable from the internet, for example with port forwarding, a
reverse proxy or a tunnel. It was not built for that and has no protection for
it.

## Getting started

Download the file for your computer from the
[Releases page](https://github.com/svenvg93/downtimer/releases) (open the
newest release and look under **Assets**):

| Your computer | Download |
|---|---|
| Windows | `downtimer_..._windows_amd64.zip` (`windows_arm64` only on a Windows computer with an ARM processor) |
| Mac with Apple chip (M1, M2, …) | `downtimer_..._macos_arm64.tar.gz` |
| Mac with Intel processor | `downtimer_..._macos_amd64.tar.gz` |
| Linux | `downtimer_..._linux_amd64.tar.gz` (`linux_arm64` for ARM, such as a Raspberry Pi with a 64-bit system) |

Not sure which Mac you have? Click the Apple menu → **About This Mac**: it says
"Chip Apple M…" or "Processor … Intel".

### Windows

1. **Unzip** the download to a folder you can find again, for example
   `Documents\Downtimer`.
2. **Double-click `downtimer.exe`.**
   Windows may warn that it "protected your PC" because the app is new and not
   signed. Click **More info** and then **Run anyway**.

### Mac

1. **Double-click** the download to unpack it. This makes a folder with
   `downtimer` in it; move that folder somewhere you can find again, for
   example your Documents folder.
2. **Double-click `downtimer`** inside it. It opens in a Terminal window.
   The first time, macOS says it cannot check the app for malware, because the
   app is not signed by Apple. Click **Done**, open **System Settings → Privacy &
   Security**, scroll down and click **Open Anyway** next to the message about
   `downtimer`. Then double-click it again and choose **Open**.

### Linux

Unpack the download and start the app from a terminal in that folder:

```sh
tar -xzf downtimer_*_linux_amd64.tar.gz
./downtimer
```

### Then

The app's window opens (on Windows a small black window, on Mac and Linux a
terminal), and your browser shows the **Downtimer dashboard**. If the browser
does not open by itself, copy the address shown in the app's window (usually
`http://localhost:8080`) into your browser.

That's it: Downtimer is now checking your connection by pinging `8.8.8.8`
(a server run by Google that is always online).

**Keep the app's window open** — that is the app itself. You can close the
browser tab whenever you like; monitoring carries on, and you can open the
address again later to look at the results.

To stop, click **Quit app** in the dashboard, or close the app's window.

## Testing for a daily reconnect

To see whether your provider disconnects you every day and how long that takes:

1. **Leave Downtimer running for at least 24 hours**, better 48 or more. That
   way you can see whether the reconnect comes at the same time each day.
2. **Keep the computer awake and plugged in.** If it goes to sleep, Downtimer
   stops checking, and waking up can look like an outage. Turn off sleep in
   your power settings for as long as the test runs (the screen may turn off).
3. **Connect the computer to the router with a cable if you can.** Then Wi-Fi
   hiccups don't show up as outages.
4. **Leave the settings as they are.** Checking once a second and counting a
   single missed reply as an outage catches even short reconnects of a few
   seconds.

Then look at the **Outages** list in the dashboard. The **External IP** column
shows the address before and after each outage, with **(changed)** when the
provider gave you a new one. A daily reconnect looks like one outage of a few
seconds to a minute or two, about 24 hours apart, each time with a changed IP
address. Downtimer checks the IP address right after every outage, so the
column fills in a few seconds after the connection is back.

Everything is also in `events.log` (see
[Your results are saved automatically](#your-results-are-saved-automatically)),
so you can close the dashboard and look again later.

> Many mobile providers share public IP addresses between customers (carrier-grade
> NAT, or CGNAT). The address Downtimer shows is then the shared one, and it can
> occasionally change without an outage. A change at the same moment as an
> outage is the reconnect you're looking for.

## Reading the dashboard

At the top you see whether the connection is **Online** (green) or **DOWN**
(red). While it is down, a red bar shows since when, with a timer counting up.

The boxes underneath give the numbers so far:

| Box | What it means |
|---|---|
| **Latency now** | How long the last reply took, in milliseconds (ms). Lower is better; under 50 ms is good for most things. |
| **Average latency** | The average reply time, with the fastest (min) and slowest (max). |
| **Packet loss** | The share of checks that got no reply. Anything above 0% means replies went missing. |
| **Outages** | How many times the connection went down. |
| **Total downtime** | How long it was down in total, and how much of the time it was working ("available"). |
| **Monitoring for** | How long Downtimer has been checking. |
| **External IP** | Your current public IP address. |

Below that:

- **Latency chart** — reply times over time. Red marks along the bottom are
  checks that got no reply, and red areas are outages. Pick how far back to look
  (5 minutes up to 7 days) in the menu at the top right of the chart, and point
  at the chart to see the exact time and value.
- **Outages** — every outage with when it started and ended, how long it lasted,
  and whether your public IP address changed.
- **External IP changes** — every time your public IP address changed.
- **Event log** — everything that happened, newest first.

## Your results are saved automatically

Downtimer writes everything that happens to **`events.log`** in a `logs` folder
next to the app, so you still have it after closing the app. Open it with any
text editor (Notepad, TextEdit). The app's window shows where it is.

Each line starts with the date and time. Outages look like this:

```text
2026-12-04 21:14:03.512  OUTAGE STARTED - 8.8.8.8 not reachable since 21:14:02.498 (Request timed out)
2026-12-04 21:16:41.009  OUTAGE ENDED - 8.8.8.8 was down for 2m 38s (158 missed pings)
2026-12-04 21:16:44.250  EXTERNAL IP CHANGED from 203.0.113.10 to 198.51.100.7
```

Each time you start Downtimer it adds to the same file, so it holds everything
from the first day on. It stays small: there is one line per event, not per
check.

> The dashboard (chart, outage list) only shows what happened since the app was
> started. Closing the app clears it, but `events.log` is kept.

## Changing what is checked

In the **Settings** box at the top of the dashboard:

| Setting | What it does |
|---|---|
| **Host or IP** | What to check. A website name (like `google.com`) or an IP address. |
| **Interval (ms)** | How often to check. `1000` = once per second. |
| **Timeout (ms)** | How long to wait for a reply before counting it as missed. |
| **Outage after N timeouts** | How many missed replies in a row count as an outage. Use `1` to catch every drop, or `3` to ignore single hiccups. |

Click **Apply & restart** to use the new settings. **Stop** pauses checking and
**Start** carries on.

### Tip: is it my Wi-Fi/router or my internet provider?

Run Downtimer twice at the same time (start it again — the second copy gets its
own address, shown in its window):

- In one, check your **router**, usually `192.168.1.1` or `192.168.0.1`.
- In the other, check the **internet**, for example `8.8.8.8` or `1.1.1.1`.

If both go down at the same moment, the problem is in your own network (Wi-Fi,
cables, router). If only the internet one goes down, the problem is most likely
with your internet provider.

## Questions

**The browser does not open, or I closed the tab.**
Open the address shown in the app's window (usually `http://localhost:8080`)
in any browser.

**The dashboard says "The Downtimer app is not running".**
The app's window was closed. Start Downtimer again; the page reconnects by
itself.

**Does it slow down my internet?**
No. Each check is a tiny message of less than 100 bytes, once per second.

**Where does the public IP address come from?**
Downtimer asks a free public service (api.ipify.org, with icanhazip.com and
checkip.amazonaws.com as backups) about once a minute and right after an outage.
Only a plain web request is sent, no other information. You can turn this off
with `-ipcheck 0` (see below).

**On Mac, it says the app "cannot be opened" or "is damaged".**
macOS blocks apps that are not signed by Apple. Follow the **Open Anyway** step
under [Mac](#mac). If that button does not show up, open Terminal in the
Downtimer folder and run `xattr -d com.apple.quarantine downtimer` once.

## Starting with options (optional)

You can also give the settings when starting the app from a terminal in the
Downtimer folder (PowerShell or Command Prompt on Windows, Terminal on Mac and
Linux). For example, to check `1.1.1.1` twice a second and only count three
missed replies in a row as an outage:

```powershell
# Windows
.\downtimer.exe -target 1.1.1.1 -interval 500 -threshold 3
```

```sh
# Mac and Linux
./downtimer -target 1.1.1.1 -interval 500 -threshold 3
```

| Option | What it does | Default |
|---|---|---|
| `-target` | Host or IP to check | `8.8.8.8` |
| `-interval` | Time between checks, in milliseconds | `1000` |
| `-timeout` | How long to wait for a reply, in milliseconds | `1000` |
| `-threshold` | Missed replies in a row that count as an outage | `1` |
| `-ipcheck` | Check the public IP every this many seconds; `0` turns it off | `60` |
| `-port` | Port of the dashboard address | `8080` |
| `-logdir` | Folder for the event log | `logs` next to the app |
| `-no-browser` | Don't open the browser when starting | |
| `-lan` | Also let other devices on your network open the dashboard (no login!) | off |

### Opening the dashboard from another device

Start Downtimer with `-lan` to open the dashboard from another computer, tablet
or phone on the same network, for example:

```sh
./downtimer -lan          # Mac and Linux
.\downtimer.exe -lan      # Windows
```

The app's window then also lists **Network** addresses, such as
`http://192.168.1.20:8080/`. Open one of those on the other device. Use the
address with the numbers; a computer name won't work.

The first time, Windows (and macOS, if its firewall is on) asks whether to allow
Downtimer on the network. Allow it for **private** networks only.

> Anyone on the same network can then open the dashboard, change the settings
> and close the app, because there is no login. Only use `-lan` on a network you
> trust, such as your home network, never on public Wi-Fi.

## For developers

Building, running from source and releasing are described in
[DEVELOPMENT.md](https://github.com/svenvg93/downtimer/blob/main/DEVELOPMENT.md).
