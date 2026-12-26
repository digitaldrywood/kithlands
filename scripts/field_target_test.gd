extends SceneTree
## Run with STUDIO_OUT and a display to save the ten-family target plate.
const HUD := preload("res://field_hud.gd")
const FOCUS := preload("res://battle_focus.gd")
const ART := preload("res://quarry_portrait.gd")
var hud := HUD.new()
var names := {}
var count := 0
var targets: Array[Dictionary] = []


func _initialize() -> void:
	assert(FOCUS.auto_label({}, 0.) == "")
	assert(FOCUS.auto_label({"auto_action":"heal", "auto_in":1.25}, .5) == "Auto heal 0.8s")
	assert(FOCUS.auto_label({"auto_action":"strike"}, 0.) == "Auto strike ready")
	assert(FOCUS.auto_label({"auto_action":"shot", "auto_in":.2}, .3) == "Auto shot ready")
	var selected := {"target": "bat", "focus": {"kill_xp": 6, "rested_xp": 4}}
	var bat := {"id": "bat", "level": 1}
	assert(ART.training_hint(selected, bat) == "6 XP + 4 rested")
	assert(ART.training_hint(selected, {"id": "other", "level": 1}) == "")
	selected.focus.erase("rested_xp")
	assert(ART.training_hint(selected, bat) == "6 XP")
	selected.combat = true
	assert(ART.training_hint(selected, bat) == "")
	var mixed := {"level": 14, "leader": 0, "party": [{"level": 14}, {"level": 10}]}
	assert(ART.target_color(mixed, 8) == Color("a6afb6"))
	mixed.leader = 1
	assert(ART.target_color(mixed, 8) == Color("ffe165"))
	assert(ART.target_color({"level": 14}, 8) == Color("a6afb6"))
	call_deferred("run")


func field(id: String) -> Dictionary:
	var path := ProjectSettings.globalize_path("res://../shared/field_%s.json" % id)
	return JSON.parse_string(FileAccess.get_file_as_string(path))


func record(model: String, title: String) -> void:
	assert(model in ART.FAMILIES, model)
	if title.length() > str(names.get(model, "")).length():
		names[model] = title
	count += 1


func run() -> void:
	for source in ["combat", "wilderness", "sunwash", "ninth_lock", "reckoning"]:
		var foes: Dictionary = field(source).foes
		for kind in foes:
			record(foes[kind].get("model", kind), foes[kind].name)
	var keeper: Dictionary = field("crossing").tale.keeper
	record(keeper.model, keeper.name)
	for story in field("origins").stories:
		if story.has("habitat"):
			record(story.habitat.model, field("chronicles")[story.id].guard)
	assert(names.size() == ART.FAMILIES.size())
	var hunts: Dictionary = field("hunts").homelands
	assert(ART.HOMELAND_ATLAS.get_size() == Vector2(384, 96 * hunts.size()))
	var slots := {}
	for story in field("origins").stories:
		var target: Dictionary = hunts[story.id].duplicate()
		target.id = "rare_" + story.id
		if story.has("habitat"):
			target.model = story.habitat.model
		for step in [1, 3, 7]:
			var patrol := {"id": "origin_%s_%d" % [story.id, step]}
			assert(ART.homeland_slot(patrol, story.id) == -1)
			slots[ART.homeland_slot(patrol)] = true
		slots[ART.homeland_slot(target)] = true
		if OS.get_environment("STUDIO_TARGETS") == "hunts":
			targets.append(target)
	assert(not slots.has(-1) and slots.size() == 4 * hunts.size())
	var stage := SubViewport.new()
	stage.size = Vector2i(832, 640)
	root.add_child(stage)
	stage.add_child(hud)
	hud.set_process(false)
	_phone_targets()
	hud.reticle._marked = "scribe"
	for scale_ui: float in [.65, 1., 1.25]:
		var origin := Vector2(420, 260)
		hud.reticle._marker = Rect2(origin, Vector2(134, 58) * scale_ui)
		var bar := origin + Vector2(99, 26) * scale_ui
		assert(hud.reticle.hits_marker(bar, "scribe"))
		assert(hud.reticle.hits_marker(origin + Vector2(24, 27) * scale_ui, "scribe"))
		assert(not hud.reticle.hits_marker(bar, "captain"))
		assert(not hud.reticle.hits_marker(origin + Vector2(103, 53) * scale_ui, "scribe"))
		hud.sheet.hide()
		assert(not hud.reticle.hits_marker(bar, "scribe"))
		hud.sheet.show()
	var selections := []
	hud.select_caster.connect(func(id): selections.append(id))
	hud.info = {"incoming": {"id": "scribe", "remaining": 1.2}}
	hud.caster_button.button_down.emit()
	hud.info.incoming.id = "steward"
	hud.caster_button.pressed.emit()
	assert(selections.is_empty())
	hud.caster_button.button_down.emit()
	hud.age = 1.2
	hud.caster_button.pressed.emit()
	assert(selections.is_empty())
	hud.age = 0.
	hud.caster_button.button_down.emit()
	hud.caster_button.pressed.emit()
	assert(selections == ["steward"])
	hud.info = {"secondary_cast": {"id": "jelly", "remaining": 1.5}}
	assert(FOCUS.incoming_cast(hud).is_empty())
	hud.caster_button.button_down.emit()
	hud.caster_button.pressed.emit()
	assert(selections == ["steward", "jelly"])
	hud.caster_button.button_down.emit()
	hud.info.incoming = {"id": "wolf", "remaining": .7}
	hud.caster_button.pressed.emit()
	assert(selections.size() == 2)
	hud.info.erase("incoming")
	hud.age = 1.5
	assert(FOCUS.selectable_cast(hud).is_empty())
	hud.age = 0.
	hud.info = {}
	# Only the target plaque is under test. World reticles need 3D actors.
	for child in hud.get_children():
		if child.get_script() == preload("res://field_reticle.gd"):
			child.free()
	for child in hud.sheet.get_children():
		if child is CanvasItem:
			child.hide()
	hud.sheet.draw.disconnect(hud._paint)
	hud.sheet.draw.connect(plate)
	hud.sheet.size = stage.size
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	hud.sheet.queue_redraw()
	await process_frame
	if DisplayServer.get_name() != "headless":
		await RenderingServer.frame_post_draw
		var out := OS.get_environment("STUDIO_OUT")
		if out:
			var err := stage.get_texture().get_image().save_png(out.path_join("plate.png"))
			assert(err == OK)
	print("Matched %d enemy records to %d target families" % [count, names.size()])
	quit()


func _phone_targets() -> void:
	hud.touch = true
	hud.info = {"combat": true, "party": [], "leader": 0}
	hud.march.position = Vector2(18, 298)
	hud.march.size = Vector2(113, 44)
	hud.power_button.hide()
	for width in [360., 390., 430., 540.]:
		hud.touch_width = width
		hud.sheet.size = Vector2(672, 1454)
		var unit: float = width / hud.sheet.size.x
		hud.foe = {"name": "Iron Steward", "cast": "Rockfall"}
		FOCUS.layout(hud, 310, 298)
		var card := hud.pursue.get_rect().merge(hud.target.get_rect())
		assert(card.position.y >= hud.march.get_rect().end.y + 8)
		assert(card.position.x >= 16 and card.end.x <= hud.sheet.size.x - 16)
		assert(not hud.pursue.get_rect().intersects(hud.target.get_rect()))
		assert(hud.target.size.x * unit >= 44. and hud.target.size.y * unit >= 44.)
		assert(FOCUS._phone_scale(hud) * 14. * unit >= 13.)
		assert(FOCUS.below_target(hud) >= card.end.y + 32. * FOCUS._phone_scale(hud))
		hud.foe = {}
		FOCUS.layout(hud, 310, 298)
		assert(not hud.pursue.visible and hud.target.size.y * unit >= 44.)
	hud.touch = false
	hud.info = {}


func plate() -> void:
	for i in (ART.FAMILIES.size() if targets.is_empty() else targets.size()):
		var model: String = ART.FAMILIES[i]
		hud.foe = {
			"kind": model, "name": names[model], "level": 12, "phase": 1 + i % 2,
			"hp": 654, "max_hp": 1200, "status": "Attacking", "cast": ""
		}
		hud.info = {"party": [], "focus": {"distance": 2., "reach": 3., "clear": true, "closing": false}}
		if not targets.is_empty():
			var target := targets[i]
			hud.foe.merge({"id": target.id, "kind": target.kind, "model": target.get("model", target.kind), "name": target.name, "level": target.level}, true)
		if i % 3 == 0:
			hud.info.focus.shot_reach = 5.75
		if i in [2, 3]:
			hud.foe.assist_count = i - 1
		if i in [0, 1]:
			hud.info.level = 15
			hud.info.leader_gray = 9
			hud.info.party_gray = 4
			hud.foe.level = 4 if i == 0 else 8
		hud.info.focus.elite = i % 2 == 0
		if i > 5:
			hud.info.focus.distance = 19.8
			hud.info.focus.closing = i > 7
			hud.info.focus.clear = i != 6
		hud.touch = i % 2 == 1
		FOCUS.layout(hud, 36 + (i % 2) * 416, 26 + floori(i / 2.) * 126)
		assert(not hud.target.get_rect().intersects(hud.pursue.get_rect()))
		FOCUS.draw(hud)
