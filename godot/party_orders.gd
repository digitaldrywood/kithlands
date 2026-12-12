extends CanvasLayer

const PRIORITIES := {
	"focus": "Leader’s target",
	"nearest": "Nearest threat",
	"wounded": "Lowest health %",
	"caster": "Casting first"
}
var game: Node
var trigger := Button.new()
var curtain := ColorRect.new()
var page := Control.new()
var pending := ""
var hint := Button.new()
var signature := ""


func _ready() -> void:
	game = get_parent()
	layer = 79
	game.shelf._button(trigger, "Party orders   ·   T", self)
	trigger.pressed.connect(toggle)
	curtain.color = Color("050a12ed")
	add_child(curtain)
	curtain.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	curtain.hide()
	curtain.add_child(page)
	game.shelf._button(hint, "", self)
	hint.pressed.connect(cancel)
	hint.hide()
	get_viewport().size_changed.connect(layout)
	layout()


func layout() -> void:
	var screen := get_viewport().get_visible_rect().size
	page.size = Vector2(800, 580)
	page.scale = Vector2.ONE * minf(screen.x / 820, screen.y / 600)
	page.position = (screen - page.size * page.scale) / 2
	game.shelf.place_shortcut(trigger, true)
	hint.size = Vector2(400, 44)
	hint.position = Vector2(screen.x / 2 - 200, 52)


func _process(_dt: float) -> void:
	var allowed: bool = game.booted and not game.founding and game.shelf.trigger.visible
	if not allowed:
		cancel()
		curtain.hide()
	trigger.visible = allowed and not curtain.visible and pending.is_empty()
	if curtain.visible and allowed:
		var key: String = str(game.state.leader) + game.state.formation
		for member in game.state.party:
			key += member.hero_id + member.priority + str(member.has("post")) + member.tactic.label
		if key != signature:
			signature = key
			refresh()


func toggle() -> void:
	cancel()
	curtain.visible = not curtain.visible
	signature = ""


func cancel() -> void:
	pending = ""
	hint.hide()


func _button(title: String, rect: Rect2, action: Callable) -> Button:
	var b := Button.new()
	game.shelf._button(b, title, page)
	b.position = rect.position
	b.size = rect.size
	b.pressed.connect(action)
	return b


func _label(title: String, rect: Rect2, pt: int) -> void:
	var label := Label.new()
	page.add_child(label)
	label.text = title
	label.position = rect.position
	label.size = rect.size
	label.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	label.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	label.add_theme_font_size_override("font_size", pt)
	label.add_theme_color_override("font_color", Color("f3d193"))


func refresh() -> void:
	for child in page.get_children():
		page.remove_child(child)
		child.queue_free()
	_label("Party orders", Rect2(0, 0, 800, 60), 34)
	_label(
		"Choose companion skills and targets. The leader stays under your control.",
		Rect2(0, 58, 800, 32),
		17
	)
	for i in game.state.party.size():
		var m: Dictionary = game.state.party[i]
		var id: String = m.hero_id
		var lead: bool = i == int(game.state.leader)
		var y: int = 96 + i * 97
		var face := _button(
			m.name + "\n" + ("Leading" if lead else "Take lead"),
			Rect2(8, y, 201, 62),
			_lead.bind(i)
		)
		face.icon = game.shelf.HUD.portrait(id)
		face.disabled = lead or m.hp <= 0
		var priority: String = m.priority
		var index := (PRIORITIES.keys().find(priority) + 1) % PRIORITIES.size()
		_button(
			"Target\n" + PRIORITIES[priority],
			Rect2(215, y, 164, 62),
			_order.bind(id, PRIORITIES.keys()[index])
		)
		if lead:
			_label("Manual skills    ·    Direct movement", Rect2(384, y, 408, 62), 17)
		else:
			var held := m.has("post")
			_button("Skills\n" + m.tactic.label, Rect2(385, y, 144, 62), _order.bind(id, "tactics"))
			_label(m.tactic.detail, Rect2(15, y + 62, 770, 30), 15)
			_button(
				"Follow" if held else "Hold here",
				Rect2(535, y, 116, 62),
				_order.bind(id, "follow" if held else "hold")
			)
			_button("Set position", Rect2(657, y, 135, 62), _post.bind(id, m.name))
	if game.state.party.size() == 1:
		_label(
			"Finish a homeland story to recruit a hero.\nOpen the roster with R to begin.",
			Rect2(0, 211, 800, 100),
			20
		)
	_label("Formation", Rect2(0, 383, 800, 32), 19)
	var shapes := ["wedge", "column", "spread"]
	for i in shapes.size():
		var shape: String = shapes[i]
		_button(shape.capitalize(), Rect2(89 + 210 * i, 420, 200, 50), _shape.bind(shape)).disabled = (
			game.state.formation == shape
		)
	_button("Regroup everyone", Rect2(154, 502, 238, 52), _order.bind("", "rally"))
	_button("Return", Rect2(408, 502, 238, 52), toggle)


func _shape(shape: String) -> void:
	game.link.intent.formation = shape


func _lead(index: int) -> void:
	game.link.intent.leader = index


func _order(hero: String, mode: String) -> void:
	game.link.intent.order = {"hero": hero, "mode": mode}


func _post(hero: String, title: String) -> void:
	curtain.hide()
	pending = hero
	hint.text = title + "   ·   Tap ground within 10 m   ·   Cancel"
	hint.show()


func position_member(mouse: Vector2) -> void:
	var cam: Camera3D = game.camera
	var p = Plane(Vector3.UP, 0).intersects_ray(
		cam.project_ray_origin(mouse), cam.project_ray_normal(mouse)
	)
	if p != null:
		game.link.intent.order = {"hero": pending, "mode": "guard", "x": p.x, "z": p.z}
	cancel()


func handle_key(event: InputEventKey) -> bool:
	if event.keycode == KEY_T and (trigger.visible or curtain.visible):
		toggle()
		return true
	if curtain.visible:
		if event.keycode == KEY_ESCAPE:
			toggle()
		return true
	if event.keycode == KEY_ESCAPE and pending:
		cancel()
		return true
	return false
