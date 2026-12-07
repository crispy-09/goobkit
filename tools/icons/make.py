#!/usr/bin/env python3
"""Draws the Goob apps' icons: the app icons (a flat dark tile with the app's mark in pale green and a ":3" face),
the menu bar / tray marks, and GoobLink's menu bar phone at each battery level.

    python3 make.py <out folder>        needs rsvg-convert (librsvg) and, for GoobBar's .icns, iconutil (macOS)

Writes <out>/<app>/: appicon.png (1024), appicon.icon/ (Icon Composer: the tile is the fill, the mark one layer),
tray.svg, tray-template.png (36 px, black: a macOS template image), tray.png (32 px, the app icon), and for
link battery/*.png (36 px templates). Copy them into each app's build/ folder (build/tray/ for the tray files).
"""
import json, os, subprocess, sys

OUT = sys.argv[1]
TILE, MARK = "#2e2f29", "#a2b883"

def face(cx, cy, s, c, sw=None):
    sw = sw or 0.2 * s
    return (f'<circle cx="{cx-0.95*s}" cy="{cy-0.4*s}" r="{0.24*s}" fill="{c}"/><circle cx="{cx+0.95*s}" cy="{cy-0.4*s}" r="{0.24*s}" fill="{c}"/>'
            f'<path d="M{cx-0.8*s},{cy+0.2*s} q{0.4*s},{0.62*s} {0.8*s},0 q{0.4*s},{0.62*s} {0.8*s},0" fill="none" stroke="{c}" stroke-width="{sw}" stroke-linecap="round" stroke-linejoin="round"/>')

g, f = MARK, TILE
MARKS = {
    "music": f'<path d="M262,560 A250,250 0 0 1 762,560" fill="none" stroke="{g}" stroke-width="46" stroke-linecap="round"/>'
             f'<rect x="216" y="486" width="92" height="190" rx="44" fill="{g}"/><rect x="716" y="486" width="92" height="190" rx="44" fill="{g}"/>' + face(512, 580, 104, g),
    "link": f'<rect x="238" y="322" width="440" height="296" rx="40" fill="{g}" fill-opacity="0.3" stroke="{g}" stroke-width="34"/>'
            f'<rect x="184" y="640" width="548" height="44" rx="22" fill="{g}"/>'
            f'<rect x="556" y="396" width="250" height="356" rx="58" fill="{g}" stroke="{f}" stroke-width="26"/>' + face(681, 574, 58, f),
    "messages": f'<rect x="222" y="262" width="580" height="400" rx="130" fill="{g}"/><path d="M330,620 L300,790 Q296,812 318,800 L500,650 Z" fill="{g}"/>' + face(512, 468, 105, f),
    "bar": f'<rect x="150" y="404" width="724" height="216" rx="66" fill="{g}"/>' + face(512, 516, 62, f),
}

def svg(inner, box="0 0 1024 1024", defs=""):
    return f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="{box}">{defs}{inner}</svg>'

def appicon(mark):
    defs = '<defs><filter id="sh" x="-20%" y="-20%" width="140%" height="140%"><feDropShadow dx="0" dy="12" stdDeviation="14" flood-opacity="0.28"/></filter></defs>'
    return svg(f'<rect x="100" y="100" width="824" height="824" rx="186" fill="{TILE}" filter="url(#sh)"/>'
               f'<rect x="101.5" y="101.5" width="821" height="821" rx="185" fill="none" stroke="#fff" stroke-opacity="0.12" stroke-width="3"/>' + mark, defs=defs)

def tface(cx, cy, s, c): return face(cx, cy, s, c, sw=0.42 * s)

def phone(c, inner=""):
    return f'<rect x="4.75" y="1.25" width="8.5" height="15.5" rx="2.4" fill="none" stroke="{c}" stroke-width="1.5"/>' + inner

def tray(kind, c="#000"):
    if kind == "messages":
        return f'<path d="M5,2.5 h8 a3,3 0 0 1 3,3 v4.5 a3,3 0 0 1 -3,3 h-4.2 l-3.3,2.9 v-2.9 h-0.5 a3,3 0 0 1 -3,-3 v-4.5 a3,3 0 0 1 3,-3 z" fill="none" stroke="{c}" stroke-width="1.5" stroke-linejoin="round"/>' + tface(9, 8, 2.1, c)
    if kind == "music":
        return f'<path d="M3,10.5 a6,6 0 0 1 12,0" fill="none" stroke="{c}" stroke-width="1.5" stroke-linecap="round"/><rect x="1.7" y="9.3" width="3" height="5.6" rx="1.4" fill="{c}"/><rect x="13.3" y="9.3" width="3" height="5.6" rx="1.4" fill="{c}"/>' + tface(9, 11.6, 1.9, c)
    if kind == "bar":
        return f'<rect x="1.2" y="5.6" width="15.6" height="6.8" rx="2.6" fill="none" stroke="{c}" stroke-width="1.5"/>' + tface(9, 9.2, 1.5, c)
    return phone(c, tface(9, 8.6, 1.45, c))  # link: the phone with the face (battery not known)

def battery(level=None, charging=False, away=False, c="#000"):
    """GoobLink's menu bar phone: filled from the bottom by the battery level; while charging a bolt inside it, cut
    out of the fill and solid above it; dim and struck through while the phone is away. A little wider than the
    plain mark's phone, for the bolt."""
    body = f'<rect x="4.25" y="1.25" width="9.5" height="15.5" rx="2.5" fill="none" stroke="{c}" stroke-width="1.5"/>'
    if away:
        return f'<g opacity="0.45">{body}<path d="M2.5,15.5 L15.5,2.5" stroke="{c}" stroke-width="1.5" stroke-linecap="round"/></g>'
    h = max(1.2, 11.2 * level / 100)
    top = 15.0 - h
    if not charging:
        return body + f'<rect x="6.2" y="{top}" width="5.6" height="{h}" rx="0.9" fill="{c}"/>'
    bolt = "M10.3,4.6 L6.9,9.6 H8.8 L7.7,13.4 L11.1,8.4 H9.2 Z"
    return (body + f'<defs><mask id="m"><rect width="18" height="18" fill="#fff"/><path d="{bolt}" fill="#000" stroke="#000" stroke-width="0.5" stroke-linejoin="round"/></mask>'
            f'<clipPath id="c"><rect x="0" y="0" width="18" height="{top}"/></clipPath></defs>'
            f'<rect x="6.2" y="{top}" width="5.6" height="{h}" rx="0.9" fill="{c}" mask="url(#m)"/>'
            f'<path d="{bolt}" fill="{c}" clip-path="url(#c)"/>')

def write(path, text):
    os.makedirs(os.path.dirname(path), exist_ok=True)
    open(path, "w").write(text)

def png(src, dst, px):
    os.makedirs(os.path.dirname(dst), exist_ok=True)
    subprocess.run(["rsvg-convert", "-w", str(px), "-h", str(px), src, "-o", dst], check=True)

def rgb(hexc): return ",".join(f"{int(hexc[i:i+2], 16)/255:.5f}" for i in (1, 3, 5))

for app, mark in MARKS.items():
    d = f"{OUT}/{app}"
    write(f"{d}/appicon.svg", appicon(mark))
    png(f"{d}/appicon.svg", f"{d}/appicon.png", 1024)
    # Icon Composer: the system draws the tile (the fill) and its shape; the mark is drawn for an 824-point tile on
    # a 1024 canvas, hence the scale. No glass: no specular edge, no translucency, no shadow.
    write(f"{d}/appicon.icon/Assets/mark.svg", svg(mark))
    write(f"{d}/appicon.icon/icon.json", json.dumps({
        "fill": {"solid": f"srgb:{rgb(TILE)},1.00000"},
        "groups": [{"layers": [{"image-name": "mark.svg", "name": "mark",
                                "position": {"scale": 1.243, "translation-in-points": [0.0, 0.0]}}],
                    "shadow": {"kind": "none", "opacity": 0.0}, "specular": False,
                    "translucency": {"enabled": False, "value": 0.5}}],
        "supported-platforms": {"circles": ["watchOS"], "squares": "shared"}}, indent=2) + "\n")
    write(f"{d}/tray.svg", svg(tray(app), "0 0 18 18"))
    png(f"{d}/tray.svg", f"{d}/tray-template.png", 36)
    png(f"{d}/appicon.svg", f"{d}/tray.png", 32)

b = f"{OUT}/link/battery"
states = {"away": battery(away=True)}
for lv in range(0, 101, 10):
    states[f"{lv:03d}"] = battery(lv)
    states[f"{lv:03d}-charging"] = battery(lv, charging=True)
for name, inner in states.items():
    write(f"{b}/{name}.svg", svg(inner, "0 0 18 18"))
    png(f"{b}/{name}.svg", f"{b}/{name}.png", 36)
    os.remove(f"{b}/{name}.svg")

if sys.platform == "darwin":  # GoobBar isn't a Wails app: it takes a plain .icns
    d = f"{OUT}/bar"; s = f"{d}/AppIcon.iconset"; os.makedirs(s, exist_ok=True)
    for px in (16, 32, 128, 256, 512):
        png(f"{d}/appicon.svg", f"{s}/icon_{px}x{px}.png", px)
        png(f"{d}/appicon.svg", f"{s}/icon_{px}x{px}@2x.png", px * 2)
    subprocess.run(["iconutil", "-c", "icns", s, "-o", f"{d}/AppIcon.icns"], check=True)
