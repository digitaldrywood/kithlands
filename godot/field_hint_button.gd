extends Button

var _hint_body: Label
var _host: Control
var _bill: PanelContainer
var _delay: Timer
var recipe_hint := ""


func set_recipe_hint(host: Control, text: String) -> void:
	if not _delay:
		_host = host
		_delay = Timer.new()
		_delay.one_shot = true
		_delay.wait_time = .55
		add_child(_delay)
		_delay.timeout.connect(_show_bill)
		mouse_entered.connect(_delay.start.bind(-1.))
		mouse_exited.connect(_clear_bill)
		pressed.connect(_clear_bill)
		visibility_changed.connect(_clear_bill)
		tree_exiting.connect(_clear_bill)
	recipe_hint = text
	if text.is_empty():
		_clear_bill()
	elif is_instance_valid(_bill) and _hint_body.text != text:
		_hint_body.text = text
		_position_bill.call_deferred()


func _clear_bill() -> void:
	_delay.stop()
	if is_instance_valid(_bill):
		_bill.hide()
		_bill.queue_free()
		_bill = null
		_hint_body = null


func _show_bill() -> void:
	if not is_hovered() or recipe_hint.is_empty() or not is_visible_in_tree() or is_instance_valid(_bill):
		return
	_bill = _make_custom_tooltip(recipe_hint)
	_bill.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_hint_body.mouse_filter = Control.MOUSE_FILTER_IGNORE
	_hint_body.custom_minimum_size.x = minf(385., size.x - 24.)
	_host.add_child(_bill)
	_bill.resized.connect(_position_bill)
	_position_bill()


func _position_bill() -> void:
	if not is_instance_valid(_bill) or not is_inside_tree():
		return
	var origin := _host.get_global_transform().affine_inverse() * global_position
	var below := origin.y + size.y + 4.
	var top := below if below + _bill.size.y < _host.size.y else origin.y - _bill.size.y - 4.
	_bill.position = Vector2(origin.x, maxf(0., top))


func refresh_hint() -> void:
	if not is_instance_valid(_bill) and is_instance_valid(_hint_body) and _hint_body.text != tooltip_text:
		_hint_body.text = tooltip_text
		_hint_body.get_parent().visible = not tooltip_text.is_empty()


func _make_custom_tooltip(for_text: String) -> Object:
	if for_text.is_empty():
		return null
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
