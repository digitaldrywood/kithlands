extends "res://field_hint_button.gd"
## Keep the native button and its asynchronous portrait. Independent labels
## let the quest use the entire width below the portrait in the three-column view.

const GOLD := Color("f0cb84")
const PAPER := Color("fff4dc")
const DIM := Color("adc2ca")
const MINT := Color("91dfcd")
var _lines: Array[Label] = []
var _bold := FontVariation.new()


func _ready() -> void:
	_bold.base_font = ThemeDB.fallback_font
	_bold.variation_embolden = .75
	for i in 7:
		var line := Label.new()
		line.mouse_filter = Control.MOUSE_FILTER_IGNORE
		line.clip_text = true
		line.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
		add_child(line)
		_lines.append(line)


func clear_card() -> void:
	for line in _lines:
		line.hide()
	icon = null
	set_meta("cameo", "")
	accessibility_name = ""
	accessibility_description = ""
	tooltip_text = ""


func _line(i: int, value: String, x: int, y: int, width: int, pt: int, color: Color,
		align := HORIZONTAL_ALIGNMENT_LEFT, heavy := false) -> void:
	var line := _lines[i]
	line.text = value
	line.position = Vector2(x, y)
	line.horizontal_alignment = align
	line.add_theme_font_size_override("font_size", pt)
	line.add_theme_font_override("font", _bold if heavy else ThemeDB.fallback_font)
	line.add_theme_color_override("font_color", color)
	line.size = Vector2(width, 0)
	line.show()


func present(card: Dictionary, current: bool, copying: bool, first_empty := false, full_preview := false) -> void:
	clear_card()
	var wide := size.x > 400
	vertical_icon_alignment = VERTICAL_ALIGNMENT_CENTER if wide else VERTICAL_ALIGNMENT_TOP
	for state in ["normal", "hover", "pressed", "disabled"]:
		var style := get_theme_stylebox(state) as StyleBoxFlat
		style.content_margin_top = 0 if wide else 6
	var slot := "%02d" % int(card.slot)
	var tag := slot + ("   CURRENT" if current else "")
	var ink := GOLD if current else DIM
	var unavailable: bool = card.get("unavailable", false)
	var empty := not unavailable and not card.has("hero")
	var frame := get_theme_stylebox("normal") as StyleBoxFlat
	frame.bg_color = Color("0b1928f5")
	frame.border_color = Color("b59462")
	frame.set_border_width_all(1)
	if current:
		frame.bg_color = Color("102e35fa")
		frame.border_color = GOLD
		frame.set_border_width_all(2)
	elif empty:
		frame.bg_color = Color("09162475")
		frame.border_color = Color("bcc7cd55")
		if first_empty or copying:
			frame.bg_color = Color("0a1b29cb")
			frame.border_color = Color("ceb070")
	modulate = Color("ffffffa8") if disabled and not unavailable else Color.WHITE
	if unavailable or not card.has("hero"):
		var action := "Copy here" if copying else "Create a hero"
		if current:
			action = "Return to creation"
		if unavailable:
			action = "Save unavailable"
		accessibility_name = "Slot %s, %s" % [tag, action]
		_line(0, tag, 14, 8, 140, 14, ink)
		if size.y < 60.:
			_line(0, "+  " + slot, 0, 11, int(size.x), 16, GOLD, HORIZONTAL_ALIGNMENT_CENTER)
			tooltip_text = "Create a hero in slot " + slot
			return
		var compact := empty and not copying and not first_empty and not current
		if compact:
			_line(1, "+", 0, int(size.y / 2) - 17, int(size.x), 24, PAPER, HORIZONTAL_ALIGNMENT_CENTER)
		else:
			_line(1, action if unavailable or current else "+  " + action, 0, int(size.y / 2) - 10,
				int(size.x), 17, GOLD, HORIZONTAL_ALIGNMENT_CENTER)
		return
	var minutes := int(card.get("minutes", 0))
	var clock := "%dh %02dm" % [floori(minutes / 60.), minutes % 60]
	var group := "Solo" if card.get("party", 1) == 1 else "Party of %d" % card.party
	var career := "Lv. %d   ·   %s" % [card.level, card.career]
	var chapter: String = card.get("chapter", "")
	var objective: String = card.get("objective", "")
	accessibility_name = "%s, %s, %s, %s, %s" % [tag, card.name, career, group, clock]
	var details := PackedStringArray()
	for key in ["location", "chapter", "recap", "objective"]:
		if card.get(key, "") and card[key] not in details:
			details.append(card[key])
	accessibility_description = "\n".join(details)
	if not full_preview:
		tooltip_text = accessibility_description
	var w := int(size.x) - 94
	if wide:
		_line(0, tag, 81, 5, 116, 14, ink)
		_line(1, card.name, 199, 2, w - 190, 18, PAPER, HORIZONTAL_ALIGNMENT_LEFT, true)
		_line(2, clock, 81, 5, w, 14, DIM, HORIZONTAL_ALIGNMENT_RIGHT)
		_line(3, career + "   ·   " + group, 81, 27, w, 15, DIM)
		_line(4, chapter if not objective else objective, 81, 51, w, 15, MINT)
	else:
		_line(0, tag, 81, 3, w - 77, 13, ink)
		_line(1, clock, 81, 3, w, 13, DIM, HORIZONTAL_ALIGNMENT_RIGHT)
		_line(2, card.name, 81, 18, w, 18, PAPER, HORIZONTAL_ALIGNMENT_LEFT, true)
		_line(3, career, 81, 40, w, 15, DIM)
		_line(4, chapter, 81, 59, w, 14, GOLD)
		_line(6, group, 4, 60, 76, 13, DIM, HORIZONTAL_ALIGNMENT_CENTER)
		var span := int(size.x) - 26
		var font := ThemeDB.fallback_font
		var wraps := font.get_string_size(objective, HORIZONTAL_ALIGNMENT_LEFT, -1, 14).x > span
		var parts := objective.split(" · ", false, 1)
		if (
			wraps and parts.size() == 2
			and font.get_string_size(parts[0], HORIZONTAL_ALIGNMENT_LEFT, -1, 14).x <= span
			and font.get_string_size(parts[1], HORIZONTAL_ALIGNMENT_LEFT, -1, 14).x <= span
		):
			objective = "\n".join(parts)
		var task := _lines[5]
		task.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
		task.max_lines_visible = 2
		task.add_theme_constant_override("line_spacing", -2)
		_line(5, objective, 13, 79 if wraps else 88, span, 14, MINT)
		task.size.y = size.y - task.position.y - 2.
