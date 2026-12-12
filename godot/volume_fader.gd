extends Button
## The label is a mute/restore button, the track accepts click, drag and touch.
signal adjusted(percent: int)
const STONE := Color("425165")
const AMBER := Color("ecbf6b")
const IVORY := Color("ffeed0")
var track := HSlider.new()
var nameplate := Label.new()
var number := Label.new()
var previous := 100


func build(title: String) -> void:
	nameplate.text = title
	for caption in [nameplate, number]:
		add_child(caption)
		caption.mouse_filter = Control.MOUSE_FILTER_IGNORE
		caption.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
		caption.add_theme_font_size_override("font_size", 17)
		caption.add_theme_color_override("font_color", IVORY)
		caption.size = Vector2(96, 50)
	nameplate.position.x = 15
	number.position.x = 311
	number.size.x = 56
	number.horizontal_alignment = HORIZONTAL_ALIGNMENT_RIGHT
	number.add_theme_color_override("font_color", AMBER)
	track.position = Vector2(111, 0)
	track.size = Vector2(196, 50)
	track.focus_mode = Control.FOCUS_ALL
	track.step = 1
	track.allow_lesser = false
	track.scrollable = false
	track.tooltip_text = "Drag to adjust " + title.to_lower() + " volume"
	tooltip_text = "Mute or restore " + title.to_lower() + " volume"
	for mode in ["slider", "grabber_area", "grabber_area_highlight"]:
		var bar := StyleBoxFlat.new()
		bar.bg_color = STONE if mode == "slider" else AMBER
		bar.set_corner_radius_all(3)
		bar.content_margin_top = 3
		bar.content_margin_bottom = 3
		track.add_theme_stylebox_override(mode, bar)
	add_child(track)
	track.value_changed.connect(func(n: float): adjusted.emit(roundi(n)))
	pressed.connect(func(): adjusted.emit(0 if track.value > 0 else previous))


func display(percent: int) -> void:
	if percent > 0:
		previous = percent
	track.set_value_no_signal(percent)
	number.text = "%d%%" % percent if percent else "Off"
	track.editable = not disabled
