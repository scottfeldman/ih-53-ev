# A25X500 main-fuse finger/debris cover for IH-53 EV.
# Press-fits (light slip) onto the two 3/8-16 standoff studs.
# Blind pockets cap the stud tips (~1 in engagement past the nuts).
# Closed bottom wraps the fuse (full width, straight sides).
# Back-open cable slots at the ends for 2/0. Open back for stands.
# Flush "MAIN FUSE" on the front for Bambu AMS (body orange, letters black).
# Run inside FreeCAD / freecadcmd. Units: mm. ASCII only.
#
# Install orientation:
#   X = along fuse (left/right), origin at mid-stud
#   Y = 0 at open back (chassis side), +Y toward stud entry face
#   Z = 0 at stud / fuse centerline, +Z up
# Print: front face on the bed so AMS can print black letters in the first
# layers. Load FuseCover_Body.stl + FuseCover_Letters.stl as one multi-part
# object; assign orange / black; keep relative position.

import math
import os
import struct
import uuid
import zipfile

import FreeCAD as App
import MeshPart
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
OUTER_L = 6.75 * IN           # was 5.75; +1.00 in
AIR_GAP = 0.12 * IN
# Tight depth: stud pocket + blade + half body + gap + front wall (no deep tunnel).
OUTER_D = STUD_PROTRUSION + FUSE_H + FUSE_OD / 2.0 + AIR_GAP + WALL + 2.0
# Height +0.50 in total, pockets stay on Z=0 (+0.25 top / -0.25 bottom).
Z_TOP = FUSE_OD / 2.0 + AIR_GAP + WALL + 0.25 * IN
Z_BOT = -(FUSE_OD / 2.0 + AIR_GAP + WALL + 0.25 * IN)

BOSS_OD = 0.60 * IN
STUD_CAP = 2.5                # solid wall covering stud tip (mm)
POCKET_DEPTH = STUD_PROTRUSION - 0.05 * IN
BOSS_LEN = POCKET_DEPTH - (WALL - STUD_CAP)
# Cable slots open from the back so the floor stays full-width.
CABLE_SLOT_DEPTH = OUTER_D * 0.70
CABLE_SLOT_Z = -0.25 * IN     # slots moved down 1/4 in from centerline
CORNER_R = 5.0                # vertical outer corners
FOLD_R = 4.0                  # top/front and front/bottom folds

# Flush "MAIN FUSE" embedded in the front face (AMS / multi-material)
LABEL_TEXT = "MAIN FUSE"
LABEL_FONT = "/usr/share/fonts/liberation/LiberationSans-Bold.ttf"
LABEL_SIZE = 14.0             # mm font height
LABEL_DEPTH = 0.8             # mm into front face (~2-4 layers)

COLOR_BODY = (1.0, 0.45, 0.08)      # print orange
COLOR_LETTERS = (0.05, 0.05, 0.05)  # print black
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


def _mesh_from_shape(shape, deflection=0.15):
    mesh = MeshPart.meshFromShape(
        Shape=shape,
        LinearDeflection=deflection,
        AngularDeflection=0.5,
    )
    points, facets = mesh.Topology
    return points, facets


def _rgb_to_displaycolor(rgb):
    """3MF basematerials displaycolor #RRGGBBAA."""
    r = int(max(0.0, min(1.0, rgb[0])) * 255.0 + 0.5)
    g = int(max(0.0, min(1.0, rgb[1])) * 255.0 + 0.5)
    b = int(max(0.0, min(1.0, rgb[2])) * 255.0 + 0.5)
    return "#{:02X}{:02X}{:02X}FF".format(r, g, b)


def _3mf_object_xml(obj_id, name, mat_pid, mat_index, points, facets):
    lines = [
        '  <object id="{}" name="{}" type="model" pid="{}" pindex="{}">'.format(
            obj_id, name, mat_pid, mat_index
        ),
        "   <mesh>",
        "    <vertices>",
    ]
    for p in points:
        lines.append(
            '     <vertex x="{:.5f}" y="{:.5f}" z="{:.5f}" />'.format(p.x, p.y, p.z)
        )
    lines.append("    </vertices>")
    lines.append("    <triangles>")
    for a, b, c in facets:
        lines.append(
            '     <triangle v1="{}" v2="{}" v3="{}" />'.format(a, b, c)
        )
    lines.append("    </triangles>")
    lines.append("   </mesh>")
    lines.append("  </object>")
    return "\n".join(lines)


def export_ams_3mf(path, body_shape, letters_shape):
    """Write a multi-object 3MF so Bambu Studio can assign two filaments.

    FreeCAD's single-object 3MF merge is why both parts land on filament 1.
    This file has two model objects + orange/black basematerials.
    """
    body_pts, body_tris = _mesh_from_shape(body_shape)
    letter_pts, letter_tris = _mesh_from_shape(letters_shape, deflection=0.08)

    mat_pid = 1
    body_id = 2
    letters_id = 3
    model = "\n".join(
        [
            '<?xml version="1.0" encoding="UTF-8"?>',
            '<model unit="millimeter" xml:lang="en-US" '
            'xmlns="http://schemas.microsoft.com/3dmanufacturing/core/2015/02" '
            'xmlns:m="http://schemas.microsoft.com/3dmanufacturing/material/2015/02">',
            " <metadata name=\"Application\">ih-53-ev FuseCover AMS export</metadata>",
            " <resources>",
            '  <basematerials id="{}">'.format(mat_pid),
            '   <base name="Orange" displaycolor="{}" />'.format(
                _rgb_to_displaycolor(COLOR_BODY)
            ),
            '   <base name="Black" displaycolor="{}" />'.format(
                _rgb_to_displaycolor(COLOR_LETTERS)
            ),
            "  </basematerials>",
            _3mf_object_xml(body_id, "FuseCover_Body", mat_pid, 0, body_pts, body_tris),
            _3mf_object_xml(
                letters_id, "FuseCover_Letters", mat_pid, 1, letter_pts, letter_tris
            ),
            " </resources>",
            " <build>",
            # Separate build items => Bambu can load as one object with two parts.
            '  <item objectid="{}" />'.format(body_id),
            '  <item objectid="{}" />'.format(letters_id),
            " </build>",
            "</model>",
            "",
        ]
    )

    content_types = """<?xml version="1.0" encoding="UTF-8"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
 <Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
 <Default Extension="model" ContentType="application/vnd.ms-package.3dmanufacturing-3dmodel+xml"/>
</Types>
"""
    rels = """<?xml version="1.0" encoding="UTF-8"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
 <Relationship Target="/3D/3dmodel.model" Id="rel0" Type="http://schemas.microsoft.com/3dmanufacturing/2013/01/3dmodel"/>
</Relationships>
"""
    with zipfile.ZipFile(path, "w", compression=zipfile.ZIP_DEFLATED) as zf:
        zf.writestr("[Content_Types].xml", content_types)
        zf.writestr("_rels/.rels", rels)
        zf.writestr("3D/3dmodel.model", model)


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


def cable_back_slot(x_center, y0, slot_depth, slot_w, z_center=0.0):
    """Cable slot open at the back face, round closed end toward the front.
    Does not notch the floor, so bottom stays as wide as the top."""
    r = slot_w / 2.0
    x_cut = WALL + 8.0
    straight = Part.makeBox(
        x_cut,
        slot_depth + 1.0,
        slot_w,
        App.Vector(x_center - x_cut / 2.0, y0 - 1.0, z_center - r),
    )
    round_end = Part.makeCylinder(
        r,
        x_cut,
        App.Vector(x_center - x_cut / 2.0, y0 - 1.0 + slot_depth, z_center),
        App.Vector(1, 0, 0),
    )
    return straight.fuse(round_end)


def front_label_solid(text, font_path, size, depth):
    """Letter solids for the front face: readable from outside (+Y), thickness -Y."""
    chars = Part.makeWireString(text, font_path, size, 0.0)
    solids = []
    for char_wires in chars:
        if not char_wires:
            continue
        # ShapeString lies in XY (letter height along +Y). Map to XZ on the front.
        face = Part.Face(char_wires)
        face.rotate(App.Vector(0, 0, 0), App.Vector(1, 0, 0), 90.0)
        # Extrude into the part (-Y); outer face sits at Y=0 before placement.
        solids.append(face.extrude(App.Vector(0, -depth, 0)))
    label = solids[0]
    for s in solids[1:]:
        label = label.fuse(s)
    label = label.removeSplitter()
    # Mirror in X so text reads correctly when viewing the front from outside
    # (outward normal +Y: right x up must equal +Y, not -Y).
    mat = App.Matrix()
    mat.scale(-1.0, 1.0, 1.0)
    return label.transformGeometry(mat)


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
            cable_back_slot(
                side * (OUTER_L / 2.0),
                y0,
                CABLE_SLOT_DEPTH,
                CABLE_EXIT,
                CABLE_SLOT_Z,
            )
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

    # Flush "MAIN FUSE" on the front: cut from body, separate letter solids for AMS.
    def _place_front_label(solid):
        bb = solid.BoundBox
        solid.translate(
            App.Vector(
                -(bb.XMin + bb.XMax) / 2.0,
                y1 - bb.YMax,
                -(bb.ZMin + bb.ZMax) / 2.0,
            )
        )
        return solid

    letters = _place_front_label(
        front_label_solid(LABEL_TEXT, LABEL_FONT, LABEL_SIZE, LABEL_DEPTH)
    )
    # Slightly deeper cutter so the recess clears the outer face cleanly.
    cutter = _place_front_label(
        front_label_solid(LABEL_TEXT, LABEL_FONT, LABEL_SIZE, LABEL_DEPTH + 0.15)
    )
    body = shell.cut(cutter).removeSplitter()
    letters = letters.removeSplitter()

    add_shape(doc, "FuseCover_Body", body, COLOR_BODY)
    add_shape(doc, "FuseCover_Letters", letters, COLOR_LETTERS)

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
    stl_body = os.path.join(OUT_DIR, "FuseCover_Body.stl")
    stl_letters = os.path.join(OUT_DIR, "FuseCover_Letters.stl")
    stl_preview = os.path.join(OUT_DIR, "FuseCover.stl")
    step = os.path.join(OUT_DIR, "FuseCover.step")
    doc.saveAs(fcstd)
    inject_gui_document(
        fcstd,
        [
            ("FuseCover_Body", COLOR_BODY, 0),
            ("FuseCover_Letters", COLOR_LETTERS, 0),
            ("RefStud_L", COLOR_STUD, 70),
            ("RefStud_R", COLOR_STUD, 70),
            ("RefFuseBody", COLOR_FUSE_BODY, 50),
            ("RefFuseBlades", COLOR_FUSE_BLADE, 40),
        ],
    )
    body.exportStl(stl_body)
    letters.exportStl(stl_letters)
    # Combined preview mesh (same coords) for a quick single-file look.
    body.fuse(letters).exportStl(stl_preview)
    body.fuse(letters).exportStep(step)
    ams_3mf = os.path.join(OUT_DIR, "FuseCover_AMS.3mf")
    export_ams_3mf(ams_3mf, body, letters)

    bb = body.BoundBox
    print("Saved", fcstd)
    print("Saved", stl_body, "(orange body)")
    print("Saved", stl_letters, "(black letters)")
    print("Saved", ams_3mf, "(two objects for Bambu AMS)")
    print("Saved", stl_preview)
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
