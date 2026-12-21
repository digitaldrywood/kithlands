extends "res://satchel_theme.gd"

const Jump := preload("res://field_jump.gd")
const PREVIEW_RUN_SPEED := 6.66

var trigger := Button.new()
var last_block := ""
var curtain := ColorRect.new()
var page := Panel.new()
var title := Label.new()
var subtitle := Label.new()
var wallet := Label.new()
var detail := Label.new()
var back := Button.new()
var action := Button.new()
var figures: SubViewport
var camera: Camera3D
var portrait := TextureRect.new()
var preview
var gait := Button.new()
var jump := Button.new()
var turn := Label.new()
var status := Label.new()
var leap: Jump
var running := false
var studio_height := 0.
var studio_size := 0.
var load_failed := false
var game
var offer := {}
var from_party := false
var reviewing := false
var pending := false
var landing_actor := 0
var landing_hero := ""
var landing_riding := false


func _ready() -> void:
	game = get_parent()
	layer = 55
	resting = _plate(Color("102330"), BRASS)
	add_child(trigger)
	trigger.hide()
	_button(trigger, "", toggle)
	add_child(curtain)
	curtain.set_anchors_and_offsets_preset(Control.PRESET_FULL_RECT)
	curtain.color = Color("030912aa")
	curtain.hide()
	curtain.add_child(page)
	page.add_theme_stylebox_override("panel", _plate(Color("0b1925fc"), BRASS, 12))
	page.size = Vector2(532, 546)
	for line in [title, subtitle, wallet, detail]:
		page.add_child(line)
		line.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
		line.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	_label(title, 26, GOLD)
	_label(subtitle, 16, MUTED)
	_label(wallet, 18, GOLD)
	_label(detail, 17, PAPER)
	detail.autowrap_mode = TextServer.AUTOWRAP_WORD_SMART
	_place(title, 14, 12, 504, 38)
	_place(subtitle, 14, 50, 504, 28)
	_place(wallet, 14, 402, 504, 28)
	_place(detail, 20, 430, 492, 44)
	page.add_child(status)
	_label(status, 20, PAPER)
	status.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	status.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	_place(status, 16, 80, 500, 276)
	page.add_child(turn)
	_label(turn, 16, MUTED)
	turn.text = "Drag to rotate"
	turn.horizontal_alignment = HORIZONTAL_ALIGNMENT_CENTER
	turn.vertical_alignment = VERTICAL_ALIGNMENT_CENTER
	_place(turn, 20, 358, 160, 42)
	page.add_child(gait)
	page.add_child(jump)
	_button(gait, "Run", _toggle_run)
	_button(jump, "Jump", _jump)
	gait.focus_mode = Control.FOCUS_ALL
	jump.focus_mode = Control.FOCUS_ALL
	_place(gait, 182, 358, 160, 42)
	_place(jump, 352, 358, 160, 42)
	page.add_child(back)
	page.add_child(action)
	_button(back, "Close", _back)
	_button(action, "", _choose)
	_place(back, 20, 478, 150, 48)
	_place(action, 182, 478, 330, 48)
	action.add_theme_stylebox_override("normal", _plate(Color("1c4b44"), Color("78c3ac")))
	action.focus_mode = Control.FOCUS_ALL
	back.focus_mode = Control.FOCUS_ALL
	page.add_child(portrait)
	portrait.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	portrait.mouse_default_cursor_shape = Control.CURSOR_DRAG
	portrait.gui_input.connect(_rotate)
	_place(portrait, 16, 80, 500, 276)


func _toggle_run() -> void:
	running = not running
	gait.text = "Stand" if running else "Run"


func _jump() -> void:
	if not preview or leap:
		return
	var profile: Dictionary = game.world.get("jumps", {}).get(offer.hero, {})
	if profile:
		leap = Jump.new(profile, game.shelf.settings.values.motion > 0)
		leap.saddle()


func _rotate(event: InputEvent) -> void:
	if event is InputEventMouseMotion and event.button_mask & MOUSE_BUTTON_MASK_LEFT:
		preview.rotation.y += event.relative.x * .012
	elif event is InputEventScreenDrag:
		preview.rotation.y += event.relative.x * .012


func _request_preview() -> void:
	load_failed = false
	portrait.hide()
	var packs = get_tree().get_first_node_in_group("hero_packs")
	if not packs or packs.ensure("mount_" + offer.model, _downloaded):
		_studio()
	_describe()


func _downloaded(id: String, success: bool) -> void:
	if not curtain.visible or id != "mount_" + offer.model:
		return
	load_failed = not success
	if success:
		_studio()
	_describe()


func _studio() -> void:
	portrait.show()
	if not figures:
		figures = SubViewport.new()
		camera = Camera3D.new()
		preload("res://hero_stage.gd").setup(self, figures, camera)
		figures.size = Vector2i(840, 464)
		portrait.texture = figures.get_texture()
		for disk in figures.get_children():
			if disk is MeshInstance3D:
				disk.scale = Vector3(1.58, 1., 1.58)
	preview = preload("res://field_mount.gd").new()
	figures.add_child(preview)
	if not preview.setup(offer.model):
		_close()
		return
	var tall: bool = offer.model in preload("res://field_mount.gd").TALL
	var center := 1.46 if tall else 1.05
	studio_size = 3.72 if tall else 2.86
	camera.size = studio_size
	camera.position = Vector3(0., center + .85, 6.)
	camera.look_at(Vector3.UP * center)
	studio_height = camera.position.y
	preview.rotation.y = -1.02
	figures.render_target_update_mode = SubViewport.UPDATE_ALWAYS


func _process(dt: float) -> void:
	var current: Dictionary = game.state.get("mount", {})
	if landing_actor:
		_check_landing(current)
	if curtain.visible:
		if current.get("hero") != offer.hero or game.state.get("combat") or game.spirits.departed():
			_close()
			return
		var screen := get_viewport().get_visible_rect().size
		page.scale = Vector2.ONE * minf(1.2, minf(screen.x / 560., screen.y / 574.))
		page.position = (screen - page.size * page.scale) * .5
		if preview:
			if leap and not leap.advance(dt):
				leap = null
			var clearance := maxf(0., leap.lift) * .85 if leap else 0.
			camera.size = studio_size + clearance
			camera.position.y = studio_height + clearance * .5
			var travel := Vector3.BACK * dt * PREVIEW_RUN_SPEED if running else Vector3.ZERO
			preview.advance(dt, travel, leap)
		if current != offer or pending and not game.link.in_flight and game.link.orders.is_empty():
			pending = false
			offer = current
			_describe()
		return
	trigger.visible = (
		game.shelf.trigger.visible and game.tactics.trigger.visible and not current.is_empty()
		and (current.owned or current.at_vendor) and not game.spoils.visible
	)
	if not trigger.visible:
		return
	game.shelf.place_shortcut(trigger, true)
	trigger.position.y -= (trigger.size.y + 6.) * trigger.scale.y
	trigger.text = "Dismount" if current.riding else "Ride" if current.owned else "Stable"
	if landing_actor:
		trigger.text = "Cancel"
	if not game.hud.touch:
		trigger.text += "  ·  F4"
	var blocked: String = current.get("ride_blocked", "") if current.owned and not current.riding else ""
	trigger.tooltip_text = blocked if blocked else current.name
	trigger.accessibility_description = trigger.tooltip_text
	if last_block and last_block != blocked:
		if game.hud.toast == last_block:
			game.hud.toast_left = 0.
			game.hud.toast = ""
		last_block = ""


func _leader():
	if game.state.get("party"):
		return game.actors.get(game.state.party[int(game.state.leader)].id)
	return null


func _cancel_landing() -> void:
	landing_actor = 0
	game.hud.notify("Dismount cancelled" if landing_riding else "Ride cancelled")


func _switch_mount() -> void:
	if landing_actor:
		_cancel_landing()
		return
	if game.link.changing_mount() or game.link.orders_full() or game.hud.incoming_hero:
		return
	var actor = _leader()
	if actor and actor.jumping:
		landing_actor = actor.get_instance_id()
		landing_hero = offer.hero
		landing_riding = offer.riding
		game.hud.notify("Dismount on landing" if landing_riding else "Ride on landing")
	else:
		game.order("mount:off" if offer.riding else "mount:ride:" + offer.hero)


func _check_landing(current: Dictionary) -> void:
	var actor = _leader()
	if (
		not actor or actor.get_instance_id() != landing_actor or actor.down
		or current.get("hero") != landing_hero or current.riding != landing_riding
		or game.hud.incoming_hero or game.link.orders_full()
		or not current.owned or game.state.get("combat") or game.spirits.departed()
		or not game._field_open() or game.tactics.pending or game.spoils.visible
		or current.get("ride_blocked", "") or game.link.changing_mount()
	):
		_cancel_landing()
	elif not actor.jumping:
		landing_actor = 0
		game.order("mount:off" if landing_riding else "mount:ride:" + landing_hero)


func toggle() -> void:
	if curtain.visible:
		_close()
		return
	offer = game.state.get("mount", {})
	if not offer or game.spirits.departed():
		return
	if offer.owned and not game.bag.visible:
		if not offer.riding and offer.get("ride_blocked", ""):
			last_block = offer.ride_blocked
			game.hud.notify(last_block)
		elif not game.state.get("combat", false):
			_switch_mount()
		return
	if game.state.get("combat", false):
		return
	from_party = game.bag.visible and game.bag.page == "party"
	game.bag.handle_escape()
	game.auto_run = false
	trigger.hide()
	curtain.show()
	_request_preview()
	if curtain.visible:
		back.grab_focus()


func _describe() -> void:
	status.visible = preview == null
	for control in [gait, jump, turn]:
		control.visible = preview != null
	title.text = offer.name
	subtitle.text = "%s    ·    Level %d" % [offer.vendor_name, offer.level]
	var speed := roundi((float(offer.speed) - 1.) * 100.)
	wallet.text = "%d gold    ·    You have %d" % [offer.cost, game.state.gold]
	if not preview:
		back.text = "Close"
		action.disabled = not load_failed
		action.text = "Retry preview" if load_failed else "Loading…"
		status.text = "Couldn’t load the preview" if load_failed else "Preparing your mount…"
		detail.text = "Check your connection and try again." if load_failed else "Drag to rotate once the mount appears."
		return
	var blocked: String = offer.get("buy_blocked", "")
	if offer.owned:
		pending = false
		reviewing = false
		blocked = offer.get("ride_blocked", "") if not offer.riding else ""
		wallet.text = "Owned    ·    %d gold remaining" % game.state.gold
		action.text = "Dismount" if offer.riding else "Ride now"
	elif reviewing:
		action.text = "Confirm purchase  ·  %d gold" % offer.cost
	else:
		action.text = "Buy for %d gold" % offer.cost
	back.text = "Cancel" if reviewing else "Close"
	detail.text = "Ride %d%% faster outside combat. Allies keep pace." % speed
	if blocked:
		detail.text = "Travel %d%% faster. %s" % [speed, blocked]
	elif reviewing:
		detail.text = "Buy this mount? You’ll have %d gold left." % [game.state.gold - offer.cost]
	action.disabled = pending or not blocked.is_empty()


func _choose() -> void:
	if action.disabled:
		return
	if not preview:
		_request_preview()
		return
	if offer.owned:
		_switch_mount()
		_close()
	elif reviewing:
		pending = true
		game.order("mount:buy:" + offer.hero)
		_describe()
	else:
		reviewing = true
		_describe()
		back.grab_focus()


func _back() -> void:
	if reviewing and not pending:
		reviewing = false
		_describe()
	else:
		_close()
		if from_party:
			game.bag.show_page("party")
			game.bag.shortcut.grab_focus()


func _close() -> void:
	running = false
	gait.text = "Run"
	leap = null
	curtain.hide()
	reviewing = false
	pending = false
	if figures:
		figures.render_target_update_mode = SubViewport.UPDATE_DISABLED
	if preview:
		preview.queue_free()
		preview = null


func _input(event: InputEvent) -> void:
	if not curtain.visible or not event is InputEventKey:
		return
	if event.pressed and not event.echo and event.keycode in [KEY_ESCAPE, KEY_F4]:
		_back()
	elif event.keycode in [KEY_ENTER, KEY_SPACE, KEY_TAB, KEY_LEFT, KEY_RIGHT]:
		return
	get_viewport().set_input_as_handled()
