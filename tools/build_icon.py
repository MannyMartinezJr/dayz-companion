"""Draws the app icon: an amber map pin on a green map tile.

Usage: python3 tools/build_icon.py            (needs Pillow)
Writes icon/app.ico. Then, from the project folder:
  go run github.com/tc-hib/go-winres@v0.3.3 make --in icon/winres.json --arch amd64
which writes rsrc_windows_amd64.syso. Go puts that file into the program by itself.
"""
import math
from PIL import Image, ImageDraw

SIZES = [16, 20, 24, 32, 40, 48, 64, 128, 256]


def draw(size):
    n = size * 8  # drawn large, then shrunk for smooth edges
    small = size <= 24  # leave out fine detail that would turn to mush
    im = Image.new("RGBA", (n, n))
    d = ImageDraw.Draw(im)
    p = lambda *xy: [(x * n, y * n) for x, y in xy]

    tile = Image.new("RGBA", (n, n), "#5f8f4e")
    t = ImageDraw.Draw(tile)
    t.polygon(p((0, .74), (.3, .8), (.62, .9), (1, .84), (1, 1), (0, 1)), fill="#4d9fc4")  # coast
    if not small:
        t.polygon(p((0, 0), (.42, 0), (.3, .22), (.12, .34), (0, .36)), fill="#46733d")  # forest
        t.polygon(p((1, .42), (.84, .5), (.8, .66), (1, .72)), fill="#46733d")
        t.line(p((-.05, .58), (.25, .52), (.5, .66), (.78, .36), (1.05, .2)),
               fill="#f3e3b0", width=int(.055 * n), joint="curve")  # road
    mask = Image.new("L", (n, n))
    ImageDraw.Draw(mask).rounded_rectangle([.02 * n, .02 * n, .98 * n, .98 * n], .2 * n, fill=255)
    im.paste(tile, (0, 0), mask)

    def pin(r, tip, color, cy=.37):
        # A circle and the two lines from it that meet at the tip.
        a = math.acos(r / (tip - cy))
        s, c = r * math.sin(a), r * math.cos(a)
        d.ellipse([(.5 - r) * n, (cy - r) * n, (.5 + r) * n, (cy + r) * n], fill=color)
        d.polygon(p((.5 - s, cy + c), (.5 + s, cy + c), (.5, tip)), fill=color)

    edge = .06 if small else .04
    pin(.27 + edge, .87 + edge * 1.6, "#16181a")
    pin(.27, .87, "#ffb52e")
    hole = .115
    d.ellipse([(.5 - hole) * n, (.37 - hole) * n, (.5 + hole) * n, (.37 + hole) * n], fill="#16181a")
    return im.resize((size, size), Image.LANCZOS)


if __name__ == "__main__":
    ims = [draw(s) for s in SIZES]
    ims[-1].save("icon/app.ico", sizes=[(s, s) for s in SIZES], append_images=ims[:-1])
