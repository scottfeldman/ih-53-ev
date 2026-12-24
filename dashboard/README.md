# IH-53 EV dashboard

Go + Fiber + HTMX + Gomponents instrument panel for the Raspberry Pi 5 + PiCAN 3.

Listens on `:10000`, talks **SocketCAN** `can0` at **250 kbps** (BMS-side CAN1 tap). Orion remains the TSM2500 charge master. Live telemetry is **listen-only** (Orion broadcasts + TSM2500 status + HyPer TPDOs). OBD2 TX is limited to **DTC poll** (Mode `$03` / `$07`) and **confirm-clear** (Mode `$04`).

## Hardware

- Pi 5 + [PiCAN 3](https://www.skpang.co.uk/collections/hats/products/pican3-can-bus-board-for-raspberry-pi-4-with-3a-smps-rtc)
- Optional **GlobalSat BU-353N** USB GPS receiver (provisioned via `gpsd` by `install.sh`; falls back to HyPer X1 CAN speed when not installed)
- Tap **CAN-PI-H / CAN-PI-L** on Orion CAN1 at the front, between DeutschDTM3-1 and the CANOP-1 isolator (same net as CANdapter-1 / TSM2500), **not** the HyPer side of the isolator — see [`schematic/wires.md`](../schematic/wires.md) §8.5
- PiCAN **120 Ω jumper open** (Orion + HyPer already terminate)
- Bitrate **250000** — ignore `500000` in the [PiCAN Python examples](https://github.com/skpang/PiCAN-Python-examples)

SocketCAN bring-up is done by **systemd-networkd**, not by the process.

## Dev (Mac)

```bash
cd dashboard
GOWORK=off go run ./cmd/dashboard --demo --listen :10000
```

## Build for Pi 5

```bash
cd dashboard
GOWORK=off GOOS=linux GOARCH=arm64 go build -o ih53ev-dashboard ./cmd/dashboard
```

## Install on Pi

Fresh [Raspberry Pi 5](https://www.raspberrypi.com/products/raspberry-pi-5/) plus the official [Touch Display 2 10″](https://www.raspberrypi.com/products/touch-display-2/) (1200×1920). Connection steps: [Touch Display 2 docs](https://www.raspberrypi.com/documentation/accessories/touch-display-2.html). Vehicle wiring (PiCAN 3 SMPS, SW5, CAN tap): [`schematic/wires.md`](../schematic/wires.md) §11.

**PiCAN 3:** the HAT covers the same 5 V/GND pins the display pigtail uses. Use a stacking header and pick 5 V/GND off the top, or tap 5 V/GND on the PiCAN to display J1. In the truck, power from the PiCAN **3 A SMPS** only — do **not** also plug USB-C into the Pi. Leave USB empty.

Flash [Raspberry Pi OS](https://www.raspberrypi.com/software/) (64-bit, **desktop** — not Lite). Enable SSH in Imager customisation.

```bash
git clone https://github.com/scottfeldman/ih-53-ev.git
cd ih-53-ev/dashboard
sudo ./install.sh
sudo reboot
```

`install.sh` builds the dash, enables it on boot as fullscreen Chromium kiosk, and matches the current desktop: landscape 10″ panel, taskbar at the bottom, solid red background, dash icon centered. It also enables the PiCAN 3 battery-backed RTC (PCF8523) and makes it the clock the Pi reads at boot. Reboot is required so the PiCAN overlay can create `can0`; until then the app exits and the browser has nothing to open. After reboot, Chromium fills the screen. Tap **Desktop** (then confirm) to leave kiosk; open **IH-53 EV Dashboard** from the Raspberry menu or the desktop icon to return. If the image is sideways the wrong way, change `DISPLAY_TRANSFORM` in `install.sh` from `90` (Left) to `270` (Right) and re-run.

## Flags

| Flag | Default | Meaning |
|------|---------|---------|
| `--iface` | `can0` | SocketCAN interface |
| `--listen` | `:10000` | HTTP bind |
| `--demo` | off | Synthetic state, no CAN |
| `--canmap` | auto | Orion + HyPer layout YAML |
| `--gpsd` | `127.0.0.1:2947` | Optional Pi 5 USB GPS (`gpsd`) address for speedometer (empty disables) |
| `--log-can` | off | Log every RX frame |

## Orion broadcasts (CAN1)

Telemetry is **push**, not OBD2 poll — so the laptop Orion utility can stay on CAN1 without fighting the dash.

Program custom messages in the Orion utility (**CANBUS Settings → Edit CANBUS Messages**) to match [`canmap.yaml`](canmap.yaml). Standard 11-bit IDs, **big-endian**, CAN1:

| ID | Rate | Contents |
|----|------|----------|
| `0x6B0` | 104 ms | pack A (i16 ×0.1), pack V (u16 ×0.1), SOC (u8 ×0.5%), relay state (u16), checksum |
| `0x6B1` | 104 ms | DCL (u16 A), CCL (u16 A), high temp (i8 °C), low temp (i8 °C), checksum |
| `0x6B2` | 104 ms | Ah (u16 ×0.1), DOD (u8 ×0.5%), SOH (u8 %), cycles (u16), avg temp (i8 °C), checksum |
| `0x6B3` | 104 ms | open V (u16 ×0.1), summed V (u16 ×0.01), resistance (u16 ×0.001 Ω), 12 V (u8 ×0.1), checksum |
| `0x6B4` | 104 ms | J1772 plug state (u8 0–4), AC current limit (u16 A), AC power limit (u16 W), AC voltage (u16 ×0.1 V), checksum |

Export reference: [`Orion_CANBUS.dbc`](Orion_CANBUS.dbc). All messages must be **enabled**, **Transmit**, **CAN1**, Speed **104 ms**. **Pack CCL** field length = **2** bytes. Until `0x6B4` is enabled, the J1772 diagram falls back to `0x6B0` Relay State + TSM2500 status.

**Cell broadcast** (all 30 taps): Orion utility → CANBUS Settings → **Enable Battery Cell Broadcast** on CAN1, ID **`0x36`** (matches `canmap.yaml`). Each frame is one tap: ID, instant V, IR + shunt bit, open V, checksum. The main screen shows a **5×6** grid (modules × taps).

Pack SOC uses the utility default (0.5% counts). Live pack / cell / J1772 values stay on the custom broadcasts. The dash **does** poll OBD2 Mode `$03` / `$07` about once a second so the Faults panel can show official DTC text such as **P0ACA · Charge Interlock Fault**. Unplug the CANdapter utility while the dash is polling; only one OBD2 client can talk to `0x7E3` at a time. If the dash sees another tool request `0x7E3` / `0x7DF`, it pauses polling for 2 s.

## HyPer X1 TPDOs

Program in TAU SmartView (do not add Node ID). See `hyper:` in [`canmap.yaml`](canmap.yaml): `0x190` / `0x191` / `0x192`.

## TSM2500

Listen-only status `0x18EBF340` (BMS J1939 SA `0xF3`). Never transmits `0x18E540F3`.

## Commands from the dash?

| Action | On bus? | Notes |
|--------|---------|--------|
| Read SOC / V / A / temps / cells summary | No TX | Orion broadcasts |
| Read charger / X1 | No TX | Status / TPDOs |
| Set charge V/A | **Never** | Orion owns TSM2500 |
| Drive / throttle | **Never** | Analog throttle |
| Read Orion DTCs | Poll TX | Mode `$03` stored + `$07` pending, ~1 Hz |
| Clear Orion DTCs | Optional TX | Mode `$04` once; unplug utility first |

Normal driving telemetry is **read-only**. DTC poll/clear are the only OBD2 commands on the dash.

## Safety

- Stale sources show **NO DATA**, not the last good value
- Fault clear is POST + browser confirm + `confirm=yes`
- CANdapter-1 and Pi share CAN1; OBD2 conflict if the utility is live while the dash polls or clears DTCs
