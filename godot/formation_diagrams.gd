extends RefCounted
## A brass chevron marks the leader. Blue dots show the two companion positions.
const SLOTS := {
	"wedge": [Vector2(10, 28), Vector2(34, 28)],
	"spread": [Vector2(5, 35), Vector2(39, 35)],
	"column": [Vector2(22, 23), Vector2(22, 37)]
}
const NEXT := {"wedge": "column", "column": "spread", "spread": "wedge"}
const ADVICE := {
	"wedge": "Stay close for support.",
	"column": "Follow single file through narrow paths.",
	"spread": "Fan out. Orders control dodging."
}
static var cache := {}


static func shortcut(shape: String) -> String:
	var next: String = NEXT[shape]
	return "%s   ·   %s\nSwitch to %s" % [shape.capitalize(), ADVICE[shape], next.capitalize()]


static func icon(shape: String) -> Texture2D:
	if cache.has(shape):
		return cache[shape]
	var img := Image.create(44, 44, false, Image.FORMAT_RGBA8)
	for y in 44:
		for x in 44:
			var p := Vector2(x, y)
			var dy := p.y - 2 - absf(p.x - 22) * 1.2
			if absf(p.x - 22) <= 7 and dy >= 0 and dy <= 6:
				img.set_pixel(x, y, Color("ffce75"))
			for slot in SLOTS[shape]:
				if p.distance_to(slot) <= 4.8:
					img.set_pixel(x, y, Color("81d5ce"))
	cache[shape] = ImageTexture.create_from_image(img)
	return cache[shape]
