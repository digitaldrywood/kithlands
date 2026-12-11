extends CanvasLayer

signal ordered(id: String)
signal select_member(index: int)
signal cycle_light
signal formation

const GOLD := Color("f5d58f")
const INK := Color("0c151cf0")
const ROLES := [Color("71b9ef"), Color("fa8b62"), Color("75e7ae")]
var roster := VBoxContainer.new()
var commands := HBoxContainer.new()
var objective := Label.new()
var note := Label.new()
var title := Label.new()
var looks := Button.new()
var line := Button.new()
var inventory := Label.new()
var enemy := Label.new()
var damage := Label.new()
var bars: Array[ProgressBar] = []
var buttons: Dictionary = {}


func style(fill: Color, edge: Color, padding := 10) -> StyleBoxFlat:
	var s := StyleBoxFlat.new()
	s.bg_color = fill
	s.border_color = edge
	s.set_border_width_all(1)
	s.set_corner_radius_all(6)
	s.content_margin_left = padding
	s.content_margin_right = padding
	s.content_margin_bottom = padding * 0.7
	s.content_margin_top = padding * 0.7
	return s


func button(b: Button, primary := false) -> void:
	b.focus_mode = Control.FOCUS_NONE
	b.custom_minimum_size.y = 44
	b.add_theme_font_size_override("font_size", 17)
	b.add_theme_color_override("font_color", GOLD if primary else Color.WHITE)
	for key in ["normal", "hover", "pressed", "disabled"]:
		var bg := Color("174345") if primary else INK
		if key in ["hover", "pressed"]:
			bg = Color("335864")
		b.add_theme_stylebox_override(key, style(bg, GOLD if primary else Color("746247")))


func lettering(label: Label, size: int, color: Color) -> void:
	label.add_theme_color_override("font_color", color)
	label.add_theme_font_size_override("font_size", size)
	label.add_theme_constant_override("outline_size", 5)
	label.add_theme_color_override("font_outline_color", Color("071116ee"))
	label.mouse_filter = Control.MOUSE_FILTER_IGNORE


func place(c: Control, anchor: Vector2, rect: Rect2) -> void:
	add_child(c)
	c.anchor_left = anchor.x
	c.anchor_right = anchor.x
	c.anchor_top = anchor.y
	c.anchor_bottom = anchor.y
	c.position = get_viewport().get_visible_rect().size * anchor + rect.position
	c.size = rect.size


func _ready() -> void:
	place(roster, Vector2.ZERO, Rect2(18, 16, 253, 0))
	lettering(title, 16, GOLD)
	roster.add_child(title)
	place(looks, Vector2.RIGHT, Rect2(-245, 16, 226, 44))
	button(looks)
	looks.pressed.connect(func(): cycle_light.emit())
	place(line, Vector2.RIGHT, Rect2(-245, 68, 226, 44))
	button(line)
	line.pressed.connect(func(): formation.emit())
	place(enemy, Vector2(0.5, 0), Rect2(-280, 22, 560, 40))
	lettering(enemy, 25, Color("ffac89"))
	enemy.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	place(inventory, Vector2.RIGHT, Rect2(-320, 122, 301, 0))
	inventory.horizontal_alignment = HORIZONTAL_ALIGNMENT_RIGHT
	inventory.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	lettering(inventory, 16, Color("e9dec6"))
	var bottom := PanelContainer.new()
	place(bottom, Vector2(0.5, 1), Rect2(-617, -139, 1234, 126))
	bottom.add_theme_stylebox_override("panel", style(Color("09141bee"), Color("7f704f"), 13))
	var stack := VBoxContainer.new()
	bottom.add_child(stack)
	for label in [objective, note]:
		stack.add_child(label)
		label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
		label.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
	lettering(objective, 19, GOLD)
	lettering(note, 17, Color.WHITE)
	stack.add_child(commands)
	commands.alignment = BoxContainer.ALIGNMENT_CENTER
	commands.add_theme_constant_override("separation", 8)
	add_child(damage)
	lettering(damage, 34, GOLD)
	objective.text = "Arriving at the Old Mill…"


func lock(info: String) -> void:
	note.text = info
	for b in buttons.values():
		b.disabled = true


func offline() -> void:
	objective.text = "The local adventure server is unavailable"
	note.text = "Start the Old Mill launcher, then retry."
	actions([{"id": "", "label": "Reconnect"}])


func actions(options: Array) -> void:
	for child in commands.get_children():
		commands.remove_child(child)
		child.queue_free()
	buttons.clear()
	for option in options:
		var b := Button.new()
		button(b, buttons.is_empty())
		b.text = option.label
		b.tooltip_text = option.label
		b.clip_text = true
		b.size_flags_horizontal = Control.SIZE_EXPAND_FILL
		b.pressed.connect(ordered.emit.bind(str(option.id)))
		commands.add_child(b)
		buttons[option.id] = b


func refresh(data: Dictionary, leader: int, column: bool) -> void:
	title.text = "OLD MILL    ·    LV %d    /    %d XP" % [data.level, data.xp]
	objective.text = data.objective
	note.text = data.message
	note.tooltip_text = note.text
	inventory.text = "%s\n%s" % [data.gear, data.bag]
	line.visible = data.party.size() > 1 and not data.enemy
	line.text = "Formation    ·    " + ("Column" if column else "Wedge")
	enemy.text = ""
	if data.enemy:
		enemy.text = "%s    %d / %d" % [data.enemy.name, data.enemy.hp, data.enemy.max_hp]
	for old in roster.get_children():
		if old != title:
			roster.remove_child(old)
			old.queue_free()
	bars.clear()
	for i in data.party.size():
		var member = data.party[i]
		var card := Button.new()
		button(card, i == leader)
		card.custom_minimum_size = Vector2(253, 53)
		card.pressed.connect(select_member.emit.bind(i))
		card.tooltip_text = "Lead with " + member.name
		roster.add_child(card)
		var caption := Label.new()
		card.add_child(caption)
		caption.position = Vector2(11, 4)
		lettering(caption, 16, ROLES[i])
		caption.text = "%s  ·  %s    %d/%d" % [member.name, member.role, member.hp, member.max_hp]
		var bar := ProgressBar.new()
		card.add_child(bar)
		bar.mouse_filter = Control.MOUSE_FILTER_IGNORE
		bar.position = Vector2(12, 32)

		bar.max_value = member.max_hp
		bar.value = member.hp
		bar.show_percentage = false
		bar.add_theme_stylebox_override("background", style(Color("080e15"), Color.TRANSPARENT, 0))
		bar.add_theme_stylebox_override("fill", style(ROLES[i], Color.TRANSPARENT, 0))
		bar.size = Vector2(227, 10)
		bars.append(bar)
	actions(data.actions)
