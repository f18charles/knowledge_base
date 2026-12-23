---
title: Nerves Purpose and Work
type: framework
status: draft
confidence: medium
sources:
  - https://nerves-project.org/
  - https://hexdocs.pm/nerves/getting-started.html
  - https://github.com/nerves-project/nerves
tags: [frameworks, elixir, nerves, purpose]
created: 2026-12-23
updated: 2026-12-23
---

# Nerves — purpose and work

## What it is / purpose

Nerves is an open-source framework for building embedded systems in Elixir. Its purpose is to make firmware for IoT devices reproducible, maintainable, and remotely updatable: a Nerves project is a normal Mix application plus a cross-compiled system image (Buildroot + the Erlang VM + drivers), and everything on the device — hardware access, networking, supervision, updates — is written in Elixir/OTP. Nerves targets Raspberry Pi, BeagleBone, x86_64, and other boards, and is used for connected products, sensors, industrial gateways, and kiosks where a small team wants the same language and OTP reliability on devices as on the server.

## How it works

Nerves builds a complete firmware image from three inputs: a `nerves_system_*` target package (Buildroot configuration, kernel, bootloader, drivers, tools), your Mix release (your app + dependencies + the Erlang VM), and rootfs overlays/config. The artifact is a `.fw` file that `fwup` writes onto an A/B partition layout. On boot, the bootloader runs `shoehorn`, which starts the BEAM release; the OTP application supervision tree starts networking, hardware workers, update clients, and your business logic. A firmware validation handshake tells the bootloader the new slot is good; otherwise the next reboot falls back to the previous slot.

**Boot and runtime flow**

1. Power-on: bootloader selects the active slot (A or B) and starts `erlinit`/`shoehorn`.
2. `shoehorn` locates the release, starts the BEAM, and runs the release's applications.
3. The application's top supervisor starts `VintageNet`, `Nerves.Runtime`, `NervesHubLink` (if present), and your device GenServers.
4. Device workers talk to hardware via `circuits_gpio`/`circuits_i2c`/`circuits_spi`/`circuits_uart` (NIFs wrapping `/dev` and sysfs).
5. `VintageNet` brings up interfaces and reports connection state; `nerves_time` sets the clock; `nerves_ssh` provides shell access.
6. Once boot succeeds, the firmware is validated (`validate_firmware`); the next reboot stays on this slot.
7. For OTA, `nerves_hub_link` downloads a new `.fw` into the inactive slot and reboots into it; if the new firmware fails to validate, the device reverts.

**Core building blocks**

| Block | Role |
|---|---|
| Mix project + `nerves_system_*` | Application code + target system image definition |
| `mix firmware` / `fwup` | Builds the `.fw` and writes it to media or streams OTA |
| A/B partitions | Two firmware slots with automatic revert on failed validation |
| `shoehorn` / `nerves_runtime` | Boot, firmware validation, KV access, shutdown, reboot |
| `VintageNet` (+ `nerves_pack`) | Network interface management (Ethernet, Wi-Fi, USB, cellular) |
| `circuits_*` | GPIO, I2C, SPI, UART hardware access |
| OTP supervision tree | Device main loop: supervisors restart crashed hardware/network workers |
| NervesHub + `nerves_hub_link` | Fleet management, OTA updates, remote config and console |
| `nerves_ssh`, `nerves_time`, `nerves_heart` | Remote shell, NTP, hardware watchdog |

## Key concepts

- **Target vs host** — code is compiled for `MIX_TARGET` (e.g. `rpi4`, `x86_64`) or for `host`; `config/host.exs` and `config/target.exs` separate the two, and `config/runtime.exs` applies to both.
- **Firmware is immutable** — the root filesystem is read-only; state lives in writable partitions, KV storage, or databases you explicitly manage.
- **A/B updates with revert** — each firmware is written to the inactive slot; validation gates whether the device keeps it.
- **The device is an OTP node** — GenServers, supervisors, PubSub, Telemetry, even Phoenix/LiveView are available on-device.
- **Inject hardware for tests** — wrap GPIO/I2C in behaviours so host tests can run with fakes; real hardware is verified on target.
- **`Nerves.Runtime.KV`** — read-only key/value store from U-Boot environment: serial number, firmware slot, provisioning data.
- **Fleet operations** — NervesHub channels, firmware signing keys, device certificates, remote config, and remote IEx console.

## Typical stack and ecosystem

Elixir/OTP release, Nerves 1.11+, a `nerves_system_*` target (Raspberry Pi 4/5, BeagleBone, x86_64), `nerves_runtime`, `nerves_pack` (VintageNet + Wi-Fi + SSH + NTP + heart + MOTD), `circuits_gpio`/`circuits_i2c`/`circuits_spi`/`circuits_uart`, `nerves_hub_link` for OTA, `nerves_time`, optional `ecto_sqlite3` for local state, `telemetry` for device metrics, and NervesHub (SaaS or self-hosted) for fleet management. For local UI, a LAN-only Phoenix app or LiveView dashboard; for tests, ExUnit on host with injected hardware behaviours.

## Deployment/runtime model

Deployment is firmware-centric. `mix firmware` (with `MIX_TARGET` set) cross-compiles the app and release, assembles the Buildroot image, and packages a `.fw` file; `mix firmware.burn` writes it to an SD card/USB for first provisioning. Updates go over the air through NervesHub (`mix upload` pushes to a channel; devices pull it) or a custom OTA mechanism; `fwup` writes the new image to the inactive A/B slot, the device reboots, and the firmware validates or reverts. Fleet config, signing keys, and device certificates are managed via NervesHub. The runtime is a single BEAM node per device with no container runtime; resource limits are the board's CPU/RAM/flash.

## How it compares to siblings

Nerves is not a web or data framework — it uses the same Elixir/OTP runtime that Phoenix, Ecto, and Broadway build on, but targets constrained hardware instead of servers. Against embedded stacks like Yocto or ESP-IDF, Nerves trades C/C++ and custom Linux images for Elixir/OTP, supervised concurrency, and one build toolchain; the cost is a larger footprint (BEAM on a 1GB+ board) and no hard real-time guarantees. Many Nerves devices also run Phoenix/LiveView for local UIs and Ecto/SQLite for state, so the Elixir frameworks complement rather than compete.

## Dependencies and machine requirements

- **Runtime and toolchain:** Elixir 1.13–1.17 for Nerves 1.11.1 (mix.exs allows `~> 1.13.0` through `~> 1.17.0`; the Erlang/OTP version comes from the `nerves_system_*` target, not your host), Mix, Hex, Git, and the `nerves_bootstrap` archive (`mix archive.install hex nerves_bootstrap`). Nerves downloads the per-target Buildroot/fwup toolchain automatically on first build.
- **Framework dependencies:** `nerves` (+ `nerves_bootstrap`), a target system such as `nerves_system_rpi4`, `nerves_system_rpi5`, `nerves_system_bbb`, or `nerves_system_x86_64` (each pins Buildroot, kernel, OTP, and drivers), `nerves_runtime`, and usually `nerves_pack` (VintageNet, Wi-Fi, SSH, NTP, watchdog). Hardware projects add `circuits_gpio`, `circuits_i2c`, `circuits_spi`, `circuits_uart`; fleets add `nerves_hub_link`. `nerves_system_*` versions must align with Nerves and OTP.
- **External services:** none required at runtime for a standalone device. NervesHub (hosted or self-hosted) is optional for OTA/fleet management; OTA also needs a firmware signing key and per-device provisioning.
- **Native build prerequisites:** a Linux x86_64/arm64 build host with `make`, `git`, `curl`, and cross-compilers fetched by the system package (macOS via Docker is common; Windows needs WSL2 or a Linux VM). Building needs several GB of disk (8–16 GB+ recommended) and 4+ GB RAM. `fwup` is installed by Nerves for burning firmware.
- **Target hardware:** Linux-class boards with 256 MB–2 GB+ RAM and 4 GB+ flash/SD (Raspberry Pi 4 with 1 GB+ recommended); a real board or an x86_64 target is needed to test hardware and networking. No hard real-time guarantees.
- **Machine requirements (practical, workload-dependent):** a 16 GB / 8+ core dev machine is comfortable — Buildroot cross-compiles are the bottleneck. A device node typically uses ~100–300 MB RAM for a small Nerves app, leaving headroom on 512 MB–1 GB boards.
- **Operating system and architecture:** device images are Linux ARM/ARM64/x86_64; build on Linux (macOS via Docker, Windows via WSL2). Open SSH and Erlang distribution ports (22, 4369, 9100–9109) only if you debug or cluster over the network.

## Related notes

- `frameworks/elixir/nerves/syntax.md`
- `frameworks/elixir/nerves/strengths-and-weaknesses.md`
- `frameworks/elixir/phoenix/purpose-and-work.md`
- `frameworks/elixir/ecto/purpose-and-work.md`
- `languages/elixir/strengths-and-weaknesses.md`
- `languages/elixir/syntax.md`
