#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Mirrors the real UI: night-blue sarau stage with a gold spotlight cone on
the left, the evening programme as a dashed timeline on the right.
"""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
GOLD = (250, 204, 21)
INDIGO = (129, 140, 248)
SKY = (56, 189, 248)
INK = (233, 237, 255)
MUTED = (170, 184, 232)

ACTS = [
    ("1. Alfama viewpoint", "Fernando Pessoa", True),
    ("2. Graca square at dusk", "Eugenio de Andrade", False),
    ("3. Chiado cafe table", "Mario de Sa-Carneiro", True),
    ("4. Bairro Alto window", "Florbela Espanca", True),
    ("5. Estrela garden bench", "Cesario Verde", False),
]


def font(size, bold=False):
    name = "DejaVuSerif-Bold.ttf" if bold else "DejaVuSerif.ttf"
    p = "/usr/share/fonts/truetype/dejavu/" + name
    if os.path.exists(p):
        return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (5, 10, 30))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(5 + int(9 * y / H), 10 + int(12 * y / H), 30 + int(30 * y / H)))
    d.ellipse([-220, -260, 480, 300], fill=INDIGO + (48,))
    # header pills
    d.rounded_rectangle([48, 34, 420, 90], 28, fill=(148, 163, 255, 26), outline=INDIGO + (90,))
    d.text((74, 48), "ARA 1336 · SARAU", font=font(25, True), fill=INK)
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 72
        d.rounded_rectangle([x, 34, x + 60, 90], 28, fill=GOLD if i == 0 else (148, 163, 255, 30))
        d.text((x + 15, 50), lab, font=font(20, True), fill=(35, 26, 2) if i == 0 else INK)
    d.text((52, 112), "Poetry Guide — tonight's programme", font=font(32, True), fill=INK)
    # stage panel (left)
    d.rounded_rectangle([48, 176, 660, 700], 32, fill=(10, 19, 56, 235), outline=INDIGO + (80,), width=2)
    sel = int(t * len(ACTS)) % len(ACTS)
    cx = 354 + int((sel - 2) * 34)
    d.polygon([(cx, 196), (cx - 185, 620), (cx + 185, 620)], fill=GOLD + (34,))
    d.ellipse([cx - 150, 596, cx + 150, 652], fill=GOLD + (70,))
    d.ellipse([cx - 12, 184, cx + 12, 208], fill=GOLD)
    place, poet, _ = ACTS[sel]
    d.text((354, 330), "ACT %d / 5" % (sel + 1), font=font(19, True), fill=GOLD, anchor="mm")
    d.text((354, 392), place.split(". ", 1)[1], font=font(35, True), fill=INK, anchor="mm")
    d.text((354, 442), poet, font=font(25), fill=(165, 180, 252), anchor="mm")
    d.text((354, 508), "4.14 km · walk 55 min · total 145 min", font=font(22, True), fill=(253, 230, 138), anchor="mm")
    # programme timeline (right)
    d.rounded_rectangle([692, 176, 1152, 700], 32, fill=(148, 163, 255, 20), outline=INDIGO + (70,), width=2)
    d.text((728, 200), "Programme", font=font(27, True), fill=INK)
    x_line = 752
    for i in range(24):
        y = 258 + i * 18
        d.line([(x_line, y), (x_line, y + 9)], fill=INDIGO + (130,), width=3)
    for i, (place, poet, relevant) in enumerate(ACTS):
        y = 252 + i * 88
        if i == sel:
            d.rounded_rectangle([786, y - 8, 1124, y + 70], 18, fill=GOLD + (30,), outline=GOLD + (200,), width=2)
        r = 13
        d.ellipse([x_line - r, y + 12 - r, x_line + r, y + 12 + r],
                  fill=GOLD if relevant else SKY, outline=(10, 19, 56), width=3)
        d.text((806, y), place, font=font(21, True), fill=INK)
        d.text((806, y + 32), poet, font=font(19), fill=MUTED)
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.05).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 15) for i in range(15)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=220, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
