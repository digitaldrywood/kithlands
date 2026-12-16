from pathlib import Path

from fontTools.fontBuilder import FontBuilder
from fontTools.pens.ttGlyphPen import TTGlyphPen

OUTPUT = Path(__file__).resolve().parents[1] / "godot/type/KithlandsSymbols.ttf"


def polygon(*points):
    pen = TTGlyphPen(None)
    pen.moveTo(points[0])
    for point in points[1:]:
        pen.lineTo(point)
    pen.closePath()
    return pen.glyph()


def disk(hollow):
    pen = TTGlyphPen(None)
    for radius, sign in [(320, 1), (220, -1)] if hollow else [(320, 1)]:
        def at(x, y):
            return round(400 + radius * x), round(310 + sign * radius * y)

        pen.moveTo(at(0, 1))
        for x, y in [(1, 0), (0, -1), (-1, 0), (0, 1)]:
            pen.qCurveTo(at(-y + x * 0.4142, x + y * 0.4142),
                         at(x - y * 0.4142, y + x * 0.4142), at(x, y))
        pen.closePath()
    return pen.glyph()


def build():
    symbols = {
        "→": (1000, polygon((62, 358), (740, 358), (535, 560), (604, 629),
                           (922, 310), (604, -9), (535, 60), (740, 262), (62, 262))),
        "✓": (920, polygon((54, 307), (145, 390), (350, 160), (781, 698),
                           (876, 623), (354, -28))),
        "●": (800, disk(False)),
        "○": (800, disk(True)),
    }
    cmap = {ord(c): f"uni{ord(c):04X}" for c in symbols}
    glyphs = {".notdef": TTGlyphPen(None).glyph()}
    metrics = {".notdef": (500, 0)}
    for char, (width, glyph) in symbols.items():
        key = cmap[ord(char)]
        glyphs[key] = glyph
        metrics[key] = width, min(x for x, y in glyph.coordinates)
    font = FontBuilder(1000, isTTF=True)
    font.setupGlyphOrder(list(glyphs))
    font.setupCharacterMap(cmap)
    font.setupGlyf(glyphs)
    font.setupHorizontalMetrics(metrics)
    font.setupHorizontalHeader(ascent=1069, descent=-293)
    font.setupNameTable({"familyName": "Kithlands Symbols", "styleName": "Regular",
                         "fullName": "Kithlands Symbols", "psName": "KithlandsSymbols"})
    font.setupOS2(sTypoAscender=1069, sTypoDescender=-293, usWinAscent=1069, usWinDescent=293)
    font.setupPost()
    font.font["head"].created = font.font["head"].modified = 3786912000
    font.font.recalcTimestamp = False
    font.save(OUTPUT)


if __name__ == "__main__":
    build()
