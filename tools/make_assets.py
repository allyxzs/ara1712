#!/usr/bin/env python3
"""Generate assets/print.png and assets/demo.gif (PIL, offline)."""
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parent.parent
AMBER = (251, 191, 36)
BG = (16, 11, 2)
CARD = (36, 26, 5)
CREAM = (255, 247, 224)
MUTED = (214, 201, 168)


def font(size, bold=False):
    names = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
    ]
    for n in names:
        try:
            return ImageFont.truetype(n, size)
        except OSError:
            pass
    return ImageFont.load_default()


def draw_barbell(d, cx, cy, plates):
    """plates: list per side, heaviest innermost. Returns nothing."""
    heights = {25: 210, 20: 192, 15: 174, 10: 150, 5: 122, 2.5: 98, 1.25: 76}
    widths = {25: 34, 20: 30, 15: 28, 10: 24, 5: 20, 2.5: 16, 1.25: 14}
    total = sum(widths[p] + 4 for p in plates)
    d.rounded_rectangle([cx - total - 90, cy - 7, cx + total + 90, cy + 7], 7, fill=(190, 190, 190))
    for sign in (-1, 1):
        x = cx + sign * 46
        for p in plates:
            w, h = widths[p], heights[p]
            x0 = x if sign > 0 else x - w
            shade = tuple(int(c * (0.72 + 0.28 * p / 25)) for c in AMBER)
            d.rounded_rectangle([x0, cy - h // 2, x0 + w, cy + h // 2], 9,
                                fill=shade, outline=(146, 64, 14), width=3)
            label = str(p).replace(".0", "")
            d.text((x0 + w / 2, cy), label, font=font(15, True), fill=(36, 26, 5), anchor="mm")
            x += sign * (w + 4)
        cx0 = cx + sign * 34
        d.rounded_rectangle([min(cx0, cx0 + sign * 12), cy - 32, max(cx0, cx0 + sign * 12), cy + 32],
                            4, fill=(212, 212, 212))


def frame(plates, headline, sub):
    img = Image.new("RGB", (1200, 675), BG)
    d = ImageDraw.Draw(img)
    d.ellipse([820, -260, 1420, 340], fill=(74, 50, 3))
    d.text((60, 48), "ARA 1712", font=font(30, True), fill=MUTED)
    d.text((60, 88), "Strength Training Log", font=font(52, True), fill=CREAM)
    d.text((60, 152), "Sets, reps & progressive overload", font=font(26), fill=AMBER)
    d.rounded_rectangle([60, 205, 1140, 500], 24, fill=CARD, outline=(107, 85, 24), width=2)
    draw_barbell(d, 600, 352, plates)
    d.text((600, 528), headline, font=font(34, True), fill=AMBER, anchor="ma")
    d.text((600, 580), sub, font=font(23), fill=MUTED, anchor="ma")
    # KPI pills
    for i, (k, v) in enumerate([("Volume", "13,618 kg"), ("Heaviest", "160 kg"), ("Next squat", "110 kg")]):
        x = 60 + i * 368
        d.rounded_rectangle([x, 618, x + 340, 660], 21, fill=CARD, outline=(107, 85, 24))
        d.text((x + 170, 639), f"{k}: {v}", font=font(20, True), fill=CREAM, anchor="mm")
    return img


def main():
    assets = ROOT / "assets"
    assets.mkdir(exist_ok=True)
    still = frame([25, 20, 1.25], "112.5 kg on the bar", "25 + 20 + 1.25 kg per side")
    still.save(assets / "print.png")
    steps = [
        ([], "20 kg — just the bar", "warm-up"),
        ([25], "70 kg", "25 kg per side"),
        ([25, 15], "100 kg", "25 + 15 kg per side"),
        ([25, 20, 1.25], "112.5 kg", "25 + 20 + 1.25 kg per side"),
        ([25, 20, 15, 5, 2.5], "155 kg", "progressive overload, plate by plate"),
    ]
    frames = [frame(p, h, s) for p, h, s in steps]
    frames[0].save(assets / "demo.gif", save_all=True, append_images=frames[1:],
                   duration=900, loop=0)
    print("wrote", assets / "print.png", "and", assets / "demo.gif")


if __name__ == "__main__":
    main()
