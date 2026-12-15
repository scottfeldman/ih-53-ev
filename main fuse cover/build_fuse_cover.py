# A25X500 main-fuse finger/debris cover for IH-53 EV.
# Press-fits (light slip) onto the two 3/8-16 standoff studs.
# Blind pockets cap the stud tips (~1 in engagement past the nuts).
# Closed bottom wraps the fuse (full width, straight sides).
# Back-open cable slots at the ends for 2/0. Open back for stands.
# Run inside FreeCAD / freecadcmd. Units: mm. ASCII only.
#
# Install orientation:
#   X = along fuse (left/right), origin at mid-stud
#   Y = 0 at open back (chassis side), +Y toward stud entry face
#   Z = 0 at stud / fuse centerline, +Z up
# Print suggestion: open-back on bed (rotate so -Y faces down).

import math
import os
import struct
import uuid
import zipfile

import FreeCAD as App
import Part

OUT_DIR = "/home/sfeldma/Work/ih-53-ev/main fuse cover"
DOC_NAME = "MainFuseCover"

IN = 25.4

# --- measured / datasheet (A25X225-700 Form 101 fig.3) ---
STUD_CTC = 2.75 * IN          # measured stud center-to-center
STUD_OD = 0.375 * IN          # 3/8-16 (nut takes 9/16 wrench)
STUD_HOLE = 0.395 * IN        # light slip (+0.020 in)
STUD_PROTRUSION = 1.00 * IN   # exposed stud past nut

FUSE_A = 3.84 * IN            # overall length (blade tip to tip)
FUSE_B = 1.50 * IN            # body OD
FUSE_D = 2.91 * IN            # datasheet hole centers (ref only)
FUSE_E = 2.28 * IN            # body length
FUSE_F = 0.41 * IN            # blade hole
FUSE_G = 1.00 * IN            # blade width
FUSE_H = 0.25 * IN            # blade thickness
FUSE_OD = FUSE_B
FUSE_LEN = FUSE_A

CABLE_EXIT = 1.10 * IN        # 2/0 + heatshrink + slight entry angle
SHELF_CLEAR = 1.00 * IN

# --- cover envelope ---
WALL = 3.0
OUTER_L = 5.75 * IN
AIR_GAP = 0.12 * IN
# Tight depth: stud pocket + blade + half body + gap + front wall (no deep tunnel).
OUTER_D = STUD_PROTRUSION + FUSE_H + FUSE_OD / 2.0 + AIR_GAP + WALL + 2.0
Z_TOP = FUSE_OD / 2.0 + AIR_GAP + WALL
Z_BOT = -(FUSE_OD / 2.0 + AIR_GAP + WALL)

BOSS_OD = 0.60 * IN
STUD_CAP = 2.5                # solid wall covering stud tip (mm)
POCKET_DEPTH = STUD_PROTRUSION - 0.05 * IN
BOSS_LEN = POCKET_DEPTH - (WALL - STUD_CAP)
# Cable slots open from the back so the floor stays full-width.
CABLE_SLOT_DEPTH = OUTER_D * 0.70
CORNER_R = 5.0                # vertical outer corners
FOLD_R = 4.0                  # top/front and front/bottom folds

COLOR_COVER = (0.15, 0.15, 0.17)
COLOR_FUSE_BODY = (0.92, 0.88, 0.78)
COLOR_FUSE_BLADE = (0.72, 0.72, 0.74)
COLOR_STUD = (0.75, 0.75, 0.78)


def add_shape(doc, name, shape, color, transparency=0):
    obj = doc.addObject("Part::Feature", name)
    obj.Label = name
    obj.Shape = shape
    if hasattr(obj, "Visibility"):
        obj.Visibility = True
    vo = getattr(obj, "ViewObject", None)
    if vo is not None:
        vo.Visibility = True
        vo.ShapeColor = color
        if transparency:
            vo.Transparency = transparency
    return obj


def rounded_box(x0, x1, y0, y1, z0, z1, r):
    """Axis-aligned box with vertical-edge fillets (r clipped to half-sides)."""
    dx = x1 - x0
    dy = y1 - y0
    dz = z1 - z0
    r = min(r, dx / 2.0 - 0.01, dy / 2.0 - 0.01)
    if r <= 0:
        return Part.makeBox(dx, dy, dz, App.Vector(x0, y0, z0))
    sw = (x0 + r, y0 + r)
    se = (x1 - r, y0 + r)
    ne = (x1 - r, y1 - r)
    nw = (x0 + r, y1 - r)

    def arc(cxy, a0, a1):
        c = App.Vector(cxy[0], cxy[1], z0)
        return Part.ArcOfCircle(
            Part.Circle(c, App.Vector(0, 0, 1), r),
            math.radians(a0),
            math.radians(a1),
        ).toShape()

    def pt(ang, cxy):
        return App.Vector(
            cxy[0] + r * math.cos(math.radians(ang)),
            cxy[1] + r * math.sin(math.radians(ang)),
            z0,
        )

    e = [
        arc(sw, 180.0, 270.0),
        Part.makeLine(pt(270, sw), pt(270, se)),
        arc(se, 270.0, 360.0),
        Part.makeLine(pt(0, se), pt(0, ne)),
        arc(ne, 0.0, 90.0),
        Part.makeLine(pt(90, ne), pt(90, nw)),
        arc(nw, 90.0, 180.0),
        Part.makeLine(pt(180, nw), pt(180, sw)),
    ]
    return Part.Face(Part.Wire(e)).extrude(App.Vector(0, 0, dz))


def vent_slot(x_c, y_c, z0, z1, length, width):
    """Slot through top, long in X."""
    return Part.makeBox(
        length,
        width,
        z1 - z0 + 2.0,
        App.Vector(x_c - length / 2.0, y_c - width / 2.0, z0 - 1.0),
    )


def _pack_rgba(r, g, b, a=1.0):
    """FreeCAD App::Color packed uint32: RRGGBBAA."""
    return (
        (int(r * 255.0 + 0.5) << 24)
        | (int(g * 255.0 + 0.5) << 16)
        | (int(b * 255.0 + 0.5) << 8)
        | int(a * 255.0 + 0.5)
    )


def _shape_appearance_blob(r, g, b, transparency=0.0):
    """Minimal MaterialList version=3 blob (one material)."""
    # File stores packed colors little-endian; diffuse ff555555 => 0x555555FF.
    diffuse = _pack_rgba(r, g, b)
    ambient = _pack_rgba(max(r * 0.35, 0.0), max(g * 0.35, 0.0), max(b * 0.35, 0.0))
    specular = _pack_rgba(0.53, 0.53, 0.53)
    emissive = _pack_rgba(0.0, 0.0, 0.0)
    u = str(uuid.uuid4())
    return b"".join(
        [
            struct.pack("<I", 1),
            struct.pack("<I", diffuse),
            struct.pack("<I", ambient),
            struct.pack("<I", specular),
            struct.pack("<I", emissive),
            struct.pack("<f", 0.9),
            struct.pack("<f", float(transparency)),
            struct.pack("<f", 0.0),
            struct.pack("<f", 0.0),
            struct.pack("<I", len(u)),
            u.encode("ascii"),
        ]
    )


def _color_list_blob(r, g, b):
    return struct.pack("<I", 1) + struct.pack("<I", _pack_rgba(r, g, b))


def _view_provider_xml(name, appearance_file, line_file, point_file, transparency, tree_rank):
    return """        <ViewProvider name="{name}" expanded="0" treeRank="{rank}" Extensions="True">
            <Extensions Count="1">
                <Extension type="Gui::ViewProviderFaceTexture" name="ViewProviderFaceTexture">
                </Extension>
            </Extensions>
            <Properties Count="21" TransientCount="0">
                <Property name="AngularDeflection" type="App::PropertyAngle" status="1">
                    <Float value="28.6499996185302734"/>
                </Property>
                <Property name="BoundingBox" type="App::PropertyBool" status="1">
                    <Bool value="false"/>
                </Property>
                <Property name="Deviation" type="App::PropertyFloatConstraint" status="1">
                    <Float value="0.2000000029802322"/>
                </Property>
                <Property name="DisplayMode" type="App::PropertyEnumeration" status="1">
                    <Integer value="0"/>
                </Property>
                <Property name="DrawStyle" type="App::PropertyEnumeration" status="1">
                    <Integer value="0"/>
                </Property>
                <Property name="Lighting" type="App::PropertyEnumeration" status="1">
                    <Integer value="1"/>
                </Property>
                <Property name="LineColor" type="App::PropertyColor" status="1">
                    <PropertyColor value="421075200"/>
                </Property>
                <Property name="LineColorArray" type="App::PropertyColorList" status="1">
                    <ColorList file="{line}"/>
                </Property>
                <Property name="LineMaterial" type="App::PropertyMaterial" status="1">
                    <PropertyMaterial ambientColor="858993408" diffuseColor="421075200" specularColor="0" emissiveColor="0" shininess="1.0000000000000000" transparency="0.0000000000000000" image="" imagePath="" uuid=""/>
                </Property>
                <Property name="LineWidth" type="App::PropertyFloatConstraint" status="1">
                    <Float value="2.0000000000000000"/>
                </Property>
                <Property name="OnTopWhenSelected" type="App::PropertyEnumeration" status="1">
                    <Integer value="0"/>
                </Property>
                <Property name="PointColor" type="App::PropertyColor" status="1">
                    <PropertyColor value="421075200"/>
                </Property>
                <Property name="PointColorArray" type="App::PropertyColorList" status="1">
                    <ColorList file="{point}"/>
                </Property>
                <Property name="PointMaterial" type="App::PropertyMaterial" status="1">
                    <PropertyMaterial ambientColor="858993408" diffuseColor="421075200" specularColor="0" emissiveColor="0" shininess="1.0000000000000000" transparency="0.0000000000000000" image="" imagePath="" uuid=""/>
                </Property>
                <Property name="PointSize" type="App::PropertyFloatConstraint" status="1">
                    <Float value="2.0000000000000000"/>
                </Property>
                <Property name="Selectable" type="App::PropertyBool" status="1">
                    <Bool value="true"/>
                </Property>
                <Property name="SelectionStyle" type="App::PropertyEnumeration" status="1">
                    <Integer value="0"/>
                </Property>
                <Property name="ShapeAppearance" type="App::PropertyMaterialList" status="1">
                    <MaterialList file="{appearance}" version="3"/>
                </Property>
                <Property name="ShowInTree" type="App::PropertyBool" status="1">
                    <Bool value="true"/>
                </Property>
                <Property name="Transparency" type="App::PropertyPercent" status="1">
                    <Integer value="{transparency}"/>
                </Property>
                <Property name="Visibility" type="App::PropertyBool" status="1">
                    <Bool value="true"/>
                </Property>
            </Properties>
        </ViewProvider>
""".format(
        name=name,
        rank=tree_rank,
        line=line_file,
        point=point_file,
        appearance=appearance_file,
        transparency=int(transparency),
    )


def inject_gui_document(fcstd_path, objects):
    """freecadcmd saves no GuiDocument.xml; without it FreeCAD GUI hides objects."""
    extras = {}
    vp_xml = []
    for i, (name, color, transparency) in enumerate(objects):
        app = "ShapeAppearance" if i == 0 else "ShapeAppearance{}".format(i)
        line = "LineColorArray" if i == 0 else "LineColorArray{}".format(i)
        point = "PointColorArray" if i == 0 else "PointColorArray{}".format(i)
        extras[app] = _shape_appearance_blob(color[0], color[1], color[2], transparency / 100.0)
        extras[line] = _color_list_blob(0.1, 0.1, 0.1)
        extras[point] = _color_list_blob(0.1, 0.1, 0.1)
        vp_xml.append(_view_provider_xml(name, app, line, point, transparency, 1000 + i))

    gui_xml = (
        "<?xml version='1.0' encoding='utf-8'?>\n"
        "<!--\n FreeCAD Document, see https://www.freecad.org for more information...\n-->\n"
        '<Document SchemaVersion="1" HasExpansion="1">\n'
        "    <Expand />\n"
        '    <ViewProviderData Count="{}">\n'
        "{}"
        "    </ViewProviderData>\n"
        '    <Camera settings="OrthographicCamera {{&#10;'
        "  viewportMapping ADJUST_CAMERA&#10;"
        "  position 0 -180 40&#10;"
        "  orientation 0.6 0.6 0.0  0.5&#10;"
        "  nearDistance -200&#10;"
        "  farDistance 400&#10;"
        "  aspectRatio 1&#10;"
        "  focalDistance 200&#10;"
        "  height 200&#10;"
        '&#10;}}&#10;"/>\n'
        "</Document>\n"
    ).format(len(objects), "".join(vp_xml))

    tmp = fcstd_path + ".tmp.zip"
    with zipfile.ZipFile(fcstd_path, "r") as zin:
        with zipfile.ZipFile(tmp, "w", compression=zipfile.ZIP_DEFLATED) as zout:
            for item in zin.infolist():
                if item.filename in ("GuiDocument.xml",) or item.filename.startswith(
                    ("ShapeAppearance", "LineColorArray", "PointColorArray", "thumbnails/")
                ):
                    continue
                zout.writestr(item, zin.read(item.filename))
            zout.writestr("GuiDocument.xml", gui_xml.encode("utf-8"))
            for name, data in extras.items():
                zout.writestr(name, data)
    os.replace(tmp, fcstd_path)


def cable_back_slot(x_center, y0, slot_depth, slot_w):
    """Cable slot open at the back face, round closed end toward the front.
    Does not notch the floor, so bottom stays as wide as the top."""
    r = slot_w / 2.0
    x_cut = WALL + 8.0
    straight = Part.makeBox(
        x_cut,
        slot_depth + 1.0,
        slot_w,
        App.Vector(x_center - x_cut / 2.0, y0 - 1.0, -r),
    )
    round_end = Part.makeCylinder(
        r,
        x_cut,
        App.Vector(x_center - x_cut / 2.0, y0 - 1.0 + slot_depth, 0.0),
        App.Vector(1, 0, 0),
    )
    return straight.fuse(round_end)


def _edge_center(edge):
    bb = edge.BoundBox
    return App.Vector(
        (bb.XMin + bb.XMax) / 2.0,
        (bb.YMin + bb.YMax) / 2.0,
        (bb.ZMin + bb.ZMax) / 2.0,
    )


def fillet_outer_box(box, x0, x1, y0, y1, z0, z1, corner_r, fold_r):
    """Round vertical corners and the top/front + front/bottom folds."""
    tol = 0.25
    h = z1 - z0
    w = x1 - x0

    corner_edges = []
    for edge in box.Edges:
        bb = edge.BoundBox
        if bb.XLength <= tol and bb.YLength <= tol and bb.ZLength >= h - tol:
            corner_edges.append(edge)
    if corner_edges:
        box = box.makeFillet(corner_r, corner_edges)

    # After corner fillets, front folds are shorter in X but still sharp lines on Y/Z.
    front_folds = []
    for edge in box.Edges:
        bb = edge.BoundBox
        c = _edge_center(edge)
        if abs(c.y - y1) > tol:
            continue
        if abs(c.z - z1) > tol and abs(c.z - z0) > tol:
            continue
        if bb.XLength < w * 0.4:
            continue
        if bb.YLength > tol or bb.ZLength > tol:
            continue
        front_folds.append(edge)
    if front_folds:
        box = box.makeFillet(fold_r, front_folds)
    return box


def make_a25x500_fuse(blade_y):
    """Form 101 blade fuse: ceramic body + end bands + bolted blades. Not for print."""
    body_len = FUSE_E
    cy = blade_y + FUSE_H / 2.0
    body = Part.makeCylinder(
        FUSE_B / 2.0,
        body_len,
        App.Vector(-body_len / 2.0, cy, 0.0),
        App.Vector(1, 0, 0),
    )
    band_l = 0.12 * IN
    band_od = FUSE_B + 0.04 * IN
    for side in (-1.0, 1.0):
        x_start = -body_len / 2.0 if side < 0 else body_len / 2.0 - band_l
        band = Part.makeCylinder(
            band_od / 2.0,
            band_l,
            App.Vector(x_start, cy, 0.0),
            App.Vector(1, 0, 0),
        )
        body = body.fuse(band)

    # Blades tip-to-tip = FUSE_A; holes on measured stud CTC.
    blades = None
    for side in (-1.0, 1.0):
        x_inner = side * (body_len / 2.0 - 0.05 * IN)
        x_outer = side * (FUSE_A / 2.0)
        x0b = min(x_inner, x_outer)
        x1b = max(x_inner, x_outer)
        blade = Part.makeBox(
            x1b - x0b,
            FUSE_H,
            FUSE_G,
            App.Vector(x0b, blade_y, -FUSE_G / 2.0),
        )
        hole = Part.makeCylinder(
            FUSE_F / 2.0,
            FUSE_H + 2.0,
            App.Vector(side * (STUD_CTC / 2.0), blade_y - 1.0, 0.0),
            App.Vector(0, 1, 0),
        )
        blade = blade.cut(hole)
        blades = blade if blades is None else blades.fuse(blade)

    return body.removeSplitter(), blades.removeSplitter()


def build():
    for d in list(App.listDocuments().keys()):
        if d == DOC_NAME or d.startswith(DOC_NAME):
            App.closeDocument(d)
    doc = App.newDocument(DOC_NAME)

    x0 = -OUTER_L / 2.0
    x1 = OUTER_L / 2.0
    y0 = 0.0
    y1 = OUTER_D
    z0 = Z_BOT
    z1 = Z_TOP

    # Straight-sided shell with rounded vertical corners + front folds. Open back.
    outer = Part.makeBox(x1 - x0, y1 - y0, z1 - z0, App.Vector(x0, y0, z0))
    outer = fillet_outer_box(outer, x0, x1, y0, y1, z0, z1, CORNER_R, FOLD_R)
    cavity = Part.makeBox(
        (x1 - WALL) - (x0 + WALL),
        (y1 - WALL) - (-1.0),
        (z1 - WALL) - (z0 + WALL),
        App.Vector(x0 + WALL, -1.0, z0 + WALL),
    )
    shell = outer.cut(cavity)

    # Back-open cable slots in the end walls (floor stays full width).
    for side in (-1.0, 1.0):
        shell = shell.cut(
            cable_back_slot(side * (OUTER_L / 2.0), y0, CABLE_SLOT_DEPTH, CABLE_EXIT)
        )

    # Blind stud pockets ~1 in deep; front face stays solid over the tips.
    front_y = y1 - WALL
    for side in (-1.0, 1.0):
        sx = side * (STUD_CTC / 2.0)
        boss = Part.makeCylinder(
            BOSS_OD / 2.0,
            BOSS_LEN,
            App.Vector(sx, front_y - BOSS_LEN, 0.0),
            App.Vector(0, 1, 0),
        )
        shell = shell.fuse(boss)
        pocket = Part.makeCylinder(
            STUD_HOLE / 2.0,
            POCKET_DEPTH,
            App.Vector(sx, front_y - BOSS_LEN, 0.0),
            App.Vector(0, 1, 0),
        )
        shell = shell.cut(pocket)

    shell = shell.removeSplitter()
    add_shape(doc, "FuseCover", shell, COLOR_COVER)

    stud_end_y = y1 - STUD_CAP - 0.5
    blade_y = stud_end_y - STUD_PROTRUSION - FUSE_H
    for side in (-1.0, 1.0):
        sx = side * (STUD_CTC / 2.0)
        stud = Part.makeCylinder(
            STUD_OD / 2.0,
            stud_end_y - (-5.0),
            App.Vector(sx, -5.0, 0.0),
            App.Vector(0, 1, 0),
        )
        add_shape(
            doc,
            "RefStud_{}".format("L" if side < 0 else "R"),
            stud,
            COLOR_STUD,
            70,
        )

    fuse_body, fuse_blades = make_a25x500_fuse(blade_y)
    add_shape(doc, "RefFuseBody", fuse_body, COLOR_FUSE_BODY, 50)
    add_shape(doc, "RefFuseBlades", fuse_blades, COLOR_FUSE_BLADE, 40)

    doc.recompute()

    os.makedirs(OUT_DIR, exist_ok=True)
    fcstd = os.path.join(OUT_DIR, "main fuse cover.FCStd")
    stl = os.path.join(OUT_DIR, "FuseCover.stl")
    step = os.path.join(OUT_DIR, "FuseCover.step")
    doc.saveAs(fcstd)
    inject_gui_document(
        fcstd,
        [
            ("FuseCover", COLOR_COVER, 0),
            ("RefStud_L", COLOR_STUD, 70),
            ("RefStud_R", COLOR_STUD, 70),
            ("RefFuseBody", COLOR_FUSE_BODY, 50),
            ("RefFuseBlades", COLOR_FUSE_BLADE, 40),
        ],
    )
    shell.exportStl(stl)
    shell.exportStep(step)

    bb = shell.BoundBox
    print("Saved", fcstd)
    print("Saved", stl)
    print("Saved", step)
    print(
        "bbox X {:.1f}:{:.1f} Y {:.1f}:{:.1f} Z {:.1f}:{:.1f} mm".format(
            bb.XMin, bb.XMax, bb.YMin, bb.YMax, bb.ZMin, bb.ZMax
        )
    )
    print(
        "stud CTC {:.2f} mm  hole {:.2f} mm  blind depth {:.1f} mm  tip cap {:.1f} mm".format(
            STUD_CTC, STUD_HOLE, POCKET_DEPTH, STUD_CAP
        )
    )
    print(
        "outer L {:.1f} D {:.1f} H {:.1f} mm  cable slot {:.1f} mm".format(
            OUTER_L, OUTER_D, z1 - z0, CABLE_EXIT
        )
    )
    print(
        "fuse body {:.1f} OD x {:.1f} L  blades {:.2f} thk".format(FUSE_B, FUSE_E, FUSE_H)
    )
    return doc


# freecadcmd file.py does not always set __name__ to "__main__"
build()
