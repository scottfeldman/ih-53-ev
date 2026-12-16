# Main fuse cover

3D-printed finger/debris cover for the A25X500 main fuse on insulated standoffs.

Press-fits (light slip) onto the two 3/8-16 studs, wraps the fuse body, and has back-open slots for 2/0 cables. Flush **MAIN FUSE** lettering on the front is meant for Bambu AMS two-color printing (orange body, black letters).

![Main fuse cover front (orange body, black letters)](preview.png)

![Main fuse cover backside with fuse/studs reference](preview-back.png)

## Build

Needs FreeCAD with `freecadcmd` on `PATH`.

From the repo root:

```bash
freecadcmd "main fuse cover/build_fuse_cover.py"
```

Or from this directory:

```bash
freecadcmd build_fuse_cover.py
```

Re-running the script rebuilds the FreeCAD document and overwrites the export files. Manual edits in the `.FCStd` are not preserved.

### Outputs

| File | Use |
|------|-----|
| `FuseCover_AMS.3mf` | **Print this** — two objects for Bambu Studio / AMS |
| `main fuse cover.FCStd` | Editable FreeCAD model (cover + reference fuse/studs) |
| `FuseCover.stl` | Single-mesh preview |
| `FuseCover.step` | CAD exchange |

## Print (Bambu AMS)

1. Open `FuseCover_AMS.3mf` in Bambu Studio.
2. Map materials: **FuseCover_Body** → orange, **FuseCover_Letters** → black (e.g. PLA Basic).
3. Orient so the **front face** (lettering) is on the bed.
4. Slice and print.

PETG is a better long-term choice near a warm high-current fuse; PLA is fine for a fit check.

## Key dimensions (parametric in `build_fuse_cover.py`)

- Stud CTC: 2.750″ (measured)
- Stud: 3/8-16, blind pockets ~1″ deep with capped tips
- Fuse: A25X500 Form 101 (1.50″ Ø body)
- Cable slots: 2/0, open from the back, shifted 1/4″ below centerline
