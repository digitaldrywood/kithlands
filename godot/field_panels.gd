extends RefCounted
## Reuse the beveled frame at any width. On GLES, submitting fresh polygon
## buffers for every edge on every HUD redraw can cost more than the scene.
const PAD := 3
const DARK := Color("07090e")
const GLINT := Color("ffdf9738")
var _tiles := {}


static func artwork(path: String) -> ImageTexture:
	var image := Image.new()
	var error := image.load_webp_from_buffer(FileAccess.get_file_as_bytes(path))
	if error != OK:
		push_error("Cannot read artwork %s (%s)" % [path, error_string(error)])
		return null
	return ImageTexture.create_from_image(image)


func draw(sheet: CanvasItem, rect: Rect2, edge: Color, fill: Color, cut: int) -> void:
	var tile := panel(edge, fill, cut)
	sheet.draw_style_box(tile, rect.grow(PAD))


func panel(edge: Color, fill: Color, cut: int) -> StyleBoxTexture:
	var key := Vector3i(edge.to_rgba32(), fill.to_rgba32(), cut)
	if _tiles.has(key):
		return _tiles[key]
	# The central texels repeat along each straight edge. Leave the corners
	# and the thin highlight inside the top lip at their natural size.
	var margin := PAD + cut + 1
	var side := margin * 2 + 2
	var image := Image.create_empty(side, side, false, Image.FORMAT_RGBA8)
	for y in side:
		for x in side:
			var dx := mini(x, side - 1 - x) + .5 - PAD
			var dy := mini(y, side - 1 - y) + .5 - PAD
			var inset := minf(minf(dx, dy), (dx + dy - cut) / sqrt(2.0))
			var color := fill if inset > 0 else Color(DARK, 0)
			color = color.blend(Color(DARK, clampf(2.5 - absf(inset), 0, 1)))
			color = color.blend(Color(edge, clampf(1.175 - absf(inset), 0, 1)))
			if y == PAD + 2 and dx >= cut:
				color = color.blend(GLINT)
			image.set_pixel(x, y, color)
	var tile := StyleBoxTexture.new()
	tile.texture = ImageTexture.create_from_image(image)
	tile.set_texture_margin_all(margin)
	# A long session can cycle through many reward and party tints.
	if _tiles.size() >= 96:
		_tiles.erase(_tiles.keys()[0])
	_tiles[key] = tile
	return tile


static func roundel(
	sheet: CanvasItem, center: Vector2, radius: float, tint: Color, rim := false
) -> void:
	var art := preload("res://icons/bezel.svg") if rim else preload("res://icons/disc.svg")
	var half := Vector2.ONE * radius * (28.0 / 25.0)
	sheet.draw_texture_rect(art, Rect2(center - half, half * 2), false, tint)
