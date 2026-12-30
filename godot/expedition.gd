extends Node3D

const Pick = preload("res://field_pick.gd")
const QuestHosts := preload("res://quest_hosts.gd")
const Sign = preload("res://field_sign.gd")
const Actor = preload("res://field_actor.gd")
const Lens = preload("res://atlas.gd")
const Link = preload("res://field_link.gd")
const Atmosphere = preload("res://atmosphere.gd")
const Feedback = preload("res://feedback.gd")
var link := Link.new()
var arrival
var _back_frame := -1
var landscapes := preload("res://world_packs.gd").new()
var atlas := Lens.new()
var stable := preload("res://stable.gd").new()
var tactics := preload("res://party_orders.gd").new()
var shelf := preload("res://company_shelf.gd").new()
var weather := Atmosphere.new()
var frog_ferries := preload("res://paper_boats.gd").new()
var memorial := preload("res://paper_boats.gd").new()
var feedback := Feedback.new()
var tracks := preload("res://snow_tracks.gd").new()
var trail := preload("res://field_trail.gd").new()
var impacts := preload("res://combat_text.gd").new()
var powers := preload("res://ancestry_effects.gd").new()
var region
var _lands: Array = []
var frontier
var wilderness
var crossing_boards: MeshInstance3D
var hud
const MINT_BED := Vector3(-3.4, 0, 1.55)
var mill: Node3D
var wheel: Node3D
var camp: Node3D
var herbs: Node3D
# Presentation radii. Go still simulates every foe. Spawn a few metres
# before the 23 m visibility boundary and allow room for short reversals.
const RELEASE_RADIUS := preload("res://world_packs.gd").RELEASE_RADIUS
var actors: Dictionary = {}
var gestures := preload("res://emote_picker.gd").new()
var gesture_keys: Dictionary = {}
var _shift_walk := ShiftWalk.new()
var envoy := preload("res://field_envoy.gd").new()
var markers: Dictionary = {}
var enemy_names: Array[Label3D] = []
var enemy_warnings: Array[Node3D] = []
var ground_warnings: Array[Node3D] = []
var wave_marks: Array[MeshInstance3D] = []
var sign_index := Sign.Index.new()
var sites: Dictionary = {}
var _portrait_prepared := false
var world: Dictionary = {}
var state: Dictionary = {}
var center := Vector3(-5, 0, 0)
var lens := 1.0
var zoom_distance := 1.0
var zoom_velocity := 0.
var orbit := 0.0
var look_goal := Vector2.INF
var look_enemy := ""
var look_site := ""
var look_leader := ""
var look_aspect := 1.
var hold_course := false
var tilt := 0.0
const MIN_PITCH := .12
var _orbit_elevation := .58
var view_button := MOUSE_BUTTON_NONE
var _touch_drag := false
var _look_window
var _return_mouse := Vector2.INF
var touch_photo := false
var view_start := Vector2.ZERO
var _pressed_look := ""
var _used_right_strafe := false
var orbit_finger := -1
var _view_points := {}
var _pinch_span := 0.
var _pinch_lens := 1.
var running_with_mouse := false
var auto_run := false
var _jump_after_switch := ""
var _saddle_jump := SaddleJump.new()
var looking := false
var travel_bearing := INF
var dueling := Vector3.ZERO
const HANDOFF_RAMP := .12
var combat_leader := ""
var handoff_age := 0.
var scout_offset := Vector3.ZERO
var dialogue_motion := DialogueMotion.new()
var combat_pull := 0.0
var melee_lift := 0.
var ranged_view := 0.
var warning_fit := Vector2.ZERO
var steady_span := 0.
var work_pull := 0.0
var work_angle := 0.
var study_site: Dictionary = {}
var opening_site := false
var manual_study_site := ""
var study_pull := 0.
var study_bias := Vector3.ZERO
var travel_pull := 0.0
var riding_pull := 0.
const BridgeLights := preload("res://bridge_lights.gd")
var portrait_fill := BridgeLights.portrait_light()
var optics: CameraAttributesPractical
var sky := CanvasLayer.new()
var notice := Label.new()
var drops := preload("res://loot_lights.gd").new()
var spirits := preload("res://spirit_return.gd").new()
var spoils := preload("res://loot_window.gd").new()
var approaching := ""
var bag := preload("res://satchel.gd").new()
var almanac := preload("res://almanac.gd").new()
var climate := preload("res://field_climate.gd").new()
var trial := preload("res://field_trial.gd").new()
var council := preload("res://council.gd").new()
var curtain := preload("res://story_curtain.gd").new()
var booted := false
var founding
var resources := {}
var _pointing := false
var _hover_host := ""
var _mouse_inside := false
var _pointer_delay := 0.
var path := MeshInstance3D.new()
var guide := ImmediateMesh.new()
@onready var camera: Camera3D = $Camera


func prop(file: String, point := Vector3.ZERO) -> Node3D:
	var model: Node3D = load("res://assets/" + file + ".glb").instantiate()
	add_child(model)
	model.position = point
	return model


static func install_symbols() -> void:
	var font := ThemeDB.fallback_font
	var symbols := preload("res://type/KithlandsSymbols.ttf")
	if symbols not in font.fallbacks:
		font.fallbacks = font.fallbacks + [symbols]


func _enter_tree() -> void:
	install_symbols()


func _ready() -> void:
	if OS.has_feature("macos"):
		get_tree().auto_accept_quit = false
		get_window().close_requested.connect(shutdown, CONNECT_ONE_SHOT)
	camera.fov = 37
	# A soft bounce brings the eyes out of shade at portrait distance.
	add_child(portrait_fill)
	if OS.has_feature("android"):
		get_tree().quit_on_go_back = false
		arrival = load("res://android_arrival.gd").new()
		add_child(arrival)
		link.disconnected.connect(arrival.hide)
	# The creator renders its own lit viewport. Keep the valley asleep until
	# setup_world has a playable company, including after a slot change.
	get_viewport().disable_3d = true
	if OS.has_feature("web") or OS.has_feature("mobile"):
		camera.far = 42.0
		get_viewport().mesh_lod_threshold = 2.0
		get_viewport().msaa_3d = Viewport.MSAA_DISABLED
	if RenderingServer.get_current_rendering_method() == "forward_plus":
		optics = CameraAttributesPractical.new()
		optics.dof_blur_far_distance = 5.1
		optics.dof_blur_far_transition = 5.5
		optics.dof_blur_amount = 0.095
		camera.attributes = optics
	add_child(weather)
	frog_ferries.lamp_tint = Vector3(.28, 2.6, 1.65)
	frog_ferries.position.z = 6.75
	add_child(frog_ferries)
	add_child(memorial)
	weather.setup(null, camera, true)
	add_child(climate)
	climate.setup(weather)
	add_child(feedback)
	add_child(trail)
	add_child(tracks)
	add_child(powers)
	add_child(path)
	path.mesh = guide
	var paint := StandardMaterial3D.new()
	paint.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	paint.albedo_color = Color("f6df92")
	path.material_override = paint
	hud = load("res://field_hud.gd").new()
	hud.compass = atlas
	hud.frame_age = link.frame_age
	link.movement_sent.connect(hud.stick_sent)
	link.disconnected.connect(hud._release_stick)
	add_child(hud)
	# Labels and selection rings live in 3D. Culling them with the HUD
	# keeps photo mode clean without changing targeting or actor state.
	hud.visibility_changed.connect(_field_labels)
	hud.add_child(impacts)
	hud.move_child(impacts, 0)
	hud.ordered.connect(order)
	hud.select_member.connect(_select_member)
	hud.trade_lead.connect(_trade_lead)
	hud.cycle_target.connect(func(): link.select_target("scout:" + hud.scout.id if hud.scout else "next"))
	hud.route.scout_foe.connect(func(id):
		if _field_open() and state.get("scout_id") == id and not state.get("target"):
			link.select_target("scout:" + id)
	)
	hud.route.face_site.connect(_look_at_site)
	hud.route.preview_quest.connect(func(id: String):
		show_bag("quests")
		preload("res://field_journal.gd").open_chapter(bag, "chapter:" + id)
	)
	hud.route.face_foe.connect(func(id):
		if state.get("target") == id:
			_look_at_enemy()
	)
	hud.select_caster.connect(link.select_target)
	hud.target_attacker.connect(func(id): link.select_target("attacker:" + id))
	hud.formation.connect(formation)
	hud.craft.connect(bag.show_trade)
	hud.inspect_recipe.connect(bag.show_recipe)
	hud.storage_requested.connect(bag.show_storage)
	hud.cycle_light.connect(change_light)
	hud.photo_requested.connect(_start_photo)
	hud.cycle_zoom.connect(func(): lens = .63 if lens > .8 else .315 if lens > .5 else 1.)
	hud.bag.connect(show_bag)
	bag.finds = hud.finds
	hud.view_find.connect(bag.show_find)
	hud.manual.connect(show_bag.bind("guide"))
	hud.recruit.connect(bag.show_recruits)
	hud.roster.connect(show_bag.bind("roster"))
	hud.talents.connect(show_bag.bind("talents"))
	hud.review_recruit.connect(bag.show_recruits)
	hud.review_contract.connect(bag.show_contract)
	hud.steps.review_join.connect(func(id: String):
		bag.show_recruits(id)
		bag.picker.review_join(id)
	)
	hud.steps.review_bond.connect(func(id: String):
		preload("res://field_journal.gd").open_chapter(bag, "view_bond:" + id)
	)
	hud.steps.inspect_gear.connect(_inspect_reward)
	add_child(sky)
	sky.layer = 3
	sky.add_child(atlas)
	atlas.expansion_changed.connect(func(is_expanded: bool):
		if is_expanded:
			bag.close_all()
		sky.visible = is_expanded or hud.visible
	)
	atlas.destination.connect(navigate)
	atlas.track_supply.connect(order)
	atlas.open_journal.connect(show_bag.bind("quests"))
	atlas.options.ordered.connect(order)
	atlas.options.changed.connect(_update_quest_bearing)
	_update_quest_bearing()
	sky.add_child(notice)
	notice.position = Vector2(30, 185)
	notice.add_theme_constant_override("outline_size", 5)
	notice.text = "Opening your adventure…"
	add_child(bag)
	add_child(drops)
	add_child(spoils)
	add_child(spirits)
	spirits.ordered.connect(order)
	spoils.prompt.reparent(hud, false)
	hud.loot_button = spoils.prompt
	spoils.inspect.connect(_choose_loot)
	spoils.ordered.connect(order)
	add_child(curtain)
	add_child(almanac)
	almanac.ordered.connect(order)
	add_child(trial)
	trial.ordered.connect(order)
	add_child(council)
	council.ordered.connect(order)
	council.sheet.inspect_gear.connect(_inspect_reward)
	council.sheet.locate_clue.connect(func(site: Dictionary):
		council.handle_escape()
		if not atlas.expanded:
			atlas.toggle(site)
	)
	council.visibility_changed.connect(_field_labels)
	bag.ordered.connect(order)
	bag.formation_requested.connect(func(shape: String): link.queue_tactic({"formation": shape}))
	bag.trade_lead.connect(_trade_lead)
	bag.review_loot.connect(hud.review_loot)
	bag.visibility_changed.connect(feedback.play_effect.bind("page"))
	bag.visibility_changed.connect(func(): hud.set_bag_open(bag.visible))
	if hud.has_signal("powers"):
		hud.connect("powers", show_bag.bind("powers"))
	if hud.has_signal("journal"):
		hud.connect("journal", show_bag.bind("quests"))
	hud.show_map.connect(func():
		if not atlas.expanded:
			atlas.toggle({}, false)
	)
	curtain.locate_choice.connect(func(id: String):
		if sites.has(id) and not atlas.expanded:
			atlas.toggle(sites[id])
	)
	hud.locate_choice.connect(func(id: String):
		if atlas.expanded:
			return
		var loot: Dictionary = hud.tracked.get("optional_loot", {})
		if loot.get("id") == id:
			atlas.toggle(loot)
		elif sites.has(id):
			atlas.toggle(sites[id])
	)
	bag.locate_clue.connect(func(site: Dictionary):
		if not atlas.expanded:
			atlas.toggle(site)
	)
	bag.training.find_camp = atlas.training_site
	bag.training.show_camp.connect(bag.locate_service.emit)
	bag.locate_service.connect(func(id: String):
		if sites.has(id) and not atlas.expanded:
			atlas.toggle(sites[id])
	)
	bag.show_map.connect(func():
		if not atlas.expanded:
			atlas.toggle({}, false)
	)
	link.battle_open = _field_open
	link.snapshot.connect(receive)
	link.disconnected.connect(func():
		trial.expect("")
		_jump_after_switch = ""
		_saddle_jump.pending = 0
		hud.incoming_hero = ""
		notice.text = "Reconnecting to the expedition…"
	)
	add_child(landscapes)
	add_child(link)
	add_child(shelf)
	add_child(tactics)
	add_child(stable)
	var gesture_layer := CanvasLayer.new()
	gesture_layer.layer = 90
	add_child(gesture_layer)
	gesture_layer.add_child(gestures)
	gestures.requested.connect(_play_gesture)
	gestures.visibility_changed.connect(func(): shelf.set_process_input(not gestures.visible))
	bag.gestures_requested.connect(_open_gestures.bind(true))
	bag.stable_requested.connect(stable.toggle)
	if OS.get_environment("FIELD_PROOF"):
		var tour = load("res://expedition_tour.gd").new()
		add_child(tour)
		tour.run(self, OS.get_environment("FIELD_PROOF"))


# Keep the mixer alive long enough to release the last audio buffers.
# Stop new frames and delayed impact sounds during this short drain.
func shutdown(code := 0) -> void:
	set_process(false)
	link.set_process(false)
	if link.snapshot.is_connected(receive):
		link.snapshot.disconnect(receive)
	await feedback.drain(climate.players.values())
	get_tree().quit(code)


func formation() -> void:
	if not state.is_empty():
		link.cycle_formation(state.formation)


func change_light() -> void:
	if booted and not (founding or bag.visible or atlas.expanded or curtain.visible):
		almanac.open()


func _inspect_reward(id: String) -> void:
	for item in state.inventory:
		if item.id == id:
			council.handle_escape()
			bag.show_page("equipment")
			bag.equipment.open_item(item)
			return


func show_bag(page: String = "bag") -> void:
	if atlas.expanded:
		atlas.toggle()
	if bag.visible and bag.current_page() == page:
		bag.handle_escape()
	else:
		bag.show_page(page)


func _stop_loot_walk() -> void:
	if approaching != "":
		link.stop_loot(approaching)
		approaching = ""


func _choose_loot(id := "", quick := false) -> void:
	if (quick or state.get("auto_loot", false)) and id == "" and spoils.visible:
		id = spoils.selection()
	var origin := point(state.party[int(state.leader)])
	var chosen := spoils.choose(Vector2(origin.x, origin.z), id)
	if chosen.is_empty():
		return
	if quick:
		if chosen.near:
			order("loot:" + str(chosen.id) + ":all")
		else:
			hud.notify("Move closer to loot " + str(chosen.name))
		return
	auto_run = false
	if chosen.near:
		approaching = ""
		_open_or_collect(chosen.id)
	else:
		spoils.dismiss()
		approaching = chosen.id
		link.enqueue("approach-loot:" + approaching)


func _open_or_collect(id: String) -> void:
	if state.get("auto_loot", false):
		order("loot:" + id + ":all")
	else:
		link.inspect_loot(id)
		spoils.open(id)


func _loot_height(at: Vector3) -> float:
	return region.footing.height(at) + region.footing.sample(at)


func _mark_reinforcements(data: Dictionary) -> void:
	var wave: Dictionary = data.get("reinforcements", {})
	var entries: Array = wave.get("entries", [])
	while wave_marks.size() < entries.size():
		var marker := MeshInstance3D.new()
		var plane := PlaneMesh.new()
		plane.subdivide_width = 7
		plane.subdivide_depth = 7
		marker.mesh = plane
		marker.layers = Sign.HUD_MASK
		marker.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		var paint := ShaderMaterial.new()
		paint.shader = preload("res://danger.gdshader")
		paint.set_shader_parameter("arrival", true)
		marker.material_override = paint
		add_child(marker)
		wave_marks.append(marker)
	for i in wave_marks.size():
		var marker := wave_marks[i]
		marker.visible = i < entries.size()
		if not marker.visible:
			continue
		var at := point(entries[i])
		at.y = .094 + region.footing.sample(at)
		marker.position = at
		var bank: RefCounted = region.footing.grade(at)
		var paint: ShaderMaterial = marker.material_override
		paint.set_shader_parameter("shelf", bank.parameters() if bank else Vector4.ZERO)
	if not entries.is_empty():
		_charge_wave(wave_marks, wave, 0., shelf.settings.values.motion > 0)


static func _charge_wave(markers: Array[MeshInstance3D], wave: Dictionary, age: float, reduced: bool) -> void:
	var left := preload("res://battle_focus.gd").wave_left(wave, age)
	var charge := .5 if reduced else clampf(1. - left / maxf(.001, wave.duration), 0., 1.)
	for marker in markers:
		if marker.visible:
			var paint: ShaderMaterial = marker.material_override
			paint.set_shader_parameter("charge", charge)


static func interrupted_loot_walk(id: String, data: Dictionary, orders: Array) -> bool:
	if not data.path.is_empty() or orders.has("approach-loot:" + id):
		return false
	for pile in data.get("loot", []):
		if pile.id == id:
			return not pile.near
	return true


func _refresh_loot(data: Dictionary) -> void:
	drops.refresh(data, _loot_height, actors)
	spoils.refresh(data)
	if bag.visible or atlas.expanded or shelf.veil.visible or almanac.visible or trial.visible or council.visible:
		_stop_loot_walk()
		spoils.dismiss()
		spoils.prompt.hide()
		return
	if approaching and interrupted_loot_walk(approaching, data, link.orders):
		approaching = ""
	if approaching == "":
		if data.get("combat", false) or data.get("cast", "") or tactics.curtain.visible:
			spoils.prompt.hide()
		else:
			var leader := point(data.party[int(data.leader)])
			spoils.offer(Vector2(leader.x, leader.z), hud.touch)
		return
	spoils.prompt.hide()
	for pile in data.get("loot", []):
		if pile.id == approaching:
			if pile.near:
				var id := approaching
				approaching = ""
				_open_or_collect(id)
			return
	_stop_loot_walk()


func navigate(p: Vector2) -> void:
	auto_run = false
	approaching = ""
	atlas.waypoint = p
	link.navigate(p)


func _trade_lead(hero_id: String) -> void:
	if state.get("combat"):
		return
	for i in state.party.size():
		if state.party[i].hero_id == hero_id and i != int(state.leader):
			_select_member(i)
			return


func _select_member(slot: int) -> void:
	if slot < 0 or slot >= state.party.size() or state.party[slot].hp <= 0:
		return
	if slot != int(state.leader):
		_saddle_jump.pending = 0
		_stop_handoff_run()
	if _jump_after_switch != state.party[slot].hero_id:
		_jump_after_switch = ""
	hud.incoming_hero = state.party[slot].hero_id
	link.select_leader(slot, hud.incoming_hero)


func _stop_handoff_run() -> void:
	if auto_run:
		auto_run = false
		link.axis = Vector2.ZERO


func _field_labels() -> void:
	camera.set_cull_mask_value(Sign.HUD_LAYER, hud.visible and not council.visible)
	hud.sheet.visible = not council.visible
	atlas.visible = not council.visible


func _prepare_portrait(site: Dictionary) -> void:
	_portrait_prepared = true
	var cache = JavaScriptBridge.get_interface("kithlandsShaderCache")
	if not cache or not cache.greet:
		return
	var residents: Array = wilderness.residents.locals if wilderness and site.get("wild", false) else region.residents.locals
	for resident in residents:
		if resident.get("talk_site", resident.get("guide")) == site.id or resident.get("portrait_site") == site.id:
			var prop: Node = resident.get("prop")
			cache.greet(is_instance_valid(prop) and prop.get_children().any(func(child): return child is OmniLight3D and child.visible))
			return
	cache.greet()


func order(id: String) -> void:
	if shelf.drill:
		shelf.drill.record_input(id, hud)
	auto_run = false
	_stop_loot_walk()
	if id.begins_with("use:") and sites.has(id.substr(4)):
		var site: Dictionary = sites[id.substr(4)]
		if state.get("party") and not shelf.drill:
			if state.get("site_hints", {}).has(site.id):
				hud.notify("%s  ·  %s" % [site.name, state.site_hints[site.id]])
				return
			if _quest_site(id, site) and not state.nearby.any(func(option): return option.id == site.id):
				hud.approach_site(site)
				return
		hud.cancel_approach()
		if not _portrait_prepared and site.get("prop") == "npc" and OS.has_feature("web"):
			_prepare_portrait(site)
		if site.kind != "ferry":
			atlas.waypoint = atlas.world_point(site)
	link.enqueue(id)
	if id.begins_with("use:"):
		var target := id.trim_prefix("use:")
		if link.orders.has(id) and state.get("nearby") and state.nearby.any(func(option): return option.get("trial") and option.id == target):
			trial.expect(target)
		else:
			trial.expect("")


func _quest_site(command: String, site: Dictionary) -> bool:
	if site.kind in [
		"detour", "detour_work", "shift", "toll", "story", "search", "npc", "dial", "sigil",
		"legacy", "aid", "frontier", "wild", "secret", "dungeon", "ferry", "ceremony"
	]:
		return true
	for entry in state.get("quests", []) if state.get("quests") else []:
		if entry.get("action") == command or site.id in entry.get("manual_sites", []):
			return true
	return state.get("story", {}).get("action") == command


func _open_gestures(picker := false) -> void:
	if not _field_open() or spoils.visible or tactics.pending or spirits.departed():
		return
	auto_run = false
	travel_bearing = INF
	_stop_loot_walk()
	_end_look()
	if picker:
		gestures.show_picker()
	else:
		gestures.show_entry()


func _play_gesture(command: String) -> void:
	if not _field_open() or not state.get("party") or spirits.departed():
		return
	var leader: Dictionary = state.party[int(state.leader)]
	var actor = actors.get(leader.id)
	if not actor or leader.hp <= 0 or link.intent.has("leader"):
		return
	if state.get("combat"):
		hud.notify("Finish the fight before using a gesture.")
	elif actor.mount or link.changing_mount() or stable.landing_actor:
		hud.notify("Dismount before using a gesture.")
	elif not actor.emote(command):
		hud.notify("Stand still before using a gesture.")


func _field_open() -> bool:
	return (
		booted and not founding and not shelf.veil.visible and not bag.visible and not gestures.visible
		and not atlas.expanded and not curtain.visible and not almanac.visible
		and not trial.visible and not council.visible and not tactics.curtain.visible and not stable.curtain.visible
	)


func _start_photo() -> void:
	if not _field_open() or state.get("combat"):
		hud.notify("Finish the fight before taking a photo.")
		return
	auto_run = false
	_end_look()
	touch_photo = true
	hud.hide()
	sky.hide()


func _leave_photo() -> void:
	touch_photo = false
	_end_look()
	hud.show()
	sky.show()


func _capture_look() -> void:
	if _touch_drag or orbit_finger >= 0 or _pinch_span > 0. or view_button == MOUSE_BUTTON_NONE:
		return
	if OS.has_feature("web"):
		_look_window = JavaScriptBridge.get_interface("window")
		if _look_window.kithlandsLook:
			_look_window.kithlandsLook(true)
		else:
			_look_window = null
	elif DisplayServer.get_name() != "headless" and not OS.has_feature("mobile"):
		_return_mouse = view_start
		Input.mouse_mode = Input.MOUSE_MODE_CAPTURED


func _end_look() -> void:
	_pressed_look = ""
	_used_right_strafe = false
	if _look_window:
		_look_window.kithlandsLook(false)
		_look_window = null
	if _return_mouse.is_finite():
		Input.mouse_mode = Input.MOUSE_MODE_VISIBLE
		if get_window().has_focus():
			get_viewport().warp_mouse(_return_mouse)
		_return_mouse = Vector2.INF
	_view_points.clear()
	_pinch_span = 0.
	orbit_finger = -1
	view_button = MOUSE_BUTTON_NONE
	_touch_drag = false
	running_with_mouse = false
	looking = false


func _notification(what: int) -> void:
	if what in [NOTIFICATION_APPLICATION_FOCUS_OUT, NOTIFICATION_APPLICATION_PAUSED]:
		_shift_walk.reset()
		if hud:
			hud._release_stick()
	if what == NOTIFICATION_APPLICATION_FOCUS_OUT:
		gesture_keys.clear()
	if what == NOTIFICATION_WM_GO_BACK_REQUEST and OS.has_feature("android"):
		if _back_frame == Engine.get_process_frames():
			return
		_back_frame = Engine.get_process_frames()
		var back := InputEventKey.new()
		back.keycode = KEY_ESCAPE
		back.pressed = true
		get_viewport().push_input(back)
		var release := InputEventKey.new()
		release.keycode = KEY_ESCAPE
		get_viewport().push_input(release)
		return
	if what == NOTIFICATION_WM_MOUSE_EXIT or what == NOTIFICATION_APPLICATION_FOCUS_OUT or what == NOTIFICATION_EXIT_TREE:
		_mouse_inside = false
		_clear_pointer()
	if what == NOTIFICATION_WM_MOUSE_EXIT and view_button != MOUSE_BUTTON_NONE and orbit_finger < 0 and not _touch_drag:
		_end_look()
	if what == NOTIFICATION_APPLICATION_FOCUS_OUT:
		_jump_after_switch = ""
		_saddle_jump.pending = 0
		auto_run = false
		_end_look()
		travel_bearing = INF


static func orbit_tilt(current: float, change: float, elevation: float) -> float:
	if change == 0.:
		return current
	var lower := maxf(-.4, MIN_PITCH - elevation)
	return clampf(maxf(current, lower) + change, lower, .63)


func _orbit_view(yaw: float, pitch: float) -> void:
	if study_site and (lens < .63 or opening_site):
		manual_study_site = study_site.id
	_turn_view(yaw, orbit_tilt(tilt, pitch, _orbit_elevation) - tilt)


func _drag_view(at: Vector2, relative := Vector2.ZERO) -> void:
	var delta := at - view_start
	if _return_mouse.is_finite() or (_look_window and _look_window.kithlandsLookState == 1):
		delta = relative
	if not looking:
		if delta.length_squared() < _drag_threshold_squared():
			return
		_capture_look()
		looking = true
		if melee_lift > 0. and absf(delta.y) > absf(delta.x) * .15:
			tilt = minf(.63, tilt + melee_lift)
			melee_lift = 0.
		if view_button != MOUSE_BUTTON_LEFT and orbit_finger < 0 and _pinch_span == 0.:
			travel_bearing = INF
		elif not is_finite(travel_bearing):
			travel_bearing = atlas.bearing
	view_start = at
	_orbit_view(-delta.x * .006, delta.y * .004)
	get_viewport().set_input_as_handled()


func _drag_threshold_squared() -> float:
	return 144. if hud.touch else 36.


func _view_span() -> float:
	var points := _view_points.values()
	return points[0].distance_to(points[1])


class ShiftWalk:
	const CHORD_MS := 80
	var _walk_at := 0
	var _consumed := false

	func reset() -> void:
		_walk_at = 0
		_consumed = false

	func press(running: bool, now: int) -> void:
		reset()
		if running:
			_walk_at = now + CHORD_MS

	func shortcut() -> void:
		if _walk_at:
			_consumed = true

	func active(held: bool, now: int) -> bool:
		if not held:
			reset()
			return false
		if _consumed or now < _walk_at:
			return false
		_walk_at = 0
		return true


func _input(event: InputEvent) -> void:
	if event is InputEventKey:
		if event.keycode == KEY_SHIFT and not event.echo:
			if event.pressed:
				_shift_walk.press(not link.axis.is_zero_approx(), Time.get_ticks_msec())
			else:
				_shift_walk.reset()
		if not event.pressed:
			gesture_keys.erase(event.keycode)
		elif gestures.visible and event.keycode in [KEY_W, KEY_A, KEY_S, KEY_D, KEY_Q, KEY_E, KEY_LEFT, KEY_RIGHT, KEY_UP, KEY_DOWN]:
			gesture_keys[event.keycode] = true
	if event is InputEventKey and event.keycode == KEY_BACK and OS.has_feature("android"):
		get_viewport().set_input_as_handled()
		return
	if _pinch_span > 0.:
		if not _field_open():
			_end_look()
			return
		if event is InputEventMouse and event.device == InputEvent.DEVICE_ID_EMULATION:
			get_viewport().set_input_as_handled()
			return
		if event is InputEventScreenDrag and _view_points.has(event.index):
			_view_points[event.index] = event.position
			if _view_points.size() == 2:
				lens = clampf(_pinch_lens * _pinch_span / maxf(1., _view_span()), .315, 1.38)
			else:
				_drag_view(event.position)
			get_viewport().set_input_as_handled()
			return
		if event is InputEventScreenTouch and not event.pressed and _view_points.has(event.index):
			_view_points.erase(event.index)
			if _view_points.is_empty():
				_end_look()
			else:
				view_start = _view_points.values()[0]
				looking = false
			get_viewport().set_input_as_handled()
			return
	if event is InputEventScreenDrag and _view_points.has(event.index):
		_view_points[event.index] = event.position
	if event is InputEventScreenTouch and not event.pressed:
		_view_points.erase(event.index)
	if event is InputEventMouseMotion:
		_mouse_inside = true
	if view_button == MOUSE_BUTTON_NONE and orbit_finger < 0:
		return
	if not _field_open():
		_end_look()
		return
	if orbit_finger >= 0:
		if event is InputEventScreenDrag and event.index == orbit_finger:
			_drag_view(event.position)
		elif event is InputEventScreenTouch and event.index == orbit_finger and not event.pressed:
			var tap: bool = (
				not looking and not event.canceled
				and event.position.distance_squared_to(view_start) < _drag_threshold_squared()
			)
			_end_look()
			get_viewport().set_input_as_handled()
			if tap and not spirits.departed() and not tactics.pending:
				var hit := _pick_field(event.position, spoils.selection())
				if not hit.is_empty():
					_stop_loot_walk()
					spoils.dismiss()
					_apply_field_hit(hit, event.position, false, false)
		return
	if event is InputEventMouseMotion:
		if running_with_mouse and not _return_mouse.is_finite() and not _look_window and not _touch_drag:
			_capture_look()
		_drag_view(event.position, event.relative)
	elif event is InputEventMouseButton and view_button == MOUSE_BUTTON_MIDDLE:
		if event.button_index == MOUSE_BUTTON_MIDDLE and not event.pressed:
			if not looking and not event.canceled:
				auto_run = not auto_run
			_end_look()
			get_viewport().set_input_as_handled()
	elif event is InputEventMouseButton and event.button_index in [MOUSE_BUTTON_LEFT, MOUSE_BUTTON_RIGHT]:
		if event.canceled:
			_end_look()
		elif event.pressed and event.button_index != view_button:
			running_with_mouse = true
			travel_bearing = INF
			looking = true
		elif not event.pressed and running_with_mouse:
			running_with_mouse = false
			view_button = MOUSE_BUTTON_RIGHT if event.button_index == MOUSE_BUTTON_LEFT else MOUSE_BUTTON_LEFT
			if view_button == MOUSE_BUTTON_LEFT:
				travel_bearing = atlas.bearing
		elif not event.pressed and event.button_index == view_button:
			var click: bool = (
				not looking
				and not _used_right_strafe
				and event.position.distance_squared_to(view_start) < _drag_threshold_squared()
			)
			var selected := _pressed_look
			_end_look()
			if click and touch_photo:
				_leave_photo()
			elif click and selected:
				if selected == state.get("target", "") and not spirits.departed():
					_look_at_enemy()
			elif click:
				handle_click(event)
		get_viewport().set_input_as_handled()


func _menu_shortcut(key: Key, shift := false) -> bool:
	if bag.MENU_KEYS.has(key):
		show_bag(bag.MENU_KEYS[key])
	elif key == KEY_M:
		atlas.toggle()
	elif key == KEY_QUESTION or (key == KEY_SLASH and shift):
		show_bag("guide")
	else:
		return false
	return true


func _unhandled_input(event: InputEvent) -> void:
	if gestures.visible:
		get_viewport().set_input_as_handled()
		return
	if touch_photo and event is InputEventKey and event.pressed and not event.echo:
		_leave_photo()
		if event.keycode in [KEY_ESCAPE, KEY_H]:
			get_viewport().set_input_as_handled()
			return
	if founding and OS.has_feature("android") and event.is_action_pressed("ui_cancel") and shelf.trigger.visible:
		shelf.trigger.pressed.emit()
		get_viewport().set_input_as_handled()
		return
	if event is InputEventKey and (event.ctrl_pressed or event.meta_pressed or event.alt_pressed):
		return
	if (
		shelf.veil.visible
		or stable.curtain.visible
		or not booted
		or founding
		or almanac.visible
		or trial.visible
		or council.visible
	):
		return
	if _field_open():
		if event is InputEventMagnifyGesture:
			if _view_points.is_empty() and event.factor > 0. and is_finite(event.factor):
				lens = clampf(lens / event.factor, .315, 1.38)
			get_viewport().set_input_as_handled()
			return
		if event is InputEventScreenTouch and event.pressed and hud.finger >= 0:
			if event.index != hud.finger and orbit_finger < 0 and view_button == MOUSE_BUTTON_NONE:
				orbit_finger = event.index
				view_start = event.position
				get_viewport().set_input_as_handled()
			return
		if event is InputEventScreenTouch and event.pressed and orbit_finger < 0:
			if _view_points.size() < 2 and (view_button == MOUSE_BUTTON_NONE or _touch_drag):
				_view_points[event.index] = event.position
				if _view_points.size() == 2:
					_pinch_span = maxf(1., _view_span())
					_pinch_lens = lens
					view_button = MOUSE_BUTTON_NONE
					looking = false
					get_viewport().set_input_as_handled()
			return
		if event is InputEventMouseButton and event.button_index == MOUSE_BUTTON_MIDDLE:
			if event.pressed and view_button == MOUSE_BUTTON_NONE:
				view_button = MOUSE_BUTTON_MIDDLE
				view_start = event.position
			return
		if event is InputEventKey and event.pressed:
			match event.keycode:
				KEY_BRACKETLEFT, KEY_BRACKETRIGHT, KEY_BRACELEFT, KEY_BRACERIGHT:
					if not looking:
						travel_bearing = INF
					_orbit_view(.14 if event.keycode in [KEY_BRACKETLEFT, KEY_BRACELEFT] else -.14, 0.)
					return
				KEY_NUMLOCK:
					if not event.echo:
						auto_run = not auto_run
					return
				KEY_END:
					if not event.echo:
						_look_at_enemy()
					return
				KEY_HOME, KEY_BACKSLASH:
					if not event.echo:
						_reset_view()
					return
	if event is InputEventKey and event.pressed and not event.echo:
		if spirits.stage == "spirit" and (event.keycode == KEY_M or atlas.expanded):
			if event.keycode in [KEY_M, KEY_ESCAPE]:
				atlas.toggle()
			return
		if atlas.expanded or bag.visible:
			if event.keycode == KEY_ESCAPE:
				if atlas.expanded:
					atlas.toggle()
				else:
					bag.handle_escape()
			else:
				_menu_shortcut(event.keycode, event.shift_pressed)
			return
		if spirits.departed():
			if event.keycode == KEY_F:
				spirits.advance()
			elif event.keycode == KEY_ESCAPE and shelf.trigger.visible:
				shelf.trigger.pressed.emit()
			return
		if event.keycode in [KEY_ENTER, KEY_KP_ENTER]:
			var pending: String = link.pending_scout()
			if (
				_field_open() and (hud.foe or pending) and not spoils.visible and not tactics.pending
				and not event.get_modifiers_mask() and not get_viewport().gui_get_focus_owner()
			):
				if pending:
					order("engage:" + pending)
				else:
					hud.pursue_target()
				get_viewport().set_input_as_handled()
			return
		if event.keycode == KEY_F4 and _field_open() and not spoils.visible and not tactics.pending:
			stable.toggle()
			return
		if event.keycode == KEY_SPACE and _field_open() and not spoils.visible and not tactics.pending:
			if hud.incoming_hero:
				_jump_after_switch = hud.incoming_hero
				get_viewport().set_input_as_handled()
			elif _jump_leader():
				get_viewport().set_input_as_handled()
			return
		if event.keycode == KEY_ESCAPE and auto_run:
			auto_run = false
			return
		if event.keycode == KEY_ESCAPE and (spoils.visible or approaching != ""):
			if spoils.back():
				return
			spoils.dismiss()
			_stop_loot_walk()
			return
		if event.keycode == KEY_ESCAPE and hud.approach_id and not tactics.pending and _field_open():
			hud.cancel_approach()
			return
		if event.keycode == KEY_ESCAPE and not tactics.pending and _field_open() and not state.get("target") and not link.target_pending() and shelf.trigger.visible:
			shelf.trigger.pressed.emit()
			return
		if event.keycode == spoils.shortcut_key.unicode_at(0) and _field_open() and not tactics.pending:
			if spoils.visible:
				_choose_loot("", event.shift_pressed)
			elif spoils.prompt.visible:
				_choose_loot(spoils.prompt.get_meta("pile"), event.shift_pressed)
			return
		if tactics.handle_key(event):
			if event.shift_pressed:
				_shift_walk.shortcut()
			return
		var index := -1
		if event.keycode >= KEY_0 and event.keycode <= KEY_Z:
			index = hud.action_keys.find(String.chr(event.keycode))
		if index >= 0 and index < state.skills.size():
			hud.use_slot(index)
			return
		if event.keycode == KEY_SLASH and not event.shift_pressed:
			_open_gestures()
			get_viewport().set_input_as_handled()
			return
		if _menu_shortcut(event.keycode, event.shift_pressed):
			return
		match event.keycode:
			KEY_F1, KEY_F2, KEY_F3:
				var slot: int = event.keycode - KEY_F1
				if slot < state.party.size() and state.party[slot].get("help_up"):
					var healer := int(state.party[slot].get("aid", {}).get("healer", 0))
					if healer > 0:
						_select_member(healer - 1)
					else:
						order("help-up:" + state.party[slot].hero_id)
				elif event.shift_pressed:
					_shift_walk.shortcut()
					if slot < state.party.size():
						order("mend:" + state.party[slot].hero_id)
				else:
					_select_member(slot)
			KEY_TAB:
				hud.cycle_target.emit()
				get_viewport().set_input_as_handled()
			KEY_ESCAPE:
				link.select_target("clear")
			KEY_L:
				change_light()
			KEY_F:
				if event.shift_pressed:
					_shift_walk.shortcut()
					formation()
				else:
					hud.interact_first()
			KEY_Z:
				lens = 0.315 if lens > 0.52 else 1.0
			KEY_H:
				hud.visible = not hud.visible
				sky.visible = hud.visible
			KEY_V:
				feedback.muted = not feedback.muted
	if not _field_open() or not event is InputEventMouseButton or not event.pressed:
		return
	if event.button_index in [MOUSE_BUTTON_WHEEL_UP, MOUSE_BUTTON_WHEEL_DOWN]:
		var direction := -1. if event.button_index == shelf.settings.zoom_in_button() else 1.
		var steps: float = event.factor if event.factor > 0. else 1.
		lens = clampf(lens + direction * steps * .075, .315, 1.38)
		return
	if event.button_index not in [MOUSE_BUTTON_LEFT, MOUSE_BUTTON_RIGHT]:
		return
	if view_button == MOUSE_BUTTON_NONE and orbit_finger < 0:
		view_button = event.button_index
		var selected: String = state.get("target", "")
		_pressed_look = selected if not tactics.pending and hud.reticle.points_to(event.position, selected) else ""
		_touch_drag = event.device == InputEvent.DEVICE_ID_EMULATION
		view_start = event.position


# A large opponent near the lens can cover the whole party on a combat
# resume. Pick a clear opening bearing once, before accepting movement.
# Never chase a circling enemy or override a turn during play.
func _open_duel(opponent) -> void:
	if not opponent or opponent.anchor_height < 3. or orbit != 0. or tilt != 0.:
		return
	var separation: Vector3 = center - opponent.position
	separation.y = 0.
	if separation.length_squared() < .01 or separation.length_squared() > 25.:
		return
	var eye := Vector3(-4.4, 0., 11.65).normalized()
	var behind := separation.normalized()
	var alignment := eye.dot(behind)
	if opponent.anchor_height > 4. and separation.length() < 2.5 and absf(alignment) > .7:
		var yaw := eye.signed_angle_to(behind, Vector3.UP)
		_turn_view(yaw - (1.14 if yaw >= 0. else -1.14), .12)
	elif alignment < -.15:
		_turn_view(eye.signed_angle_to(behind, Vector3.UP), .19)


static func scout_view(back: Vector3, aspect: float) -> Vector2:
	var distance := back.length()
	var range_weight := smoothstep(3., 12., distance)
	var shoulder := lerpf(.56, .18, range_weight)
	var angle := Vector3(-4.4, 0., 11.65).signed_angle_to(back, Vector3.UP)
	var pitch := lerpf(.03, -.38, sqrt(range_weight))
	if aspect < 1.:
		return Vector2(angle + shoulder * minf(aspect, .76), minf(pitch, -.27))
	return Vector2(angle - shoulder, pitch)


func _look_at_enemy() -> void:
	if not _field_open() or not state.get("target") or looking or spirits.departed():
		return
	if _frame_scout(state.party[int(state.leader)].id, get_viewport().get_visible_rect().size.aspect()):
		lens = maxf(lens, .8)


func _look_at_site(id: String) -> void:
	if not _field_open() or looking or spirits.departed() or state.get("target") or not sites.has(id):
		return
	var site: Dictionary = sites[id]
	var leader: String = state.party[int(state.leader)].id
	var hero = actors.get(leader)
	if not hero or hud.route.order != "view:" + id:
		return
	var back := Vector3(hero.position.x - site.x, 0., hero.position.z - site.z)
	if back.length_squared() < .01:
		return
	look_enemy = ""
	look_site = id
	_begin_look(back, leader, get_viewport().get_visible_rect().size.aspect())
	lens = maxf(lens, .8)


func _frame_scout(leader: String, aspect: float) -> bool:
	var enemy = actors.get(state.target)
	var hero = actors.get(leader)
	if not enemy or not hero or not enemy.visible or enemy.down:
		return false
	var back: Vector3 = (hero.position - enemy.position).slide(Vector3.UP)
	if back.length_squared() < .01:
		return false
	look_site = ""
	look_enemy = state.target
	_begin_look(back, leader, aspect)
	return true


func _begin_look(back: Vector3, leader: String, aspect: float) -> void:
	look_leader = leader
	look_aspect = aspect
	look_goal = scout_view(back, aspect)
	if link.axis != Vector2.ZERO or auto_run:
		hold_course = true
		if not is_finite(travel_bearing):
			travel_bearing = atlas.bearing


func _advance_look(dt: float) -> void:
	if look_site:
		if (
			not _field_open() or looking or spirits.departed() or state.get("target")
			or not hud.route.visible or hud.route.order != "view:" + look_site
			or state.party[int(state.leader)].id != look_leader
		):
			look_goal = Vector2.INF
		else:
			_ease_look(dt)
		if not look_goal.is_finite():
			look_site = ""
		return
	if look_enemy != "" and state.get("target") != look_enemy:
		look_enemy = ""
		look_goal = Vector2.INF
	if look_enemy == "":
		return
	if not _field_open() or looking or spirits.departed():
		look_goal = Vector2.INF
		return
	var leader: String = state.party[int(state.leader)].id
	var aspect := get_viewport().get_visible_rect().size.aspect()
	if leader != look_leader or (aspect < 1.) != (look_aspect < 1.):
		if not _frame_scout(leader, aspect):
			look_goal = Vector2.INF
			return
	_ease_look(dt)


func _ease_look(dt: float) -> void:
	if not look_goal.is_finite():
		return
	var delta := Vector2(angle_difference(orbit, look_goal.x), look_goal.y - tilt)
	var done: bool = delta.length() < .003 or shelf.settings.values.motion > 0
	var step := delta if done else delta * (1. - exp(-dt * 11.))
	_apply_view(step.x, step.y)
	if done:
		look_goal = Vector2.INF


func _reset_view() -> void:
	manual_study_site = ""
	var moving := link.axis != Vector2.ZERO or auto_run or running_with_mouse
	var heading := travel_bearing if is_finite(travel_bearing) else atlas.bearing
	_turn_view(angle_difference(atlas.bearing, heading) if moving else -orbit, -tilt)
	var scanning := looking and not running_with_mouse and (view_button == MOUSE_BUTTON_LEFT or orbit_finger >= 0 or _pinch_span > 0.)
	travel_bearing = atlas.bearing if scanning else INF
	lens = 1.


func _turn_view(yaw: float, pitch: float) -> void:
	look_site = ""
	look_enemy = ""
	look_goal = Vector2.INF
	hold_course = false
	_apply_view(yaw, pitch)


func _apply_view(yaw: float, pitch: float) -> void:
	orbit = wrapf(orbit + yaw, -PI, PI)
	tilt = clampf(tilt + pitch, -.4, .63)
	atlas.bearing = Lens.COMPASS + orbit
	atlas.refresh_heading()
	_update_quest_bearing()


func _update_quest_bearing() -> void:
	if not hud:
		return
	hud.route.view_bearing = atlas.bearing
	hud.route.show_direction = atlas.options.objective
	if hud.route.visible:
		hud.sheet.queue_redraw()


static func pick_supply(view: Camera3D, mouse: Vector2, bases: Dictionary, touch: bool) -> String:
	var best := INF
	var front := INF
	var chosen := ""
	for id in bases:
		var base: Vector3 = bases[id]
		var gap := Pick._gap(view, mouse, base + Vector3.UP * .08, base + Vector3.UP * .45, .4, touch)
		if gap == INF:
			continue
		var depth := -view.to_local(base).z
		if gap < best or (is_equal_approx(gap, best) and depth < front):
			chosen = id
			best = gap
			front = depth
	return chosen


func ground_at(mouse: Vector2) -> Variant:
	return region.footing.pick(camera.project_ray_origin(mouse), camera.project_ray_normal(mouse))


func handle_click(event: InputEventMouseButton) -> void:
	if tactics.pending:
		tactics.position_member(event.position)
		return
	_stop_loot_walk()
	var prior := spoils.selection()
	spoils.dismiss()
	var mouse: Vector2 = event.position
	if spirits.departed():
		if spirits.stage == "spirit":
			var ground = ground_at(mouse)
			if ground != null:
				navigate(Vector2(ground.x, ground.z))
		return
	if event.button_index == MOUSE_BUTTON_LEFT:
		var exit: Vector2 = hud.reticle.escape_at(mouse)
		if exit.is_finite():
			navigate(exit)
			return
	var hit := _pick_field(mouse, prior)
	if not hit.is_empty():
		_apply_field_hit(hit, mouse, event.button_index == MOUSE_BUTTON_RIGHT, event.shift_pressed)
		return
	var point = ground_at(mouse)
	if point != null:
		navigate(Vector2(point.x, point.z))


func _apply_field_hit(hit: Dictionary, mouse: Vector2, right_click: bool, shift: bool) -> void:
	if hit.has("target"):
		link.select_target(hit.target)
		if right_click or (hud.touch and state.target == hit.target):
			order("engage:" + hit.target)
		return
	if hit.has("pile"):
		_choose_loot(hit.pile, shift)
		return
	if hit.has("page"):
		link.talk_to_resident(almanac.sky.place)
		almanac.converse(hit, mouse.x, hud.touch, shelf.settings.values.motion > 0)
		return
	if hit.has("order"):
		order(hit.order)
		return
	var site: String = hit.get("site", "")
	if site:
		for option in hud.options:
			if option.id == site and option.get("missing_trade"):
				hud.interact_option(option)
				return
		order("use:" + site)


func _pick_field(mouse: Vector2, prior: String) -> Dictionary:
	if hud.reticle.hits_marker(mouse, state.get("target", "")):
		return {"target": state.target}
	var pile := drops.pick(camera, mouse, hud.touch, prior)
	var target := Pick.enemy(
		camera, actors.values(), mouse, zoom_distance, hud.touch, not pile.is_empty()
	)
	if target:
		return {"target": target}
	if pile != "":
		return {"pile": pile}
	if state.combat:
		return {}
	var pickup: String = region.residents.fellow.pick_station(camera, mouse, state.available, hud.touch)
	if pickup:
		return {"order": "use:" + pickup}
	var host := Pick.host(camera, region.residents.locals, mouse, hud.touch)
	if not host and is_instance_valid(region._workshop):
		host = region._workshop.pick_post(camera, mouse, hud.touch)
	if not host and frontier and frontier.visible:
		host = Pick.host(camera, frontier.residents.locals, mouse, hud.touch)
		if not host:
			host = frontier.pick_shard(camera, mouse, hud.touch)
		if not host:
			host = frontier.pick_bell(camera, mouse, hud.touch)
	if not host and wilderness and wilderness.visible:
		host = Pick.host(camera, wilderness.residents.locals, mouse, hud.touch)
	if host:
		return {"order": "use:" + host}
	var stations: Array = state.available if state.available else []
	if wilderness and wilderness.visible:
		var work := Pick.station(camera, mouse, wilderness.station_meshes, stations, center)
		if work:
			return {"site": work}
	if state.has("site_hints"):
		stations = stations + state.site_hints.keys()
	if is_instance_valid(region._heritage):
		var console: String = region._heritage.pick(camera, mouse, stations, hud.touch)
		if console:
			return {"order": "use:" + console}
	var station: String = region._outposts.pick(camera, mouse, stations, hud.touch)
	if station:
		return {"order": "use:" + station}
	for land in _lands:
		if land.visible and not land.residents.captions.is_empty():
			var resident := Sign.resident_hit(land.residents.locals, camera, mouse)
			if resident:
				return resident
	var meeting := envoy.pick(camera, mouse, hud.touch)
	if meeting:
		return {"order": meeting}
	var supplies := {}
	if not region.indoors():
		for source in state.get("fellow", {}).get("sources", []):
			if source.id in state.available and sites.has(source.id):
				var base := point(sites[source.id])
				base.y = region.footing.height(base)
				if camera.global_position.distance_to(base) < 40.:
					supplies[source.id] = base
		for option in state.nearby:
			if option.id == "quarry_road" and option.has("inspection") and region.quarry_cart:
				var cart: Node3D = region.quarry_cart.bed
				if Pick._gap(camera, mouse, cart.to_global(Vector3(-1., .65, 0.)), cart.to_global(Vector3(.85, .75, 0.)), .82, hud.touch) < INF:
					return {"order": "use:" + option.id}
			if option.has("mark"):
				var mark := point(option.mark)
				mark.y = region.footing.height(mark)
				if Pick._gap(camera, mouse, mark, mark + Vector3.UP * .12, .5, hud.touch) < INF:
					return {"order": option.id}
		var supply := pick_supply(camera, mouse, supplies, hud.touch)
		if supply:
			return {"order": "use:" + supply}
	var site: String = ""
	var range_pixels := 47.0 / zoom_distance
	var nearest := INF
	for id in resources:
		var spot: Vector3 = resources[id]
		if id not in state.available:
			continue
		var d: float
		if sites[id].kind == "fish":
			d = Pick.shoal(camera, mouse, region.harvest.get(id), hud.touch)
		elif spot.distance_to(center) <= 9 and not camera.is_position_behind(spot):
			d = camera.unproject_position(spot).distance_to(mouse)
			if d >= range_pixels:
				continue
		else:
			continue
		if d < nearest:
			nearest = d
			site = id
	nearest = minf(nearest, range_pixels)
	for id in markers:
		var marker: Sign = markers[id]
		var shown := marker.visible and bool(marker.layers & camera.cull_mask)
		if (
			not shown
			and (id not in state.available or marker.position.distance_to(center) > 7.4)
		):
			continue
		if camera.is_position_behind(marker.position):
			continue
		var distance := minf(
			camera.unproject_position(marker.click_point()).distance_to(mouse),
			camera.unproject_position(marker.position - Vector3.UP * 1.2).distance_to(mouse)
		)
		if id in supplies:
			distance = INF
		if shown and marker.text and Sign.caption_bounds(camera, marker).has_point(mouse):
			distance = 0.
		if not shown and id not in supplies:
			distance = camera.unproject_position(marker.position - Vector3.UP * 0.92).distance_to(
				mouse
			)
		if id in region.story_bounds and id in state.available:
			if Pick.story_object(camera, mouse, region.story_bounds[id], hud.touch):
				distance = 0.
		if id == "bench" and camp and camp.is_visible_in_tree() and Pick.workbench(camera, mouse, camp.global_position, hud.touch):
			distance = 0.
		if id in region.cliff_market.bounds and id in state.available:
			if Pick.story_object(camera, mouse, region.cliff_market.bounds[id], hud.touch):
				distance = 0.
		if id in region.concert.bounds and id in state.available:
			if Pick.story_object(camera, mouse, region.concert.bounds[id], hud.touch):
				distance = 0.
		if id in region.trade_posts.bounds and id in state.available:
			if Pick.story_object(camera, mouse, region.trade_posts.bounds[id], hud.touch):
				distance = 0.
		if id in region.testimony.bounds and id in state.available:
			if Pick.story_object(camera, mouse, region.testimony.bounds[id], hud.touch):
				distance = 0.
		if id in region.reedway.bounds and id in state.available:
			if Pick.story_object(camera, mouse, region.reedway.bounds[id], hud.touch):
				distance = 0.
		if id in region.assay.bounds and id in state.available:
			if Pick.story_object(camera, mouse, region.assay.bounds[id], hud.touch):
				distance = 0.
		if id in state.available:
			var props = region.utilities.get(id.get_slice("_", 1)) if id.begins_with("utility_") else region.return_jobs.get(id.get_slice("_", 0))
			if props and id in props.bounds and Pick.story_object(camera, mouse, props.bounds[id], hud.touch):
				distance = 0.
		if id in region.yard.bounds and id in state.available:
			if Pick.story_object(camera, mouse, region.yard.bounds[id], hud.touch):
				distance = 0.
		if id in region.hives.bounds and id in state.available:
			if Pick.story_object(camera, mouse, region.hives.bounds[id], hud.touch):
				distance = 0.
		if id in region.nursery.bounds and id in state.available:
			if Pick.story_object(camera, mouse, region.nursery.bounds[id], hud.touch):
				distance = 0.
		if id in region.river_bounds and id in state.available:
			if Pick.story_object(camera, mouse, region.river_bounds[id], hud.touch):
				distance = 0.
		if sites[id].kind == "ferry" and region.ferry_hit(id, camera, mouse):
			distance = 0.
		if sites[id].get("prop") == "Sluice" and id in state.available and wilderness and wilderness._sunwash:
			if wilderness._sunwash.grate_hit(camera, mouse):
				distance = 0.
		if sites[id].kind == "dial":
			var bit := preload("res://amber_court.gd").TREES.find(id)
			var lit := (int(state.get("lights", 0)) & (1 << bit)) != 0
			distance = minf(distance, Pick.dial(camera, mouse, point(sites[id]), id, lit, hud.touch))
		if distance < nearest:
			nearest = distance
			site = id
	return {"site": site} if site else {}


func _clear_pointer() -> void:
	_hover_host = ""
	if is_instance_valid(hud) and is_instance_valid(hud.reticle):
		hud.reticle.hover_id = ""
	if _pointing:
		Input.set_default_cursor_shape(Input.CURSOR_ARROW)
		_pointing = false
		drops.focus_gathering(false)


func _field_pointer(dt: float, field_open: bool) -> void:
	if (
		not field_open or hud.touch or looking or tactics.pending or spirits.departed()
		or spoils.visible or state.is_empty() or get_viewport().gui_get_hovered_control()
		or not _mouse_inside
	):
		_clear_pointer()
		return
	_pointer_delay -= dt
	if _pointer_delay > 0.:
		return
	_pointer_delay = .075
	var mouse := get_viewport().get_mouse_position()
	var look: bool = hud.reticle.points_to(mouse, state.get("target", ""))
	var hit := {} if look else _pick_field(mouse, "")
	hud.reticle.hover_id = hit.get("target", "")
	var site: String = hit.get("site", "")
	_hover_host = str(hit.get("order", site)).trim_prefix("use:")
	if not look and hit.is_empty():
		_clear_pointer()
		return
	if not _pointing:
		Input.set_default_cursor_shape(Input.CURSOR_POINTING_HAND)
		_pointing = true
	drops.focus_gathering(resources.has(site), resources.get(site, Vector3.ZERO), region.still_apparatus)


func _prepare_vale() -> void:
	mill = prop("mill")
	for n in ["Earth", "Grove", "Basalt"]:
		mill.find_child(n, true, false).hide()
	wheel = mill.find_child("MillWheel", true, false)
	camp = prop("camp", Vector3(-6, 0, -1.65))
	herbs = prop("herbs", MINT_BED)
	for sprig in herbs.get_children():
		if sprig is MeshInstance3D:
			preload("res://harvest_contact.gd").attach(sprig)
	var lamp := OmniLight3D.new()
	add_child(lamp)
	lamp.position = Vector3(-6.48, 1.35, -1.17)
	lamp.light_color = Color("ff983a")
	lamp.light_energy = 1.5
	lamp.omni_range = 2.5
	weather.fit_valley(mill)
	weather.fit_camp(camp)


func setup_world(data: Dictionary) -> void:
	# Android must not compile the default valley before the camera has
	# followed the party into its actual starting region.
	if OS.has_feature("android"):
		link.set_process(false)
	else:
		get_viewport().disable_3d = false
	prepare_world(data)
	booted = true


# The shared field archive is mounted before this step. The Vale can
# prepare while the last party rigs download, with 3D still disabled.
func prepare_world(data: Dictionary) -> void:
	if region:
		return
	world = data
	atlas.world = data
	hud.steps.plans = data.get("plans", {})
	for site in data.sites:
		site.resource = site.kind in ["plant", "gather", "fish", "mine", "herbs"]
		if site.resource:
			site.search_area = atlas.district_name(Vector2(site.x, site.z))
	region = load("res://region.gd").new()
	add_child(region)
	region.landing_chime.connect(feedback.chapel_bell)
	region.defer_vault = OS.has_feature("web") or OS.has_feature("android")
	region.setup(world, weather)
	region.return_jobs.choir.note.connect(feedback.play_effect)
	if world.has("almanac"):
		region.residents.configure(world)
	_lands.append(region)
	for site in world.sites:
		sites[site.id] = site
		if site.kind == "search":
			continue
		if site.resource:
			var spot := point(site) + Vector3(0, 0.38, -0.46)
			if site.kind == "plant":
				spot = point(site) + Vector3(0, 0.2, -1.2 if site.id == "plot" else -0.76)
			elif site.id == "mint":
				spot = MINT_BED + Vector3.UP * 0.45
			elif site.kind == "fish":
				spot = region.add_fishing_pool(site.id, point(site))
			if site.kind in ["plant", "fish", "herbs"] or site.id == "mint":
				site.work_spot = Vector3(
					spot.x,
					spot.y if site.kind == "fish" else .143 if site.id == "plot" else 0.,
					spot.z
				)
			if site.has("hollow") or site.has("spring"):
				spot.y += region.footing.height(spot)
				site.work_spot = spot - Vector3.UP * .38
			resources[site.id] = spot
			continue
		if site.id == "toll_pier_dive_larder":
			site.work_spot = Vector3(site.x, 0., site.z - 1.23)
		elif site.id == "toll_pier_mint_cast":
			site.work_spot = Vector3(site.x + .75, 0., site.z - 1.62)
		elif site.id == "toll_pier_sound_press":
			site.work_spot = preload("res://wild_sound.gd").position_for(site)
		elif site.id.begins_with("toll_pier_shelf_"):
			site.work_spot = preload("res://wild_shelf.gd").position_for(site)
		elif site.id.begins_with("toll_pier_wood_"):
			site.work_spot = preload("res://wild_wood.gd").position_for(site)
		elif site.id in ["toll_pier_sow_gauge", "toll_pier_sow_apple"]:
			site.work_spot = preload("res://wild_soundings.gd").position_for(site)
		elif site.id.begins_with("toll_pier_shoal_"):
			site.work_spot = preload("res://wild_shoals.gd").position_for(site)
		sign_index.add(site)


func _prepare_outer_lands() -> void:
	var roads: Script = load("res://wilderness.gd")
	frontier = load("res://frontier.gd").new()
	add_child(frontier)
	frontier.footing = region.footing
	frontier.setup(world, weather)
	wilderness = roads.new()
	add_child(wilderness)
	wilderness.specimens = region.library
	wilderness.footing = region.footing
	wilderness.setup(world, weather)
	_lands.append(wilderness)
	_lands.append(frontier)


func prepare_ferry(frame: Dictionary) -> void:
	var stations: Script = load("res://wild_stations.gd")
	if atlas.prepare_crossing(frame.party[int(frame.leader)].z):
		await RenderingServer.frame_post_draw
		if not is_same(frame, landscapes.pending):
			return
	_prepare_outer_lands()
	await RenderingServer.frame_post_draw
	if not is_same(frame, landscapes.pending):
		return
	wilderness.still_apparatus = region.still_apparatus
	wilderness.prepare_arrival(frame, stations)
	await RenderingServer.frame_post_draw
	if is_same(frame, landscapes.pending):
		wilderness.prepare_landing(point(frame.party[int(frame.leader)]))


func _bee_petals() -> ArrayMesh:
	var trail := preload("res://wild_carving.gd").new("rowan_bee")
	for i in 24:
		var angle := i * 2.4
		var outward := Vector3(cos(angle), 0., sin(angle))
		var offset := outward * (.3 + .63 * (i % 5) / 4.)
		var stem := Vector3.UP * (.14 + .045 * i) + offset
		var side := outward.cross(Vector3.UP) * .078
		var tip := stem + outward * .24 + Vector3.UP * .08
		var mid := (stem + tip) * .5
		trail.quad(stem, mid + side, tip, mid - side, "fffbe1")
		trail.quad(stem, mid - side, tip, mid + side, "b6edff")
	for i in 3:
		var body := Vector3(cos(i * 2.1) * .55, .8 + i * .32, sin(i * 2.1) * .55)
		trail.beam(body - Vector3.RIGHT * .1, body + Vector3.RIGHT * .085, .065, "46220d")
		trail.beam(body - Vector3.RIGHT * .052, body + Vector3.RIGHT * .025, .071, "ffb326")
		for side in [-1., 1.]:
			trail.slab(body + Vector3(.02, .075, side * .067), Vector3(.11, .019, .18), "e4faff", .22 * side, -.54 * side)
	return trail.finish()


static func _rescue_mark() -> ArrayMesh:
	var wood := preload("res://wild_carving.gd").new("rescue_mark")
	for i in 32:
		var a := i * TAU / 32.
		var b := (i + 1) * TAU / 32.
		var start := Vector3(cos(a), 0., sin(a))
		var end := Vector3(cos(b), 0., sin(b))
		wood.beam(start * 1.24 + Vector3.UP * .067, end * 1.24 + Vector3.UP * .067, .056, "ffc344" if i % 4 else "fff6ac")
	for side in [-1., 1.]:
		var at := Vector3(side * .17, .063, side * .18)
		wood.slab(at, Vector3(.19, .04, .31), "fff1a1", -.14 * side)
		wood.slab(at + Vector3(-side * .04, 0., .242), Vector3(.16, .04, .12), "ffbd46", -.14 * side)
		var peg := Vector3(side * 1.24, 0., 0.)
		wood.beam(peg, peg + Vector3.UP * .89, .056, "653519")
		wood.beam(peg + Vector3.UP * .48, peg + Vector3.UP * .74, .074, "f4b635")
		wood.slab(peg + Vector3(side * .16, .77, 0.), Vector3(.33, .21, .035), "fff5b0", .45)
	return wood.finish()


static func _siding_catch() -> ArrayMesh:
	var rail := preload("res://wild_carving.gd").new("siding_catch")
	for i in 48:
		var a := i * TAU / 48.
		var b := (i + 1) * TAU / 48.
		var start := Vector3(cos(a), 0., sin(a)) * 2.46
		var end := Vector3(cos(b), 0., sin(b)) * 2.46
		rail.beam(start + Vector3.UP * .1, end + Vector3.UP * .1, .08, "ffd053" if i % 3 else "fff2b0")
	for side in [-1., 1.]:
		var peg := Vector3(side * 2.46, 0., 0.)
		rail.beam(peg, peg + Vector3.UP * .82, .095, "472f27")
		rail.beam(peg + Vector3.UP * .55, peg + Vector3.UP * .76, .11, "ffd053")
		for end in [-1., 1.]:
			var tip := Vector3(side * .74, .12, end * .74)
			rail.beam(tip, tip + Vector3(side * .54, 0., 0.), .095, "fff2b0")
			rail.beam(tip, tip + Vector3(0., 0., end * .54), .095, "fff2b0")
	return rail.finish()


func _show_crossing_boards() -> void:
	var beacon: Dictionary = hud.tracked.get("beacon", {})
	var quiet: bool = beacon.get("id", "") == "shoal_quiet_boards"
	var petals: bool = beacon.get("id", "") == "rowan_bee"
	var rescue := QuestHosts.rescue_mark(beacon.get("id", ""))
	var siding: bool = beacon.get("id") == "toll_pier_choir_catch"
	if not quiet and not petals and not rescue and not siding and beacon.get("id") != "noon_boards":
		if crossing_boards:
			crossing_boards.hide()
		return
	if not crossing_boards:
		crossing_boards = MeshInstance3D.new()
		crossing_boards.material_override = region.materials.Craft
		crossing_boards.visibility_range_end = 38.
		add_child(crossing_boards)
	if petals or rescue or siding:
		if crossing_boards.name != beacon.id:
			crossing_boards.name = beacon.id
			if siding:
				crossing_boards.mesh = _siding_catch()
			else:
				crossing_boards.mesh = _rescue_mark() if rescue else _bee_petals()
			crossing_boards.rotation.y = 0.
			crossing_boards.scale = Vector3.ONE
	elif crossing_boards.name != beacon.id:
		crossing_boards.name = beacon.id
		var wood := preload("res://wild_carving.gd").new("noon_boards")
		for i in range(-2, 3):
			wood.slab(Vector3(.035 * (i % 2), .07, i * .29), Vector3(1.65, .14, .27), "ad713e" if i % 2 else "d49352")
		for side in [-1., 1.]:
			wood.slab(Vector3(side * .62, .14, 0.), Vector3(.085, .035, 1.44), "ffcf64")
			for end in [-1., 1.]:
				wood.beam(Vector3(side * .62, .155, end * .57), Vector3(side * .62, .18, end * .57), .03, "513525")
		if quiet:
			for side in [-1., 1.]:
				for offset in [-.37, .1]:
					wood.slab(Vector3(side * .205, .152, offset), Vector3(.56, .015, .115), "fff9da", side * .65)
		crossing_boards.mesh = wood.finish()
		crossing_boards.rotation.y = PI * .5 if quiet else 0.
		crossing_boards.scale = Vector3(1.35, 1., 1.42) if quiet else Vector3.ONE
	var spot := point(beacon)
	spot.y = region.footing.height(spot)
	crossing_boards.position = spot
	crossing_boards.show()


func make_marker(site: Dictionary) -> Label3D:
	var marker := Sign.new()
	marker.layers = Sign.HUD_MASK
	marker.prepare(site)
	if site.kind == "detour_work":
		marker.position.y = 2.26
	if site.has("work_spot"):
		marker.position.x = site.work_spot.x
		marker.position.z = site.work_spot.z
	marker.position.y += region.footing.height(marker.position)
	add_child(marker)
	return marker


func point(data: Dictionary) -> Vector3:
	return Vector3(data.x, 0, data.z)


func _retire(id: String) -> void:
	var actor: Node3D = actors[id]
	actors.erase(id)
	actor.hide()
	actor.queue_free()


func receive(data: Dictionary) -> void:
	notice.text = ""
	# A response may precede the queued switch. Only clear the preview once
	# the latest request has actually left the single-flight queue.
	var jumper := ""
	if not link.intent.has("leader"):
		jumper = _jump_after_switch
		_jump_after_switch = ""
		hud.incoming_hero = ""
	bag.equipment.stylist.catalog(data)
	if data.get("creating", false):
		if not founding:
			link.warm_scene()
			founding = load("res://founding.gd").new()
			add_child(founding)
			founding.ordered.connect(order)
			hud.hide()
			sky.hide()
			curtain.refresh(data)
		founding.zoom_in_button = shelf.settings.zoom_in_button()
		founding.reduced_motion = shelf.settings.values.motion > 0
		founding.refresh(data, link.orders.any(func(id): return id.begins_with("create:")))
		link.reveal()
		if arrival and arrival.visible:
			arrival.reveal()
		return
	if not booted and not data.has("world"):
		link.initialized = false
		return
	if landscapes.waiting(data, world):
		return
	if founding:
		shelf.trigger.hide()
		founding.queue_free()
		founding = null
		hud.show()
		sky.show()
	if not booted:
		if arrival:
			# Present the selected panorama before scene construction and driver
			# shader compilation block the main thread. Hold this single snapshot
			# until the field camera has rendered its first frame.
			link.set_process(false)
			arrival.enter(data)
			await RenderingServer.frame_post_draw
			await get_tree().process_frame
		link.warm_scene()
		setup_world(data.world)
	if not mill and absf(data.party[int(data.leader)].x) <= landscapes.VALE_APPROACH:
		_prepare_vale()
	if (
		not state.is_empty()
		and (state.party.size() < data.party.size() or data.level > state.level)
	):
		feedback.fanfare()
	var arriving := state.is_empty()
	var handoff: bool = not arriving and state.party[int(state.leader)].hero_id != data.party[int(data.leader)].hero_id
	if handoff:
		_stop_handoff_run()
	var was_fighting: bool = state.get("combat", false)
	if gestures.visible and (handoff or (data.combat and not was_fighting) or data.party[int(data.leader)].hp <= 0):
		gestures.dismiss()
	feedback.pickup(state, data, 0. if shelf.settings.values.motion > 0 else region.CHEST_REACH)
	feedback.thrush(state, data)
	state = data
	region.still_apparatus = shelf.settings.values.motion > 0
	region.council_open = council.visible
	region.refresh(data)
	if not frontier and (landscapes.index.is_empty() or landscapes.key in ["frontier", "sunwash"]):
		_prepare_outer_lands()
	if frontier:
		frontier.still_apparatus = region.still_apparatus
		frontier.refresh(data)
		wilderness.still_apparatus = region.still_apparatus
		wilderness.refresh(data)
	var hero := point(data.party[int(data.leader)])
	feedback.indoors = (region.has_method("indoors") and region.indoors()) or (wilderness and wilderness.sheltered(hero))
	climate.update(
		hero,
		data.get("contract_id", "") if data.get("contract_id", "") else data.story.id,
		feedback.muted,
		feedback.indoors,
		data.get("sky", {}),
		wilderness != null and wilderness._boundary.has_point(Vector2(hero.x, hero.z))
	)
	if world.has("almanac") and data.has("sky"):
		almanac.refresh(data.sky, world.almanac)
		region.residents.report = data.sky
	feedback.observe(data, climate.active, weather.current)
	envoy.refresh(self, data, hero)
	_mark_reinforcements(data)
	var enemy_focus: Variant = null
	var nearby := {}
	var scout_coats := OS.has_feature("macos")
	var approaching := false
	for e in data.enemies:
		if e.id == data.target and e.hp > 0:
			enemy_focus = point(e)
		var distance := point(e).distance_squared_to(hero)
		if distance <= landscapes.ACTOR_RADIUS * landscapes.ACTOR_RADIUS or (
			distance <= RELEASE_RADIUS * RELEASE_RADIUS and actors.has(e.id)
		):
			nearby[e.id] = e
		elif scout_coats and not approaching and distance <= RELEASE_RADIUS * RELEASE_RADIUS:
			approaching = Actor.HIDE_KIT.needs_coats(e)
	for id in actors.keys():
		if actors[id].hostile:
			# This also handles a rare enemy disappearing from the snapshot.
			if not nearby.has(id):
				_retire(id)
		elif int(id) >= data.party.size():
			_retire(id)
	enemy_names.clear()
	enemy_warnings.clear()
	ground_warnings.clear()
	var rescue_focus: Variant = null
	for ally in data.party:
		if ally.get("aid", {}).get("state") == "casting":
			rescue_focus = point(ally)
			break
	var contract: String = data.get("contract_id", "")
	for group in [data.party, nearby.values()]:
		for entity in group:
			var hostile: bool = entity.has("kind")
			var dist := point(entity).distance_to(hero)
			var style: String = entity.get("appearance", "") + "/" + entity.get("headwear", "")
			var contracted := hostile and not contract.is_empty() and str(entity.id).begins_with("origin_" + contract + "_")
			if hostile:
				style += "/" + entity.get("variant", "")
				if contracted:
					style += "/contract"
			if (
				actors.has(entity.id)
				and (
					actors[entity.id].kind != Actor.model(entity)
					or actors[entity.id].get_meta("style", "") != style
				)
			):
				_retire(entity.id)
			if not actors.has(entity.id):
				var actor := Actor.new()
				add_child(actor)
				actor.ground = region.footing
				actor.spawn(entity, hostile, contracted)
				actor.badge.layers = Sign.HUD_MASK
				actor.ring.layers = Sign.HUD_MASK
				if not hostile:
					actor.bones.footing = actor.shoe
					actor.bones.footfall.connect(_footfall.bind(entity.id))
					actor.hoofbeat.connect(_hoofbeat.bind(actor))
				actor.set_meta("style", style)
				actors[entity.id] = actor
			var selected: bool = (
				entity.id == data.target
				if hostile
				else entity.id == data.party[int(data.leader)].id
			)
			var focus: Variant = null
			actors[entity.id].reduced_windup = shelf.settings.values.motion > 0
			if not hostile and (not selected or data.combat or entity.hp <= 0):
				actors[entity.id].cancel_emote()
			if hostile:
				focus = Actor.enemy_focus(entity, data.party)
				if focus == null and not data.combat and dist < 2.6:
					focus = hero
			else:
				focus = Actor.party_focus(entity, nearby, enemy_focus if data.combat else null, data.party)
			actors[entity.id].update(
				entity, selected, dist, focus, selected and not hostile and link.sent_movement, rescue_focus
			)
			if not hostile:
				actors[entity.id].boating = data.get("basin", {}).get("boating", false) or data.get("launch", {}).get("boating", false)
				actors[entity.id].facade_stowed = not data.combat and Actor.facade_stow(
					point(entity), region._hall, region._workshop
				)
				var ride: Dictionary = data.get("mount", {})
				actors[entity.id].set_mount(ride.model if selected and ride.get("riding", false) else "", not arriving and not data.combat and shelf.settings.values.motion == 0)
			preload("res://signature_aura.gd").sync(
				actors[entity.id], entity, shelf.settings.values.motion > 0
			)
			if hostile and entity.get("radius", 0.) > 0. and actors[entity.id].visible:
				ground_warnings.append(actors[entity.id])
			if hostile and selected and hud.visible:
				# The target card already carries the name, health and spell timer.
				actors[entity.id].badge.hide()
			elif hostile and actors[entity.id].badge.is_visible_in_tree():
				if entity.cast.is_empty():
					enemy_names.append(actors[entity.id].badge)
				else:
					actors[entity.id].badge.offset = Vector2.ZERO
					enemy_warnings.append(actors[entity.id])
	if scout_coats:
		Actor.HIDE_KIT.scout_coats(approaching)
	_refresh_loot(data)
	var errand: Dictionary = data.get("detour") if data.get("detour") else {}
	for i in data.party.size():
		actors[data.party[i].id].attire.refresh(
			data.inventory, data.party[i].role, data.party[i].class_name, data.party[i]
		)
		var player = actors[data.party[i].id]
		hud.cameos.remember(data.party[i], null, player.attire.relics.harness.helmet)
		player.watch_hazards(data.enemies)
		var leading: bool = i == int(data.leader)
		player.carry(errand.get("cargo", "") if leading and not data.combat else "", shelf.settings.values.motion > 0)
		var gather: String = data.get("gathering", "") if leading else ""
		var helping: bool = data.party[i].tactic.has("channel")
		# Rituals have no spell owner and still belong to the leader.
		var casting: bool = leading
		if data.has("caster"):
			casting = data.caster == data.party[i].hero_id
		var job: Dictionary = region.work_site(sites.get(gather, {})) if gather else {}
		if gather and data.get("frontier", {}).get("work") and data.frontier.next_site == gather:
			job = job.merged({"field_action": data.frontier.work}, true)
		player.channel(
			gather, job,
			helping or (casting and data.cast != "" and gather == "")
		)
	var homeland: bool = region.prologues.has(data.get("sky", {}).get("place", ""))
	if arriving and data.combat and OS.has_feature("macos"):
		preload("res://cast_impact.gd").PAINT.get_rid()
		preload("res://support_bloom.gd").PAINT.get_rid()
		Feedback.SHOT.get_rid()
	feedback.warm_combat(
		weather.sky, actors, climate.active == "fenn",
		not homeland or not contract.is_empty(), not _snow_zone().is_empty(), nearby, data
	)
	var tracked := preload("res://field_journal.gd").tracked(data)
	var destination: String = tracked.get("action", "")
	sign_index.follow(hero, self)
	study_site = {}
	opening_site = false
	if (
		(data.get("first_steps") or get_viewport().get_visible_rect().size.aspect() < 1.)
		and tracked.get("offer") and destination.begins_with("use:")
		and not data.combat and not data.get("hide_objective")
	):
		var opening_id := destination.substr(4)
		if (
			opening_id in markers and opening_id in data.available and sites[opening_id].kind == "story"
			and markers[opening_id].position.distance_to(hero) < 7.4
		):
			study_site = sites[opening_id]
			opening_site = true
	# A response can arrive after _process. Place the camera before drawing
	# even the first frame or projecting labels for a distant saved party.
	if arriving:
		center = actors[data.party[int(data.leader)].id].position
		if data.combat and data.get("focus", {}).get("elite", false):
			_open_duel(actors.get(data.target))
		_follow_party(0.)
	var areas: Array[Rect2] = []
	var head := Rect2()
	if not data.combat:
		areas = Sign.clearances(camera, data.party, actors)
		if hud.sheet.is_visible_in_tree():
			var guide := preload("res://field_reticle.gd").guide_rect(hud)
			areas.append(hud.sheet.get_global_transform_with_canvas() * guide)
		if atlas.is_visible_in_tree() and not atlas.expanded:
			areas.append((atlas.get_global_transform_with_canvas() * atlas.window).grow(4.))
		head = Sign.raised_head(camera, actors[data.party[int(data.leader)].id])
		if head.has_area():
			areas.append(head)
	hud.objective_pointer = Rect2()
	var story: Dictionary = data.get("story", {})
	var guide_id: String = story.get("beacon", {}).get("id", "")
	var rescue_site := guide_id.trim_suffix("_guide") if QuestHosts.rescue_mark(guide_id) else ""
	for id in markers:
		var marker = markers[id]
		var site: Dictionary = sites[id]
		if id == rescue_site:
			marker.hide()
			continue
		var cue := errand if id == errand.get("host") else QuestHosts.cue(site, data.get("quest_hosts"), story)
		if data.get("nine") and cue.has("review") and data.story.get("action") == "use:" + id:
			cue.review = data.story.objective if int(data.nine.rescued) == 9 else ""
			for option in data.nearby if data.get("nearby") else []:
				if option.id == id:
					cue.review = option.label
					break
		if cue and id != destination.trim_prefix("use:") and destination.begins_with("use:") and destination.substr(4) in data.available:
			cue = cue.merged({"quiet": true})
		marker.visible = not data.combat and marker.position.distance_to(hero) < (16. if cue else 7.4)
		if not marker.visible:
			continue
		var objective: String = ""
		if destination == "use:" + id and not data.get("hide_objective"):
			objective = tracked.get("label", site.name) if tracked.get("turn_in") else tracked.get("objective", site.name)
		var resident: bool = site.kind in ["npc", "merchant"] or site.get("prop") == "npc" or (site.kind == "dungeon" and not cue.is_empty())
		match site.kind:
			"aid":
				marker.visible = id in data.available and (resident or not objective.is_empty())
			"wild":
				marker.visible = (
					site.has("to") or resident or (site.get("crossing") and id in data.available)
				)
				marker.position.y = 2.65
			"frontier":
				marker.visible = (
					id == "cf00"
					or (data.frontier.next_site == id and not data.get("hide_objective"))
				)
				marker.position.y = 2.55
			"story":
				marker.visible = id in data.available and (
					not objective.is_empty() or resident or cue.has("review") or cue.get("status") == "offer"
				)
			_:
				marker.visible = resident or (not objective.is_empty() and id in data.available)
		if site.kind == "story" and not resident:
			marker.host_bounds = region.story_bounds.get(id, AABB())
		if resident:
			marker.position.y = 2.46 + region.footing.height(marker.position)
			if site.kind in ["npc", "wild", "dungeon", "merchant"]:
				QuestHosts.align(marker, id, wilderness.residents.locals if wilderness and site.get("wild") else region.residents.locals, camera)
		if marker.visible:
			# Only a visible, tracked story prop can invite an approach.
			# Hidden gathering nodes never steer the camera.
			if (
				site.kind == "story" and not objective.is_empty()
				and site.prop in ["flower", "ore", "altar", "treasure"]
			):
				study_site = site
			if objective and not cue and site.kind in ["detour", "detour_work"]:
				var anchor: Vector3 = region._outposts.objective_anchor(id)
				if anchor.is_finite():
					for button in [hud.target, hud.pursue]:
						if button.is_visible_in_tree():
							areas.append((button.get_global_transform_with_canvas() * Rect2(Vector2.ZERO, button.size)).grow(4.))
					marker.point_to(camera, anchor, hud.touch, areas)
					if marker.badge and marker.badge.visible:
						hud.objective_pointer = hud.sheet.get_global_transform_with_canvas().affine_inverse() * areas.back()
					continue
			marker.present(camera, site, objective, hud.touch, areas, head, cue, id == _hover_host)
	if manual_study_site != study_site.get("id", ""):
		manual_study_site = ""
	if herbs:
		herbs.visible = data.herbs
	bag.refresh(data)
	trial.refresh(data, link.orders)
	council.refresh(data)
	curtain.refresh(data)
	if data.path.is_empty() and not link.intent.has("go"):
		atlas.waypoint = null
	if data.combat and not was_fighting and bag.visible:
		bag.close_all()
	hud.refresh(data)
	spirits.refresh(data)

	atlas.tracked = hud.tracked
	_show_crossing_boards()
	atlas.update_state(data)
	if not enemy_names.is_empty() or not enemy_warnings.is_empty():
		_place_battle_captions(0.)
	link.survey_revision = atlas.fog.revision
	draw_route(hero, data.path)
	for hit in Feedback.flights(data.events, actors):
		play_event(hit)
	if jumper and jumper == data.party[int(data.leader)].hero_id and _field_open() and not spoils.visible and not tactics.pending:
		_jump_leader()
	if arriving:
		link.reveal()


func _trail(at: Vector3, force: float) -> void:
	if climate.active not in ["fenn", "rook"] or shelf.settings.values.motion > 0 or feedback.indoors:
		return
	at.y = _loot_height(at)
	trail.mark(at, climate.active, force)


func _hoofbeat(pair: bool, actor: Node3D) -> void:
	if actor.mount and actors.get(state.party[int(state.leader)].id) == actor:
		_trail(actor.mount.to_global(actor.mount.hoof_position), .85 if pair else .64)
	feedback.hoofbeat(pair, Vector2(actor.position.x, actor.position.z), climate.active, actor._mount_model)


func _mounted_landing(fore: bool, at: Vector3, actor: Node3D) -> void:
	var here := Vector2(at.x, at.z)
	var reduced: bool = shelf.settings.values.motion > 0
	if actors.get(state.party[int(state.leader)].id) == actor:
		_trail(at, 1.48 if fore else .94)
	feedback.mounted_touchdown(fore, here, climate.active, actor._mount_model, reduced)


class SaddleJump:
	var pending := 0

	func buffer(actor: Actor) -> bool:
		pending = actor.mount.get_instance_id() if actor.mounting else 0
		return pending != 0

	func ready(game, field_open: bool) -> bool:
		var actor: Actor = game.stable._leader()
		if (
			not actor or actor.down or not actor.visible or not actor.mount
			or actor.mount.get_instance_id() != pending or not field_open
			or game.hud.incoming_hero or game.spoils.visible or game.tactics.pending
			or game.link.changing_mount() or game.stable.landing_actor
		):
			pending = 0
			return false
		if actor.mounting:
			return false
		pending = 0
		return true


func _jump_leader() -> bool:
	var leader: Dictionary = state.party[int(state.leader)]
	var actor = actors.get(leader.id)
	if not actor or actor.down or not actor.visible or link.changing_mount() or stable.landing_actor:
		return false
	if _saddle_jump.buffer(actor):
		return true
	var profile: Dictionary = world.get("jumps", {}).get(leader.hero_id, {})
	if not actor.jump(profile, shelf.settings.values.motion > 0):
		return false
	actor.bones.leap.contact.connect(_jump_contact.bind(actor, leader.hero_id))
	if actor.mount:
		actor.bones.leap.hoof_landed.connect(_mounted_landing.bind(actor))
	return true


func _jump_contact(landing: bool, actor: Node3D, origin: String) -> void:
	if landing and actor.mount:
		return
	var here := Vector2(actor.position.x, actor.position.z)
	if actors.get(state.party[int(state.leader)].id) == actor:
		_trail(actor.position, 1.18 if landing else .82)
	if actor.mount:
		feedback.mounted_jump(landing, here, climate.active, actor._mount_model, shelf.settings.values.motion > 0)
	else:
		feedback.jump(here, climate.active, origin, landing, shelf.settings.values.motion > 0)


func _snow_zone() -> String:
	if feedback.indoors or shelf.settings.values.motion > 0:
		return ""
	if climate.district == "rime":
		return "rime"
	return "vara" if region._active_land == "vara" else ""


func _footfall(at: Vector3, swimming: bool, id: String) -> void:
	var leader: Dictionary = state.party[int(state.leader)]
	if leader.id == id and leader.hp > 0:
		var snow := "" if swimming else _snow_zone()
		if snow and actors.has(id):
			var bones = actors[id].bones
			tracks.mark(bones.planted_foot, bones.planted_side, snow, region.footing)
		_trail(at, .76 if swimming else .62)
		feedback.footfall(Vector2(at.x, at.z), climate.active, leader, state.get("inventory"), swimming)


func draw_route(start: Vector3, route: Array) -> void:
	guide.clear_surfaces()
	if route.is_empty():
		return
	var started := false
	var cursor := start
	for p in route:
		var end := point(p)
		var dir := cursor.direction_to(end)
		var offset := dir.cross(Vector3.UP) * 0.042
		while cursor.distance_to(end) > 0.32 and cursor.distance_to(start) < 18:
			if not started:
				started = true
				guide.surface_begin(Mesh.PRIMITIVE_TRIANGLES)
			var middle: Vector3 = cursor + Vector3.UP * (0.084 + region.footing.height(cursor))
			for v in [
				middle - offset,
				middle + offset,
				middle + dir * 0.16,
				middle + offset,
				middle - offset,
				middle + dir * 0.16
			]:
				guide.surface_add_vertex(v)
			cursor += dir * 0.39
		cursor = end
		if cursor.distance_to(start) > 18:
			break
	if started:
		guide.surface_end()


func play_event(hit: Dictionary) -> void:
	if hit.kind == "technique" and hit.has("recipients"):
		preload("res://support_bloom.gd").distribute(actors, state.party, hit, shelf.settings.values.motion > 0)
	if hit.kind == "signature":
		# One release per cast. The persistent markings come from actor
		# snapshots so a resume can restore them without replaying audio.
		var origin = actors.get(hit.actor)
		if origin and origin.visible:
			feedback.play_signature(hit.label, origin.global_position)
		return
	if hit.kind == "rupture":
		var wave := preload("res://rupture.gd").new()
		if hit.label in ["bolt", "scatter"]:
			var archer = actors.get(hit.actor)
			if archer and archer.visible:
				archer.loose_bolt()
		if hit.label in ["dive", "howl"]:
			var beast = actors.get(hit.actor)
			if beast and beast.visible and not beast.down:
				var mark := Vector3(hit.x, beast.position.y, hit.z)
				var path: Vector3 = mark - beast.position
				wave.rotation.y = atan2(path.x, path.z) if path.length_squared() > .01 else beast.rotation.y
				beast.gesture(hit.kind)
				beast.strike_at(mark, null, true)
		feedback.rupture(hit)
		powers.add_child(wave)
		wave.release(hit, region.footing, shelf.settings.values.motion > 0, state.get("enemies", []))
		return
	if hit.kind == "craft" and actors.has(hit.actor):
		var maker = actors[hit.actor]
		var station: String = state.get("station", "")
		var nearest := INF
		var location := {}
		for place in sites.values():
			if place.kind != station:
				continue
			var gap: float = maker.position.distance_squared_to(Vector3(place.x, 0, place.z))
			if gap < nearest:
				nearest = gap
				location = place
		maker.handcraft(location, bag, hit.get("label", ""))
	if hit.kind == "market_bell":
		feedback.chapel_bell(Vector2(hit.x, hit.z), .63 if hit.target == "roost_east" else .47)
	if hit.kind == "conch_note":
		var pitch: float = {"low": .31, "middle": .39, "high": .465}.get(hit.label, .39)
		feedback.chapel_bell(Vector2(hit.x, hit.z), pitch)
	if hit.kind == "chime":
		var site: Dictionary = sites.get(hit.get("target", ""), {})
		var receipt = state.get("council")
		if wilderness and site.get("crossing", false):
			var tone: float = wilderness.sound_witness(site.id)
			if tone > 0.:
				feedback.chapel_bell(Vector2(site.x, site.z), tone)
				return
		if site.get("id") == "shaft" and receipt:
			var tones: Array[float] = region.shaft_tones(receipt)
			var at := Vector2(site.x, site.z)
			for i in tones.size():
				if i > 0:
					await get_tree().create_timer(.68).timeout
					if state.get("council") != receipt:
						return
				region.ring_bell("shaft")
				feedback.chapel_bell(at, tones[i])
			if not tones.is_empty():
				return
		if hit.get("label") == "signal" and not site.is_empty():
			var shaft := Vector2(site.x, site.z)
			for beat in clampi(int(hit.amount), 1, 4):
				if beat > 0:
					await get_tree().create_timer(.33).timeout
				feedback.chapel_bell(shaft, .72)
			return
		if site.get("prop") in feedback.ROAD_SOUNDS:
			feedback.play_effect(feedback.ROAD_SOUNDS[site.prop], Vector2(site.x, site.z), 0., 1.)
			return
		if site.get("prop") == "Sluice":
			var at := Vector2(site.x, site.z)
			feedback.play_effect("anchor", at, 0., .72)
			feedback.play_effect("breaker", at, -3., .84)
			return
		if site.get("prop") == "RoadBell":
			feedback.chapel_bell(Vector2(site.x, site.z))
			return
		if site.get("kind") == "detour" and site.story in ["fenn", "rook", "vara", "brin"] and site.index > 0:
			var errand: Dictionary = state.detour if state.get("detour") else {}
			feedback.signal_station(
				site.story, int(site.index), int(errand.get("lit", 0)),
				Vector2(site.x, site.z), shelf.settings.values.motion > 0
			)
			for control in region._outposts.apparatus:
				if is_instance_valid(control) and control.site_id == site.id and control.buoy:
					control.buoy.strike()
					break
			return
	if hit.kind in ["equip", "craft", "trade", "chime"]:
		if hit.kind == "craft":
			feedback.craft(state.get("station", ""))
		else:
			feedback.play_effect("coins" if hit.kind == "trade" else hit.kind)
		return
	if hit.get("radius", 0) > 0:
		powers.play(hit, region.footing, shelf.settings.values.motion > 0)
		if not hit.get("passive", false):
			feedback.play_effect("notice")
		return
	if hit.kind == "council":
		if bag.visible:
			bag.close_all()
		var target: String = hit.get("target", "")
		var locals: Array = wilderness.residents.locals if wilderness and sites.get(target, {}).get("wild", false) else region.residents.locals
		council.show_dialogue(target, locals, shelf.settings.values.motion > 0)
		if council.visible and council.card.has("pipe_knocks"):
			feedback.pipe_knocks(int(council.card.pipe_knocks))
		return
	if hit.kind == "review_trade":
		hud.review_gathering(hit.target, hit.label, state)
		return
	if hit.kind == "angle":
		bag.show_page("garden",hit.target)
		return
	if hit.kind == "open":
		for site in world.sites:
			if site.id == hit.target:
				bag.show_page(
					(
						{
							"npc": "quests",
							"merchant": "shop",
							"plant": "garden",
							"recruit": "roster"
						}
						. get(site.kind, "craft")
					),
					site.id
				)
				break
		return
	var source = actors.get(hit.actor)
	var target = actors.get(hit.target)
	if hit.kind == "pickup":
		if source and source.visible and not state.get("combat") and shelf.settings.values.motion == 0:
			source.pick_up(Vector3(hit.x, source.goal.y, hit.z))
		return
	if hit.kind in ["inspect", "unseal"]:
		if source and source.visible and sites.has(hit.target):
			var subject: Dictionary = sites[hit.target]
			if subject.get("tone", 0.) > 0.:
				region.ring_bell(subject.id)
				feedback.chapel_bell(Vector2(subject.x, subject.z), subject.tone)
			if hit.kind == "unseal":
				subject = subject.duplicate()
				subject.prop = "treasure"
				var land = wilderness if subject.kind == "secret" else region
				var chest: MeshInstance3D = land.harvest.get(hit.target) if land else null
				if chest and chest.is_visible_in_tree():
					subject.work_spot = chest.global_position
					land.reveal_contents(chest, subject.kind == "chest")
				source.study_object(subject)
				source.bones.job.preserve_framing = true
				return
			if subject.id == "quarry_road" and region.quarry_cart:
				subject = subject.duplicate()
				subject.prop = "treasure"
				subject.work_spot = region.quarry_cart.bed.to_global(Vector3(-.42, .46, .87))
			elif subject.kind in ["dial", "sigil", "chest"]:
				subject = subject.duplicate()
				subject.prop = "treasure" if subject.kind == "chest" else "gate"
			elif subject.get("resource"):
				subject = subject.duplicate()
				subject.prop = "flower"
				if subject.kind == "mine":
					subject.prop = "ore"
				elif subject.kind == "gather" and subject.id != "mint":
					subject.prop = "treasure"
			source.study_object(subject)
			if subject.kind == "chest" and region.harvest.has(hit.target):
				source.bones.job.preserve_framing = _chest_in_view(source, region.harvest[hit.target])
		return
	if hit.kind == "gather":
		if frontier and state.get("frontier", {}).get("bell") and hit.target == state.frontier.next_site:
			frontier.ring_bell(hit.target)
			feedback.chapel_bell(Vector2(sites[hit.target].x, sites[hit.target].z), .52)
			return
		var task: Dictionary = sites.get(hit.target, {})
		if task.get("kind") == "frontier" and hit.get("label"):
			task = task.merged({"kind": hit.label}, true)
		if source and source.visible and not region.has_fieldwork_motion(hit.target):
			source.collect(task, bag, hit.get("label", ""))
		feedback.gather(task)
		return
	if source and source.visible and not hit.get("passive", false):
		source.gesture(hit.kind, hit.get("projectile", ""), target)
	if not target or target.position.distance_to(center) > 18:
		return
	var has_contact: bool = hit.amount > 0 or hit.get("absorbed", 0) > 0
	if hit.get("drained_from"):
		var victim = actors.get(hit.drained_from)
		if victim and victim.visible and target.visible:
			feedback.spell(
				victim.position + Vector3.UP * victim.anchor_height * .6,
				target.position + Vector3.UP * target.anchor_height * .52,
				Color("ffd782"), true, false, Callable(), target, "", true,
				shelf.settings.values.motion > 0
			)
	if (
		source and source.visible
		and (source.throwing or (source.bones and source.casts(hit.kind, hit.get("projectile", ""))))
		and not hit.get("passive", false)
	):
		# A warp can retire a recipient between wind-up and release.
		# Resolve the original instance, never its same-ID replacement.
		var recipient: int = target.get_instance_id()
		var launch := func(point: Vector3, color: Color):
			_launch(point, color, hit, source, instance_from_id(recipient))
		if hit.kind == "mend" and source.bones and source.bones.support.waiting():
			source.mend_release.connect(launch, CONNECT_ONE_SHOT)
			return
		if (source.throwing or target.hostile) and has_contact and source.attack == 1.:
			if source.bones and source.bones.volley.active:
				var volley = source.bones.volley
				volley.lift = volley.QUIET_LIFT if shelf.settings.values.motion > 0 else volley.LIFT
			source.spell_recipient = target
			source.spell_release.connect(launch, CONNECT_ONE_SHOT)
			return
	# Casters above release from their animated hand. A creature's shot
	# starts near the front of its rig, clear of its body and facing the mark.
	if source and source.visible and hit.get("projectile", "") and not hit.get("passive", false):
		var muzzle: Vector3 = source.position + Vector3.UP * source.anchor_height * .63
		var gap: Vector3 = (target.position - source.position) * Vector3(1., 0., 1.)
		muzzle += gap.limit_length(.46)
		_launch(muzzle, Color("ff8063"), hit, source, target)
		return
	# Damage, health bars and logs remain on server time. Time the local
	# reaction and sound to the pose, including every target of one swing.
	var monster_swing: bool = source and source.hostile and not source.down and hit.get("melee", false) and not target.hostile
	var hero_swing: bool = source and source.bones and source.bones.has_melee_pose() and target.hostile
	if (
		(monster_swing or hero_swing) and source.visible and has_contact and not hit.get("passive", false)
		and source.attack == 1. and source.goal.distance_to(target.goal) <= 3.5
	):
		if monster_swing:
			source.strike_at(target.goal, target)
		elif not source.melee_contact.has_connections():
			source.melee_recipient = target
		# Bound methods compare equal even with different targets. Each
		# area hit needs its own one-shot callback.
		var recipient: int = target.get_instance_id()
		var on_contact := func(edge: Vector3):
			_land(edge, hit, source, instance_from_id(recipient))
		source.melee_contact.connect(on_contact, CONNECT_ONE_SHOT)
		return
	_land(Vector3.INF, hit, source, target)


func _launch(point: Vector3, color: Color, hit: Dictionary, source, target) -> void:
	if not point.is_finite() or not is_instance_valid(source):
		return
	if not is_instance_valid(target) or actors.get(hit.target) != target:
		return
	if hit.has("branches") or (hit.get("projectile") == "arrow" and not source.hostile):
		var contact := func(shot: Dictionary, body: Node3D):
			_land(Vector3.INF, shot, source, body, true)
		feedback.linked_shot(point, hit, target, actors, contact, shelf.settings.values.motion > 0)
		return
	var at: Vector3 = target.position + Vector3.UP * target.anchor_height * .55
	# Resolve the presentation once for both flight and impact. Preserve
	# the original snapshot for the combat log and other listeners.
	var projectile: String = hit.get("projectile", "")
	var style: String = Feedback.school_shot(projectile, source.bones.career) if source.bones else projectile
	if style != projectile:
		hit = hit.duplicate()
		hit.projectile = style
	var arrival := _land.bind(Vector3.INF, hit, source, target, true)
	if point.distance_squared_to(at) < .04:
		arrival.call()
	else:
		feedback.spell(
			point, at, color, hit.amount < 0, false, arrival, target,
			style, source.hostile, shelf.settings.values.motion > 0, false,
			source.throwing_stone() if style == "stone" else null
		)


func _land(edge: Vector3, hit: Dictionary, source, target, launched := false) -> void:
	if not is_instance_valid(target) or actors.get(hit.target) != target:
		return
	if target.position.distance_to(center) > 18:
		return
	if hit.amount > 0:
		if target.bones:
			target.bones.recoil()
		else:
			target.recoil = 1.0
	var tint := (
		Color("80ffb3")
		if hit.amount < 0
		else (Color("ff8871") if not target.hostile else Color("ffe282"))
	)
	var contact_point := Vector3.INF
	if edge.is_finite():
		var at: Vector3 = target.position + Vector3.UP * target.anchor_height * .57
		if target.hostile and is_instance_valid(source) and source.bones and source.attire.relics.hand.mesh:
			var wrist: Transform3D = source.bones.get_bone_global_pose(source.bones._ids.WristR)
			var weapon: Transform3D = source.bones.global_transform * wrist * source.attire.relics.hand.transform
			edge = source.attire.relics.contact_point(weapon, at)
			if edge.distance_squared_to(at) <= .04:
				contact_point = edge
		if edge.distance_squared_to(at) > .04:
			feedback.spell(edge, at, tint, false, true, Callable(), null, "", false, shelf.settings.values.motion > 0)
	elif (
		not launched and hit.kind not in ["hit", "technique"]
		and not hit.get("melee", false) and not hit.get("passive", false)
		and is_instance_valid(source) and source.position.distance_to(target.position) > 2.7
	):
		feedback.spell(
			source.position + Vector3.UP * 1.3, target.position + Vector3.UP, tint,
			hit.amount < 0, false, Callable(), null, "", false, shelf.settings.values.motion > 0
		)
	if hit.kind != "technique":
		feedback.impact(
			hit,
			Vector2(target.position.x, target.position.z),
			Vector2(source.position.x, source.position.z) if is_instance_valid(source) else Vector2.INF,
			launched
		)
	impacts.impact(self, hit, target, tint, edge.is_finite() or hit.get("melee", false), contact_point)
	if hit.has("siphon") and is_instance_valid(source) and actors.get(hit.actor) == source:
		var arrival := _land.bind(Vector3.INF, hit.siphon, source, source, true)
		feedback.siphon(target, source, arrival, shelf.settings.values.motion > 0)


func _process(dt: float) -> void:
	if touch_photo and (not _field_open() or state.get("combat")):
		_leave_photo()
	if region:
		region.advance_net(dt)
	trail.advance(dt, climate.active, shelf.settings.values.motion > 0)
	if tracks.visible:
		tracks.advance(dt, _snow_zone(), shelf.settings.values.motion > 0)
	if wheel and weather.turn_wheel(wheel, dt, state.get("mill_running", false)):
		if center.distance_squared_to(wheel.global_position) < 196. and not feedback.indoors:
			feedback.mill_paddle(Vector2(wheel.global_position.x, wheel.global_position.z))
	frog_ferries.drift(state.get("ferry_lights", 0), center, dt, state.get("ferry_lit", false))
	memorial.drift(state.get("paper_boats", 0), center, dt, state.get("boats_lit", false))
	if feedback.score:
		feedback.score.reading = (
			bag.visible or almanac.visible or trial.visible or council.visible or shelf.veil.visible
		)
	var mode := int(shelf.settings.values.movement)
	var turning := false
	link.read_story = bag.archive_selection()
	link.roadmap = bag.roadmap_selection()
	link.fitting = bag.equipment.who if bag.equipment.is_visible_in_tree() else ""
	link.axis = Vector2.ZERO
	var shortcut := gestures.visible or not gesture_keys.is_empty() or Input.is_key_pressed(KEY_CTRL) or Input.is_key_pressed(KEY_META) or Input.is_key_pressed(KEY_ALT)
	if mode != 2 and not shortcut:
		link.axis = Input.get_vector("ui_left", "ui_right", "ui_up", "ui_down")
	var field_open := _field_open()
	if _saddle_jump.pending and _saddle_jump.ready(self, field_open):
		_jump_leader()
	hud.receipt_covered = not field_open
	_field_pointer(dt, field_open)
	if _look_window and _look_window.kithlandsLookState == -1:
		_end_look()
	if not field_open:
		_end_look()
		if not (tactics.curtain.visible or atlas.expanded or bag.visible or almanac.visible):
			travel_bearing = INF
	if mode in [0, 3] and (field_open or is_finite(travel_bearing)) and not shortcut:
		var horizontal := float(Input.is_key_pressed(KEY_D)) - float(Input.is_key_pressed(KEY_A))
		var strafe := float(Input.is_key_pressed(KEY_E))
		if not hud.action_keys.contains("Q"):
			strafe -= float(Input.is_key_pressed(KEY_Q))
		if view_button == MOUSE_BUTTON_RIGHT or running_with_mouse or mode == 3:
			if mode == 0 and view_button == MOUSE_BUTTON_RIGHT and horizontal != 0.:
				_used_right_strafe = true
			strafe += horizontal
		elif field_open and horizontal != 0.:
			turning = true
			if is_finite(travel_bearing):
				travel_bearing -= horizontal * dt * 2.4
			else:
				_orbit_view(-horizontal * dt * 2.4, 0.)
		link.axis += Vector2(
			strafe,
			float(Input.is_key_pressed(KEY_S)) - float(Input.is_key_pressed(KEY_W))
		)
	var stick: Vector2 = hud.movement_stick(
		field_open and not link.menu_open and spirits.stage != "fallen",
		link.axis != Vector2.ZERO or running_with_mouse or link.intent.has("go") or link.intent.has("talk_place") or link.intent.has("inspect_loot")
	)
	if not field_open or spirits.stage == "fallen" or link.axis.y != 0. or running_with_mouse or stick != Vector2.ZERO:
		auto_run = false
	if running_with_mouse or auto_run:
		link.axis.y = -1.
	# A short stick throw for precision movement on the keyboard. Clamp
	# diagonals before scaling. The server still sets each hero's speed.
	if _shift_walk.active(Input.is_key_pressed(KEY_SHIFT), Time.get_ticks_msec()):
		link.axis = link.axis.limit_length() * .22
	link.axis += stick
	if not field_open or spirits.stage == "fallen":
		if link.axis == Vector2.ZERO or spirits.stage == "fallen":
			travel_bearing = INF
		link.axis = Vector2.ZERO
	elif link.axis != Vector2.ZERO:
		_stop_loot_walk()
	if turning or looking or link.axis == Vector2.ZERO or not is_finite(travel_bearing):
		hold_course = false
	_advance_look(dt)
	if field_open and is_finite(travel_bearing) and not looking and not hold_course:
		var offset := angle_difference(atlas.bearing, travel_bearing)
		if link.axis == Vector2.ZERO:
			travel_bearing = INF
		elif absf(offset) < .002 or shelf.settings.values.motion > 0:
			_turn_view(offset, 0.)
			travel_bearing = INF
		else:
			_turn_view(offset * (1. - exp(-dt * 8.)), 0.)
	var heading := travel_bearing if is_finite(travel_bearing) else atlas.bearing
	var manual := link.axis != Vector2.ZERO or turning or (looking and view_button == MOUSE_BUTTON_RIGHT)
	if manual and _field_open() and state.get("party"):
		var controlled = actors.get(state.party[int(state.leader)].id)
		if controlled:
			controlled.manual_heading = Vector3.FORWARD.rotated(Vector3.UP, heading)
	link.axis = link.axis.rotated(-heading).limit_length()
	_follow_party(dt)


# Look over a cloak only when it lies between the camera and the work.
# Measure across and along the sightline in metres. The compass and party
# remain in their original places even when the leader is the obstruction.
func _clearance(at: Vector3, toward_eye: Vector3, skip: Node3D = null) -> float:
	var elevation := 0.
	var across := toward_eye.cross(Vector3.UP)
	for member in state.party:
		var body = actors.get(member.id)
		if not body or body == skip or not body.visible or body.down:
			continue
		var delta: Vector3 = body.position - at
		var depth := delta.dot(toward_eye)
		if depth <= 0. or depth > 5.:
			continue
		var width: float = .51 * body.rig.scale.x
		var overlap := 1. - smoothstep(width, width + .42, absf(delta.dot(across)))
		var height: float = delta.y + 1.99 * body.rig.scale.y
		var angle := atan2(height, maxf(.01, depth - width * .72))
		elevation = maxf(elevation, minf(1.21, angle) * overlap * smoothstep(0., .32, depth))
	return elevation


static func _blocks_view(eye: Vector3, anchor: Vector3, feet: Vector3, size: Vector3, hidden: bool, radius := 0.) -> bool:
	var line := Vector2(eye.x - anchor.x, eye.z - anchor.z)
	var length := line.length()
	if length < .01:
		return false
	var offset := Vector2(feet.x - anchor.x, feet.z - anchor.z)
	var along := offset.dot(line) / length
	var margin := .16 if hidden else 0.
	if along < .4 - margin or along > length + .28 + margin:
		return false
	margin += radius * minf(along / length, 1.)
	if absf(offset.cross(line)) / length > .48 * size.x + margin:
		return false
	var height := lerpf(anchor.y, eye.y, minf(along / length, 1.)) - feet.y
	return height > -.15 - margin and height < 1.98 * size.y + margin


func _clear_travel_view() -> void:
	var leader = actors[state.party[int(state.leader)].id]
	var anchor: Vector3 = leader.position + Vector3.UP * (.84 * leader.rig.scale.y + .24 * riding_pull)
	if leader.jumping and not leader.mount:
		anchor.y += leader.rig.position.y
	var traveling: bool = not state.get("combat", false) and not leader.down
	for member in state.party:
		var ally = actors.get(member.id)
		if not ally:
			continue
		var covered: bool = traveling and ally != leader and not ally.down and not ally.mount and _blocks_view(
			camera.position, anchor, ally.position + Vector3.UP * ally.rig.position.y,
			ally.rig.scale, not ally.rig.visible
		)
		if ally.rig.visible == covered:
			ally.rig.visible = not covered
			ally.shadow.visible = not covered and not ally.mount
	var guardian = envoy.guide
	if guardian:
		var size := Vector3.ONE * (float(guardian.anchor_height) / 1.98)
		var hidden := traveling and _blocks_view(
			camera.position, anchor, guardian.position, size, not guardian.rig.visible
		)
		guardian.rig.visible = not hidden
		guardian.shadow.visible = not hidden
	var face := Vector3.INF
	if traveling and leader.bones and (leader.social.posing() or leader.jumping):
		face = leader.bones.face_position()
	hud.guide_faces.clear()
	for land in _lands:
		if land.visible:
			_clear_bystanders(land.residents.locals, anchor, traveling, face)
	if traveling and hud.visible and region.visible:
		var station: Rect2 = region.residents.fellow.station_screen_rect(camera, state.available)
		if station.has_area():
			hud.guide_faces.append(hud.sheet.get_global_transform_with_canvas().affine_inverse() * station.grow(8.))
	if state.get("combat", false) and hud.visible and hud.journal_button.visible:
		hud.reserve_enemy(camera, weather.sightlines[3])
		for ray in weather.threats:
			hud.reserve_enemy(camera, ray)
	hud.position_guide()


func _clear_bystanders(locals: Array, anchor: Vector3, traveling: bool, hero_face := Vector3.INF) -> void:
	for entry in locals:
		var rig: Node3D = entry.rig
		if not rig.visible:
			continue
		var interactive: bool = entry.has("talk_site") or entry.has("guide") or entry.has("duty") or entry.role == "Trader"
		var hidden: bool = not entry.body.visible
		var covered := false
		if traveling:
			var size := rig.scale
			if interactive and hud.visible:
				var offset := camera.position - rig.position
				var reach := .81 * size.x + (.16 if hidden else 0.)
				covered = offset.y > -.15 and offset.y < 2.1 * size.y and Vector2(offset.x, offset.z).length_squared() < reach * reach
				size.x *= .64
			var overlap := rig.position - anchor
			var clearance := .46 * rig.scale.x + (.15 if hidden else 0.)
			if absf(overlap.y + .84) < 1.45 and Vector2(overlap.x, overlap.z).length_squared() < clearance * clearance:
				covered = true
			if not entry.get("speaking", false):
				covered = covered or _blocks_view(camera.position, anchor, rig.position, size, hidden)
				if not covered and hero_face.is_finite():
					covered = _blocks_view(camera.position, hero_face, rig.position, rig.scale, hidden, .16)
			if not covered and rig.position.distance_squared_to(camera.position) < 12. and entry.has("prop"):
				var prop: MeshInstance3D = entry.prop
				if prop.visible and prop.mesh:
					var sight := camera.position.direction_to(anchor)
					var item := prop.to_global(prop.get_aabb().get_center()) - camera.position
					var depth := item.dot(sight)
					var margin := .18 if hidden else 0.
					covered = depth > -.1 and depth < 1.65 + margin and item.slide(sight).length() < .54 * rig.scale.x + margin
		if entry.body.visible == covered:
			entry.body.visible = not covered
			entry.contact.visible = not covered
		if covered and entry.has("cue"):
			entry.cue.hide()
		if traveling and interactive and not covered and hud.visible and entry.has("eyes") and rig.position.distance_squared_to(anchor) < 25.:
			var eyes: MeshInstance3D = entry.eyes
			var face := eyes.to_global(eyes.get_aabb().get_center())
			if camera.is_position_behind(face):
				continue
			var screen := camera.unproject_position(face)
			var crown := camera.unproject_position(face + camera.global_basis.y * .28 * rig.scale.y)
			var radius := clampf(screen.distance_to(crown), 18., 82.)
			if screen.x - radius <= (hud.route.tracker_width + 39.) * hud.sheet.scale.x and screen.x + radius >= 0.:
				var bounds := Rect2(screen, Vector2.ZERO).grow(radius)
				hud.guide_faces.append(hud.sheet.get_global_transform_with_canvas().affine_inverse() * bounds)


func _chest_in_view(actor: Node3D, chest: MeshInstance3D) -> bool:
	var screen := get_viewport().get_visible_rect().size
	var clear := Rect2(screen * Vector2(.15, .1), screen * Vector2(.7, .71))
	var box := chest.mesh.get_aabb()
	box = box.expand(Vector3(0., 1.35, -.95))
	for i in 8:
		var corner := chest.to_global(box.get_endpoint(i))
		if camera.is_position_behind(corner) or not clear.has_point(camera.unproject_position(corner)):
			return false
	var seal := chest.to_global(Vector3(0., .87, -.54))
	return not _blocks_view(camera.position, seal, actor.position, actor.rig.scale, false)


func _advance_zoom(dt: float, reduced: bool) -> void:
	var gap := log(zoom_distance / lens)
	if dt <= 0. or reduced or absf(gap) < .0005:
		zoom_distance = lens
		zoom_velocity = 0.
		return
	var rate := 26.
	zoom_velocity = clampf(zoom_velocity, minf(0., -rate * gap), maxf(0., -rate * gap))
	var slope := zoom_velocity + rate * gap
	var decay := exp(-rate * dt)
	zoom_distance = lens * exp((gap + slope * dt) * decay)
	zoom_velocity = (zoom_velocity - rate * slope * dt) * decay


class DialogueMotion:
	var offset := Vector3.ZERO
	var yaw := 0.
	var velocity := Vector4.ZERO

	func reset() -> void:
		offset = Vector3.ZERO
		yaw = 0.
		velocity = Vector4.ZERO

	func follow(target: Vector3, angle: float, dt: float) -> void:
		if offset == target and yaw == angle:
			velocity = Vector4.ZERO
			return
		var rate := 14.
		var step := clampf(dt, 0., .05)
		var delta := offset - target
		var gap := Vector4(delta.x, delta.y, delta.z, yaw - angle)
		if gap.length_squared() < .00000001:
			offset = target
			yaw = angle
			velocity = Vector4.ZERO
			return
		var bound := -rate * gap
		velocity = velocity.clamp(bound.min(Vector4.ZERO), bound.max(Vector4.ZERO))
		var slope := velocity + rate * gap
		var decay := exp(-rate * step)
		var remaining := (gap + slope * step) * decay
		velocity = (velocity - rate * slope * step) * decay
		offset = target + Vector3(remaining.x, remaining.y, remaining.z)
		yaw = angle + remaining.w


static func dialogue_turn(arm: Vector3, separation: Vector3) -> float:
	var line := separation.slide(Vector3.UP)
	var distance := line.length()
	if distance < .4:
		return 0.
	var eye := arm.slide(Vector3.UP).normalized()
	var side := line.dot(Vector3.UP.cross(eye))
	var depth := line.dot(eye)
	var spread := asin(minf(.92, 1.08 / distance))
	var gap := maxf(0., spread - atan2(absf(side), absf(depth)))
	return -gap * signf(depth) * (-1. if side < 0. else 1.)


static func dialogue_clearance(arm: Vector3, visitor: Vector3, speaker: Vector3, screen: Vector2, page: Rect2, fov: float) -> Vector3:
	var portrait := screen.x <= screen.y
	if portrait and page.position.y < screen.y * .24:
		return Vector3.ZERO
	if not portrait and screen.x - page.end.x < screen.y * .68:
		return Vector3.ZERO
	var eye := arm.normalized()
	var right := Vector3.UP.cross(eye).normalized()
	var up := eye.cross(right)
	var focal := screen.y * .5 / tan(deg_to_rad(fov) * .5)
	var limit := Vector2(screen.x * .5 - 16., screen.y * .46) / focal
	var start := -limit
	if portrait:
		start.y = (screen.y * .5 - minf(page.position.y, screen.y * .32) + 12.) / focal
	else:
		start.x = (page.end.x + 16. - screen.x * .5) / focal
	var low := -Vector2.INF
	var high := Vector2.INF
	var padding := Vector2(.48, .39)
	for face: Vector3 in [visitor, speaker]:
		var depth := arm.length() - face.dot(eye)
		var center := Vector2(face.dot(right), face.dot(up))
		low = low.max(center + padding - limit * depth)
		high = high.min(center - padding - start * depth)
	var fit := (low - high) / (limit - start)
	var nearest := arm.length() - maxf(visitor.dot(eye), speaker.dot(eye))
	var approach := minf(0., 5.4 - nearest) if not portrait else 0.
	var extra := maxf(approach, maxf(fit.x, fit.y))
	var minimum := low - limit * extra
	var maximum := high - start * extra
	var pan := Vector2.ZERO.clamp(minimum, maximum) if portrait else (minimum + maximum) * .5
	return Vector3(pan.x, extra, pan.y)


static func melee_clearance(line: Vector3, eye: Vector3, elevation: float, angles := Vector2.ZERO, focused := false) -> float:
	if not focused and not angles.is_zero_approx():
		return 0.
	var depth := absf(line.dot(eye))
	var across := absf(line.dot(eye.cross(Vector3.UP)))
	var overlap := 1. - smoothstep(.45, 1.35, across)
	var near := smoothstep(.1, .65, depth) * (1. - smoothstep(1.9, 3.35, depth))
	return clampf(1.08 - elevation - angles.y, 0., .61 - minf(angles.y, 0.)) * overlap * near


static func companion_clearance(offset: Vector3, eye: Vector3, scale: Vector3, elevation: float) -> float:
	var depth := offset.dot(eye)
	if depth <= .2 or depth >= 4.:
		return 0.
	var side := absf(offset.dot(eye.cross(Vector3.UP)))
	var width := .48 * scale.x
	var overlap := 1. - smoothstep(width, width + .48, side)
	var height := offset.y + 1.98 * scale.y
	var angle := atan2(height, maxf(.01, depth - width * .72))
	var lift := clampf(minf(angle, 1.04) - elevation, 0., .55)
	return lift * overlap * smoothstep(.2, .72, depth) * (1. - smoothstep(3., 4., depth))


static func scout_clearance(arm: Vector3, head: Vector3, feet: Vector3, screen: Vector2, card: Rect2, fov: float, guide := Rect2()) -> Vector3:
	var back := arm.normalized()
	var depth := arm.length() - back.dot(head)
	var near := arm.length() - back.dot(feet)
	if minf(depth, near) < 1.:
		return Vector3.ZERO
	var right := Vector3.UP.cross(back).normalized()
	var up := back.cross(right)
	var focal := screen.y * .5 / tan(deg_to_rad(fov * .5))
	var x := screen.x * .5 + head.dot(right) * focal / depth
	var y := screen.y * .5 - head.dot(up) * focal / depth
	var lateral := 0.
	var top := card.end.y + 12.
	var journal_weight := 0.
	if screen.x < screen.y and guide.has_area():
		var overlap := 1. - smoothstep(guide.end.y, guide.end.y + 60., y)
		var margin := smoothstep(-82., 16., x) * smoothstep(-.28, -.04, y / screen.y)
		var side_limit := near * screen.x * .275 / focal - feet.dot(right)
		lateral = clampf((guide.end.x + 90. - x) * depth / focal, 0., maxf(0., side_limit)) * overlap * margin
		x += lateral * focal / depth
		var over_guide := 1. - smoothstep(guide.end.x + 64., guide.end.x + 146., x)
		journal_weight = overlap * margin * over_guide
		top = lerpf(top, maxf(top, minf(guide.end.y + 10., screen.y * .45)), over_guide)
	var edge := absf(x - card.get_center().x) - card.size.x * .5
	var share := maxf(journal_weight, (1. - smoothstep(8., 90., edge)) * smoothstep(-.28, -.04, y / screen.y))
	var lift := (top - y) * depth / focal
	var bottom := screen.y * .77
	var allowance := feet.dot(up) + near * (bottom - screen.y * .5) / focal
	var room := bottom - top
	if lift <= 0. or room <= 0.:
		return Vector3(0., 0., lateral)
	var retreat := clampf((lift - allowance) * focal / room, 0., lerpf(3.2, 8.2, journal_weight))
	lift -= retreat * (screen.y * .5 - top) / focal
	allowance += retreat * (bottom - screen.y * .5) / focal
	if lateral > 0.:
		var extra := retreat * share * screen.x * .275 / focal
		var ideal := (guide.end.x + 90. - screen.x * .5) * (depth + retreat * share) / focal - head.dot(right)
		lateral += minf(extra, maxf(0., ideal - lateral)) * journal_weight
	return Vector3(clampf(lift, 0., clampf(allowance, 0., lerpf(3., 5., journal_weight))) * share, retreat * share, lateral)


static func warning_clearance(arm: Vector3, view: float, rim: Vector3, edge: float, fov: float) -> Vector2:
	var direction := arm.normalized()
	var up := Vector3.UP.slide(direction).normalized()
	var forward := arm.slide(Vector3.UP).normalized()
	var slope := maxf(.2, edge - .5) * 2. * tan(deg_to_rad(fov * .5))
	var required := direction - up / slope
	var deficit := maxf(0., rim.dot(required) - view * arm.length())
	var gain := maxf(1., forward.dot(required))
	var shift := minf(.65, .52 * deficit / gain)
	return Vector2(shift, clampf((deficit - shift * gain) / arm.length(), 0., .24))


func _fit_warning(arm: Vector3, view: float, focus: Vector3, eye: Vector3) -> Vector2:
	var leader: Vector3 = actors[state.party[int(state.leader)].id].position
	var edge: float = 1. - (122. + hud.bar_offset) / hud.sheet.size.y
	var fit := Vector2.ZERO
	for caster in ground_warnings:
		if not is_instance_valid(caster) or not caster.visible:
			continue
		var ring: MeshInstance3D = caster.get("warning")
		if not ring or not ring.visible:
			continue
		var radius := ring.scale.x
		var gap := (ring.global_position - leader).slide(Vector3.UP).length() - radius
		if gap > .8:
			continue
		var rim := ring.global_position + eye * radius - focus
		var required := warning_clearance(arm, view, rim, edge, camera.fov)
		fit = fit.max(required * (1. - smoothstep(0., .8, gap)))
	return fit


func _combat_ease(dt: float) -> float:
	var id: String = state.party[int(state.leader)].id if booted and hud.visible and state.get("combat") else ""
	if combat_leader and id and combat_leader != id:
		handoff_age = 0.
	elif not combat_leader:
		handoff_age = HANDOFF_RAMP
	combat_leader = id
	var remaining := HANDOFF_RAMP - handoff_age
	var ramp := minf(remaining, dt)
	handoff_age += ramp
	var elapsed := dt - ramp * (remaining - .5 * ramp) / HANDOFF_RAMP
	return 1. - exp(-6. * elapsed)


func _place_battle_captions(dt: float) -> void:
	var warning_age := 0.
	if booted and dt > 0. and (ground_warnings or enemy_warnings or state.has("reinforcements")):
		warning_age = link.frame_age(state, hud.age, dt)
		if state.has("reinforcements") and warning_age != hud.age:
			_charge_wave(wave_marks, state.reinforcements, warning_age, shelf.settings.values.motion > 0)
	for caster in ground_warnings:
		if is_instance_valid(caster):
			caster.update_ground_warning(warning_age)
	# Ordinary names yield to the party panel as the camera moves. Cast
	# warnings and the selected target have their own presentation.
	var active_text: bool = booted and not impacts.active.is_empty() and (
		not hud.overlay_areas.is_empty() or (
			state.get("combat", false) and state.party.any(func(member): return member.get("impact", 0.) > hud.age)
		)
	)
	if booted and (active_text or envoy.show_name or not enemy_names.is_empty() or not enemy_warnings.is_empty()):
		var reserved: Array[Rect2] = []
		var screen: Transform2D = hud.sheet.get_global_transform_with_canvas()
		for area in preload("res://field_reticle.gd").caption_controls(hud):
			reserved.append(screen * area)
		if atlas.is_visible_in_tree() and not atlas.expanded:
			reserved.append((atlas.get_global_transform_with_canvas() * atlas.window).grow(4.))
		if hud.pack.is_visible_in_tree():
			var left: float = maxf(0., hud.bar_start - 36.)
			var top: float = hud.sheet.size.y - hud.bar_offset - 134.
			var size := Vector2(hud.pack.get_rect().end.x - left + 8., hud.sheet.size.y - top)
			reserved.append(screen * Rect2(Vector2(left, top), size))
		var marker := preload("res://field_reticle.gd").marker_rect(self)
		if marker.has_area():
			reserved.append(marker)
		reserved.append_array(Sign.clearances(camera, state.party, actors))
		var first_cast := reserved.size()
		preload("res://field_reticle.gd").exposure_marks(self, get_viewport().get_visible_rect(), reserved)
		if not enemy_warnings.is_empty():
			for warning in enemy_warnings:
				if is_instance_valid(warning) and warning.update_warning(warning_age):
					Sign.cast_caption(camera, warning.badge, reserved, hud.touch, warning)
		impacts.clear_casts(self, reserved, first_cast)
		if envoy.show_name:
			envoy.caption(camera, reserved)
		for tag in enemy_names:
			if is_instance_valid(tag):
				Sign.enemy_caption(camera, tag, reserved)


static func _opponent_margin(actor, aspect: float) -> float:
	if not actor.hostile:
		return 0.
	return clampf(actor.anchor_height * .8 - 1., 0., 1.45) * (1. - smoothstep(.87, 1., aspect))


func _follow_party(dt: float) -> void:
	var framing_ease := _combat_ease(dt)
	if dt == 0. and combat_leader:
		framing_ease = 1.
	var reduced: bool = shelf.settings.values.motion > 0
	_advance_zoom(dt, reduced)
	var working := 0.
	var traveling := 0.
	var attention := 0.
	var airborne := 0.
	var stature := 0.
	var toward_eye := Vector3(-4.4, 0., 11.65).normalized().rotated(Vector3.UP, orbit)
	var clearance := 0.
	var subject := Vector3.ZERO
	if booted:
		var actor: Node3D = actors[state.party[int(state.leader)].id]
		if absf(angle_difference(atlas.leader_yaw, actor.rotation.y)) > .01:
			atlas.leader_yaw = actor.rotation.y
			atlas.refresh_heading()
		stature = smoothstep(2.4, 2.79, float(actor.anchor_height))
		if actor.jumping and not reduced:
			airborne = actor.bones.leap.camera_lift()
		# At portrait zoom a normal tracking delay can push a descending
		# hero behind the journal or the skill bar. Keep the compass fixed.
		var near := 1. - smoothstep(.40, .63, zoom_distance)
		if state.get("combat", false):
			near = 0.
		elif hud.visible:
			if not reduced:
				if not actor.bones.job.preserve_framing:
					working = actor.bones.job.weight * near
				traveling = actor.motion * near
				var framing := near
				if opening_site and working <= 0.:
					if study_site.prop == "npc":
						framing = 0.
					if atlas.options.objective and not hud.collapsed and is_equal_approx(lens, 1.) and not council.visible:
						framing = 1. - smoothstep(.76, 1.05, get_viewport().get_visible_rect().size.aspect())
				if framing > 0. and (working > 0. or (study_site and manual_study_site.is_empty())):
					var job = actor.bones.job
					if working > 0. and job.at_ground():
						var hands := actor.position.lerp(job.focus, .44) + Vector3.UP * .69
						clearance = maxf(
							job.plant_clearance(actor.position, toward_eye, _clearance(job.focus, toward_eye)),
							_clearance(hands, toward_eye, actor)
						) * working
					var at: Vector3 = job.focus if working > 0. else actor.study_position(study_site)
					subject = at - actor.position
					subject.y = 0.
					var weight: float = job.weight if working > 0. else 1.
					attention = framing * weight * (1. - smoothstep(4.9, 7., subject.length()))
		center = (
			center.lerp(actor.position, framing_ease if combat_leader else 1 - exp(-dt * (7. + 13. * near)))
			if center.distance_to(actor.position) < 10
			else actor.position
		)
		region.residents.river_gathering(memorial, state.get("river_crowd", false))
		var visitors: Array[Rect2] = []
		for member in state.party:
			var ally = actors.get(member.id)
			if ally and not ally.down and ally.rig.is_visible_in_tree():
				visitors.append(region.residents.visitor_bounds(ally.position))
				if ally.mount:
					ally.mount.append_footprint(visitors)
		var visitor_face: Vector3 = actor.bones.face_position() if actor.bones and not actor.down else Vector3.INF
		for land in _lands:
			land.residents.visitor_face = visitor_face
			land.residents.visitor_right = camera.global_basis.x
		if council.visible and council.speaker:
			council.separate_speaker(actor.global_position, camera.global_basis.x, visitors)
		if council.speaker and visitor_face.is_finite() and is_instance_valid(council.speaker.get("eyes")):
			council.speaker.listener = visitor_face
			var eyes: MeshInstance3D = council.speaker.eyes
			actor.bones.speaker = eyes.to_global(eyes.get_aabb().get_center())
		if wilderness:
			wilderness.boat_lead = actor
		for land in _lands:
			land.follow(center, visitors)
		hud.focus_heritage(is_instance_valid(region._heritage) and region._heritage.showing_puzzle())
	weather.motes.position = center + Vector3.UP
	var speaker_mark := Vector4.ZERO
	if council.visible and not state.get("combat") and is_instance_valid(council.speaker.get("eyes")):
		var eyes: MeshInstance3D = council.speaker.eyes
		if eyes.is_visible_in_tree():
			var face := eyes.to_global(eyes.get_aabb().get_center())
			speaker_mark = Vector4(face.x, face.y - .31, face.z, .88)
	weather.track(state, actors, speaker_mark)
	# Keep the same compass heading as the camera lowers to eye level.
	var in_combat: bool = hud.visible and state.get("combat", false)
	var fighting := in_combat and not reduced
	# At portrait distance the rear rank can fill the frame. Ease back for
	# melee and return to the chosen zoom without changing wheel settings.
	var floor_lens := .59 if hud.sheet.scale.x > 1.0 else .51
	combat_pull = lerpf(combat_pull, 1.0 if fighting else 0.0, 1 - exp(-dt * 5.))
	# Keep the feet above the action bar even while stationary. Reduced
	# motion uses one fixed minimum for the whole walk and stop cycle.
	var minimum := .419 if reduced else .367
	if hud.sheet.scale.x > 1.:
		minimum += .031
	var framed := maxf(zoom_distance, minimum) if hud.visible else zoom_distance
	var view := lerpf(framed, maxf(framed, floor_lens), combat_pull)
	view = maxf(view, .315 + .031 * stature)
	var ride: Dictionary = state.get("mount", {})
	var riding: bool = ride.get("riding", false)
	var tall_mount: bool = riding and ride.model in preload("res://field_mount.gd").TALL
	var ride_ease := 1. if reduced or dt == 0. else 1. - exp(-dt * 11.)
	riding_pull = lerpf(riding_pull, float(riding), ride_ease)
	var riding_lens := .605 if tall_mount else .52
	view = lerpf(view, maxf(view, riding_lens), riding_pull)
	# Leave room below the working hands for the skill bar. Looking down
	# over the bench also clears foreground workers at close zoom.
	work_pull = lerpf(work_pull, working, 1. - exp(-dt * 7.))
	travel_pull = lerpf(
		travel_pull, traveling, 1. - exp(-dt * (8. if traveling > travel_pull else 3.))
	)
	view = lerpf(view, maxf(view, .413), travel_pull)
	view = lerpf(view, maxf(view, .47), work_pull)
	# Centre between the hands and the subject, without changing navigation,
	# orbit or the player's chosen lens. Restore a clean photo immediately.
	if not hud.visible or reduced or fighting:
		study_pull = 0.
		study_bias = Vector3.ZERO
	else:
		var ease := 1. if dt == 0. else 1. - exp(-dt * 6.)
		study_pull = lerpf(study_pull, attention, ease)
		study_bias = study_bias.lerp(subject.limit_length(5.) * (.5 * attention), ease)
	var depth := absf(study_bias.dot(toward_eye))
	if study_pull > .001:
		# Allow for perspective when either subject is in front. At 37°
		# vertical FOV a metre of arm shows ~.67 m of vertical space.
		var aspect := get_viewport().get_visible_rect().size.aspect()
		var across := absf(study_bias.dot(toward_eye.cross(Vector3.UP)))
		var span := maxf(
			.49 + .04 * across + .117 * depth,
			(.56 + across) / (4.2 * maxf(.5, aspect))
		)
		view = lerpf(view, maxf(view, minf(1.28, span)), study_pull)
	# Fit a ranged exchange between the side margins. Use the leader's
	# actual feet so a handoff doesn't briefly measure from the former tank.
	var other = actors.get(state.target) if in_combat else null
	var share := 0.
	var line := Vector3.ZERO
	var span_needed := 0.
	var tail_bias := Vector3.ZERO
	var boss_lift := 0.
	var span_limit := 1.52
	var party_bias := Vector3.ZERO
	var party_weight := 0.
	if other and other.visible and not other.down:
		var leader = actors[state.party[int(state.leader)].id]
		line = other.position - leader.position
		line.y = 0.
		var distance := line.length()
		var screen_aspect := maxf(.4, get_viewport().get_visible_rect().size.aspect())
		var aspect := maxf(.625, screen_aspect)
		var portrait_fit := 1. - smoothstep(.7, 1., aspect)
		share = smoothstep(1.5, 2.85, distance) if reduced else smoothstep(2.1, 3.65, distance)
		share = lerpf(share, smoothstep(.85, 1.9, distance), portrait_fit)
		var height := float(other.anchor_height)
		var broad := smoothstep(2.5, 2.95, height)
		var tall := smoothstep(3., 5.1, height)
		share = maxf(share, maxf(tall, broad * portrait_fit))
		share *= 1. - smoothstep(8., 11., distance)
		boss_lift = (1.16 + .52 * portrait_fit) * tall * share
		var width := distance if reduced else absf(line.dot(toward_eye.cross(Vector3.UP)))
		var along := distance if reduced else absf(line.dot(toward_eye))
		# Reserve a metre past each endpoint and allow for foreshortening.
		span_needed = maxf((width * .5 + 1.) / (4.35 * aspect), .69 + .065 * along)
		# A tank and its target can both fit while the whole back line
		# falls off the side of a tablet. Frame the engaged group at the
		# wide lens. Leave deliberate close-ups and distant posts alone.
		var wide_lens := smoothstep(.72, .98, zoom_distance)
		var group: Array = state.party
		if wide_lens > 0. and aspect < 1. and distance < 9.:
			for enemy in state.get("enemies", []):
				if enemy.id == state.target or (not enemy.get("victim", "") and enemy.get("remaining", 0.) <= 0.):
					continue
				if group.size() == state.party.size():
					group = state.party.duplicate()
				group.append(enemy)
		if reduced and wide_lens > 0. and aspect < 1. and group.size() > 1 and distance < 9.:
			var positions := [Vector3.ZERO, line]
			var margins := [0., 0.]
			var lower := Vector3.ZERO.min(line)
			var upper := Vector3.ZERO.max(line)
			for member in group:
				var ally = actors.get(member.id)
				if not ally or ally == leader or ally.down or not ally.visible:
					continue
				var offset: Vector3 = ally.position - leader.position
				offset.y = 0.
				var weight := 1. - smoothstep(7., 9., offset.length())
				var margin := _opponent_margin(ally, aspect) * weight
				var extent := Vector3(margin, 0., margin)
				offset *= weight
				positions.append(offset)
				margins.append(margin)
				lower = lower.min(offset - extent)
				upper = upper.max(offset + extent)
			party_bias = (upper + lower) * .5
			var radius := 0.
			for index in positions.size():
				radius = maxf(radius, positions[index].distance_to(party_bias) + margins[index])
			party_weight = wide_lens * (1. - smoothstep(.82, 1., aspect)) * (1. - smoothstep(8., 9., distance))
			party_weight *= smoothstep(0., 1.3, radius - distance * .5)
			span_needed = lerpf(span_needed, maxf(span_needed, (radius + 1.) / (4.35 * aspect)), party_weight)
		elif not reduced and wide_lens > 0. and group.size() > 1 and distance < 9.:
			var right := toward_eye.cross(Vector3.UP)
			var low := minf(0., line.dot(right))
			var high := maxf(0., line.dot(right))
			var near_edge := maxf(0., line.dot(toward_eye))
			var far_edge := minf(0., line.dot(toward_eye))
			for member in group:
				var ally = actors.get(member.id)
				if not ally or ally == leader or ally.down or not ally.visible:
					continue
				var offset: Vector3 = ally.position - leader.position
				var weight := 1. - smoothstep(7., 9., offset.length())
				var margin := _opponent_margin(ally, aspect) * weight
				low = minf(low, offset.dot(right) * weight - margin)
				high = maxf(high, offset.dot(right) * weight + margin)
				near_edge = maxf(near_edge, offset.dot(toward_eye) * weight)
				far_edge = minf(far_edge, offset.dot(toward_eye) * weight)
			var portrait := 1. - smoothstep(.96, 1.36, aspect)
			var foreground := smoothstep(2.1, 3.9, near_edge - maxf(0., line.dot(toward_eye))) * (1. - smoothstep(8., 9., distance))
			party_weight = wide_lens * maxf(portrait, foreground)
			party_bias = right * ((high + low) * .5) + toward_eye * ((near_edge + far_edge) * .5)
			span_needed = maxf(span_needed, ((high - low) * .5 + 1.) / (4.35 * aspect))
			span_needed = maxf(span_needed, .72 + .075 * (near_edge - far_edge) + .075 * foreground)
		else:
			party_weight = 0.
		if broad > 0.:
			var vertical_fit := maxf(.74, height * .24) * broad
			var shoulder_room := maxf(0., height * .36 - 1.)
			span_needed = maxf(span_needed + shoulder_room / (4.35 * aspect), vertical_fit)
			span_limit += .16 * tall
		if other.kind in ["kiln_newt", "lockjaw"]:
			var reach: float = other._rest_scale.z * (1.56 if other.kind == "kiln_newt" else 2.1)
			var narrow := 1. - smoothstep(.87, 1.35, screen_aspect)
			var extension := maxf(0., reach - 1.) * narrow
			var shift := extension * .5 * smoothstep(.3, 1.8, distance)
			share = maxf(share, narrow * (1. - smoothstep(8., 11., distance)))
			tail_bias = line.normalized() * shift * share
			var margin := extension - shift + party_weight * shift
			span_needed += margin / (4.35 * aspect)
			span_limit += margin / (4.35 * aspect)
		var horizontal_fit := aspect / screen_aspect
		span_needed *= horizontal_fit
		span_limit *= horizontal_fit
	var required := minf(span_limit, span_needed)
	if not hud.visible:
		ranged_view = 0.
		steady_span = 0.
	elif reduced or boss_lift > 0.:
		if ranged_view > 0.:
			steady_span = view + ranged_view
		steady_span = lerpf(steady_span, required * maxf(share, party_weight), framing_ease)
		ranged_view = 0.
		view = maxf(view, steady_span)
	else:
		var extra := maxf(0., required - view) * maxf(share, party_weight)
		ranged_view = lerpf(maxf(ranged_view, steady_span - view), extra, framing_ease)
		steady_span = 0.
		view += ranged_view
	var close := 1.0 - smoothstep(0.315, 0.73, view)
	close *= 1. - maxf(.53 * work_pull, .17 * travel_pull)
	if optics and optics.dof_blur_far_enabled != (view < 0.4 and not reduced):
		optics.dof_blur_far_enabled = view < 0.4 and not reduced
	# Share the close frame with a nearby opponent without turning the compass.
	var bias := Vector3.ZERO
	if reduced:
		bias = (line * .5 * share).lerp(party_bias, party_weight) + Vector3.UP * .35 * maxf(share, party_weight)
	elif fighting:
		if other and other.visible and not other.down:
			var toward: Vector3 = other.position - actors[state.party[int(state.leader)].id].position
			# In the overhead view, bias only toward foes between us and
			# the camera, where the action bar can cover a second attack.
			var ahead := clampf(toward.dot(toward_eye) - .65, 0., 3.1)
			var wide := toward_eye * ahead * .52
			bias = (toward.limit_length(2.7) * .46).lerp(wide, smoothstep(.54, .73, view))
			bias = bias.lerp(line * .5 + Vector3.UP * .35, share)
			bias.x = lerpf(bias.x, party_bias.x, party_weight)
			bias.z = lerpf(bias.z, party_bias.z, party_weight)
	bias += tail_bias
	bias.y += boss_lift
	dueling = dueling.lerp(bias, framing_ease if in_combat else 1 - exp(-dt * 5.0))
	var focus := center + dueling + Vector3(0, 0.52, -0.45).lerp(Vector3.UP * 1.05, close)
	var shared_center := center + study_bias + toward_eye * (.21 * depth) + Vector3.UP * .93
	focus = focus.lerp(shared_center, study_pull)
	focus.y += riding_pull * (.82 if tall_mount else .65)
	var headroom := stature * (1. - smoothstep(.315, .48, view)) * (1. - riding_pull)
	focus.y += .11 * headroom
	var jump_follow := 1. - smoothstep(.33, .58, view)
	if riding:
		jump_follow = .55 * (1. - smoothstep(.56, .85, view))
	focus.y += airborne * (.85 + .15 * headroom) * jump_follow
	var arm := Vector3(-4.4, lerpf(8.25, 1.95, close), 11.65).rotated(Vector3.UP, orbit)
	var elevation := asin(arm.normalized().y)
	_orbit_elevation = elevation
	var lift_goal := 0.
	if fighting and not looking:
		var focused: bool = look_enemy != "" and state.target == look_enemy
		var angles := Vector2(orbit, tilt)
		lift_goal = melee_clearance(line, toward_eye, elevation, angles, focused)
		if (
			view < .78 and state.party.size() > 1 and line.length_squared() < 16.
			and other and other.visible and not other.down and (focused or angles.is_zero_approx())
		):
			var leader_id: String = state.party[int(state.leader)].id
			var mark: Vector3 = other.position + Vector3.UP * other.anchor_height * .6
			var weight := (1. - smoothstep(.55, .78, view)) * (1. - smoothstep(2.5, 4., line.length()))
			for member in state.party:
				var ally = actors.get(member.id)
				if member.id == leader_id or not ally or not ally.visible or ally.down:
					continue
				var lift := companion_clearance(ally.position - mark, toward_eye, ally.rig.scale, elevation + tilt)
				lift_goal = maxf(lift_goal, lift * weight)
	if reduced or not hud.visible:
		melee_lift = 0.
	else:
		melee_lift = lerpf(melee_lift, lift_goal, 1. - exp(-dt * (5. if lift_goal > melee_lift else 3.)))
	var pitch := clampf(elevation + tilt + melee_lift, MIN_PITCH, 1.24)
	if not hud.visible or reduced or fighting:
		work_angle = 0.
	else:
		var speed := 10. if clearance > work_angle else 3.4
		work_angle = lerpf(work_angle, clearance, 1. - exp(-dt * speed))
	arm = arm.rotated(arm.cross(Vector3.UP).normalized(), maxf(pitch, work_angle) - elevation)
	var clearance_goal := Vector3.ZERO
	if booted and hud.visible and not reduced and not fighting and hud.info.get("focus", {}).get("scouting"):
		var quarry = actors.get(state.target)
		if quarry and quarry.visible and not quarry.down:
			var card: Rect2 = hud.pursue.get_rect().merge(hud.target.get_rect())
			card = card.grow_side(SIDE_BOTTOM, 65. if hud.info.focus.has("quest") and not hud.collapsed else 34.)
			var head: Vector3 = quarry.position + Vector3.UP * quarry.anchor_height - focus
			var feet: Vector3 = actors[state.party[int(state.leader)].id].position - focus
			var guide := preload("res://field_reticle.gd").guide_rect(hud)
			clearance_goal = scout_clearance(arm * view, head, feet, hud.sheet.size, card, camera.fov, guide)
	scout_offset = scout_offset.lerp(clearance_goal, 1. - exp(-dt * 7.))
	if not hud.visible or reduced or not booted:
		scout_offset = Vector3.ZERO
	if scout_offset.length_squared() > .000001:
		focus += arm.cross(Vector3.UP.cross(arm)).normalized() * scout_offset.x
		focus -= Vector3.UP.cross(arm).normalized() * scout_offset.z
		view += scout_offset.y / arm.length()
	var conversation := Vector3.ZERO
	var turn := 0.
	if reduced or not hud.visible or not booted or in_combat:
		dialogue_motion.reset()
	else:
		if council.visible and not council.right_page and is_instance_valid(council.speaker.get("eyes")):
			var eyes: MeshInstance3D = council.speaker.eyes
			var leader = actors[state.party[int(state.leader)].id]
			var rig: Node3D = council.speaker.rig
			if rig.is_visible_in_tree() and leader.bones:
				var visitor: Vector3 = leader.bones.face_position() - focus
				var speaker := eyes.to_global(eyes.get_aabb().get_center()) - focus
				var page := council.sheet.get_global_rect()
				turn = dialogue_turn(arm, rig.global_position - leader.global_position)
				var framing := arm.rotated(Vector3.UP, turn)
				conversation = dialogue_clearance(framing * view, visitor, speaker, get_viewport().get_visible_rect().size, page, camera.fov)
		dialogue_motion.follow(conversation, turn, dt)
		arm = arm.rotated(Vector3.UP, dialogue_motion.yaw)
	var dialogue_offset := dialogue_motion.offset
	if dialogue_offset.length_squared() > .000001:
		focus += Vector3.UP.cross(arm).normalized() * dialogue_offset.x
		focus += arm.cross(Vector3.UP.cross(arm)).normalized() * dialogue_offset.z
		var distance := arm.length() * view
		view += maxf(dialogue_offset.y, minf(0., 5.4 - distance)) / arm.length()
	if reduced or not hud.visible:
		warning_fit = Vector2.ZERO
	else:
		var fit := Vector2.ZERO
		if fighting and ground_warnings and not looking and is_zero_approx(orbit) and is_zero_approx(tilt) and is_equal_approx(lens, 1.):
			fit = _fit_warning(arm, view, focus, toward_eye)
		var rate := 6. if fit.length_squared() > warning_fit.length_squared() else 3.
		warning_fit = warning_fit.lerp(fit, 1. - exp(-dt * rate))
		focus += toward_eye * warning_fit.x
		view += warning_fit.y
	camera.position = focus + arm * view
	if booted and (tilt < 0. or orbit != 0.):
		# Keep the view above uphill bends even on a tight orbit.
		for step in [1., .75, .5, .25]:
			var probe := focus.lerp(camera.position, step)
			var lift: float = region.footing.height(probe) + .34 - probe.y
			if lift > 0.:
				camera.position.y += lift / step
	camera.look_at(focus)
	if booted:
		weather.frame_mill(camera.global_position, dt, reduced)
		_clear_travel_view()
		hud.warning_obstacles.clear()
		if in_combat and hud.sheet.size.x >= 940 and hud.FOCUS.selectable_cast(hud):
			var subjects: Array = state.party.duplicate()
			if hud.foe:
				subjects.append(hud.foe)
			subjects.append(hud.FOCUS.selectable_cast(hud))
			for rect in Sign.clearances(camera, subjects, actors):
				hud.warning_obstacles.append(Rect2(rect.position / hud.sheet.scale, rect.size / hud.sheet.scale).grow(12.))
		hud.skill_obstacles.clear()
		if (hud.hovered >= 0 or hud.inspected_slot >= 0) and hud.visible and (state.get("combat") or hud.foe):
			var subjects: Array = [state.party[int(state.leader)]]
			if hud.foe:
				subjects.append(hud.foe)
			for member in state.party:
				if member.id != subjects[0].id:
					subjects.append(member)
			for rect in Sign.clearances(camera, subjects, actors):
				hud.skill_obstacles.append(Rect2(rect.position / hud.sheet.scale, rect.size / hud.sheet.scale).grow(12.))
	if booted and hud.visible:
		for land in _lands:
			if land.visible and not land.residents.captions.is_empty():
				var leader: Node3D = actors[state.party[int(state.leader)].id]
				var protected := Rect2()
				var action: String = hud.tracked.get("action", "")
				if not in_combat and not state.get("hide_objective") and action.begins_with("use:"):
					var host := action.trim_prefix("use:")
					if state.get("quest_hosts") and state.quest_hosts.has(host):
						protected = Pick.host_area(camera, land.residents.locals, host, hud.touch)
				Sign.arrange_captions(camera, land.residents.captions, leader, protected)
	_place_battle_captions(dt)
	if booted:
		var graphics := preload("res://graphics_profile.gd")
		var level := int(shelf.settings.values.graphics)
		var far_plane: float
		if climate.active in ["vault", "court"]:
			far_plane = graphics.cavern_depth(level, camera.global_transform, center, region.cavern_bounds)
		else:
			far_plane = graphics.homeland_depth(level, region._active_land, camera.global_transform)
		var focus_depth := camera.position.distance_to(focus)
		far_plane = maxf(far_plane, focus_depth + 16.)
		if not is_equal_approx(camera.far, far_plane):
			camera.far = far_plane
		climate.camera_depth(focus_depth, camera.far)
	# Reuse the portrait light for diffuse reef and lava bounce. Keep
	# the source near shoulder height as the camera pitches overhead.
	var reef := climate.influence("fenn")
	var orchard := climate.influence("rook")
	var bounce := 2.12 * reef + 1.48 * orchard
	portrait_fill.visible = booted and (close > .1 or bounce > 0.)
	if portrait_fill.visible:
		var side := camera.global_basis.x
		var front := camera.global_basis.z
		var offset := front * 1.35 - side * .62 + Vector3.UP * 1.72
		var tint := Color("dfecff")
		if bounce > 0.:
			var reflected := Color("ffd4af") if orchard > 0. else Color("cef1fa")
			var level := 1.36 if orchard > 0. else 1.83
			var weight := (reef + orchard) * (1. - close)
			var source := Vector3(front.x, 0., front.z).normalized() * 1.12
			offset = offset.lerp(source + side * .68 + Vector3.UP * level, weight)
			tint = tint.lerp(reflected, weight)
		portrait_fill.light_color = tint
		portrait_fill.position = center + offset
		BridgeLights.expose_portrait(portrait_fill, close, bounce)
	if OS.has_feature("android") and booted and get_viewport().disable_3d:
		get_viewport().disable_3d = false
		# A first shader compile may outlast the request timeout. Let this
		# frame finish before sending the next command or movement update.
		arrival.reveal()
		RenderingServer.frame_post_draw.connect(link.set_process.bind(true), CONNECT_ONE_SHOT)
