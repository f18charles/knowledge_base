---
title: Nerves Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://nerves-project.org/
  - https://hexdocs.pm/nerves/getting-started.html
  - https://github.com/nerves-project/nerves
tags: [frameworks, elixir, nerves, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Nerves syntax

Nerves is an Elixir framework for building embedded systems and firmware. A Nerves project is an ordinary Mix/OTP application plus a **target**: a cross-compiled Buildroot system image with the Erlang VM, your release, and device drivers. You write device logic in Elixir — OTP supervisors, GenServers, `circuits_*` libraries for GPIO/I2C/SPI/UART, `VintageNet` for networking — and build a single `.fw` firmware file with `mix firmware` that is written to an SD card, USB drive, or delivered OTA via NervesHub. The syntax is standard Elixir/OTP with a handful of Nerves-specific mix tasks, config files, and runtime modules (`Nerves.Runtime`, `Nerves.Runtime.KV`, `VintageNet`).

## Brief history and versions

- **2016** — Frank Hunleth and Justin Schneck launch Nerves, packaging Elixir/Erlang with Buildroot to run on Raspberry Pi and BeagleBone boards.
- **2017–2019** — Nerves 1.x introduces `nerves_system_*` targets, fwup-based firmware updates, `mix firmware.burn`, and the `circuits_*` hardware abstraction libraries by Elixir Circuits.
- **2020–2021** — Nerves 1.7/1.8 modernize the runtime (`shoehorn` init, A/B firmware partitions, `Nerves.Runtime.KV`), `VintageNet` replaces older network setup, and NervesHub provides OTA fleet management.
- **2022–2024** — Nerves core 1.10/1.11, Buildroot and OTP upgrades, official systems for Raspberry Pi 4/5 and x86_64; live firmware validation and `nerves_hub_link` simplify OTA; Nerves supports running on x86_64 targets for development.
- **2025–today** — Nerves 1.11+ with current OTP releases; the model remains mix project + target system + firmware artifact, with NervesHub or custom OTA for fleets.

## Feature overview

**Project and firmware**
- `mix nerves.new my_device` generates `mix.exs`, `config/target.exs`, `config/host.exs`, `config/runtime.exs`, `rel/`, and `rootfs_overlay/`
- Targets select a `nerves_system_*` dependency (`nerves_system_rpi4`, `nerves_system_rpi5`, `nerves_system_bbb`, `nerves_system_x86_64`)
- `mix firmware`, `mix firmware.burn`, `mix firmware.genkey`, `mix upload` (NervesHub)

**Runtime and update model**
- A/B firmware partitions managed by `nerves_runtime` and `fwup`; automatic revert on failed boot
- `shoehorn` init handles early boot, firmware validation, and graceful shutdown
- `Nerves.Runtime` (`validate_firmware/0`, `firmware_valid?/0`, `firmware_slots/0`, `reboot/0`), `Nerves.Runtime.KV` (U-Boot environment key/values)
- `NervesHub` + `nerves_hub_link` for remote firmware updates and device management

**Hardware and connectivity**
- `circuits_gpio`, `circuits_i2c`, `circuits_spi`, `circuits_uart` for peripherals
- `VintageNet`, `VintageNetWiFi`, `nerves_pack`, `nerves_time` for networking, Wi-Fi provisioning, NTP
- `nerves_motd`, `nerves_ssh`, `nerves_logging`, `nerves_heart` (watchdog) via `nerves_pack` or explicit deps

**Tooling**
- `mix nerves.info`, `mix firmware`, `mix firmware.burn`, `mix upload`, `mix nerves.system.shell` (target shell)
- Host `mix test` for pure logic; on-device debugging over SSH/IEx (`nerves_ssh`)

## Outline

- Project layout, targets, and firmware build
- Configuration: host, target, runtime
- Supervision tree and boot (the Nerves "middleware")
- Hardware I/O and data persistence
- Validation, errors, and failure recovery
- Concurrency, networking, and OTA
- Testing firmware
- Unique-syntax / API cheat sheet
- Deliberately missing
- Pitfalls worth internalizing

## Project layout, targets, and firmware build

```elixir
# mix.exs — the firmware target is simply a dependency on a system package
defp deps do
  [
    {:nerves, "~> 1.11", runtime: false},
    {:nerves_system_rpi4, "~> 1.24", runtime: false, targets: :rpi4},
    {:nerves_runtime, "~> 0.13"},
    {:nerves_pack, "~> 0.7"},
    {:circuits_gpio, "~> 2.0"},
    {:vintage_net_wifi, "~> 0.12"},
    {:nerves_hub_link, "~> 2.0"}
  ]
end

# MIX_TARGET selects the system: rpi4, rpi5, bbb, x86_64, or host
# mix deps.get; mix firmware          -> _build/rpi4_dev/nerves/images/my_device.fw
# mix firmware.burn                   -> writes the .fw to an SD card
# mix upload my_device.local          -> OTA to a NervesHub device
```

```text
my_device/
  mix.exs
  config/host.exs          # configuration when running on your dev machine
  config/target.exs        # configuration for the device (VintageNet, firmware, etc.)
  config/runtime.exs       # runtime config for both, read at boot
  lib/my_device/application.ex
  lib/my_device.ex
  rel/                     # vm.args, erlinit.config, etc.
  rootfs_overlay/          # extra files copied into the firmware
  priv/                    # firmware keys, static data
```

## Configuration: host, target, runtime

```elixir
# config/target.exs — evaluated only when MIX_TARGET != host
import Config

config :nerves, :firmware,
  provisioning: :nerves_hub       # optional NervesHub provisioning

config :vintage_net,
  regulatory_domain: "US",
  config: [
    {"usb0", %{type: VintageNetDirect}},
    {"eth0", %{type: VintageNetEthernet, ipv4: %{method: :dhcp}}},
    {"wlan0", %{type: VintageNetWiFi, vintage_net_wifi: %{networks: []}}}
  ]

config :nerves_time, servers: [{:ntp, "pool.ntp.org"}]
config :nerves_hub_link, host: "connect.nerves-hub.org", port: 443
config :nerves_ssh, authorized_keys: []   # or load from KV/rootfs_overlay
```

```elixir
# config/runtime.exs — runs at boot on both host and target
import Config

if System.get_env("NERVES_SYSTEM") do
  config :my_device, MyDevice.StatusLED, pin: "gpio17"
end

config :logger, level: :info
```

## Supervision tree and boot (the Nerves "middleware")

```elixir
# lib/my_device/application.ex — the OTP supervision tree IS the device's main loop
defmodule MyDevice.Application do
  use Application

  @impl true
  def start(_type, _args) do
    children = [
      {Registry, keys: :unique, name: MyDevice.Registry},
      {VintageNet, []},
      {Nerves.Runtime, []},
      MyDevice.StatusLED,
      MyDevice.SensorSupervisor,
      {MyDevice.HttpServer, []}      # optional: local UI/API on the LAN
    ]

    Supervisor.start_link(children, strategy: :one_for_one, name: MyDevice.Supervisor)
  end
end
```

```elixir
# lib/my_device/status_led.ex — a GenServer owning a GPIO line
defmodule MyDevice.StatusLED do
  use GenServer
  alias Circuits.GPIO

  def start_link(opts), do: GenServer.start_link(__MODULE__, opts, name: __MODULE__)

  @impl true
  def init(opts) do
    {:ok, gpio} = GPIO.open(Keyword.fetch!(opts, :pin), :output)
    GPIO.write(gpio, 0)
    {:ok, %{gpio: gpio}}
  end

  @impl true
  def handle_cast(:ok, state) do
    GPIO.write(state.gpio, 1)
    {:noreply, state}
  end
end
```

## Hardware I/O and data persistence

```elixir
# Reading a sensor over I2C (circuits_i2c) inside a GenServer polling loop
defmodule MyDevice.Sensor do
  use GenServer
  alias Circuits.I2C

  @address 0x76

  def start_link(_), do: GenServer.start_link(__MODULE__, :ok, name: __MODULE__)

  @impl true
  def init(:ok) do
    {:ok, bus} = I2C.open("i2c-1")
    Process.send_after(self(), :poll, 1_000)
    {:ok, %{bus: bus, ref: nil}}
  end

  @impl true
  def handle_info(:poll, state) do
    {:ok, <<_status, _id, raw::size(16)>>} = I2C.write_read(state.bus, @address, <<0xFA>>, 3)
    MyDevice.Telemetry.publish(%{temperature: raw / 100.0})
    Process.send_after(self(), :poll, 1_000)
    {:noreply, state}
  end
end

# Persistent data options on a Nerves device:
# - Nerves.Runtime.KV: U-Boot environment keys (serial number, provisioning data, custom keys)
#   Nerves.Runtime.KV.get("serial_number")
# - Nerves.Runtime.firmware_slots/0 — slot metadata (A/B); `nerves_fw_active` KV key is legacy
# - SQLite (ecto_sqlite3) or DETS on a writable partition /data for application state
# - NervesHub device config for remotely managed settings
```

## Validation, errors, and failure recovery

```elixir
# Firmware validation: official systems auto-validate on boot, or your app marks the
# firmware valid once the essentials (network, sensors) are confirmed up.
# Unvalidated firmware reverts to the previous slot on the next reboot.
Nerves.Runtime.validate_firmware()        # mark the running slot valid
Nerves.Runtime.firmware_valid?()          # true when the next boot will run this firmware
Nerves.Runtime.firmware_slots()           # slot metadata for A/B updates

# Assisted validation: Nerves.Runtime's startup guard (config :nerves_runtime,
# startup_guard: ...) can require a heartbeat within a timeout and revert otherwise.
# See "Assisted firmware validation and automatic revert" in the nerves_runtime docs.

# Application-level errors follow OTP: crash a worker, let the supervisor restart it
{:ok, gpio} = GPIO.open("gpio17", :output)          # match fails -> supervisor restarts

# For unrecoverable faults or a pending slot switch:
#   Nerves.Runtime.reboot()
#   Nerves.Runtime.halt()
```

## Concurrency, networking, and OTA

```elixir
# VintageNet: inspect and change connectivity at runtime
VintageNet.info()                                       # all interfaces
VintageNet.get(["interface", "wlan0", "connection"])    # :internet | :local | :disconnected
VintageNetWiFi.configure_ap("wlan0", "MyDevice-Setup", passphrase: nil)
# Provision Wi-Fi over the air with `VintageNetWiFi` + a captive portal or NervesHub config

# Every device runs a full BEAM node: tasks, GenServers, PubSub, Ecto, Phoenix are all available
# Telemetry over PubSub for local dashboards; a LAN-only Phoenix/LiveView UI is common

# OTA updates: nerves_hub_link subscribes the device to a NervesHub channel
# and applies firmware updates in the background (downloads to the inactive slot, then reboots)
# mix upload my_device.local --flavor prod
```

## Testing firmware

```elixir
# Host tests: pure logic, GenServers with injected fake hardware, protocol codecs, etc.
# Pure modules should not call Circuits functions directly — inject the device behaviour.
defmodule MyDevice.FakeGPIO do
  @behaviour MyDevice.GPIO
  def open(_pin, _direction), do: {:ok, self()}
  def write(_gpio, value), do: send(self(), {:gpio, value})
end

defmodule MyDevice.StatusLEDTest do
  use ExUnit.Case, async: true

  test "turns the LED on" do
    start_supervised!({MyDevice.StatusLED, pin: "gpio17", gpio: MyDevice.FakeGPIO})
    assert_receive {:gpio, 0}
  end
end

# `mix test` runs on the host. On-device checks via `nerves_ssh`:
#   ssh nerves.local -> IEx session on the running firmware
# Firmware smoke tests: `mix firmware`, then boot under x86_64 target or a real board.
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Target select | `MIX_TARGET=rpi4 mix firmware` | picks `nerves_system_rpi4` |
| Build firmware | `mix firmware` | produces `.fw` in `_build/<target>_<env>/nerves/images` |
| Burn SD | `mix firmware.burn` | writes image to card device |
| OTA upload | `mix upload my_device.local` | via NervesHub |
| Target dep | `{:nerves_system_rpi4, "~> 1.24", targets: :rpi4, runtime: false}` | firmware system package |
| GPIO | `{:ok, gpio} = GPIO.open("gpio17", :output)` | `circuits_gpio` |
| I2C | `I2C.write_read(bus, 0x76, <<0xFA>>, 3)` | `circuits_i2c` |
| Networking | `VintageNet.info()` | `vintage_net` / `nerves_pack` |
| Config KV | `Nerves.Runtime.KV.get("serial_number")` | U-Boot env values |
| Slots | `Nerves.Runtime.firmware_slots()` | A/B slot metadata |
| Reboot | `Nerves.Runtime.reboot()` | switches to active slot |
| Validate fw | `Nerves.Runtime.validate_firmware()` | prevents A/B revert |
| Target config | `config/target.exs` | only when `MIX_TARGET != host` |
| Runtime config | `config/runtime.exs` | host + target at boot |
| Device shell | `ssh nerves.local` | IEx via `nerves_ssh` |

## Deliberately missing

- No display/GUI toolkit — Nerves is headless by default; UI is a web page on the LAN or external hardware.
- No built-in cellular/satellite stack — modems are `vintage_net`/`nerves_cell` style libraries you add.
- No hot code upgrade path for firmware — updates replace the whole A/B slot via fwup/NervesHub.
- No kernel-space programming in Elixir — drivers are C/DeviceTree/Buildroot packages; Elixir talks to `/dev` and sysfs via circuits libraries.
- No host emulation of GPIO/I2C hardware — test logic through injected behaviours; real timing/peripherals need a board or x86_64 target.
- No built-in fleet backend unless you use NervesHub (a separate service).

## Pitfalls worth internalizing

- **Everything is a release** — there is no `mix run` on a device; code is compiled into firmware. Changing a line means rebuilding and reflashing/uploading.
- **`config/target.exs` vs `config/host.exs`** — target config is skipped on host tests; putting device-only config in `runtime.exs` without guards can break host `mix test`.
- **Hardware calls block or crash** — `GPIO.open`/`I2C.open` pattern matches raise if the device/pin is missing; wrap in supervised init and handle `{:error, reason}`.
- **A/B revert is a safety net, not a test strategy** — a firmware that boots but is broken (no network) still gets validated; confirm connectivity and core functions before `validate_firmware()`.
- **Writable storage is not where you think** — firmware partitions are read-only; use `/data` or an explicit partition for state, and plan wear/atomic writes (SQLite or DETS).
- **Watchdogs and heartbeats** — long-blocking NIFs or tight loops can trip `nerves_heart`; yield in GenServers and avoid CPU-bound busy loops.
- **Networking config is easy to lock yourself out** — test Wi-Fi provisioning and fallbacks on a spare device; keep `usb0`/`eth0` access paths.
- **Version skew between Nerves, systems, and OTP** — `nerves_system_*` versions must match the Nerves/Buildroot expectations; upgrade them together.
- **Secrets in firmware** — images are readable; provision per-device keys (NervesHub, KV, secure element) rather than baking shared secrets into the build.
