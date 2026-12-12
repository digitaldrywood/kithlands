extends CanvasLayer
## Navigation, typography and common controls for the expedition menus.
const KEPT := "Keeps locks, packs, worn and improved gear, top tiers and unique stats or sets."
const GOLD := Color("f3ce87")
const PAPER := Color("eee5d0")
const MUTED := Color("b7c4cb")
const BRASS := Color("94693b")
const DEEP := Color("101821")
const PAGES := {
	"bag": "Satchel",
	"equipment": "Equipment",
	"party": "Party",
	"roster": "Roster",
	"craft": "Crafting",
	"garden": "Garden",
	"shop": "Trade",
	"quests": "Journal"
}
const HUD := preload("res://field_hud.gd")
const ART := HUD.ART
const RARITY := HUD.RARITY
const LAND := {
	"vault": preload("res://icons/vault_land.svg"),
	"confluence": preload("res://icons/confluence_land.svg"),
	"alden": preload("res://icons/alden_land.svg"),
	"rook": preload("res://icons/rook_land.svg"),
	"mira": preload("res://icons/mira_land.svg"),
	"brin": preload("res://icons/brin_land.svg"),
	"kest": preload("res://icons/kest_land.svg"),
	"fenn": preload("res://icons/fenn_land.svg"),
	"vara": preload("res://icons/vara_land.svg"),
	"oren": preload("res://icons/oren_land.svg"),
	"sol": preload("res://icons/sol_land.svg"),
}
const CREST := preload("res://icons/scroll.svg")
const GUIDE := preload("res://power_guide.gd")
const FILTERS := {
	"party": ["Heroes", "Powers", "Talents", "Difficulty", "Boons"],
	"roster": ["Hero stories", "Contracts", "Mastery", "Homelands"],
	"bag": ["All", "Gear", "Goods", "Worn", "Packs", "Locked", "Better"],
	"craft": ["Recipes", "Here", "Trades", "Masters", "Stocked", "Projects", "Kits"],
	"garden": ["Seeds", "Crops", "Fieldwork", "Fish", "Water", "Mine"],
	"shop": ["Buy", "Sell", "Surplus", "Orders", "Works", "Tools"],
	"quests": ["All", "Open", "Done", "Rescue", "Guide", "Bonds", "Trails"]
}
var highlight := StyleBoxFlat.new()
var resting := StyleBoxFlat.new()


func _tab_mark(button: Button, index: int) -> void:
	var mark := AtlasTexture.new()
	mark.atlas = preload("res://icons/folio.svg")
	mark.region = Rect2(index * 96, 0, 96, 96)
	mark.filter_clip = true
	button.draw.connect(_draw_mark.bind(button, mark))
	for kind in ["normal", "hover", "pressed", "disabled"]:
		button.add_theme_stylebox_override(kind, _tab_style(button.get_theme_stylebox(kind)))


func _tab_style(base: StyleBoxFlat) -> StyleBoxFlat:
	var style: StyleBoxFlat = base.duplicate()
	style.content_margin_top = 21
	return style


func _draw_mark(button: Button, mark: AtlasTexture) -> void:
	var area := Rect2(roundf(button.size.x / 2) - 10, 3, 20, 20)
	button.draw_texture_rect(mark, area, false)


func _place(c: Control, x: float, y: float, w: float, h: float) -> void:
	c.position = Vector2(x, y).round()
	c.size = Vector2(w, h).round()


func _row(items: GridContainer, select: Callable, roster: bool) -> Button:
	var b := InventoryRow.new()
	_button(b, "", select)
	b.custom_minimum_size = Vector2(0, 69)
	items.add_child(b)
	b.size_flags_horizontal = Control.SIZE_EXPAND_FILL
	var icon := TextureRect.new()
	icon.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	icon.mouse_filter = Control.MOUSE_FILTER_IGNORE
	b.add_child(icon)
	_place(icon, 10, 8, 53, 53)
	for i in 2:
		var caption := Label.new()
		b.add_child(caption)
		_label(caption, 18 if i == 0 else 15, PAPER if i == 0 else MUTED)
		caption.anchor_right = 1
		caption.offset_left = 75
		caption.offset_right = -12
		caption.offset_top = 7 + i * 28
		caption.offset_bottom = 35 + i * 28
	if roster:
		b.custom_minimum_size = Vector2(0, 122)
		icon.anchor_left = 0.5
		icon.anchor_right = 0.5
		_place(icon, -33, 4, 66, 66)
		icon.offset_left = -33
		icon.offset_right = 33
		for i in 2:
			var l := b.get_child(i + 1) as Label
			l.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
			l.offset_left = 3
			l.offset_right = -3
			l.offset_top = 68 + i * 24
			l.offset_bottom = 94 + i * 24
	return b


func _plate(bg: Color, edge: Color, radius := 6) -> StyleBoxFlat:
	var style := StyleBoxFlat.new()
	style.bg_color = bg
	style.border_color = edge
	style.set_border_width_all(1)
	style.set_corner_radius_all(radius)
	return style


func _button(b: Button, caption: String, callback: Callable) -> void:
	b.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	b.text = caption
	b.focus_mode = Control.FOCUS_NONE
	var ring := _plate(Color.TRANSPARENT, Color("ffda8b"))
	ring.set_border_width_all(3)
	b.add_theme_stylebox_override("focus", ring)
	b.mouse_default_cursor_shape = Control.CURSOR_POINTING_HAND
	b.add_theme_font_size_override("font_size", 17)
	b.add_theme_color_override("font_color", PAPER)
	b.add_theme_color_override("font_disabled_color", MUTED)
	b.add_theme_stylebox_override("normal", resting)
	b.add_theme_stylebox_override("hover", _plate(Color("293e4a"), GOLD))
	b.add_theme_stylebox_override("pressed", _plate(Color("102633"), GOLD))
	b.add_theme_stylebox_override("disabled", _plate(Color("151c25"), Color("4a4e52")))
	b.pressed.connect(callback)


func _label(l: Label, pt: int, tint: Color) -> void:
	l.oversampling_with_scale = Control.OVERSAMPLING_WITH_SCALE_ENABLED
	l.add_theme_font_size_override("font_size", pt)
	l.add_theme_color_override("font_color", tint)
	l.text_overrun_behavior = TextServer.OVERRUN_TRIM_ELLIPSIS
	l.mouse_filter = Control.MOUSE_FILTER_IGNORE


func _color(e: Dictionary) -> Color:
	if e.get("active", false) or e.get("ready", false) or e.get("ripe", false):
		return GOLD
	return Color(RARITY.get(e.get("rarity", ""), "eee5d0"))


func _carry_status(e: Dictionary) -> String:
	if e.get("serve"):
		return "Travel meal   ·   Serve to party"
	if e.has("pack_id"):
		return "%s’s pack    ·    %s" % [e.owner_name, str(e.slot).capitalize()]
	if e.slot:
		return (
			"%s    ·    %s    ·    %s"
			% [
				str(e.rarity).capitalize(),
				e.role,
				(
					"Worn"
					if e.equipped
					else "Reserved" if e.get("owner_id") else str(e.slot).capitalize()
				)
			]
		)
	return "Quantity  %d    ·    %d gold each" % [e.quantity, e.value]


class InventoryRow:
	extends Button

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
		body.custom_minimum_size.x = minf(385.0, get_viewport_rect().size.x * 0.7)
		body.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
		card.add_child(body)
		return card


# Two long destinations must each be readable and have separate hit areas.
func _layout_actions(area: Vector2, body: Control, first: Button, other: Button) -> void:
	var width := area.x - 42
	var both := first.visible and other.visible
	var half := floorf((width - 10) / 2)
	var widest := maxf(first.get_minimum_size().x, other.get_minimum_size().x)
	var stacked := both and widest > half
	var span := half if both and not stacked else width
	var lift := 54 if stacked else 0
	first.position = Vector2(21, area.y - 68 - lift).round()
	other.position = Vector2(area.x - 21 - span, area.y - 68).round()
	first.size = Vector2(span, 47)
	other.size = first.size
	body.size.y = area.y - (201 if first.visible or other.visible else 138) - lift
