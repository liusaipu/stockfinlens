#!/usr/bin/env python3
"""
Generate app icons for Windows (.ico) and macOS (.icns / AppIcon.iconset)
from the master logo image.

The master image (assets/icons/source/logo-master.png) already contains the
final design (rounded deep-blue background, rising W, lighting and colors),
so generation is a direct high-quality downscale of the master.
"""
import os
import sys
import struct
from io import BytesIO
from PIL import Image, ImageFilter

# Paths
PROJECT_ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
SRC_IMG = os.path.join(PROJECT_ROOT, "assets", "icons", "source", "logo-master.png")
OUT_DIR = os.path.join(PROJECT_ROOT, "assets", "icons", "generated")
WIN_ICON = os.path.join(PROJECT_ROOT, "build", "windows", "icon.ico")
DARWIN_DIR = os.path.join(PROJECT_ROOT, "build", "darwin", "AppIcon.iconset")
APPICON = os.path.join(PROJECT_ROOT, "build", "appicon.png")

# Ensure output dirs exist
os.makedirs(OUT_DIR, exist_ok=True)
os.makedirs(DARWIN_DIR, exist_ok=True)
os.makedirs(os.path.dirname(WIN_ICON), exist_ok=True)

# Icon sizes
WINDOWS_SIZES = [16, 20, 24, 32, 40, 48, 64, 96, 128, 256, 512]
MACOS_SIZES = [16, 32, 64, 128, 256, 512, 1024]


def load_master():
    """Load the master logo image."""
    return Image.open(SRC_IMG).convert("RGBA")


def generate_icon_design(size, for_macos=False, src=None):
    """Scale the master image down to a single icon of the given size."""
    if src is None:
        src = load_master()
    img = src.resize((size, size), Image.LANCZOS)
    # Small icons: light sharpening to keep edges crisp at tiny sizes
    if size <= 32:
        img = img.filter(ImageFilter.UnsharpMask(radius=1, percent=120, threshold=2))
    return img


def generate_macos_iconset():
    """Generate macOS AppIcon.iconset folder."""
    print("Generating macOS AppIcon.iconset...")
    src = load_master()
    for size in MACOS_SIZES:
        img = generate_icon_design(size, for_macos=True, src=src)
        path = os.path.join(DARWIN_DIR, f"icon_{size}x{size}.png")
        img.save(path, "PNG")
        if size < 1024:
            path2x = os.path.join(DARWIN_DIR, f"icon_{size}x{size}@2x.png")
            img2x = generate_icon_design(size * 2, for_macos=True, src=src)
            img2x.save(path2x, "PNG")
    print(f"  -> {DARWIN_DIR}")


def generate_windows_ico():
    """Generate Windows .ico file with multiple resolutions."""
    print("Generating Windows icon.ico...")
    src = load_master()
    images = []
    for size in WINDOWS_SIZES:
        img = generate_icon_design(size, for_macos=False, src=src)
        images.append(img)

    # ICONDIR
    icondir = struct.pack('<HHH', 0, 1, len(images))

    # Calculate offsets
    header_size = 6 + 16 * len(images)
    entries = []
    png_datas = []
    offset = header_size

    for img in images:
        buf = BytesIO()
        img.save(buf, format='PNG')
        data = buf.getvalue()
        png_datas.append(data)
        w, h = img.size
        entries.append(struct.pack(
            '<BBBBHHII',
            w if w < 256 else 0,
            h if h < 256 else 0,
            0, 0, 1, 32,
            len(data), offset
        ))
        offset += len(data)

    with open(WIN_ICON, 'wb') as f:
        f.write(icondir)
        for entry in entries:
            f.write(entry)
        for data in png_datas:
            f.write(data)

    print(f"  -> {WIN_ICON}")


def generate_appicon():
    """Generate the main appicon.png for Wails."""
    print("Generating build/appicon.png...")
    src = load_master()
    img = generate_icon_design(1024, for_macos=True, src=src)
    img.save(APPICON, "PNG")
    print(f"  -> {APPICON}")


def main():
    if not os.path.exists(SRC_IMG):
        print(f"Source image not found: {SRC_IMG}")
        sys.exit(1)

    print(f"Source: {SRC_IMG}")
    generate_macos_iconset()
    generate_windows_ico()
    generate_appicon()
    print("\nDone! All icons generated.")


if __name__ == "__main__":
    main()
