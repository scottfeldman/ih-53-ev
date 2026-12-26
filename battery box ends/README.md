# Battery box ends

3D-printed end caps for the traction battery boxes. These replace the current steel caps. First model is the open rectangular cap only: it slips over the outside of the box end.

![Battery box end cap](preview.png)

![Looking into the cap](preview-inside.png)

## Fit (first pass)

| | |
|---|---|
| Box end (outside) | 12-1/2″ × 10-1/4″ (317.50 × 260.35 mm) |
| Cap inside | same as the box end (`fit_clearance` = 0) |
| Wall / face thickness | 2.66 mm |
| Skirt height | 1-1/2″ (38.10 mm), same on all four sides |
| Cap outside | 322.82 × 265.67 × 40.76 mm |
| Side notches | 8.5 mm wide × 18 mm deep, on the left and right skirts beside the selected top skirt |
| Skirt slots | 7.45 mm × 13 mm, 3.2 mm from the skirt rim, on the top, left, and right skirts |
| Corner fillets | 2 mm inside and outside on the skirt corners and where the skirts meet the face |

The notches sit on the two side skirts, starting at the inside face of the top skirt. Depth is measured down from the skirt rim. The top corners flare outward so the mouth opens at the rim, and the bottom stays square. The open side uses `notch_r` (2 mm). The lip beside the top skirt uses `notch_lip_r` (0.5 mm), small enough to leave the 2 mm outside corner fillet. `notch_width`, `notch_depth`, `notch_r`, and `notch_lip_r` are user parameters.

Skirt corners and the skirt-to-face edges are filleted inside and outside. `inside_r` and `outside_r` are both 2 mm.

The slots run down the skirts, with the 13 mm length vertical. The top skirt has three: centre, and 125.5 mm left and right of centre. Each side skirt has two, 35 mm in from the outside faces of the top and bottom skirts. Slot size and placement are user parameters (`slot_d`, `slot_len`, `slot_edge`, `top_hole_pitch`, `side_hole_inset`).

![Side-skirt notch](preview-notch.png)

![Skirt slotted holes](preview-slots.png)

Driving sizes live as user parameters in `battery box end.sc`. Raise `fit_clearance` when we have a print-fit number; the inner opening grows by twice that value.

The inside of the face has a 12 mm × 4 mm cross. `battery box end.sc` has two configurations: **One piece** is the whole cap with that cross, and **Four pieces** splits the cap and the cross for a P1S. The long split is 45 mm off centre so it misses the middle top slot. The short split is through the middle. Each face joint is 6.66 mm tall. The ribs stand 4 mm into the cap, so they meet the box end before the face does. The skirt cuts stay 2.66 mm thick.

## Files

| File | Use |
|------|-----|
| `battery box end.sc` | Editable SolidCraft model. Configurations: One piece, Four pieces |
| `BatteryBoxEndCap.3mf` | One-piece print mesh, closed face on the bed |
| `BatteryBoxEndCap.stl` | Same orientation as the 3MF |
| `BatteryBoxEndCap.step` | One-piece CAD exchange |
| `BatteryBoxEndCap-test.3mf` | P1S fit-test corner, closed face on the bed |
| `battery box end test.sc` | Editable test-corner cut from the full cap |
| `BatteryBoxEndCap-split.3mf` | Four-piece print mesh from the main model, each closed face on the bed |
| `BatteryBoxEndCap-split.step` | Same four pieces for CAD |

Print with the closed face on the bed so the 1-1/2″ skirts stand up and need no supports.

For a P1S print, use `BatteryBoxEndCap-split.3mf`. To rebuild those pieces in SolidCraft, switch `battery box end.sc` to the **Four pieces** configuration.

![Split cap with glue cross](preview-split.png)

`BatteryBoxEndCap-test.3mf` is a 70 mm corner of the same cap for a P1S fit check. It keeps the inside corner, wall thickness, notch, and one slot on each skirt.

This cap is about 12.71″ × 10.46″. Confirm the printer bed before slicing a full-size part.
