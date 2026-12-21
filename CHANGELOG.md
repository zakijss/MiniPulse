# Changelog

All notable changes are listed here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow
[Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- Usage data, off unless you turn it on: asked once on first run, with a row in Settings to change it. When on, it sends a random install ID, the app's name and version, the device model and Onion version, and which screens you open and for how long. The data passes through Cloudflare; the server keeps the country and not your address. The README's Privacy section says the same.
- An About screen (Settings) with the release, device, Onion version and free memory.
- Settings > Measure: Latency only runs just the latency part of a test.
- Before a test, a note says about how much data it uses; X turns the note off.
- Servers on a WireGuard or NetBird network work through MiniScale, as Tailscale ones did.

### Fixed

- A history file that can't be read is kept as history.json.bad instead of being overwritten.
- The Wi-Fi signal also reads drivers that print the level as an unsigned number.

## [1.3.1] - 2026-12-07

### Fixed

- An HTTPS error caused by the device's clock being behind now says so, with the date the device thinks it is and how to set the clock (MiniDeck 1.3.3).

## [1.3.0] - 2026-11-28

### Added

- The latency while downloading and while uploading, beside each speed on the main screen and in `-cli`: how far a busy line slows everything else on it.

### Changed

- While the latency is measured, the graph panel says so instead of "Press A to test your connection".
- History's subtitle puts the server's medians first and leaves out the number of tests when it doesn't fit.
- MiniDeck 1.3.2, with Mozilla's root certificates as of 23 November 2026.

### Fixed

- A server that refused every upload (an error status after each one) gave an upload speed made of the bytes sent before each refusal. The test now ends with the server's error.
- The empty History's message ran off both sides of the screen; it now wraps.

## [1.2.0] - 2026-11-19

### Added

- The Wi-Fi signal and "Last test … ago" on the main screen update every two seconds while no test runs.

### Changed

- History's median download and upload are the selected result's server's, and "your usual" after a test only counts earlier tests against the same server.

### Fixed

- A server that took the request for its location and never answered held the test until stopped; it now goes on after five seconds.

## [1.1.1] - 2026-11-12

### Changed

- Reaches the WireGuard and NetBird networks MiniScale 1.2 can join, through its proxy (MiniDeck 1.1.0).

## [1.1.0] - 2026-11-12

### Added

- A finished test says how its download compares with your usual: the median of your earlier tests, once there are three.
- History: A shows a result on the main screen with its graphs, and START runs a new test.
- History: L2 and R2 jump to the newest and oldest result.

### Changed

- After an error, the footer reads A Retry and the error says to press A.

## [1.0.2] - 2026-11-08

### Changed

- A timeout says to try again or pick another server in Settings.
- A certificate error says to check the Miyoo's clock.
- A failed save says to check that the card has free space.
- The empty history says that tests you run with A show up there.
- Grey and red small text is easier to read (MiniDeck 1.0.3).

## [1.0.1] - 2026-11-02

### Fixed

- Deleting a result in History (Y) now asks first, like Clear all. One stray press used to remove it with no way back.
- The on-screen keyboard (server address) now shows how to leave it: B on an empty field goes back, and the footer shows B Back, or MENU Cancel once there is text (MiniDeck 1.0.1).

## [1.0.0] - 2026-11-02

### Added

- The first release: Cloudflare, LibreSpeed and OpenSpeedTest servers, a history, and settings for the test length, the number of connections and Mbit/s or MB/s.

[Unreleased]: https://github.com/zakijss/MiniPulse/compare/v1.3.1...HEAD
[1.3.1]: https://github.com/zakijss/MiniPulse/compare/v1.3.0...v1.3.1
[1.3.0]: https://github.com/zakijss/MiniPulse/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/zakijss/MiniPulse/compare/v1.1.1...v1.2.0
[1.1.1]: https://github.com/zakijss/MiniPulse/compare/v1.1.0...v1.1.1
[1.1.0]: https://github.com/zakijss/MiniPulse/compare/v1.0.2...v1.1.0
[1.0.2]: https://github.com/zakijss/MiniPulse/compare/v1.0.1...v1.0.2
[1.0.1]: https://github.com/zakijss/MiniPulse/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/zakijss/MiniPulse/releases/tag/v1.0.0
