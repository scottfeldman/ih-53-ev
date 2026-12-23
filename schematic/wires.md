# IH-53 EV wiring list

Physical wires taken from `IH53EV.kicad_sch`. Size/type is the schematic text on that run when present. **Color prefers the component wiring-harness pigtail** and is carried through splices; schematic stroke color is ignored when a harness color exists.

Inline disconnects (Anderson, DJ70xx, Weather Pack, Deutsch, USB) are drawn as two-sided symbols. Each side is a separate cable termination; mating the housings is not a wire.

**Orion BMS 2 Main I/O** on this vehicle is the **CWHMIO 18 AWG** harness (Sumitomo 8240-4892 crimps), not 22 AWG.

## Color rules

1. If a factory harness / pigtail has a color, that color is the color of the whole run, including splices and bulkhead connectors.
2. When two pigtails meet (for example TSM2500 CAN into Orion CAN1), **keep the Orion (or other “bus owner”) color on the trunk**; the other pigtail keeps its factory color only up to the splice.
3. Traction **2/0 DLO** is **orange** (EV HV jacket). Polarity is **red** (+) / **black** (−) adhesive heatshrink at each lug — not a red/black jacket.
4. 12 V **GXL** (schematic: GLX) battery and DC-DC 12 V feeds have no colored pigtail: **red = +**, **black = −**.
5. Vehicle **DCIS pack HV** (10 AWG / 18 AWG HV from the 3-way toward the pack) is **red = +**, **black = −**. Factory DCIS pigtail stays **yellow / gray** only up to `dj70310-6.3-1`.
6. Orion CWHMIO colors: pin 1 (Always_On) = **green**, pin 2 (READY) = solid **blue**, and pin 3 (CHARGE) = solid **red** (2 and 3 from [Orion’s CANdapter troubleshooting page](https://www.orionbms.com/troubleshooting/problems-connecting-bms-unit-pc-software/); pin 1 from this harness). Pins 6, 7, 13, 14 from this vehicle’s harness. Remaining pins still **verify on harness card**.

## Wire key (from schematic)

| Code | Meaning |
| --- | --- |
| AWG | conductor size |
| TXL | 12 V / 48 V primary (18 AWG on this sheet) |
| GXL | 12 V 10 AWG (schematic label **GLX**) |
| HV | 600–1000 V DC pack (silicone / EV) |
| AC | J1772 / T92 mains (600 V) |
| 300VAC | RAC02 tap only (schematic may say 18AWG AC — same run) |
| DLO | traction / pack 2/0 |

## Harness color map (factory pigtails)

| Device | Pin / lead | Color | Size | Source |
| --- | --- | --- | --- | --- |
| Orion CWHMIO (`Main-I/O-Connector`) | 1 Always_On_Power | **green** | 18 AWG | this harness |
| Orion CWHMIO | 2 READY_Power | **blue** | 18 AWG | [Orion troubleshooting](https://www.orionbms.com/troubleshooting/problems-connecting-bms-unit-pc-software/) |
| Orion CWHMIO | 3 CHARGE_Power | **red** | 18 AWG | same |
| Orion CWHMIO | 6 Charger_Safety | **red/white** | 18 AWG | this harness |
| Orion CWHMIO | 7 DISCHARGE_enable | **blue/white** | 18 AWG | this harness |
| Orion CWHMIO | 12 Ground | **black** (typical; verify) | 18 AWG | CWHMIO; ground convention |
| Orion CWHMIO | 13 J1772_Control_Pilot | **orange/white** | 18 AWG | this harness |
| Orion CWHMIO | 14 J1772_Proximity_Detect | **brown/white** | 18 AWG | this harness |
| Orion CWHMIO | 17 CAN1_Shield | drain / bare | shield | CWHMIO CAN1 STP |
| Orion CWHMIO | 18 CAN1_H | CAN1 pair (gray jacket STP; inner *verify*) | 18 AWG pair, 12 ft | [purchasing guide](https://www.orionbms.com/manuals/pdf/orionbms2_purchasing_guide.pdf) |
| Orion CWHMIO | 19 CAN1_L | CAN1 pair (with pin 18) | 18 AWG pair, 12 ft | same |
| TSM2500 AC | L / N / PE | **brown** / **blue** / **green-yellow** | 2.5 mm² (~14 AWG) | [TSM2500 manual](https://www.thunderstruck-ev.com/images/companies/1/Chargers/ThunderStruck-TSM2500-ManualV1.09.pdf) |
| TSM2500 DC | + / − | **red** / **black** | 6 mm² (~10 AWG **HV**, not TXL) | same (SB50); pack voltage |
| TSM2500 CAN | H / L | **green/white** / **blue/white** | 0.5 mm² | same; [Orion TSM2500 note](https://www.orionbms.com/charger-integration/interfacing-tsm2500-chargers/) (splice onto Orion CAN1 colors) |
| DCIS output | + / − | **red** / **black** | 6.0 mm² (~10 AWG) | [DCIS schematic](https://www.fastandquiet.com/downloadable/600w-dc-dc-converter-isolated-dcis-schematic.PDF) |
| DCIS input | + / − | factory **yellow** / **gray**; vehicle **red** / **black** | 10 AWG **HV** (factory pigtail 1.5 mm²) | factory pigtail to 3-way; vehicle HV is red/black |
| DCIS key | Key_Switch_Control | **green** | 0.5 mm² | same |
| HyPer 9 encoder (not on this sheet) | K1-35 / 21 / 33 / 9 | red / yellow / green / black | 18 / 20 AWG | [HyPer manual](https://www.go-ev.com/PDFs/HyPer_System_User_Manual_RevA_1.pdf) |
| HyPer 9 K1 CAN, K1-24, K1-25, K1-26 | — | *verify on K1 print* (colors vary by kit) | 18–20 AWG | HyPer manual: identify by pin number |
| HyPer 9 B+ / B− | DC lugs | **orange** jacket; red / black HS | 2/0 DLO | EV orange; polarity by heatshrink |
| CANdapter USB | cable | black jacket (USB 2.0) | USB | CANdapter |

## Connector reference

| Device | Mating connector | Contacts / wire | Source |
| --- | --- | --- | --- |
| Orion BMS 2 Main I/O (`Main-I/O-Connector`) | TE 1376360-1 | **18 AWG** + Sumitomo 8240-4892 (this harness) | user; [Orion wiring manual](https://www.orionbms.com/manuals/pdf/orionbms2_wiring_manual.pdf) |
| Orion voltage taps (cell taps, not drawn as wires on this sheet) | TE 1318389-1 | 22 AWG + TE 1123343-2 (gold); group colors orange / red / yellow, grounds black | same |
| HyPer 9 X1 K1 | TE AMPSEAL 35-pin 776164-1, pins 770854-1 | typically 18–20 AWG | [HyPer System User Manual](https://www.go-ev.com/PDFs/HyPer_System_User_Manual_RevA_1.pdf) |
| HyPer 9 B+ / B− | inverter DC lugs | 2/0 DLO, ring terminal | schematic |
| TSM2500 AC input | DJ7031-4.8 (`DJ7031-4.8`; 4.8-11 / 4.8-21) | 2.5 mm² (~14 AWG) brown / blue / green-yellow | TSM2500 manual; schematic |
| TSM2500 DC output | Anderson SB50 (`AndersonSB50`) | 6 mm² (~10 AWG **HV**) red / black | same |
| TSM2500 CAN | charger CAN pair | 0.5 mm² green/white + blue/white | same |
| DCIS 600 W output | DJ7021-8-21 (`DJ7021-8-1`) | 6.0 mm² factory; vehicle **10 AWG GXL** red / black | DCIS schematic; schematic |
| DCIS 600 W input / enable | dj70310-6.3-11 (`dj70310-6.3-1`) | 10 AWG **HV** vehicle red / black (factory 1.5 mm² yellow / gray); 18 AWG **HV** / 0.5 mm² green key | this vehicle / DCIS schematic |
| CANdapter CAN | DE-9 (DB9) | twisted pair to pins 7 (CAN_H) and 2 (CAN_L) | [CANdapter manual](https://www.ewertenergy.com/products/candapter/downloads/candapter_manual.pdf) |
| CANdapter USB | USB-B on adapter | USB cable | CANdapter manual |
| Blue Sea 5032 buses | #10-32 stud | ring terminal | [Blue Sea 5032](https://www.bluesea.com/products/5032/ST_Blade_Split_Bus_Fuse_Block) |
| Blue Sea 5032 circuits | #8-32 screw | ring or spade | same |
| J1772 inlet | SAE J1772 socket | AC pins + CP / PP | schematic |
| Anderson 350 A / 600 V (`SB350-1`) | SB350 housing | 2/0 contacts | schematic |
| Anderson SB50 | SB50 housing | 6–10 AWG contacts | TSM2500 DC only |
| DJ7021-8-21 | 2-way, 8.0 mm | DCIS 12 V output | schematic (included with DCIS) |
| dj70310-6.3-11 | 3-way, 6.3 mm | DCIS pack input / key | schematic (included with DCIS) |
| DJ7031-4.8 | 3-way, 4.8 mm | TSM2500 AC | schematic (included with TSM2500) |
| Delphi Weather Pack 4 (`DWP1`) | Weather Pack 4-way | 18 AWG (Orion colors carried through) | schematic |
| Deutsch DTM 3 (`DeutschDTM3-1`) | DTM 3-way | 16–22 AWG | schematic |
| BB CANOP isolator (`CANOP-1`) | terminal-block CAN / power | no factory pigtail color | Advantech BB-CANOP |
| HV terminal blocks (TB1/TB3 +, TB2 −) | 5/16″ and **1/4-20** studs | 2/0 lugs on 5/16″; 10/18 AWG HV on 1/4″ | schematic |
| Gigavac GV200QA-1 (`K5`) | M8 HV terminals; coil X1/X2 | 2/0 lugs; coil from K1 harness | schematic |
| T92P11D22-12 (`K1`) | 0.250″ QC | 12 AWG AC; 18 AWG coil from Orion | TE T92 |
| T9AP1D52-12 | 0.250″ QC | 18 AWG where tied to Orion | TE T9A |
| G9EJ-1-E-UVD DC12 | 0.250″ QC | 18 AWG HV contacts (polarized 1+/2−); 18 AWG TXL coil on 3 and 4 | Omron G9EJ |
| Cole Hersee 24213 | stud contacts; QC coil | 10 AWG GXL contacts | schematic |
| MAXI 5006 | MAXI fuse holder lugs | 10 AWG GXL | schematic |
| A25X500-4 | bolted fuse | 2/0 DLO lugs | schematic |

---

## 1. Traction pack (2/0 DLO)

Tesla modules **BT2–BT6** in series. Inter-module runs are unlabeled next to the modules; 2/0 DLO labels sit on that pack string. Jacket is **orange** (EV HV). Mark every lug with **red** (+) or **black** (−) adhesive heatshrink.

| ID | Size / type | Color | End A | A termination | End B | B termination |
| --- | --- | --- | --- | --- | --- | --- |
| HV-01 | 2/0 DLO | orange, black HS | BT2 − | module − lug | TB2 5/16″ | 5/16″ stud, ring lug |
| HV-02 | 2/0 DLO | orange, red HS | BT2 + | module + lug | BT3 − | module − lug |
| HV-03 | 2/0 DLO | orange, red HS | BT3 + | module + lug | BT4 − | module − lug |
| HV-04 | 2/0 DLO | orange, red HS | BT4 + | module + lug | BT5 − | module − lug |
| HV-05 | 2/0 DLO | orange, red HS | BT5 + | module + lug | BT6 − | module − lug |
| HV-06 | 2/0 DLO | orange, red HS | BT6 + | module + lug | F4 (A25X500-4) | bolted fuse pad |
| HV-07 | 2/0 DLO | orange, red HS | F4 | bolted fuse pad | SW1 (Kill Switch HVBD6AXR) | switch HV terminal |
| HV-08 | — | — | SW1 output | **M10 stud through TB1** | TB1 | bar clamp, no cable |
| HV-09 | 2/0 DLO | orange, red HS | TB1 5/16″ | 5/16″ stud, ring lug | SB350-1 right + | SB350 contact (2/0) |
| HV-10 | 2/0 DLO | orange, black HS | TB2 5/16″ | 5/16″ stud, ring lug | SB350-1 right − | SB350 contact (2/0) |
| HV-11 | 2/0 DLO | orange, red HS | SB350-1 left top (pack + bus) | SB350 contact (2/0) | TB3 5/16″ (pack + bus) | 5/16″ stud, ring lug |
| HV-12 | 2/0 DLO | orange, red HS | SB350-1 left bottom (inverter B+) | SB350 contact (2/0) | HyPer 9 **B+** | inverter B+ lug |
| HV-13 | 2/0 DLO | orange, black HS | HyPer 9 **B−** | inverter B− lug | K5 (GV200QA-1) **A2−** | Gigavac M8 HV terminal |
| HV-14 | 2/0 DLO | orange, red HS | K5 **A1+** | Gigavac M8 HV terminal | TB3 5/16″ (pack + bus) | 5/16″ stud, ring lug |

SB350 left housing mates to right housing: pack + bus ↔ TB1, inverter B+ ↔ TB2−.

**CS1** (LEM **DHAB S/155**) sits on HV-01, between BT2 − and TB2. The 2/0 passes through the aperture; the sensor does not break the conductor. That is the only cable that carries traction, charge, and DC-DC current. Housing arrow points **toward BT2 −** so discharge reads positive on the Orion (charge reads negative). If it comes out backwards, invert the sensor direction in the Orion profile. CH1 is ±50 A (40 mV/A), CH2 is ±800 A (2.5 mV/A), offset 2.5 V at 0 A. Mate is TE **1-1456426-5** with contacts **1670146-1** and seals **967067-1**. Orion’s wiring manual tested these four wires at 18 in and prefers them short because the outputs are single-ended analog. A longer run is fine. Use one **22 AWG 4-conductor shielded** cable, shield landed at the Orion end only, and keep it off the 2/0 and the inverter cables. Do not tap +5 V for anything else.

| ID | Size / type | Color | End A | A termination | End B | B termination |
| --- | --- | --- | --- | --- | --- | --- |
| CS-5V | 22 AWG, 4-cond shielded | red | CS1 pin **A** | MCON 1.2 | CurrentSensor **+5V** | BMS current-sensor connector |
| CS-CH2 | same cable | white | CS1 pin **B** (CH2, ±800 A) | MCON 1.2 | CurrentSensor **High_Channel** | same |
| CS-GND | same cable | black | CS1 pin **C** | MCON 1.2 | CurrentSensor **GND** | same |
| CS-CH1 | same cable | yellow | CS1 pin **D** (CH1, ±50 A) | MCON 1.2 | CurrentSensor **Low_Channel** | same |

### Bus bars TB1 / TB2 / TB3

Schematic symbols `Terminal_Block+` (TB1, TB3) and `Terminal_Block−` (TB2). TB2/TB3: **two 5/16″-18** (2/0) and **two 1/4-20**. TB1 replaces one 5/16″ with an **M10** clearance for SW1 (HVBD6AXR) output stud ([datasheet](https://downloads.rinconpower.com/hvbd-series-datasheet.pdf): 2× M10, 31.8 mm c-c, 19.1 mm thread). The other SW1 stud hangs off the bar for HV-07.

Same copper blank for all three; landings:

| Bar | Net | 5/16″ / M10 A | 5/16″ B | 1/4-20 A | 1/4-20 B |
| --- | --- | --- | --- | --- | --- |
| TB1 | pack + (rear / Anderson) | **SW1 M10 stud** (was HV-08) | HV-09 (SB350 +) | CH-DC+2 (32 A breaker) | DC-IN+2 (CB4) |
| TB2 | pack − | HV-01 (BT2 −) | HV-10 (SB350 −) | CH-DC−2 (CB3) | DC-IN−2 (10 A breaker) |
| TB3 | pack + (inverter / K5) | HV-11 (SB350 left top) | HV-14 (K5 A1+) | PC-01 (precharge) | unused |

Physical part: C110 copper **1/4″ × 2-1/2″ × 3.54″** (63.5 × 90 × 6.35 mm). TB2/TB3: two **5/16″-18** and two **1/4-20**. TB1: one **M10** (SW1 output), one **5/16″-18** (HV-09), two **1/4-20**. **SM40-M10** offset toward the 1/4-20 end. See FreeCAD `bus bars/bus bars.FCStd`.

Cell taps on BT2–BT6 are **not** wired on this sheet. Orion tap harness is 22 AWG to TE 1318389-1 (orange / red / yellow groups, black grounds). Schematic notes **internal termination** at the Orion BMS 2 Main-I/O-Connector CAN1.

---

## 2. Charger HV DC

TSM2500 DC is the included **Anderson SB50** (`AndersonSB50`). Mating is not a wire: left housing is the charger pigtail, right housing is the vehicle. Pigtail colors **red / black** carry through. Vehicle runs are **10 AWG HV** (labeled). Factory pigtail is 6 mm² (~10 AWG) unlabeled on the charger side of the SB50.

SB50 mates top-to-top: charger **+** (left top) → vehicle right top → 32 A 2-pole → TB1 **1/4-20** (pack +). Charger **−** (left bottom) → vehicle right bottom → Circuit_Breaker3 → TB2 **1/4-20** (pack −).

| ID | Size / type | Color | End A | A termination | End B | B termination | Source |
| --- | --- | --- | --- | --- | --- | --- | --- |
| CH-DC+ | 6 mm² charger pigtail | red | TSM2500 **DC_Output_+** | charger DC + | AndersonSB50 left top | SB50 contact | TSM2500 pigtail |
| CH-DC− | 6 mm² charger pigtail | black | TSM2500 **DC_Ouput_−** | charger DC − | AndersonSB50 left bottom | SB50 contact | TSM2500 pigtail |
| CH-DC+V | 10 AWG HV | red | AndersonSB50 right top | SB50 contact | 2Pole_1000V_DC_32Amp1 B | breaker HV terminal | carry TSM2500 red |
| CH-DC+2 | 10 AWG HV | red | 2Pole_1000V_DC_32Amp1 A | breaker HV terminal | TB1 1/4-20 | 1/4″ stud, ring lug | carry TSM2500 red |
| CH-DC−V | 10 AWG HV | black | AndersonSB50 right bottom | SB50 contact | Circuit_Breaker3 B | breaker HV terminal | carry TSM2500 black |
| CH-DC−2 | 10 AWG HV | black | Circuit_Breaker3 A | breaker HV terminal | TB2 1/4-20 | 1/4″ stud, ring lug | carry TSM2500 black |

---

## 3. DC-DC converter (pack → 12 V)

DCIS factory connectors are drawn: **dj70310-6.3-11** (`dj70310-6.3-1`) 3-way input/key, **DJ7021-8-21** (`DJ7021-8-1`) 2-way 12 V output. Mating is not a wire. Factory pigtail stays **yellow / gray / green** only to the 3-way. Vehicle pack HV from that connector is **red / black**. Key stays **green**. 12 V output is **red / black**.

Pack input vehicle runs are **10 AWG HV** (same cable as charger DC). Factory pigtail to the 3-way is 1.5 mm². Key is pack voltage (DCIS: “key switch control voltage is consistent with the input voltage”), so the vehicle key run and the K4 tap are **18 AWG HV**, not TXL. 12 V output vehicle runs are **10 AWG GXL** (labeled GLX). If 10 AWG HV will not enter the 6.3 mm contacts, splice a short 14–16 AWG tail into the housing.

dj70310 pin order top → bottom: Input+ / Input− / Key. DJ7021 pin order top → bottom: Output+ / Output−. Left = DCIS pigtail, right = vehicle on the 3-way; **right = DCIS pigtail, left = vehicle** on the 2-way (as drawn).

| ID | Size / type | Color | End A | A termination | End B | B termination | Source |
| --- | --- | --- | --- | --- | --- | --- | --- |
| DC-IN0+ | 1.5 mm² factory pigtail | yellow | DCIS-1 **Input+** | DCIS 3-pin | dj70310-6.3-1 left top | 6.3 mm contact | DCIS yellow |
| DC-IN0− | 1.5 mm² factory pigtail | gray | DCIS-1 **Input−** | DCIS 3-pin | dj70310-6.3-1 left mid | 6.3 mm contact | DCIS gray |
| DC-KEY0 | 0.5 mm² factory pigtail | green | DCIS-1 **Key_Switch_Control** | DCIS 3-pin | dj70310-6.3-1 left bottom | 6.3 mm contact | DCIS green |
| DC-IN+ | 10 AWG HV | red | dj70310-6.3-1 right top | 6.3 mm contact | Circuit_Breaker4 A | breaker HV terminal | vehicle HV+ |
| DC-K4TAP | 18 AWG HV | red | splice on DC-IN+ | — | K4 pin 1 (+) | G9EJ #250 QC | pack + to key relay |
| DC-IN+2 | 10 AWG HV | red | Circuit_Breaker4 B | breaker HV terminal | TB1 1/4-20 | 1/4″ stud | vehicle HV+ |
| DC-IN− | 10 AWG HV | black | dj70310-6.3-1 right mid | 6.3 mm contact | 2Pole_1000V_DC_10Amp1 A | breaker HV terminal | vehicle HV− |
| DC-IN−2 | 10 AWG HV | black | 2Pole_1000V_DC_10Amp1 B | breaker HV terminal | TB2 1/4-20 | 1/4″ stud | vehicle HV− |
| DC-KEY | 18 AWG HV | green | dj70310-6.3-1 right bottom | 6.3 mm contact | K4 pin 2 (−) | G9EJ #250 QC | carry DCIS green |
| DC-OUT+ | 6.0 mm² factory pigtail | red | DCIS-1 **Output+** | DCIS 2-pin | DJ7021-8-1 right top | 8.0 mm contact | DCIS red |
| DC-OUT− | 6.0 mm² factory pigtail | black | DCIS-1 **Output−** | DCIS 2-pin | DJ7021-8-1 right bottom | 8.0 mm contact | DCIS black |

Precharge path from pack + into the inverter (no pigtail). Schematic unlabeled; **18 AWG HV** (T9A QC), **red**. CB2 is **1-pole 1000 V DC 10 A**.

| ID | Size / type | Color | End A | A termination | End B | B termination |
| --- | --- | --- | --- | --- | --- | --- |
| PC-01 | 18 AWG HV (unlabeled) | red | TB3 1/4-20 | 1/4″ stud | CB2 | breaker HV terminal |
| PC-02 | 18 AWG HV (unlabeled) | red | CB2 | breaker HV terminal | K2 (T9AP1D52-12) pin 3 | T9A QC |
| PC-03 | 18 AWG HV (unlabeled) | red | K2 pin 4 | T9A QC | HyPer 9 **Precharge/Key_Switch_In** (K1-24) | AMPSEAL 776164-1 pin 24 |

K1-24 is the only HyPer 9 K1 pin that sees pack voltage on a non-isolated X1 (HyPer manual). If the K1 pigtail for pin 24 is a different color, use that K1 color instead of red from the splice to the AMPSEAL.

---

## 4. J1772 / charger AC

TSM2500 AC is the included **DJ7031-4.8** (`DJ7031-4.8`). Right housing is the charger pigtail (**brown / blue / green-yellow**); left is vehicle **12 AWG AC**. Those colors carry through the T92 to the J1772 inlet.

RAC02-12SE/277 is 2 W (≈47 mA at 115 VAC). Do **not** run 12 AWG AC to F7 / RAC02. Tap **18 AWG 300VAC** off the L1/L2 mains and fuse it at F7 (F5×20, 1 A / Recom T1A slow-blow).

DJ7031 pin order top → bottom: L / N / PE.

| ID | Size / type | Color | End A | A termination | End B | B termination |
| --- | --- | --- | --- | --- | --- | --- |
| AC-L1 | 12 AWG AC | brown | J1772 **L1** | J1772 inlet L1 | T92 pin 24 | 0.250″ QC |
| AC-L1-F7 | 18 AWG 300VAC | brown | splice on AC-L1 | — | F7 (F5×20, 1 A max) | fuse clip |
| AC-L1-RAC | 18 AWG 300VAC | brown | F7 | fuse clip | RAC02 **VAC_IN(L)** | RAC02 AC pin |
| AC-L2 | 12 AWG AC | blue | J1772 **L2/N** | J1772 inlet L2/N | T92 pin 14 | 0.250″ QC |
| AC-L2-TAP | 18 AWG 300VAC | blue | splice on AC-L2 | — | RAC02 **VAC_IN(N)** | RAC02 AC pin |
| AC-GND | 12 AWG AC | green-yellow | J1772 **Equipment Ground** | J1772 inlet PE | DJ7031-4.8 left bottom *and* chassis GND | 4.8 mm contact / chassis |
| AC-CHG-L | 12 AWG AC | brown | T92 pin 23 | 0.250″ QC | DJ7031-4.8 left top | 4.8 mm contact |
| AC-CHG-N | 12 AWG AC | blue | T92 pin 13 | 0.250″ QC | DJ7031-4.8 left mid | 4.8 mm contact |
| AC-CHG-L0 | 2.5 mm² charger pigtail | brown | DJ7031-4.8 right top | 4.8 mm contact | TSM2500 **AC_Input_Line** | charger AC pin 1 |
| AC-CHG-N0 | 2.5 mm² charger pigtail | blue | DJ7031-4.8 right mid | 4.8 mm contact | TSM2500 **AC_Input_Neutral** | charger AC pin 2 |
| AC-CHG-PE0 | 2.5 mm² charger pigtail | green-yellow | DJ7031-4.8 right bottom | 4.8 mm contact | TSM2500 **AC_Input_Earth_Ground** | charger AC pin 3 |

T92P11D22-12 (`K1`) closes L1/L2 to the charger when the BMS charge coil is on.

---

## 5. 12 V vehicle battery and Blue Sea 5032

Battery / 12 V bus has no pigtail: **red = +**, **black = −**. F5 and F6 are both **MAXI 5006 50 A**. All 10 AWG 12 V runs are **GXL** (schematic **GLX**). 12 V feed from F6 is **red** to match DCIS output + through the mated DJ7021-8-21.

| ID | Size / type | Color | End A | A termination | End B | B termination |
| --- | --- | --- | --- | --- | --- | --- |
| 12-BAT+ | 10 AWG GXL | red | BT1 + (12 V vehicle battery) | battery + post | F5 (MAXI 50 A) *and* F6 (MAXI 50 A) (splice) | MAXI holder lug |
| 12-HOT | 10 AWG GXL | red | F5 | MAXI holder lug | Blue Sea **Always_Hot** bus *and* K3 (Cole Hersee 24213) pin 4 | #10-32 stud / solenoid stud |
| 12-SW | 10 AWG GXL | red | K3 pin 3 | solenoid stud | Blue Sea **Switched** bus | #10-32 stud |
| 12-DJ+ | 10 AWG GXL | red | F6 | MAXI holder lug | DJ7021-8-1 left top | 8.0 mm contact |
| 12-BAT− | 10 AWG GXL | black | BT1 − | battery − post | Blue Sea **Battery−** *and* DJ7021-8-1 left bottom *and* chassis GND | #10-32 stud / 8.0 mm / chassis |

DJ7021-8-1 left mates to right: 12 V battery +/− ↔ DCIS 12 V output +/− (red / black).

Ignition / inertia (coil side of K3). No factory harness; **red** = switched 12 V, **black** = ground.

| ID | Size / type | Color | End A | A termination | End B | B termination |
| --- | --- | --- | --- | --- | --- | --- |
| 12-IGN1 | 18 AWG TXL (unlabeled) | red | SW3 (Ignition) A | switch terminal | K3 pin 2 | Cole Hersee coil QC |
| 12-IGN2 | 18 AWG TXL (unlabeled) | red | SW3 B | switch terminal | SW4 (Inertia Switch) A | switch terminal |
| 12-KEY | 18 AWG TXL | red | SW4 B | switch terminal | Blue Sea **Key_Switch** circuit | #8-32 screw, ring/spade |
| 12-K3GND | 18 AWG TXL (unlabeled) | black | K3 pin 1 | coil QC | chassis GND | ring to chassis |

Dash **Dashboard** (SW5) is Always_Hot, not this ignition chain — see §11.

K4 is **Omron G9EJ-1-E-UVD DC12** (schematic value). Coil is 12 V, 100 mA / 1.2 W, on terminals **3** and **4**: **Always_On_Power** on pin 4 and **DISCHARGE_enable** pin 7 on pin 3. K4 closes whenever Orion is sinking DISCHARGE_enable, so the DC-DC charges BT1 while the main pack is charging or the key switch is on. It no longer waits for READY. Coil has no polarity. Contacts close pack + onto the DCIS key (HV, signal current). Polarized contacts: pack + on terminal **1 (+)**, key on terminal **2 (−)**. 0.250″ QC. Top view on the Omron drawing: coil is the pair with the rectangle, contacts are the pair marked (+) and (−).

| ID | Size / type | Color | End A | A termination | End B | B termination |
| --- | --- | --- | --- | --- | --- | --- |
| 12-K4C | 18 AWG CWHMIO | **blue/white** (DISCHARGE_enable, pin 7) | K4 pin 3 | G9EJ coil QC | DISCHARGE_enable net (WP-R4) | see §7 |
| 12-K4S | 18 AWG CWHMIO | **green** (Always_On, pin 1) | K4 pin 4 | G9EJ coil QC | Always_On net (WP-R2) | see §7 |

K2 (83 mA) and K4 (100 mA) now share Orion pin 7. With READY up, pin 7 sinks about **183 mA** at 12 V, well inside its **500 mA** continuous rating. With READY off, only K4 is on it (100 mA).

---

## 6. Charge-control 12 V (RAC02 + T92 coil)

RAC02 has no colored pigtail. **Orion CWHMIO 18 AWG colors carry** onto the T92 coil.

| ID | Size / type | Color | End A | A termination | End B | B termination |
| --- | --- | --- | --- | --- | --- | --- |
| CHG-12+ | 18 AWG CWHMIO | **red** (CHARGE, pin 3) | RAC02 **+VOUT** | RAC02 DC pin | T92 **A1** *and* Orion **CHARGE_Power** pin 3 | 0.250″ QC / TE 1376360-1 pin 3 |
| CHG-12− | 18 AWG (unlabeled) | black | RAC02 **−VOUT** | RAC02 DC pin | chassis GND | ring to chassis |
| CHG-SAFE | 18 AWG CWHMIO | **red/white** (Charger_Safety, pin 6) | T92 **A2** | 0.250″ QC | Orion **Charger_Safety_(on/off)** pin 6 | TE 1376360-1 pin 6 |

---

## 7. Delphi Weather Pack 4 (12 V / BMS bulkhead)

4-way Weather Pack `DWP1` between the Blue Sea / K2 side and the Orion side. **Orion 18 AWG CWHMIO colors carry through both housings.** Schematic pin order is top → bottom.

**Right housing (BMS) — Orion pigtail side**

| ID | Size / type | Color | Weather Pack pin | End B | B termination |
| --- | --- | --- | --- | --- | --- |
| WP-R1 | 18 AWG CWHMIO | **black** (Ground, pin 12; verify) | right pin 1 (top) | Orion **Ground** pin 12 | TE 1376360-1 pin 12 |
| WP-R2 | 18 AWG CWHMIO | **green** (Always_On, pin 1) | right pin 2 | Orion **Always_On_Power** pin 1 *and* K4 pin 4 | TE 1376360-1 pin 1 / G9EJ coil |
| WP-R3 | 18 AWG CWHMIO | **blue** (READY, pin 2) | right pin 3 | Orion **READY_Power** pin 2 | TE 1376360-1 pin 2 |
| WP-R4 | 18 AWG CWHMIO | **blue/white** (DISCHARGE_enable, pin 7) | right pin 4 (bottom) | Orion **DISCHARGE_enable** pin 7 *and* K4 pin 3 | TE 1376360-1 pin 7 / G9EJ coil |

**Left housing (fuse block / K2) — same colors through the mate**

| ID | Size / type | Color | End A | A termination | Weather Pack pin |
| --- | --- | --- | --- | --- | --- |
| WP-L1 | 18 AWG | **black** (from pin 12) | Blue Sea **GND** circuit *and* CANOP-1 **GND** (CAN-ISO-GND) | #8-32 screw / isolator |
| WP-L2 | 18 AWG | **green** (Always_On) | Blue Sea **Always_On** circuit | #8-32 screw | left pin 2 |
| WP-L3 | 18 AWG | **blue** (READY) | Blue Sea **Ready/Precharge** *and* K2 pin 2 *and* CANOP-1 **12V+** (CAN-ISO-12) | #8-32 / T9A QC / isolator | left pin 3 |
| WP-L4 | 18 AWG | **blue/white** (DISCHARGE_enable) | K2 pin 1 | T9A QC | left pin 4 (bottom) |

Left mates to right, pin-for-pin.

---

## 8. CAN

Schematic: CAN1 250 kbps. **Deutsch DTM 3** (`DeutschDTM3-1`) is the CAN1 bulkhead. CAN1 runs from the BMS straight to the Deutsch. On the vehicle side of the Deutsch the order is **CANdapter-1 / PiCAN 3 tap → CANOP-1 → HyPer 9 X1**. The **BB CANOP isolator** (`CANOP-1`) and the **CANdapter** (`CANdapter-1`) both live at the **front** of the vehicle, on the vehicle side of the Deutsch. CANOP-1 is powered from **Ready/Precharge**.

**CAN shielding not terminated** on the HyPer side of the isolator. Orion CAN1 is a **12 ft shielded twisted pair** on the CWHMIO. Orion shield (pin 17) runs through the Deutsch and lands on the BMS side of the isolator. Shield grounded at one end only (Orion wiring manual).

**Trunk color = Orion CAN1 pair.** TSM2500 **green/white** (H) and **blue/white** (L) and the CANdapter-1 pigtails splice onto that pair and keep factory color only up to the splice.

### 8.1 HyPer 9 to CANOP-1 (inverter side of isolator)

HyPer 9 K1 is AMPSEAL 776164-1. CAN_H = K1-13, CAN_L = K1-2. Standard K1 kits often leave K1-13 unpopulated — identify by **pin number**; colors vary. The X1 is the non-isolated logic version, so this side stays isolated from the 12 V system.

| ID | Size / type | Color | End A | A termination | End B | B termination |
| --- | --- | --- | --- | --- | --- | --- |
| CAN-INV-H | 18–20 AWG K1 | *K1-13 harness — verify* | HyPer 9 **CAN_H** (K1-13) | AMPSEAL pin 13 | CANOP-1 pin 2 | isolator CAN TB |
| CAN-INV-L | 18–20 AWG K1 | *K1-2 harness — verify* | HyPer 9 **CAN_L** (K1-2) | AMPSEAL pin 2 | CANOP-1 pin 3 | isolator CAN TB |
| CAN-INV-SH | not terminated | — | CANOP-1 pin 1 | isolator CAN TB | — | schematic: shield not terminated |

HyPer 9 **CAN_H_RES** (K1-14) is jumpered to **CAN_L_RES** (K1-3) on the schematic with note **internal termination**. That is the inverter termination jumper, not a harness cable. CANOP-1 is also marked **internal termination**.

### 8.2 Deutsch DTM 3 to CANOP-1 (BMS side of isolator, vehicle side of Deutsch)

CANdapter-1 and the PiCAN 3 both tap this run on the vehicle side of `DeutschDTM3-1`.

| ID | Size / type | Color | End A | A termination | End B | B termination |
| --- | --- | --- | --- | --- | --- | --- |
| CAN-ISO-1 | shield drain | drain / bare | DeutschDTM3-1 left pin 1 | DTM socket | CANOP-1 pin 5 | isolator CAN TB |
| CAN-ISO-2 | 18–20 AWG STP | Orion CAN1_H (*verify inner*) | DeutschDTM3-1 left pin 2 *and* CANdapter-1 **CAN_H** *and* PiCAN 3 tap | DTM socket / tap | CANOP-1 pin 6 | isolator CAN TB |
| CAN-ISO-3 | 18–20 AWG STP | Orion CAN1_L (*verify inner*) | DeutschDTM3-1 left pin 3 *and* CANdapter-1 **CAN_L** *and* PiCAN 3 tap | DTM socket / tap | CANOP-1 pin 7 | isolator CAN TB |
| CAN-ISO-12 | 18 AWG TXL | **blue** (READY) | Blue Sea **Ready/Precharge** (WP-L3) | #8-32 screw / splice | CANOP-1 **12V+** | isolator power TB |
| CAN-ISO-GND | 18 AWG TXL | **black** (GND) | Blue Sea **GND** (WP-L1) | #8-32 screw / splice | CANOP-1 **GND** | isolator power TB |
| CAN-AD-H | 18–20 AWG STP | Orion CAN1_H (*verify inner*) | splice on **CAN-ISO-2** | tap | CANdapter-1 **CAN_H** | CANdapter DB9 pin 7 |
| CAN-AD-L | 18–20 AWG STP | Orion CAN1_L (*verify inner*) | splice on **CAN-ISO-3** | tap | CANdapter-1 **CAN_L** | CANdapter DB9 pin 2 |

### 8.3 BMS CAN1 to Deutsch DTM 3

| ID | Size / type | Color | Ends | Terminations |
| --- | --- | --- | --- | --- |
| CAN1-H | 18 AWG CWHMIO CAN1 pair | Orion CAN1_H (pin 18; *verify inner*) | DeutschDTM3-1 right pin 2; Main-I/O-Connector **CAN1_H** pin 18; TSM2500 **CAN_H** (green/white pigtail to splice only) | DTM pin; TE 1376360-1 pin 18; charger CAN |
| CAN1-L | 18 AWG CWHMIO CAN1 pair | Orion CAN1_L (pin 19; *verify inner*) | DeutschDTM3-1 right pin 3; Main-I/O-Connector **CAN1_L** pin 19; TSM2500 **CAN_L** (blue/white pigtail to splice only) | DTM pin; TE 1376360-1 pin 19; charger CAN |
| CAN1-SH | shield drain | drain / bare | DeutschDTM3-1 right pin 1 | Main-I/O-Connector **CAN1_Sheild** pin 17. Do not ground the shield elsewhere. |

### 8.4 CANdapter USB

| ID | Size / type | Color | End A | A termination | End B | B termination |
| --- | --- | --- | --- | --- | --- | --- |
| USB-1 | USB 2.0 cable | black jacket | CANdapter-1 **USB** | USB-B on adapter | USBConnector-1 | USB connector (vehicle / laptop) |

USBConnector-1 is on the vehicle side with CANdapter-1. It has a second pin with a short unterminated stub on the schematic (no far-end device).

### 8.5 Dash PiCAN 3 (RPi 5 instrument panel)

Tap **BMS-side CAN1** on the vehicle side of DeutschDTM3-1, between the Deutsch and CANOP-1 (same net as CANdapter-1 / Orion / TSM2500). Do not tap the HyPer side of the isolator. The schematic marks the PiCAN 3, CANdapter-1 and TSM2500 CAN as **not terminated**; CANOP-1 and the HyPer 9 carry the termination. **120 Ω jumper on the PiCAN 3 stays open**. Stub to the dash at 250 kbps; keep it twisted with the CAN1 pair.

| ID | Size / type | Color | End A | A termination | End B | B termination |
| --- | --- | --- | --- | --- | --- | --- |
| CAN-PI-H | 18–20 AWG STP | Orion CAN1_H (*verify inner*) | splice on **CAN-ISO-2** | tap | PiCAN 3 **CAN_H** | screw / DB9 pin 7 |
| CAN-PI-L | 18–20 AWG STP | Orion CAN1_L (*verify inner*) | splice on **CAN-ISO-3** | tap | PiCAN 3 **CAN_L** | screw / DB9 pin 2 |
| CAN-PI-G | 18 AWG TXL | black | PiCAN 3 **GND** | screw | chassis GND *or* WP-L1 ground | ring / splice |

---

## 9. J1772 pilot / proximity (Orion)

CWHMIO **18 AWG** colors carry from the I/O connector to the inlet.

| ID | Size / type | Color | End A | A termination | End B | B termination |
| --- | --- | --- | --- | --- | --- | --- |
| J1772-CP | 18 AWG CWHMIO | **orange/white** (Control_Pilot, pin 13) | Orion **J1772_Control_Pilot** pin 13 | TE 1376360-1 pin 13 | J1772 **Control Pilot** | J1772 CP pin |
| J1772-PP | 18 AWG CWHMIO | **brown/white** (Proximity_Detect, pin 14) | Orion **J1772_Proximity_Detect** pin 14 | TE 1376360-1 pin 14 | J1772 **Proximity Detect** | J1772 PP pin |

---

## 10. Contactor coils (HyPer 9 K1)

Use the **K1 harness color printed for that pin** (kits vary). No published color for K1-25 / K1-26 in the HyPer text manual.

| ID | Size / type | Color | End A | A termination | End B | B termination | Source |
| --- | --- | --- | --- | --- | --- | --- | --- |
| MC-X1 | 18–20 AWG K1 | *K1-25 harness — verify* | HyPer 9 **COIL_RETURN_+** (K1-25) | AMPSEAL 776164-1 pin 25 | K5 **X1** | Gigavac coil | HyPer K1 |
| MC-X2 | 18–20 AWG K1 | *K1-26 harness — verify* | HyPer 9 **DRIVER_OUT_1_−** (K1-26) | AMPSEAL 776164-1 pin 26 | K5 **X2** | Gigavac coil | HyPer K1 |

---

## 11. Dash instrument panel (RPi 5 / PiCAN 3 / SW5)

RPi 5 and PiCAN 3 live at the **front** (dash). They are **not** in the Ready/Precharge path. A Pi crash or a late boot does not drop Orion READY, K2, the isolator, or K4.

**SW5 Dashboard** is a dash SPST on **Always_Hot** so the Pi can boot before the key. Blue Sea **Dash/Pi** is the Always_Hot fused circuit (circuit 4 on the Always_On half of the 5032) — not the Switched / Ready half.

Typical order: SW5 on → wait for the dash → key on. Orion Always_On is already live, so a booted Pi sees BMS CAN1 before READY. If the key comes first, missed startup frames are acceptable; poll Orion for current SOC / voltages / flags and continue.

Turn SW5 **off** when leaving. The Pi will flatten BT1 if left on; K4 / DC-DC only run while Orion is sinking DISCHARGE_enable.

**Display:** official **Raspberry Pi Touch Display 2 10″** (1200×1920, Pi 5 only). DSI FFC for video/touch. The supplied GPIO pigtail feeds the panel from the Pi **5 V / GND** pins (display `J1`). No separate screen PSU.

**5 V:** use the PiCAN 3 **3 A SMPS** (6–20 V in on the screw terminal). That rail also feeds the 10″ panel. Pi 5 + 10″ TD2 + PiCAN is typically ~8–12 W; 3 A is 15 W. Leave USB empty (header power makes the Pi assume 3 A and cap USB at 600 mA). Do **not** also plug USB-C into the Pi. If you see undervoltage, drop brightness or add a 5 A 5 V supply later.

The display pigtail wants the same 5 V header pins the HAT covers. Use a stacking header and pick 5 V/GND off the top, or tap 5 V/GND on the PiCAN to display `J1`. Do not run a second 5 V supply into those pins.

| ID | Size / type | Color | End A | A termination | End B | B termination |
| --- | --- | --- | --- | --- | --- | --- |
| 12-PI | 18 AWG TXL | red | Blue Sea **Dash/Pi** | #8-32 screw | SW5 A | switch terminal |
| 12-PISW | 18 AWG TXL | red | SW5 B | switch terminal | PiCAN 3 **+12 V** | screw terminal |
| 12-PIGND | 18 AWG TXL | black | PiCAN 3 **GND** | screw terminal | chassis GND | ring to chassis |

---

## Not wired on this sheet

| Item | Notes |
| --- | --- |
| Orion **Fan_Monitor_MPI3** pin 9, **Fan_Enable_MPO3** pin 10 | No-connect (leave CWHMIO tails capped) |
| Blue Sea 5032 fused circuits 1, 3 and unused 6 | Unused (circuit 5 is Key_Switch / 12-KEY; Always_Hot circuit 4 is **Dash/Pi**) |
| Tesla module cell taps | Separate Orion tap harness (22 AWG, orange / red / yellow, black grounds) |
| HyPer 9 motor phase / encoder / thermistor | Encoder: red / yellow / green / black as in HyPer manual |
| TSM2500 12 V aux, LED, drive-away, temp | Not on this schematic |

K4 is Omron **G9EJ-1-E-UVD DC12** (see §5). SW5 is the dash **Dashboard** switch for the RPi 5 (see §11).

---

## 12. Bench, one module

One Tesla module (6 cells, about 24 V) instead of the TSM2500 and the HyPer. Unplug both vehicle mates. Do not leave the other four modules in series on these pins: the supply is 24 V and the load is being used at module voltage.

**Discharge.** Rigol **DL3021** (150 V / 40 A / **200 W**) replaces the HyPer on the SB350. Use the **right** housing (pack side). Load **−** to right **−** (HV-10, TB2, black). Load **+** to right **+** (HV-09, TB1, red) through **K2**. Leave the left housing off, so HV-11 / HV-12 and the inverter are open. Return current is HV-01 through the DHAB. At 24 V the 200 W rating is about **8 A**; the 40 A range is past the load.

K2 (T9AP1D52-12) stays on its coil. Pin 2 is READY (**blue**), pin 1 is **DISCHARGE_enable** pin 7 (**blue/white**). The coil is 83 mA. The pin sinks when discharge is allowed, so the contact closes only when READY is up and the BMS is permitting discharge. The HyPer is unplugged for this test and goes back on when the load comes off. The contact is not already the SB350 lead: pin 3 is the precharge breaker on **TB3**, and with the left housing off TB3 is open. For the test, move both contact leads. Pin 3 off CB2 onto SB350 right **+**. Pin 4 off the K1-24 wire onto the DL3021 **+**. Put both leads back when the HyPer goes back on. The NO contact is rated **20 A at 28 V DC**, so 8 A at 24 V is inside the rating. Use a short **14 AWG** lead for both the positive, through the T9A, and the negative to the DL3021. A blue 0.250″ QC fits 14 AWG. The 2/0 does not land on that terminal. The DL3021 input can stay on; K2 is what connects the module.

**12 or 18 cells.** That is about 48 V or 72 V, past the T9A’s 28 V DC rating. Do not move this load onto the Gigavac. The GV200QA-1 power contacts are rated for it, but the **Q** coil is an external-PWM 48 V coil: about 48 V for 50–100 ms to pull in (~0.6 A), then about 11 V to hold. Steady 12 V will not close it, and steady 48 V overheats it. Pin 7 is a 500 mA DC sink, so it cannot drive that coil. The X1 driver (K1-25 / K1-26) is the economizer, and the HyPer is unplugged for this test. Use a second **G9EJ-1-E-UVD DC12** and leave the installed K4 on the DCIS key. Same ratings: 15 A at 400 V DC, coil 100 mA. Coil terminals are **3** and **4**: one to READY (**blue**), the other to pin 7 (**blue/white**). Take K2’s coil off pin 7 so the two coils are not in parallel. Contacts are polarized: SB350 right **+** to terminal **1 (+)**, DL3021 **+** to terminal **2 (−)**. The 200 W load limit is about **4 A** at 48 V and about **3 A** at 72 V. The same spare also covers the one-module test if K2’s precharge leads stay put.

**Charge.** MEAN WELL **RSP-1000-24** (24 V / 40 A / 960 W) replaces the TSM2500 on the vehicle **DJ7031-4.8**. AC input, top → bottom: **L** brown, **N** blue, **PE** green-yellow. That plug is dead until the T92 closes. DC **+** to the module positive (BT2+). DC **−** to **TB2**, not to the module post, so the return stays on HV-01 and the DHAB. 24.0 V is 4.00 V per cell. The trim pot goes high enough to overcharge a Tesla cell; set the voltage before the relay closes.

### CWHMIO pins still to read off the card

| Pin | Function | Color (from card) |
| --- | --- | --- |
| 12 | Ground (expect black) | |
| 18 / 19 | CAN1_H / CAN1_L inner | |

---

## Schematic check (2026-12-23)

Parsed `IH53EV.kicad_sch` after the terminal-block symbol change (**1/4″ studs**, `Terminal_Block+` / `Terminal_Block−`). Gaps left as documented:

- Traction 2/0 is **orange** with red/black heatshrink (vehicle convention; schematic stroke may still show +/−).
- Vehicle DCIS pack HV is **red / black** from the 3-way; factory pigtail stays yellow / gray.
- F5 and F6 are both **MAXI 5006 50 A**; all 10 AWG 12 V is **GXL** (sheet says GLX). Sheet wire key may still mention SGX.
- Precharge PC-01/02/03 has no size label; assigned **18 AWG HV** (T9A QC). CB2 value is **Circuit Breaker 10A**; sheet text is **1Pole_1000V_DC_10Amp**.
- RAC02 / F7 taps: schematic has both **18AWG AC** and **18AWG 300VAC**; same runs as the wire key.
- DC-IN+ is one net with the K4 tap: **10 AWG HV** on breaker → stud, **18 AWG HV** at the tap (DC-K4TAP).
- Circuit_Breaker3 / Circuit_Breaker4 / 2-pole breakers have empty Value fields; ratings are from the reference / nearby text (32 A charger, 10 A DCIS).
- J1772 inlet instance reference is `J1773`.
- Unused: Blue Sea circuits 1, 3 and unused 6, Orion fan pins 9/10, Tesla cell-tap pins, one TB3 **1/4-20** stud, USBConnector-1 stub.
- RPi 5 + PiCAN 3 at the dash. SW5 **Dashboard** feeds them from Always_Hot **Dash/Pi**. Ready/Precharge is not gated.
- HV junction studs: schematic `Terminal_Block+` / `Terminal_Block−` now read **1/4″ studs** plus **5/16″ studs**. TB1 and TB3 are the + symbol; TB2 is the − symbol.
