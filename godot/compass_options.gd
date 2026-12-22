extends Control

signal changed
signal ordered(command: String)
const TEXTURES := {
	"crop": preload("res://items/crop.svg"),
	"timber": preload("res://items/timber.svg"),
	"herb": preload("res://items/herb.svg"),
	"fish": preload("res://items/fish.svg"),
	"ore": preload("res://items/ore.svg"),
	"rose": preload("res://compass/rose.svg"),
	"claw": preload("res://compass/claw.svg"),
	"tune": preload("res://compass/tune.svg"),
	"lens": preload("res://compass/lens.svg"),
	"heritage": preload("res://compass/heritage.svg"),
	"ferry": preload("res://compass/ferry.svg"),
	"house": preload("res://compass/house.svg"),
	"portal": preload("res://compass/portal.svg"),
	"chest": preload("res://compass/chest.svg"),
	"quest": preload("res://compass/quest.svg"),
	"folk": preload("res://compass/folk.svg"),
	"defender": preload("res://compass/defender.svg"),
	"mender": preload("res://compass/mender.svg"),
	"striker": preload("res://compass/striker.svg"),
	"ally": preload("res://compass/ally.svg"),
	"leader": preload("res://compass/leader.svg"),
	"leaf": preload("res://compass/leaf.svg"),
	"route": preload("res://compass/route.svg"),
}
const INK := Color("0c151e")
const GOLD := Color("eabe74")
const FONT := Color("f1e5ca")
const MUTED := Color("b2c6c4")
const DIM := Color("63503e")
var opacity := 0.75
var magnification := 1
var party := true
var objective := true
var gathering := false
var trade_page := false
var trades: Array = []
var muted: Array = []
var enemies := false
var allowed := false
var panel := Rect2()
var zones: Array[Rect2] = []


func _ready() -> void:
	hide()
	mouse_filter = MOUSE_FILTER_STOP


func permission(access: bool) -> void:
	if allowed != access:
		allowed = access
		queue_redraw()


func surveys(frame: Dictionary) -> void:
	var next: Array = []
	for trade in frame.get("survey_filters", []):
		if trade.learned:
			next.append(trade)
	if next.is_empty():
		trade_page = false
	var hidden: Array = frame.get("muted_trades", [])
	var active: bool = frame.get("survey", false)
	if trades != next or hidden != muted or gathering != active:
		trades = next
		muted = hidden
		gathering = active
		queue_redraw()


func display() -> void:
	trade_page = false
	var parent := get_parent() as Control
	var viewport := get_viewport_rect().size
	position = -parent.position / parent.scale
	var tall := viewport.y > viewport.x * 1.18
	var zoom := minf(2.62 if tall else 1.0, minf(viewport.x / 410, viewport.y / 494))
	scale = Vector2.ONE * zoom / parent.scale
	size = viewport / zoom
	var anchor := (size - Vector2(392, 476)) * .5
	if not parent.get("expanded") and not tall and size.y > 600 and size.x > 660:
		anchor = Vector2(size.x - 634, 107)
	panel = Rect2(anchor.round(), Vector2(392, 476))
	show()
	queue_redraw()


func _input(event: InputEvent) -> void:
	if visible and event is InputEventKey and event.pressed:
		hide()
		if event.keycode == KEY_ESCAPE:
			get_viewport().set_input_as_handled()


func _gui_input(event: InputEvent) -> void:
	if event is InputEventMagnifyGesture:
		accept_event()
		return
	if not event is InputEventMouseButton or not event.pressed:
		return
	accept_event()
	if event.canceled or event.button_index not in [MOUSE_BUTTON_LEFT, MOUSE_BUTTON_RIGHT]:
		return
	if not panel.has_point(event.position) or event.button_index == MOUSE_BUTTON_RIGHT:
		hide()
		return
	for i in zones.size():
		if not zones[i].has_point(event.position):
			continue
		if trade_page:
			_trade_pressed(i)
			queue_redraw()
			break
		match i:
			0:
				hide()
			1, 2, 3, 4, 5:
				opacity = float(i - 1) * .25
			6:
				objective = not objective
			7:
				trade_page = not trades.is_empty()
			8:
				if not allowed:
					return
				enemies = not enemies
			9:
				party = not party
			10, 11, 12:
				magnification = i - 10
		queue_redraw()
		changed.emit()
		break


func _label(x: int, y: int, word: String, pt: int, color: Color, width: int = -1) -> void:
	draw_string(
		ThemeDB.fallback_font,
		panel.position + Vector2(x, y),
		word,
		HORIZONTAL_ALIGNMENT_LEFT if width < 0 else HORIZONTAL_ALIGNMENT_CENTER,
		width,
		pt,
		color,
		3,
		TextServer.DIRECTION_AUTO,
		TextServer.ORIENTATION_HORIZONTAL,
		1.65
	)


func _row(
	y: int, symbol: String, title: String, detail: String, enabled: bool, locked := false
) -> void:
	var pos := panel.position + Vector2(16, y)
	var box := Rect2(pos, Vector2(360, 60))
	zones.append(box)
	draw_rect(box, Color("1a3035") if enabled else Color("171f2b"))
	draw_rect(box, Color("507a74") if enabled else DIM, false)
	draw_texture_rect(
		TEXTURES[symbol],
		Rect2(pos + Vector2(10, (box.size.y - 40.) * .5), Vector2(40, 40)),
		false,
		Color("94979d") if locked else Color.WHITE
	)
	_label(75, y + 26, title, 17, FONT)
	_label(75, y + 49, detail, 13, MUTED)
	_label(
		304,
		y + 39,
		"Locked" if locked else "On" if enabled else "Off",
		15,
		Color("a5efcc") if enabled else GOLD,
		67
	)


func _draw() -> void:
	if not visible:
		return
	zones.clear()
	draw_rect(panel.grow(4), Color("05080aca"))
	draw_rect(panel, INK)
	draw_rect(panel, GOLD, false, 1.5)
	draw_rect(panel.grow(-5), DIM, false)
	if trade_page:
		_filters()
		return
	_label(21, 40, "Compass settings", 22, GOLD)
	zones.append(Rect2(panel.position + Vector2(326, 9), Vector2(56, 51)))
	_label(326, 42, "×", 26, FONT, 56)
	_label(22, 76, "Minimap background", 16, FONT)
	for i in 5:
		var x := 16 + 73 * i
		var box := Rect2(panel.position + Vector2(x, 89), Vector2(68, 54))
		zones.append(box)
		var selected := is_equal_approx(opacity, float(i) * .25)
		draw_rect(box, Color("294847") if selected else Color("172333"))
		draw_rect(box, GOLD if selected else DIM, false)
		_label(
			x, 122, ["Clear", "25%", "50%", "75%", "Solid"][i], 16, GOLD if selected else FONT, 68
		)
	_row(203, "quest", "Quest bearing", "Point to the tracked objective", objective)
	# Keep the hit indices stable even when the leader lacks a tracking skill.
	var y := 267
	if trades.is_empty():
		zones.append(Rect2())
	else:
		_row(y, "leaf", "Gathering filters   ›", "Choose which trades to track", gathering)
		y += 64
	if allowed:
		_row(y, "claw", "Animal tracks", "Show nearby animals", enemies)
		y += 64
	else:
		zones.append(Rect2())
	_row(y, "ally", "Party members", "Show companions on the map", party)
	_label(17, 181, "Zoom", 16, FONT)
	for i in 3:
		var x := 79 + 100 * i
		var box := Rect2(panel.position + Vector2(x, 151), Vector2(96, 44))
		zones.append(box)
		var selected := i == magnification
		draw_rect(box, Color("294847") if selected else Color("172333"))
		draw_rect(box, GOLD if selected else DIM, false)
		_label(x, 180, ["Wide", "Normal", "Close"][i], 16, GOLD if selected else FONT, 96)


func _trade_pressed(index: int) -> void:
	if index == 0:
		trade_page = false
	elif index == 1:
		ordered.emit("survey:all:" + ("off" if gathering else "on"))
	else:
		if index - 2 >= trades.size():
			return
		var trade: Dictionary = trades[index - 2]
		if trade.learned:
			ordered.emit("survey:" + trade.name + (":on" if trade.name in muted else ":off"))


func _filters() -> void:
	_label(22, 40, "Gathering filters", 22, GOLD)
	zones.append(Rect2(panel.position + Vector2(290, 7), Vector2(92, 52)))
	_label(290, 39, "‹ Back", 17, FONT, 92)
	_row(64, "leaf", "Gathering overlay", "Show nearby search areas", gathering)
	for i in trades.size():
		var trade: Dictionary = trades[i]
		var detail := "Saved while overlay is off"
		if gathering:
			detail = "Hidden on both maps" if trade.name in muted else trade.get("hint", "Show on both maps")
		_row(128 + 64 * i, trade.icon, trade.name, detail, trade.name not in muted)
	var hint := "Saved with this company"
	if gathering:
		hint = "Approach the area, then search by sight."
		if trades.all(func(t): return t.name in muted):
			hint = "Turn on a trade to show search areas."
	_label(0, 461, hint, 14, MUTED, 392)
