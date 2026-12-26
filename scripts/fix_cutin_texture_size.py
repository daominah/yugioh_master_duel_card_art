"""Resize gathered cut-in textures to the page size declared in their atlas.

The game ships some textures at another size than the atlas was packed for
(for example 2048x2048 for a 4096x4096 page).
Spine reads the atlas regions in pixels, so such a card renders as scrambled fragments.

Safe to run again: pages that already match are only measured, not rewritten.
gather_monster_cutin_by_id.sh runs this on its output directory.

Usage:
    python scripts/fix_cutin_texture_size.py {gatheredDir}
"""

import os
import sys
from pathlib import Path

from PIL import Image


def read_pages(atlas_path):
    """Yield (file name, declared size, is premultiplied alpha) of each atlas page."""
    lines = atlas_path.read_text(encoding="utf-8").splitlines()
    for i, line in enumerate(lines):
        if not line.endswith(".png"):
            continue
        fields = {}
        for field in lines[i + 1:]:
            key, separator, value = field.partition(":")
            if not separator:  # the first region name ends the page header
                break
            fields[key.strip()] = value.strip()
        width, height = fields["size"].split(",")
        yield line, (int(width), int(height)), fields.get("pma") == "true"


def resize_page(image, size, is_premultiplied):
    image = image.convert("RGBA")
    if not is_premultiplied:
        return image.resize(size, Image.Resampling.LANCZOS)
    # Pillow premultiplies RGBA while resizing,
    # which would darken colors that are already premultiplied,
    # so resize each channel on its own.
    channels = [c.resize(size, Image.Resampling.LANCZOS) for c in image.split()]
    return Image.merge("RGBA", channels)


def main():
    if len(sys.argv) != 2:
        sys.exit(__doc__)
    for atlas_path in sorted(Path(sys.argv[1]).rglob("*.atlas")):
        for name, size, is_premultiplied in read_pages(atlas_path):
            page_path = atlas_path.parent / name
            if not page_path.exists():
                print(f"warning: missing page {page_path}", file=sys.stderr)
                continue
            with Image.open(page_path) as image:
                if image.size == size:
                    continue
                old_size = image.size
                resized = resize_page(image, size, is_premultiplied)
            # Replace in one step, so an interrupted run leaves no broken page.
            temporary_path = page_path.with_suffix(".tmp")
            resized.save(temporary_path, format="PNG")
            os.replace(temporary_path, page_path)
            print(f"resized {name}: {old_size} -> {size}")


if __name__ == "__main__":
    main()
