"""Generate the icons for Windows and Linux from the master artwork.

assets/app-icon.png becomes assets/app-icon.ico, which build.ps1 embeds in the
program. It also becomes assets/linux/<size>.png for build_flatpak.sh. Run it
when the master changes:

    python tools/genicons.py

It is not part of the build: the output is committed, so building InkFoundry
needs neither Python nor Pillow.
"""

from __future__ import annotations

import pathlib
import sys

try:
    from PIL import Image
except ImportError:  # pragma: no cover - a plain message beats a traceback
    sys.exit("Pillow is required: python -m pip install pillow")

# The sizes Windows chooses between, from the smallest menu to Explorer's
# largest view. Leaving one out makes Windows scale a neighbour, which looks soft.
ICO_SIZES = [(n, n) for n in (16, 24, 32, 48, 64, 128, 256)]

# The sizes a Linux desktop looks for, each a file named after its size.
LINUX_SIZES = (16, 24, 32, 48, 64, 128, 256, 512)

ASSETS = pathlib.Path(__file__).resolve().parent.parent / "assets"


def main() -> None:
    """Crop the empty margin, square what is left and write every size."""
    image = Image.open(ASSETS / "app-icon.png").convert("RGBA")
    image = image.crop(image.getbbox())
    side = max(image.size)
    square = Image.new("RGBA", (side, side), (0, 0, 0, 0))
    left, top = (side - image.width) // 2, (side - image.height) // 2
    square.paste(image, (left, top), image)
    target = ASSETS / "app-icon.ico"
    square.save(target, "ICO", sizes=ICO_SIZES)
    print(f"{target.name}: {target.stat().st_size} bytes")
    folder = ASSETS / "linux"
    folder.mkdir(exist_ok=True)
    for size in LINUX_SIZES:
        target = folder / f"{size}.png"
        square.resize((size, size), Image.Resampling.LANCZOS).save(target, optimize=True)
        print(f"linux/{target.name}: {target.stat().st_size} bytes")


if __name__ == "__main__":
    main()
