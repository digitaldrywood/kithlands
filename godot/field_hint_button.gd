extends Button

var _hint_body: Label


func refresh_hint() -> void:
	if is_instance_valid(_hint_body) and _hint_body.text != tooltip_text:
		_hint_body.text = tooltip_text
		_hint_body.get_parent().visible = not tooltip_text.is_empty()


func _make_custom_tooltip(for_text: String) -> Object:
	var card := PanelContainer.new()
	var back := StyleBoxFlat.new()
	back.bg_color = Color("0c141c")
	back.border_color = Color("94693b")
	back.set_border_width_all(1)
	back.set_corner_radius_all(6)
	back.set_content_margin_all(12)
	card.add_theme_stylebox_override("panel", back)
	var body := Label.new()
	body.add_theme_font_size_override("font_size", 17)
	body.add_theme_color_override("font_color", Color("eee5d0"))
	body.text = for_text
	body.custom_minimum_size.x = minf(385., get_viewport_rect().size.x * .7)
	body.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	card.add_child(body)
	_hint_body = body
	return card
