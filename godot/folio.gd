extends RefCounted
## Shared brass edgework and titles for full-screen menus.
const GOLD := Color("f3ce87")
const DEEP := Color("101821")


static var _small_print: FontFile
static var _small_heading: FontFile


static func small_print() -> FontFile:
	if not _small_print:
		_small_print = ThemeDB.fallback_font.duplicate()
		_small_print.oversampling = 1.5
	return _small_print


static func heading(title: Label, scaled := false) -> void:
	var display := FontVariation.new()
	var face := preload("res://type/Cinzel.ttf")
	if scaled and not _small_heading:
		_small_heading = face.duplicate()
		_small_heading.oversampling = 1.5
	display.base_font = _small_heading if scaled else face
	display.variation_opentype = {
		TextServerManager.get_primary_interface().name_to_tag("wght"): 650
	}
	title.add_theme_font_override("font", display)


static func decorate(book: Control, margin := 0.0, leather := false) -> void:
	var wash := GradientTexture2D.new()
	wash.gradient = Gradient.new()
	wash.gradient.colors = PackedColorArray([Color("304451"), Color("121e29"), DEEP])
	if leather:
		wash.gradient.colors = PackedColorArray([Color("412d20"), Color("261b15"), Color("191310")])
	wash.gradient.offsets = PackedFloat32Array([0, 0.45, 1])
	wash.fill_to = Vector2.DOWN
	book.draw.connect(_draw_binding.bind(book, wash, margin))


static func _draw_binding(book: Control, wash: Texture2D, margin: float) -> void:
	book.draw_set_transform(Vector2.ONE * -margin)
	var w := book.size.x + 2 * margin
	var h := book.size.y + 2 * margin
	if not book is Panel:
		book.draw_rect(Rect2(0, 0, w, h), DEEP)
		book.draw_rect(Rect2(0, 0, w, h), Color("94693b"), false, 2.0)
	book.draw_texture_rect(wash, Rect2(10, 5, w - 20, 108), false)
	for y in [6.0, h - 6]:
		book.draw_line(Vector2(28, y), Vector2(w - 28, y), Color("ba864689"))
		for x in [w * 0.5 - 10, w * 0.5, w * 0.5 + 10]:
			var p := Vector2(x, y)
			var r := 4.0 if x == w * 0.5 else 2.0
			book.draw_colored_polygon(
				PackedVector2Array(
					[p + Vector2(-r, 0), p + Vector2(0, -r), p + Vector2(r, 0), p + Vector2(0, r)]
				),
				GOLD
			)
	for x in [7.0, w - 7]:
		book.draw_line(Vector2(x, 30), Vector2(x, h - 30), Color("ba86465c"))
		for y in [7.0, h - 7]:
			var p := Vector2(x, y)
			var u := Vector2.RIGHT if x < 10 else Vector2.LEFT
			var v := Vector2.DOWN if y < 10 else Vector2.UP
			var trim := PackedVector2Array(
				[p + u * 31, p + u * 13, p + (u + v) * 6, p + v * 13, p + v * 31]
			)
			book.draw_polyline(trim, GOLD, 1.45, true)
			book.draw_circle(p + u + v, 2.6, GOLD, true, -1, true)
	book.draw_set_transform(Vector2.ZERO)
