<p align="center"><img src="docs/hero.jpg" alt="A clear purple Miyoo Mini Plus on a red stand showing a finished speed test in MiniPulse, on a concrete bench at a kart track, with a white one, a digital watch and a flask" width="100%"></p>

[![CI](https://github.com/zakijss/MiniPulse/actions/workflows/ci.yml/badge.svg)](https://github.com/zakijss/MiniPulse/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/zakijss/MiniPulse)](https://github.com/zakijss/MiniPulse/releases)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

# MiniPulse

Latency, jitter, download and upload speed over the Miyoo Mini Plus's Wi-Fi. Part of [MiniDeck](https://github.com/zakijss/MiniDeck).

- Tests against Cloudflare's nearest data centre (no account), or your own [LibreSpeed](https://github.com/librespeed/speedtest) or [OpenSpeedTest](https://openspeedtest.com) server, at home or reached through MiniScale (Tailscale, WireGuard or NetBird).
- Three connections for ten seconds each way, as browser speed tests do, with the Wi-Fi signal beside each result.
- Measures the latency while downloading and uploading as well, which shows whether a busy line slows everything else on it.
- Says how a download compares with your usual: the median of your earlier tests against the same server.
- Keeps the last 50 results.

<p align="center"><img src="docs/desk.jpg" alt="Close up: a grey Miyoo Mini Plus on a red stand measuring download speed in MiniPulse, at a kart track" width="100%"></p>

## Install

Open [MiniMart](https://github.com/zakijss/MiniMart) and pick **Apps > MiniPulse**: it checks the download and keeps your settings on updates. Or unzip `minipulse-VERSION.zip` from [Releases](https://github.com/zakijss/MiniPulse/releases/latest) onto the root of the SD card and restart. Every MiniDeck app comes in one zip too: [minideck-all.zip](https://github.com/zakijss/MiniDeck/releases/latest/download/minideck-all.zip).

Needs a Miyoo Mini Plus on Onion OS 4.4, with Wi-Fi. Other devices and firmwares aren't supported.

## Using it

**A** starts and stops a test (and tries again after an error), **X** opens the history and **Y** the settings: the server, the test length (5, 10 or 20 seconds each way), the connections (1, 3 or 6), Mbit/s or MB/s, and whether to measure the latency only (a few seconds, almost no data). Before the first test a note says about how much data it uses (up to about 100 MB for ten seconds each way); X there starts and turns the note off. The Wi-Fi signal on the main screen updates every two seconds, so you can walk around to find a better spot before testing.

In the history, **A** shows a result with its graphs, **START** runs a new test, **Y** deletes a result, **X** clears them all, and **L2**/**R2** jump to the newest and oldest. The medians shown are those of the selected result's server.

## Privacy

Usage data is off unless you turn it on: MiniPulse asks once on first run, and **Settings > Usage data** changes it later. When on, it sends a random install ID (shared by the MiniDeck apps on the card), the app's name and version, the device model and Onion version, which screens you open and for how long, and that a test was started. It never sends your test results, servers or addresses. The server takes your country from the request and does not store your IP address. The data passes through Cloudflare on its way to the developer's server.

## Building

```sh
make check                     # vet, tests, scripts
make package VERSION=1.0.0     # dist/: the release zip, app.json, SHA256SUMS
make deploy HOST=root@miyoo    # build and copy to a device over SSH
```

Go runs in Docker unless you pass `GO=go` (Go 1.27). The interface, themes and networking come from the [MiniDeck library](https://github.com/zakijss/MiniDeck); see its [development notes](https://github.com/zakijss/MiniDeck/blob/main/docs/DEVELOPMENT.md) and [contributing guide](https://github.com/zakijss/MiniDeck/blob/main/CONTRIBUTING.md).

## License

[MIT](LICENSE). Third-party components are listed in [NOTICE](NOTICE). Not made by or affiliated with Miyoo.
