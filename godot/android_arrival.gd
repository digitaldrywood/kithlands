extends CanvasLayer
## Keep a tappable-looking HUD off screen until the first Android 3D
## frame is ready. The artwork is shared with the homeland chapter cards.

var backdrop := TextureRect.new()
var title := Label.new()
var caption := Label.new()
var mark := TextureRect.new()


func _ready() -> void:
	layer = 110
	var shade := ColorRect.new()
	shade.color = Color("091420")
	add_child(shade)
	shade.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	add_child(backdrop)
	backdrop.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	backdrop.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	backdrop.stretch_mode = TextureRect.STRETCH_KEEP_ASPECT_COVERED
	backdrop.self_modulate = Color(.36, .40, .47)
	backdrop.mouse_filter = Control.MOUSE_FILTER_STOP
	for label in [title, caption]:
		backdrop.add_child(label)
		label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
		label.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
		label.mouse_filter = Control.MOUSE_FILTER_IGNORE
		label.add_theme_color_override("font_shadow_color", Color("08131d"))
		label.add_theme_constant_override("shadow_outline_size", 4)
	title.add_theme_font_override("font", preload("res://type/Cinzel.ttf"))
	title.add_theme_color_override("font_color", Color("ffda98"))
	title.text = "Kithlands"
	caption.add_theme_color_override("font_color", Color("fff4db"))
	backdrop.add_child(mark)
	mark.texture = preload("res://icons/compass.svg")
	mark.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	mark.mouse_filter = Control.MOUSE_FILTER_IGNORE
	backdrop.resized.connect(_layout)
	_layout()
	enter({})


func _layout() -> void:
	var size := backdrop.size
	var unit := minf(size.x, size.y)
	var center := size * .5
	mark.size = Vector2.ONE * unit * .15
	mark.position = center - Vector2(mark.size.x * .5, unit * .23)
	title.add_theme_font_size_override("font_size", int(unit * .078))
	caption.add_theme_font_size_override("font_size", int(unit * .029))
	for label in [title, caption]:
		label.size = Vector2(size.x, unit * .16)
		label.position = Vector2(0, center.y - label.size.y * .5)
	caption.position.y += unit * .11


func enter(frame: Dictionary) -> void:
	var story: Dictionary = frame.get("story", {})
	var scene := "res://gallery/%s.webp" % story.get("id", "")
	backdrop.texture = load(scene) if story.get("id") and ResourceLoader.exists(scene) else null
	var nameplate := str(story.get("name", ""))
	caption.text = (
		"Preparing your company…"
		if nameplate.is_empty()
		else "Entering %s…" % nameplate
	)
	show()


func reveal() -> void:
	await RenderingServer.frame_post_draw
	hide()
	backdrop.texture = null
