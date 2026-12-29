extends Node3D
## Interpolate the authoritative pose. No movement, hits or casts are decided here.
signal hoofbeat(pair: bool)
signal melee_contact(edge: Vector3)
signal spell_release(point: Vector3, tint: Color)
signal mend_release(point: Vector3, tint: Color)

const Cargo := preload("res://errand_cargo.gd")
var cargo: Cargo
var _parcel := ""
var _quiet_cargo := false
var signature: MeshInstance3D
var weave: RefCounted

const HIDE_KIT := preload("res://field_hide.gd")
const DEFAULT_CUES := {"slime": "acid", "wolf": "howl", "reef_mantis": "surge", "kiln_newt": "vent", "bat": "dive"}
const WARNING_PATTERNS := {
	"acid": 1, "howl": 2, "surge": 3, "undertow": 3, "flood": 3,
	"vent": 4, "vent_pulse": 4, "rockfall": 5, "dive": 6,
	"choir": 7, "forge": 8, "keel": 9,
	"briar": 10, "briar_fire": 11, "briar_frost": 12, "briar_swarm": 13,
	"toll": 14, "toll_shards": 15, "toll_final": 16, "hoist": 17,
	"bolt": 18, "scatter": 19, "rigging_echo": 20,
}
const NATIVE_FAUNA := HIDE_KIT.NATIVE_FAUNA
const LANDING := preload("res://field_landing.gd")
const FIN_CONTACTS := [
	Vector3(.050, -.353, .170), Vector3(.042, -.362, .171), Vector3(.201, .061, -.033),
]
const HEIGHTS = {
	"reef_mantis": 1.49,
	"kiln_newt": 1.28,
	"lockjaw": 1.55,
	"tollkeeper": 2.16,
	"archivist": 3.36,
	"wolf": 1.63,
	"bat": 1.91,
	"boss": 2.65,
	"slime": 1.13,
	"goblin": 1.94
}
var rig: Node3D
var _enemy_scene: PackedScene
var mount
var _flight_up := Vector3.UP
var _mount_model := ""
var _seat_velocity := 0.
var _seat_sampled := false
var _takeoff: Array[Transform3D] = []
var _launch := Transform3D.IDENTITY
var _mount_time := 0.
var _launch_cloth := 0.
var _departing_weight := 0.
var _departing_hem := 1.
var _fade_duration := .24
var _departure := Transform3D.IDENTITY
var _seat_pose: Array[Transform3D] = []
const STEP_WIDTH := .53
var _step_mount
var _drop_time := 0.
var _drop_duration := 0.
var _seat_height := 0.
var body: Node3D
var kind: String
var actor_id: String
var _warning_title := ""
var _warning_remaining := 0.
var _warning_tick := -1
var _ring_duration := 0.
var _ring_remaining := 0.
var hostile: bool
var reduced_windup := false
var ground: RefCounted
var facade_stowed := false
const PATCH_HEIGHT := .038
const RING_HEIGHT := .07
var shadow := MeshInstance3D.new()
var _shadow_lift := 0.
var _footprint_grade := Vector4.ZERO
var _landing := LANDING.new()
var goal: Vector3
const LUNGE_PEAK := .69
const THROW_PEAK := .48
var throwing := false
const ENEMY_ATTACK_RATE := 2.7
const WOLF_TURN_RATE := 7.2
const LUNGE_TURN_RATE := {
	"wolf": WOLF_TURN_RATE, "lockjaw": 6.8, "tollkeeper": 6.4,
	"bat": 11., "boss": 7.5, "archivist": 6.8, "goblin": 10.,
	"slime": 7., "reef_mantis": 8.6, "kiln_newt": 7.4,
}
const PATROL_TURN_RATE := {
	"bat": 10., "boss": 6.5, "archivist": 5.5, "wolf": WOLF_TURN_RATE,
	"reef_mantis": 7.8, "kiln_newt": 6.4, "goblin": 9., "slime": 6.,
	"lockjaw": 4.6, "tollkeeper": 4.2
}
const STRIKE_TURN_RATE := 11.5
const BOW_TURN_RATE := 16.5
const THROW_TURN_RATE := 18.
var _strike_aim := Vector3.INF
var spell_recipient: Node3D
var _mend_targets: Array[Node3D] = []
var melee_recipient: Node3D
var _strike_pitch := 0.
var _strike_alignment := Quaternion.IDENTITY
var _strike_delay := 0.
var _melee_lunge := false
var attack := 0.0
var recoil := 0.0
var phase := 0.0
var down := false
var loot_id := ""
var loot_lift := 0.
var boating := false
var motion := 0.0
var badge := preload("res://field_sign.gd").Caption.new()
var ring := MeshInstance3D.new()
var rim := ShaderMaterial.new()
var aim: Vector3
var facing_target := false
var anchor_height := 2.36
var gathering := false
var mounting: bool:
	get:
		return not _takeoff.is_empty()
var jumping: bool:
	get:
		return bones != null and bones.leap != null
var bones
var attire: Node3D
var _cast_light: OmniLight3D
var warning: MeshInstance3D
var _pulse_preview: MeshInstance3D
var _surge: MeshInstance3D
var _livery := ""
var kiln_shell: MeshInstance3D
var _marked := false
var _identity := ""
var _homeland_foe := false
var _battle_stage := 1
var _river_crown: Array[MeshInstance3D] = []
var _pending_heading := Vector3.ZERO
var _conversation_side := 0.
var manual_heading := Vector3.ZERO
var _manual_segment := false
var _steerable_target := false
var _stride := preload("res://field_stride.gd").new()
var _creature: RefCounted
var _machine: RefCounted
var _observed := false
var _falling := false
var _deferred_pose := false
var _patrol := false
var _channel := ""
var _work_origin := Vector3.ZERO
var _work_menu: CanvasLayer
var _charge := false
var _wind := 0.
var _rest_scale := Vector3.ONE
var _loss := 0.
var _previous_goal := Vector3.ZERO
var _escaping := false
var _drape
var social := preload("res://field_emotes.gd").new()


static func facade_stow(point: Vector3, hall, shop) -> bool:
	for building in [hall, shop]:
		if not is_instance_valid(building) or not building.is_inside_tree():
			continue
		var local: Vector3 = building.to_local(point)
		var x := absf(local.x)
		var side := absf(x - 4.2) <= 1.25 and absf(local.z) <= 4.45
		var panel := absf(absf(local.z) - 3.75) <= 1.25 and x <= 4.9
		if side or (panel and (local.z < 0. or x >= 1.29)):
			return true
	return false


static func model(info: Dictionary) -> String:
	if info.has("kind"):
		return info.get("model", info.kind)
	var id: String = info.hero_id
	return "hero" if id == "alden" else id


func spawn(info: Dictionary, enemy: bool, contracted := false) -> void:
	hostile = enemy
	kind = model(info)
	actor_id = info.id
	_homeland_foe = not contracted and HIDE_KIT.homeland(actor_id)
	anchor_height = HEIGHTS.get(kind, 2.36)
	var path := "res://assets/%s.glb" % kind
	if (
		kind in ["lockjaw", "tollkeeper"]
		and FileAccess.file_exists("res://homelands/%s.scn" % kind)
	):
		path = "res://homelands/%s.scn" % kind
	var template: PackedScene = load(path)
	if enemy:
		_enemy_scene = template
	rig = template.instantiate()
	if enemy and (actor_id.begins_with("reedway_fish_") or actor_id in ["basin_weirjaw", "basin_belly", "basin_reaver", "basin_sifter"]):
		preload("res://mudfish.gd").fit(rig, actor_id)
	add_child(rig)
	rig.scale = Vector3.ONE * {"brin": 0.84, "sol": 1.09, "fenn": 0.89, "oren": 1.03}.get(kind, 1.0)
	if kind == "sol":
		rig.scale = Vector3(1.48, 1.21, 1.39)
		anchor_height = 2.79
	if kind == "oren":
		anchor_height = 2.67
	if kind == "brin":
		rig.scale.x = 1.2
		rig.scale.z = 1.15
	if hostile:
		if actor_id == "basin_weirjaw":
			rig.scale *= 2.22
			anchor_height *= 2.22
		elif actor_id in ["basin_belly", "basin_reaver", "basin_sifter"]:
			rig.scale *= 1.48
			anchor_height *= 1.48
		elif actor_id == "ember_sow":
			rig.scale *= 1.52
		elif actor_id == "hollow_treasurer":
			rig.scale *= 1.42
		elif actor_id == "brass_dissenter":
			rig.scale *= 1.52
		elif actor_id == "iron_grazer":
			rig.scale *= 1.49
		elif actor_id == "breath_broker":
			rig.scale *= 1.3
		elif actor_id == "kite_eater":
			rig.scale *= 1.58
		elif actor_id == "velvet_queen":
			rig.scale *= 1.36
		elif kind in NATIVE_FAUNA:
			var form: String = info.get("variant", "hunter")
			rig.scale *= {"hatchling": .84, "guardian": 1.47}.get(form, 1.08)
			var crest := rig.find_child("Crown", true, false) as Node3D
			if form == "hatchling":
				HIDE_KIT.hatchling(rig, kind)
			crest.visible = form != "hatchling"
			crest.scale = Vector3.ONE if form == "guardian" else Vector3(1., .47, .53)
		elif info.get("variant") == "guardian":
			rig.scale *= {"wolf": 1.66, "slime": 1.68, "bat": 1.33, "goblin": 1.34}.get(kind, 1.0)
		elif info.has("model"):
			var model_scale := 1.2 if kind == "lockjaw" else 1.52
			rig.scale *= model_scale
			anchor_height *= model_scale
		_coat(info.get("livery", ""), info.kind, info.get("variant") == "regional")
		_show_phase(info.get("phase", 1))
	else:
		bones = preload("res://field_skeleton.gd").new()
		rig.add_child(bones)
		bones.setup(rig, kind)
		attire = preload("res://field_attire.gd").new()
		rig.add_child(attire)
		attire.setup(rig)
		bones.volley = attire.relics.volley
		var head := rig.find_child("Cowl", true, false) as MeshInstance3D
		var source := head.mesh
		preload("res://lineage_style.gd").new().sculpt(rig, kind, info.get("appearance", ""))
		bones.fit_neck(head, source)
		_drape = preload("res://field_drape.gd").new()
		_drape.bind(rig, kind, attire._paint)
		preload("res://field_finish.gd").apply_tone(rig, kind, info.get("appearance", ""))
		set_headwear(info.get("headwear", ""))
	_rest_scale = rig.scale
	body = rig.find_child("Flitter" if kind == "bat" else "Beast", true, false)
	if enemy:
		if kind == "wolf" and _rest_scale.z > 1.:
			body.position.z -= 1.26 - 1.23 / _rest_scale.z
		_creature = preload("res://field_creature_motion.gd").new()
		_creature.bind(body)
		# Large guardians and taller variants may project beyond our margin.
		_patrol = _rest_scale.y < 1.2 and kind in [
			"bat", "slime", "goblin", "wolf", "reef_mantis", "kiln_newt"
		]
	phase = float(hash(actor_id) % 777)
	goal = _position(info)
	position = goal
	_stride.reset(position)
	rotation.y = -PI / 2 if enemy else PI / 2
	add_child(shadow)
	shadow.mesh = PlaneMesh.new()
	shadow.position.y = PATCH_HEIGHT
	shadow.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	var dark := ShaderMaterial.new()
	if not enemy:
		shadow.mesh.size = Vector2(2.1, 2.6)
		dark.shader = preload("res://sole.gdshader")
		dark.set_shader_parameter(&"lift", 0.)
	else:
		var span := Vector2(2.2, 3.36 if kind == "kiln_newt" else 2.18)
		shadow.mesh.size = preload("res://creature_contact.gd").SPAN.get(kind, span) * _rest_scale.y
		dark.shader = preload("res://predator_contact.gdshader")
		dark.set_shader_parameter(&"size_factor", _rest_scale.y)
	shadow.material_override = dark
	add_child(ring)
	var disk := PlaneMesh.new()
	disk.size = Vector2.ONE * (1.94 if enemy else 1.26)
	ring.mesh = disk
	ring.position.y = RING_HEIGHT
	ring.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	rim.shader = preload("res://selection.gdshader")
	rim.set_shader_parameter("hostile", enemy)
	ring.material_override = rim
	add_child(badge)
	badge.pixel_size = 0.006
	badge.font_size = 33
	badge.outline_size = 12 if enemy else 8
	if enemy:
		badge.outline_modulate = Color("100b13")
	badge.billboard = BaseMaterial3D.BILLBOARD_ENABLED
	badge.no_depth_test = true
	if not enemy:
		badge.position.y = anchor_height
	if ground:
		_field_detail()
	preload("res://field_finish.gd").bind_expressions(rig)


# The inspection and creation stages have no terrain and keep full detail.
# Let the renderer use the imported LODs against projected screen size, so
# zooming in restores the fine meshes and animation never loses a joint.
func _field_detail() -> void:
	var mobile := OS.has_feature("web") or OS.has_feature("mobile")
	for piece: MeshInstance3D in rig.find_children("*", "MeshInstance3D", true, false):
		if piece.layers == 0:
			continue
		piece.set_layer_mask_value(preload("res://bridge_lights.gd").ACTOR_LAYER, true)
		piece.lod_bias = .78 if mobile else .56
		if (
			piece.name
			in [
				&"Expression",
				&"Wisps",
				&"BeltCharm",
				&"GuildSign",
				&"FittedCharm",
				&"FittedRing1",
				&"FittedRing2",
				&"FittedNeck"
			]
		):
			# Small ornaments lie entirely within the body's cast shadow.
			piece.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF


func set_headwear(style: String) -> void:
	preload("res://headwear.gd").new().wear(rig, kind, style)


func _coat(livery: String, identity := "", regional := false) -> void:
	_marked = false
	_livery = livery
	_identity = identity
	_battle_stage = 1
	_river_crown.clear()
	if actor_id == "ember_sow":
		preload("res://ember_sow.gd").fit(rig)
		anchor_height = 1.86 * rig.scale.y
		return
	if actor_id == "hollow_treasurer":
		if not _machine:
			_machine = preload("res://hollow_treasurer.gd").new()
			_machine.fit(rig)
		anchor_height = 2.4 * rig.scale.y
		return
	if actor_id == "brass_dissenter":
		if not _machine:
			_machine = preload("res://brass_dissenter.gd").new()
			_machine.fit(rig)
		anchor_height = 1.54 * rig.scale.y
		return
	if actor_id == "iron_grazer":
		if not _machine:
			_machine = preload("res://iron_grazer.gd").new()
			_machine.fit(rig)
		anchor_height = 1.72 * rig.scale.y
		return
	if actor_id == "breath_broker":
		if not _machine:
			_machine = preload("res://breath_broker.gd").new()
			_machine.fit(rig)
		anchor_height = 1.67 * rig.scale.y
		return
	if actor_id == "kite_eater":
		preload("res://kite_eater.gd").fit(rig)
		anchor_height = HEIGHTS[kind] * rig.scale.y
		return
	if actor_id == "velvet_queen":
		preload("res://velvet_queen.gd").fit(rig)
		anchor_height = HEIGHTS[kind] * rig.scale.y
		return
	var guardian := kind in ["lockjaw", "tollkeeper"]
	var style := HIDE_KIT.coat_identity(actor_id, identity, _homeland_foe)
	# Native crests are built into the articulated head. Avoid mounting
	# the legacy kind's attachments or tinting natural shell markings.
	if kind in NATIVE_FAUNA:
		HIDE_KIT.apply(rig, kind, "", actor_id if actor_id.begins_with("rare_") else "")
	else:
		HIDE_KIT.apply(rig, kind, "" if guardian else _livery, style)
	if actor_id == "silver_advocate":
		preload("res://silver_advocate.gd").fit(rig)
	elif kind == "goblin" and _creature:
		_creature.fit_crossbow()
	if kind == "slime":
		kiln_shell = rig.find_child("E*_Beast_Kiln", true, false) as MeshInstance3D
		var fronds := rig.find_child("Fronds", true, false) as Node3D
		if fronds:
			fronds.visible = not regional and not kiln_shell and not _homeland_foe
	if hostile:
		anchor_height = HEIGHTS[kind] * rig.scale.y
		if kiln_shell:
			anchor_height += .48 * rig.scale.y
		# Keep cast labels above added antlers, pipes and forge chimneys.
		var extra: float = (
			{
				"origin_alden_1": .06,
				"origin_alden_3": .4,
				"origin_alden_7": .59,
				"origin_mira_1": .08,
				"origin_mira_3": .49,
				"origin_brin_3": .12,
				"origin_brin_7": .24,
				"origin_kest_7": .18,
				"origin_vara_7": .04,
				"origin_oren_1": .56,
				"origin_oren_3": .44,
				"origin_sol_1": .27,
				"origin_sol_7": .08,
				"rare_alden": .23,
				"rare_brin": .21,
				"rare_mira": .43,
				"drowned": .32,
				"rare_oren": .64,
				"rare_sol": .44,
				"rare_kest": .22,
				"rare_vara": .38,
				"rare_fenn": .19,
				"rowan_boss": .64,
				"warden_hound": .25,
				"lock_biter": .07,
				"wake_singer": .47,
				"wake_forger": .15,
				"wake_lord": .43,
				"clinker_boss": .19,
				"cf_boss": 1.5,
				"cf_left": .83,
				"cf_right": .39,
				"cf_pat05": .21,
				"cf_pat11": .45,
				"cf_pat14": .36
			}
			. get(style, 0.)
		)
		anchor_height += extra * rig.scale.y
		var clearance: float = {
			"sun_lockjaw": .99,
			"relay_keeper": .86,
			"archivist": .77,
			"boss": 1.22,
			"brine_boss": .79,
			"rime_boss": .91,
			"rowan_boss": .46,
			"clinker_boss": .84,
			"wake_lord": 1.5,
			"wake_singer": 1.32,
			"warden_hound": .3,
		}.get(style, 0.)
		badge.position.y = anchor_height + clearance


# A boss can disengage and return to the first phase. Never infer the
# current phase from HP or keep an old mantle after the server resets it.
func _show_phase(stage: int) -> void:
	if stage == _battle_stage:
		return
	_battle_stage = stage
	_river_crown.clear()
	for piece in rig.find_children("*__Phase*", "MeshInstance3D", true, false):
		piece.visible = piece.get_meta("stage", 1) == stage
		if piece.visible and _identity in HIDE_KIT.RIVER_GUARDIANS:
			_river_crown.append(piece)


static func party_focus(member: Dictionary, enemies: Dictionary, fallback: Variant, party: Array = []) -> Variant:
	if member.get("role") == "Healer" and member.get("hp", 0) > 0:
		var center := Vector3.ZERO
		var count := 0
		for ally in party:
			if ally.id != member.id and ally.hp > 0 and ally.get("incoming_heal", 0) > 0:
				center += Vector3(ally.x, 0., ally.z)
				count += 1
		if count:
			return center / count
	var plan: Dictionary = member.get("tactic", {})
	var id: String = plan.get("cast_target", plan.get("order_target", ""))
	var recipient: Dictionary = enemies.get(id, {})
	if recipient.get("hp", 0) > 0:
		return Vector3(recipient.x, 0., recipient.z)
	return fallback


static func enemy_focus(info: Dictionary, party: Array) -> Variant:
	if info.get("cast", "") and info.has("aoe_x") and info.has("aoe_z"):
		return Vector3(info.aoe_x, 0., info.aoe_z)
	if info.get("status", "") in ["Pursuing", "Running"]:
		return null
	var victim: String = info.get("victim", "")
	if victim:
		for member in party:
			if member.id == victim and member.hp > 0:
				return Vector3(member.x, 0., member.z)
	return null


func strike_at(at: Vector3, recipient: Node3D = null, fixed_impact := false) -> void:
	_strike_aim = at
	_melee_lunge = not fixed_impact and LUNGE_TURN_RATE.has(kind)
	melee_recipient = recipient if _melee_lunge else null


func _finish_strike() -> void:
	_strike_pitch = 0.
	_strike_alignment = Quaternion.IDENTITY
	_strike_delay = 0.
	if throwing:
		throwing = false
		_creature.drop_stone()
		if attack > THROW_PEAK:
			spell_release.emit(Vector3.INF, Color.WHITE)
	spell_recipient = null
	melee_recipient = null
	if _strike_aim.is_finite():
		_strike_aim = Vector3.INF
		melee_contact.emit(Vector3.INF)


func update(
	info: Dictionary, selected: bool, dist: float, focus: Variant,
	direct := false, rescue_focus: Variant = null
) -> void:
	var controlled := selected and not hostile
	_steerable_target = controlled and rescue_focus == null
	if controlled and rescue_focus != null:
		focus = rescue_focus
	_stride.sample()
	_previous_goal = goal
	goal = _position(info)
	if not selected or focus != null or info.hp <= 0:
		_manual_segment = false
	elif goal != _previous_goal:
		_manual_segment = direct
	var was_down := down
	down = info.hp <= 0
	if hostile:
		var next: String = info.get("loot_id", "") if down else ""
		if loot_id != next and loot_id != "":
			HIDE_KIT.mark(rig, false)
		loot_id = next
		if not down:
			loot_lift = 0.
		elif not was_down and _deferred_pose and not _machine:
			_creature.advance(self, Vector3.ZERO, 0., 0., 0.)
			_deferred_pose = false
	if not visible or goal.distance_to(position) > 4.8 or (hostile and was_down != down):
		position = goal
		_stride.reset(goal)
		_pending_heading = Vector3.ZERO
		motion = 0.
	if hostile and down:
		_finish_strike()
		if _marked:
			HIDE_KIT.mark(rig, false)
			_marked = false
		if not was_down:
			if ground:
				_slope()
			_falling = _observed and visible and dist < 23
		# A distant or reloaded drop uses a pouch. Never replay a stale
		# collapse when the camera returns after leaving the area.
		_falling = _falling and dist < 23
		visible = _falling
		badge.hide()
		ring.hide()
		if warning:
			warning.hide()
		if _cast_light:
			_cast_light.hide()
		return
	visible = dist < 23 or (hostile and selected)
	if hostile:
		if was_down:
			_creature.revive(rig, _rest_scale)
			_falling = false
			recoil = 0.
			attack = 0.
		_observed = true
		_creature.stun_left = info.get("stun_left", 0.)
		if actor_id == "hollow_treasurer":
			_machine.recount = info.get("variant") == "recount"
		elif actor_id == "iron_grazer":
			_machine.belly = info.get("variant") == "belly"
		elif actor_id == "breath_broker":
			_machine.gills = info.get("variant") == "gills"
		if kind == "bat":
			if actor_id == "kite_eater" and info.get("variant") == "grounded":
				_creature.stun_left = .76
			_creature.prepare_dive(info, reduced_windup)
		elif kind == "wolf":
			_creature.prepare_rush(info, reduced_windup)
		elif kind in NATIVE_FAUNA or kind in ["goblin", "slime"]:
			_creature.prepare_spell(kind, info, reduced_windup)
		if _livery != info.get("livery", "") or _identity != info.kind:
			_coat(info.get("livery", ""), info.kind, info.get("variant") == "regional")
			if ground:
				_field_detail()
		_show_phase(info.get("phase", 1))
		if _marked != (selected and visible):
			_marked = selected and visible
			HIDE_KIT.mark(rig, _marked)
		telegraph(info)
	if not visible:
		return
	facing_target = focus != null
	if facing_target:
		aim = focus
	ring.visible = selected
	if hostile:
		badge.visible = selected or dist < 7.8 or not info.cast.is_empty()
		badge.modulate = Color("ffce89") if selected else Color("ffb39b")
		if info.cast.is_empty():
			_warning_tick = -1
			badge.pixel_size = .006
			badge.text = "%s  ·  %d" % [info.name, info.level]
		else:
			var title := "%s\n%s  ·  " % [info.name, info.cast]
			if _warning_title != title:
				_warning_title = title
				_warning_tick = -1
			_warning_remaining = info.remaining
			update_warning(0.)
			badge.modulate = Color("ffcd85")
	else:
		# Timed effects already appear beside each party health bar.
		badge.visible = down
		badge.modulate = Color("80e5da")
		badge.text = "Reviving" if info.get("aid", {}).get("state") == "casting" else "Fallen"


func update_warning(age: float) -> bool:
	var left := _warning_remaining - age
	if left <= 0.:
		badge.hide()
		return false
	var tick := ceili(left * 10.)
	if tick != _warning_tick:
		_warning_tick = tick
		badge.text = _warning_title + preload("res://field_action_bar.gd").countdown(left) + "s"
	return true


# Use consecutive server positions, not rendered drift. An outward step is
# an attempt to evade. Only the server decides whether it prevented a hit.
func watch_hazards(enemies: Array) -> void:
	var start := Vector2(_previous_goal.x, _previous_goal.z)
	var finish := Vector2(goal.x, goal.z)
	var distance := start.distance_to(finish)
	if down or not visible or distance > 2.4:
		bones.evade(Vector3.ZERO)
		_escaping = false
		return
	if distance < .035 and not _escaping:
		return
	var inside := false
	for enemy in enemies:
		var radius: float = enemy.get("radius", 0.)
		if radius <= 0. or enemy.get("remaining", 0.) <= 0.:
			continue
		var center := Vector2(enemy.aoe_x, enemy.aoe_z)
		var before := start.distance_to(center)
		var after := finish.distance_to(center)
		inside = inside or after < radius
		if not _escaping and before <= radius and after - before > .034:
			bones.evade(Vector3(finish.x - start.x, 0., finish.y - start.y))
			_escaping = true
	_escaping = _escaping and inside


func _site_position(site: Dictionary) -> Vector3:
	if not site:
		return position
	if site.has("work_spot"):
		return site.work_spot
	return Vector3(site.x, position.y, site.z)


# A plate healer can take point and switch back to contact attacks.
# The server identifies each ranged action, even before the new pose starts.
func throwing_stone() -> MeshInstance3D:
	return _creature._stone if _creature and kind == "goblin" else null


func loose_bolt() -> void:
	if _creature and not down:
		_creature.loose_bolt()


func casts(event: String, projectile: String) -> bool:
	return attire.relics.caster or (attire.casting and (event == "mend" or projectile != ""))


func _can_emote(allow_travel := false) -> bool:
	return (
		bones and visible and not mount and _seat_pose.is_empty() and not down and _loss == 0.
		and not jumping and not gathering and not _charge and attack == 0. and recoil == 0.
		and not facing_target and not cargo and bones.job.weight == 0. and bones.job._tail == 0.
		and bones.support.weight == 0. and not bones.speaker.is_finite()
		and (allow_travel or (motion < .1 and Vector2(goal.x - position.x, goal.z - position.z).length_squared() < .0001))
	)


func emote(command: String) -> bool:
	return _can_emote() and social.start(command)


func cancel_emote() -> void:
	if social.posing():
		social.interrupt(self)


func jump(profile: Dictionary, reduced: bool) -> bool:
	if not bones or jumping or mounting or not _seat_pose.is_empty() or down or _loss > 0. or not visible:
		return false
	if gathering or _charge or (bones.job._mode != "study_loot" and (bones.job.weight > 0. or bones.job._tail > 0.)):
		return false
	if not profile.get("style") or profile.get("height", 0.) <= 0. or profile.get("duration", 0.) <= 0.:
		return false
	if bones.job._mode == "study_loot":
		bones.job._tail = 0.
	cancel_emote()
	bones.leap = preload("res://field_jump.gd").new(profile, reduced)
	if mount:
		bones.leap.saddle()
	else:
		var scale_y := _rest_scale.y * (.65 if attire._armor == "Cloth" else 1.)
		bones.leap.match_stride(0. if kind == "fenn" else scale_y)
	return true


func gesture(event: String, projectile := "", recipient: Node3D = null) -> void:
	if hostile and (kind in NATIVE_FAUNA or kind == "wolf") and _creature.releasing_cast():
		return
	if event == "technique":
		# Secondary combat labels arrive alongside the actual action.
		return
	if bones and event in ["mend", "guard"]:
		bones.support.start(event == "guard")
		if event == "mend" and bones.support.waiting() and recipient and recipient != self and not _mend_targets.has(recipient):
			_mend_targets.append(recipient)
	else:
		if bones:
			if attack == 1. and _strike_delay == 0. and (melee_recipient != null or spell_recipient != null):
				return
			if melee_recipient != null:
				melee_contact.emit(Vector3.INF)
			if spell_recipient != null:
				spell_release.emit(Vector3.INF, Color.WHITE)
			bones.volley.target = Vector3.INF
			bones.draw_turn = 0.
			bones.strike_turn = 0.
			bones.sun_cast = bones.career == "Oathkeeper" and projectile != ""
		_finish_strike()
		_melee_lunge = false
		throwing = hostile and not down and (
			(kind == "goblin" and projectile == "stone")
			or (kind == "archivist" and projectile == "tide")
		)
		attack = 1.


func channel(id: String, site: Dictionary, casting: bool) -> void:
	_charge = casting
	if id and id != _channel:
		_work_origin = goal
		bones.job.begin(_work_kind(site), _site_position(site))
	if site.has("haul_pose"):
		bones.job.haul_pose = site.haul_pose
	_channel = id
	gathering = not id.is_empty()


func _work_kind(site: Dictionary) -> String:
	if site.has("field_action"):
		return site.field_action
	if site.has("haul_pose"):
		return "haul"
	if site.get("kind") == "detour_work":
		return {"Wheat": "wheat", "Bushel": "grind", "Kettle": "bake"}.get(site.get("model", ""), "gather")
	var specimen: String = site.get("hollow", site.get("id", ""))
	match specimen:
		"mint":
			return "herbs"
		"redcap", "apiary", "apple":
			return specimen
	return site.get("kind", "gather")


# Use the same resting place as region.story_site. An explicit planting
# position replaces the generic offset behind the arrival point.
func study_position(site: Dictionary) -> Vector3:
	var focus := _site_position(site)
	if not site.has("work_spot") and site.prop not in ["npc", "trail", "gate"]:
		focus.z -= .66
	return focus


func pick_up(at: Vector3) -> void:
	if down or jumping or attack > 0. or gathering or _charge or mount or not _seat_pose.is_empty():
		return
	_work_origin = goal
	_work_menu = null
	bones.job.begin("study_loot", at, .82)


func study_object(site: Dictionary) -> void:
	_work_origin = goal
	_work_menu = null
	bones.job.begin("study_" + site.prop, study_position(site), 1.42)


func collect(site: Dictionary, panel: CanvasLayer = null, action := "") -> void:
	_work_menu = panel
	_work_origin = goal
	var kind := _work_kind(site)
	if kind == "plant":
		if action == "water":
			kind = "water"
		elif action == "check":
			kind = "gather"
		elif action.begins_with("harvest:"):
			kind = action.trim_prefix("harvest:")
			if kind not in ["apple", "pumpkin", "sunroot", "flax", "sage", "blossom"]:
				kind = "herbs"
	bones.job.finish(kind, _site_position(site), panel != null and panel.visible)


func handcraft(site: Dictionary, panel: CanvasLayer, trade := "") -> void:
	_work_origin = goal
	_work_menu = panel
	bones.job.handcraft(site.get("kind", "craft"), _site_position(site), trade, panel.visible)


func carry(parcel: String, quiet: bool) -> void:
	_quiet_cargo = quiet
	if _parcel == parcel:
		return
	_parcel = parcel
	if parcel.is_empty():
		cargo.queue_free()
		cargo = null
		return
	if not cargo:
		cargo = Cargo.new()
		rig.add_child(cargo)
		cargo.hide()
	cargo.build(parcel)


func _hang_cargo() -> void:
	var wrist: Transform3D = bones.get_bone_global_pose(bones._ids.WristR)
	var grip: Vector3 = wrist * attire.relics.hand.position
	var height := .38 if _parcel == "alden" else .29
	var sway := 0. if _quiet_cargo else .105 * motion * sin(bones.cargo_phase - .6)
	var turn := Basis(Vector3.UP, PI * .5) * Basis(Vector3.BACK, sway)
	cargo.transform = Transform3D(turn, grip - turn.y * height)


func _leave_saddle(steed: Node3D) -> void:
	_departing_weight = steed.presence
	_departing_hem = attire._hem.ride
	_fade_duration = steed.fade_duration(reduced_windup)
	_seat_pose.clear()
	_departure = rig.transform
	_drop_time = 0.
	var fall := maxf(0., _departure.origin.y)
	_seat_velocity = maxf(_seat_velocity, -fall / .18)
	var impact := sqrt(_seat_velocity ** 2 + 36. * fall)
	_drop_duration = maxf(.18, (_seat_velocity + impact) / 18.)
	for i in bones.get_bone_count():
		_seat_pose.append(bones.get_bone_pose(i))


func _finish_step() -> void:
	if _step_mount:
		_step_mount.hide()
		_step_mount.queue_free()
		_step_mount = null


func _step_down(dt: float) -> void:
	var t := _drop_time
	var unfold := smoothstep(.14, .55, t)
	var push := smoothstep(0., .22, t) * (1. - smoothstep(.23, .55, t))
	var across := smoothstep(.08, .45, t)
	var recover := smoothstep(.6, .94, t)
	var rest := Transform3D(Basis.from_scale(_rest_scale), Vector3.ZERO)
	rig.transform = _departure.interpolate_with(rest, unfold)
	rig.position.x -= STEP_WIDTH * across * (1. - recover)
	rig.position.y = _departure.origin.y * (1. - smoothstep(.31, .57, t)) + .14 * push
	rig.basis = Basis(Vector3.BACK, .16 * push) * rig.basis
	for i in _seat_pose.size():
		bones.set_bone_pose(i, _seat_pose[i].interpolate_with(bones.get_bone_pose(i), unfold))
	bones.step_down(t, across, recover, STEP_WIDTH / _rest_scale.x, dt)
	_step_mount.reveal(1. - smoothstep(.28, .59, t))
	_rider_shadow(1. - _step_mount.presence)
	if t >= .94:
		_finish_step()
		_seat_pose.clear()
		rig.transform = rest


func _land_rider(dt: float) -> void:
	if _step_mount:
		var height_before := rig.position.y
		_drop_time += dt * (1. + 2. * motion)
		_step_down(dt)
		if dt > 0.:
			_seat_velocity = clampf((rig.position.y - height_before) / dt, -6., 6.)
		return
	_drop_time += dt
	_rider_shadow(1. - _departing_weight * pow(maxf(0., 1. - _drop_time / _fade_duration), 2.))
	var cushion := .06
	var contact := _drop_duration + cushion
	var remaining := maxf(0., contact - _drop_time)
	var elapsed := _drop_time
	if remaining < 2. * cushion:
		elapsed = _drop_duration - remaining * remaining / (4. * cushion)
	var progress := elapsed / _drop_duration
	var unfold := smoothstep(0., minf(.26, _drop_duration), _drop_time)
	var rest := Transform3D(Basis.from_scale(_rest_scale), Vector3.ZERO)
	rig.transform = _departure.interpolate_with(rest, unfold)
	var height := _departure.origin.y * (1. + progress) + _seat_velocity * elapsed
	rig.position.y = height * (1. - progress)
	if unfold < 1.:
		for i in _seat_pose.size():
			bones.set_bone_pose(i, _seat_pose[i].interpolate_with(bones.get_bone_pose(i), unfold))
	if progress >= 1.:
		_seat_pose.clear()
		_rider_shadow(1.)
		rig.transform = rest


func _rise_to_saddle(dt: float) -> void:
	_mount_time += dt
	var t := minf(1., _mount_time / .5)
	var lift := smoothstep(0., .72, t)
	var tuck := smoothstep(.06, .8, t)
	rig.transform = _launch.interpolate_with(rig.transform, lift)
	rig.position.y += .14 * lift * (1. - smoothstep(.68, 1., t))
	for i in _takeoff.size():
		bones.set_bone_pose(i, _takeoff[i].interpolate_with(bones.get_bone_pose(i), tuck))
	if _launch_cloth > 0.:
		social.drape(self, _launch_cloth * (1. - lift))
		if lift >= 1.:
			_launch_cloth = 0.
	mount.reveal(smoothstep(0., .84, t), true)
	_rider_shadow(1. - mount.presence)
	if t >= 1.:
		_takeoff.clear()


func set_mount(model: String, animate: bool = false) -> void:
	if model == _mount_model:
		return
	_finish_step()
	var step := animate and _takeoff.is_empty() and not jumping and not reduced_windup and motion < .1
	if _launch_cloth > 0.:
		social.drape(self, 0.)
		_launch_cloth = 0.
	_takeoff.clear()
	_seat_pose.clear()
	if mount and model.is_empty() and _seat_sampled and visible:
		_leave_saddle(mount)
	_seat_sampled = false
	if jumping:
		bones.leap = null
		if not mount:
			rig.position.y = 0.
	if mount:
		if _seat_pose.is_empty():
			mount.hide()
			mount.queue_free()
		else:
			mount.hoofbeat.disconnect(hoofbeat.emit)
			if step:
				_step_mount = mount
			else:
				mount.release(reduced_windup)
		mount = null
		_mount_model = ""
		if _seat_pose.is_empty():
			rig.transform = Transform3D(Basis.from_scale(_rest_scale), Vector3.ZERO)
	if not model.is_empty():
		mount = preload("res://field_mount.gd").new()
		add_child(mount)
		mount.ground = ground
		if mount.setup(model):
			_mount_model = model
			mount.hoofbeat.connect(hoofbeat.emit)
			if animate and visible and not down:
				_launch = rig.transform
				_launch_cloth = maxf(social.cloth_weight, social.recovery_cloth)
				_mount_time = 0.
				for i in bones.get_bone_count():
					_takeoff.append(bones.get_bone_pose(i))
				mount.reveal(0.)
		else:
			mount.queue_free()
			mount = null
	bones.riding = mount != null
	bones.wide_saddle = _mount_model == "groveback"
	_seat_height = .19 - .82 * _rest_scale.y if kind == "fenn" else .115 - bones._hip * _rest_scale.y
	var tread: Vector3 = mount.TREADS.get(model, Vector3.ZERO) if mount else Vector3.ZERO
	bones.fit_stirrup(tread, _rest_scale, _seat_height, .09 if kind == "kest" else .108)
	if _seat_pose.is_empty():
		_rider_shadow(1. - mount.presence if mount else 1.)
	else:
		shadow.visible = true


func _rider_shadow(weight: float) -> void:
	shadow.visible = weight > 0.
	shadow.material_override.set_shader_parameter(&"presence", weight)


func _process(dt: float) -> void:
	if social.posing() and not _can_emote(true):
		cancel_emote()
	if not _seat_pose.is_empty() and not visible:
		_finish_step()
		_seat_pose.clear()
		_rider_shadow(1.)
		rig.transform = Transform3D(Basis.from_scale(_rest_scale), Vector3.ZERO)
	var previous_height := rig.position.y
	if jumping:
		rig.position.y = 0.
		if not visible or (down and bones.leap.flight <= 0.) or not bones.leap.advance(dt):
			bones.leap = null
	if not visible:
		_mend_targets.clear()
		_finish_strike()
		# Retire a pending impact if a scene transition hides its source.
		if bones and (attack > 0. or mend_release.has_connections()):
			attack = 0.
			melee_contact.emit(Vector3.INF)
			spell_release.emit(Vector3.INF, Color.WHITE)
			mend_release.emit(Vector3.INF, Color.WHITE)
		if hostile or _loss == float(down):
			return
	if hostile and down:
		var finished: bool = _machine.fall(self,dt) if _machine else _creature.fall(self, dt)
		if finished:
			_falling = false
			hide()
		return
	var origin := position
	position = _stride.advance(position, goal, dt)
	if ground and (position.x < -150. or hostile):
		position.y = _surface_height(position)
	var travel := position - origin
	travel.y = 0.
	var speed := travel.length() / maxf(dt, .001)
	var weight := 0. if boating else smoothstep(.045, .94 if hostile else 1.6, speed)
	motion = lerpf(motion, weight, 1. - exp(-dt * (17. if weight > motion else 11.)))
	var working := false
	var work_turn := false
	var direction := aim - position if facing_target else goal - origin
	var steering := manual_heading != Vector3.ZERO
	if not facing_target and (_manual_segment or steering):
		direction = manual_heading
	elif steering and _steerable_target and attack <= 0. and not _charge and not gathering:
		if not bones.support.mending() and not bones.support.waiting():
			direction = manual_heading
	manual_heading = Vector3.ZERO
	if not hostile:
		var covered := is_instance_valid(_work_menu) and _work_menu.visible
		# Arrival interpolation can lag behind a completed gather event.
		# Only actual departure from the server-side endpoint interrupts it.
		var moved := goal.distance_squared_to(_work_origin) > .04
		# Keep the confirmed action queued while interpolation closes the last
		# span. The work timer only runs once the displayed boots arrive.
		var arrived := not jumping and position.distance_squared_to(_work_origin) <= .0225
		var cancel := down or attack > 0. or moved
		var toward: Vector3 = bones.job.focus - position
		var bearing := Vector2(toward.z, toward.x)
		var align := arrived and not cancel and bearing.length_squared() > .0009
		var gap := absf(angle_difference(rotation.y, bearing.angle())) if align else 0.
		work_turn = bones.job.face(gathering, covered, align, gap, bones._pivot_step < 1.)
		working = bones.job.advance(dt, gathering, covered, cancel, arrived and not work_turn)
		working = working or work_turn
		if working and not cancel:
			direction = toward
		_wind = lerpf(_wind, float(_charge and not down), 1. - exp(-dt * 8.5))
		bones.charge = _wind
	# A short step can finish before the hips have turned. Keep the
	# last walking bearing through arrival, until the pivot catches up.
	if _strike_aim.is_finite():
		if is_instance_valid(melee_recipient) and melee_recipient.is_visible_in_tree():
			var offset := basis * to_local(melee_recipient.global_position)
			if offset.length_squared() <= 3.5 * 3.5:
				_strike_aim = position + offset
		direction = _strike_aim - position
	elif attack > 0. and is_instance_valid(melee_recipient):
		direction = melee_recipient.global_position - global_position
	elif attack > 0. and is_instance_valid(spell_recipient):
		direction = spell_recipient.global_position - global_position
	if not _mend_targets.is_empty():
		if down or not bones.support.waiting():
			_mend_targets.clear()
		elif attack <= 0. and not working:
			var toward := Vector3.ZERO
			for ally in _mend_targets:
				if is_instance_valid(ally) and ally.visible:
					toward += ally.global_position - global_position
			if toward.length_squared() > .0009:
				direction = toward
	direction.y = 0.
	var patrolling := hostile and attack <= 0. and not down and PATROL_TURN_RATE.has(kind)
	var continue_turn := patrolling and not facing_target
	var walking := not hostile and not down and not facing_target and not working
	var listening: bool = (
		walking and bones.speaker.is_finite() and not jumping and not steering
		and attack <= 0. and speed <= .06 and not _charge and not gathering
	)
	var offset := 0.
	var glance := 0.
	if not listening or not mount:
		_conversation_side = 0.
	if listening:
		direction = bones.speaker - global_position
		direction.y = 0.
		var turn := angle_difference(rotation.y, atan2(direction.x, direction.z))
		if mount:
			if _conversation_side == 0.:
				_conversation_side = -1. if turn > 0. else 1.
			offset = _conversation_side * .81 * (1. - smoothstep(1.7, 2.65, direction.length()))
			direction = direction.rotated(Vector3.UP, offset)
			turn = wrapf(turn + offset, -PI, PI)
		if direction.length_squared() < .09 or absf(turn) < (.045 if mount else .14):
			direction = Vector3.ZERO
	elif (walking or continue_turn) and direction.length_squared() <= .0009:
		direction = _pending_heading
	_pending_heading = Vector3.ZERO
	if not hostile:
		bones.career = attire._title
	var rate: float = ENEMY_ATTACK_RATE if hostile else 2.38 * bones.tempo()
	var attack_dt := dt
	var prior_yaw := rotation.y
	if direction.length_squared() > .0009 and not down:
		var facing := atan2(direction.x, direction.z)
		var target := lerp_angle(rotation.y, facing, 1.0 - exp(-dt * 17))
		if _strike_aim.is_finite():
			var remaining := maxf(attack - LUNGE_PEAK, .0001)
			var to_contact := remaining / ENEMY_ATTACK_RATE
			if LUNGE_TURN_RATE.has(kind):
				var limit: float = LUNGE_TURN_RATE[kind]
				var turn_time := absf(angle_difference(rotation.y, facing)) / limit
				if _melee_lunge:
					var delay := clampf(turn_time - to_contact, 0., minf(dt, PI / limit - _strike_delay))
					_strike_delay += delay
					attack_dt -= delay
				to_contact = maxf(to_contact, turn_time)
			rotation.y = lerp_angle(rotation.y, facing, minf(1., dt / to_contact))
		elif hostile and attack > 0. and not throwing and LUNGE_TURN_RATE.has(kind):
			var limit: float = LUNGE_TURN_RATE[kind]
			var release := 1. - smoothstep(.16, .46, attack) if _melee_lunge else 1.
			rotation.y = rotate_toward(rotation.y, target, dt * limit * release)
		elif throwing or (not hostile and attack > 0. and attire.relics.volley.active):
			if is_instance_valid(spell_recipient):
				var release: float = THROW_PEAK if throwing else 1. - bones.release_phase()
				var left := attack - release
				if throwing:
					var portion := minf(1., dt * rate / maxf(.0001, left))
					target = lerp_angle(rotation.y, facing, 1. - pow(1. - portion, 1.6))
				else:
					if attack == 1. and speed < .03 and not mount and not jumping:
						var arc := angle_difference(rotation.y, facing)
						if absf(arc) > .45:
							bones.draw_turn = arc
							bones.draw_start = rotation.y
					elif attack > .9 and absf(bones.draw_turn) > 2.8:
						var arc := angle_difference(rotation.y, facing)
						if arc * bones.draw_turn < 0. and absf(arc) > 2.8:
							bones.draw_turn = arc + angle_difference(bones.draw_start, rotation.y)
					var remaining := smoothstep(0., 1. - release, left)
					var next := smoothstep(0., 1. - release, left - dt * rate)
					target = lerp_angle(rotation.y, facing, 1. - next / maxf(.000001, remaining))
			var turn_rate := THROW_TURN_RATE if throwing else BOW_TURN_RATE
			rotation.y = rotate_toward(rotation.y, target, dt * turn_rate)
		elif not hostile and attack > 0. and (is_instance_valid(melee_recipient) or is_instance_valid(spell_recipient)):
			var plant_time: float = maxf(0., (attack - 1. + .7 * bones.release_phase()) / rate)
			var arc := angle_difference(rotation.y, facing)
			var turn_time := absf(arc) / STRIKE_TURN_RATE
			if attack == 1. and _strike_delay == 0. and not mount and not jumping and speed < .03 and turn_time >= .24:
				bones.begin_strike_turn(rotation.y, arc)
			if bones.strike_turn:
				bones.aim_strike_step(facing, maxf(plant_time, turn_time) + .14 * bones.release_phase() / rate)
			var delay := clampf(turn_time - plant_time, 0., minf(dt, .25 - _strike_delay))
			_strike_delay += delay
			attack_dt -= delay
			var portion := dt / maxf(.0001, maxf(plant_time, turn_time))
			rotation.y = lerp_angle(rotation.y, facing, minf(1., portion))
		elif patrolling:
			rotation.y = rotate_toward(rotation.y, target, dt * PATROL_TURN_RATE[kind])
		elif hostile:
			rotation.y = target
		elif working:
			rotation.y = rotate_toward(rotation.y, facing, dt * 7.25)
		elif attack > 0.:
			var release := 1. - smoothstep(.05, .95, bones._plant)
			rotation.y = rotate_toward(rotation.y, target, dt * STRIKE_TURN_RATE * release)
		elif jumping and speed <= .06 and (mount or kind != "fenn"):
			var flight: float = bones.leap.flight
			var airborne := smoothstep(0., .14, flight) * (1. - smoothstep(.83, 1., flight))
			var air_rate := 4. if mount else 8.
			rotation.y = rotate_toward(rotation.y, target, dt * air_rate * airborne)
		elif mount and speed <= .06 and mount.settling():
			glance = clampf(angle_difference(prior_yaw, facing), -.23, .23)
		elif listening or (mount and speed <= .06):
			rotation.y = rotate_toward(rotation.y, target, dt * 2.6)
		else:
			var rate_limit := 8. + 4. * motion
			if mount:
				rate_limit = mount.turn_rate(rate_limit)
			rotation.y = rotate_toward(rotation.y, target, dt * rate_limit)
		if (walking or continue_turn) and not listening and absf(angle_difference(rotation.y, facing)) >= .002:
			_pending_heading = direction
	if ground or _footprint_grade != Vector4.ZERO:
		_slope()
	phase += dt * (1.0 + 0.33 * motion)
	var previous := attack
	attack = move_toward(attack, 0, attack_dt * rate)
	# Accelerate into the action, ease back through recovery. Damage timing
	# and hit results are already settled by the server.
	recoil = move_toward(recoil, 0.0, dt * 3.9)
	var flinch := sin(PI * recoil) * recoil
	if hostile:
		var releasing := throwing and previous > THROW_PEAK and attack <= THROW_PEAK
		if releasing:
			attack = THROW_PEAK
		var peak := THROW_PEAK if throwing else LUNGE_PEAK
		var hit := smoothstep(0.0, peak, attack) * (1.0 - smoothstep(peak, 1.0, attack))
		var displacement := (basis.inverse() * travel) / _rest_scale
		_deferred_pose = _outside_view()
		if _machine:
			_machine.advance(displacement,dt,hit,flinch)
		else:
			_creature.advance(self, displacement, dt, hit, flinch, _deferred_pose, angle_difference(prior_yaw, rotation.y))
		if releasing:
			spell_recipient = null
			if kind == "archivist":
				spell_release.emit(_creature.lens_origin(), Color("47cbff"))
			else:
				spell_release.emit(_creature.drop_stone(), Color("ff8063"))
		if attack <= (0. if throwing else LUNGE_PEAK):
			_finish_strike()
		return
	var was_fallen := _loss > 0.
	var grounded: bool = _seat_pose.is_empty() and (not jumping or bones.leap.flight >= 1.)
	_loss = move_toward(_loss, float(down and grounded), dt * 1.65)
	var normal := Vector3.UP
	# The deck skin can sit above the landscape used for the actor pivot.
	# Always derive the height afresh, including on the first step off a span.
	var deck_height := float(ground.sample(position)) if ground else 0.
	ring.position.y = RING_HEIGHT + deck_height
	var deck := PATCH_HEIGHT + deck_height
	shadow.position = Vector3.UP * deck
	if _loss > 0.:
		# The shadow holds the sampled terrain in actor space. Lay the rig on
		# that plane without moving its authoritative position or selection.
		var tipped := smoothstep(.29, 1., _loss)
		shadow.position = Vector3.UP * deck + shadow.basis.x * (.64 * _rest_scale.y * tipped)
		normal = Vector3(-shadow.basis.x.y, 1., -shadow.basis.z.y).normalized()
		if _footprint_grade.w > 0. and kind != "fenn":
			var reach := basis.x * (.53 * _rest_scale.y * tipped)
			var center := position + reach
			var slope := _surface_axes(center, ground.grade(position))
			normal = Vector3(-slope.x.y, 1., -slope.z.y).normalized()
		var bank := Quaternion.IDENTITY.slerp(Quaternion(Vector3.UP, normal), smoothstep(.0, .5, _loss))
		var roll := Basis.from_euler(Vector3(.46 * sin(_loss * PI), 0., -1.56 * tipped))
		rig.basis = Basis(bank) * roll * Basis.from_scale(_rest_scale)
		if kind == "fenn":
			# The swimmer solves three points along the tail against terrain.
			rig.position.y = .31 * smoothstep(.57, 1., _loss)
	elif was_fallen:
		rig.basis = Basis.from_scale(_rest_scale)
		rig.position.y = 0.
	bones.fallen = smoothstep(.04, .87, _loss)
	# The shoulders start the rise before the legs straighten. An
	# interrupted fall has less time to load the supporting arm.
	var brace := smoothstep(.04, .45, _loss) * (1. - smoothstep(.6, 1., _loss))
	bones.push_up = move_toward(bones.push_up, 0. if down else brace, dt * 7.)
	bones.engaged = facing_target
	bones.steering = steering or listening or (work_turn and absf(angle_difference(prior_yaw, rotation.y)) > .001)
	if not listening:
		bones.speaker = Vector3.INF
	var contact: bool = bones.sample_swing(previous, attack)
	var hit: float = bones.effort(bones.swing_clock)
	bones.robed = attire._armor == "Cloth"
	bones.armored = attire._hem.articulated
	bones.delivering = cargo != null and not (working or mount or down or _loss > 0. or attack > 0. or _charge or bones.support.weight > 0.)
	if mount:
		mount.position.y = ground.saddle_deck(position) if ground else 0.
		var up := _mount_up(travel, dt)
		mount.basis = Basis(Quaternion(Vector3.UP, up))
		mount.glance = -.28 * offset if listening else glance
		mount.advance(dt, basis.inverse() * travel, bones.leap)
		bones.rider_balance = mount.rider_balance
		bones.saddle_lift = mount.rider_lift
		var seat_rotation: Quaternion = mount.seat.basis.orthonormalized().get_rotation_quaternion()
		var seat_angles := seat_rotation.get_euler()
		bones.saddle_pitch = seat_angles.x
		bones.saddle_roll = seat_angles.z
		var level := seat_rotation.inverse() * Quaternion(up, Vector3.UP) * seat_rotation
		bones.rider_level = Quaternion(Vector3.UP, ((level * Vector3.UP) / _rest_scale).normalized())
	if bones.volley.active and is_instance_valid(spell_recipient):
		bones.volley.target = spell_recipient.global_position + Vector3.UP * spell_recipient.anchor_height * .55
	elif attack == 0.:
		bones.volley.target = Vector3.INF
	bones.tank_shield = attire.relics.harness.tank_shield
	if social.posing() and (working or listening):
		cancel_emote()
	if _step_mount and (down or attack > 0. or _charge or bones.support.active() or working):
		_leave_saddle(_step_mount)
		_step_mount.release(reduced_windup)
		_step_mount = null
	bones.animate(dt, 0. if mount else motion, hit, working, attire.casting, attire.relics.hand.mesh != null)
	if social.posing():
		if steering or travel.length_squared() > .000001 or motion >= .1:
			social.leave_seat(self)
		if social.posing():
			social.advance(self, dt)
	social.recover(self, dt)
	if mount:
		rig.transform = mount.transform * mount.seat * Transform3D(Basis.from_scale(_rest_scale), Vector3.UP * _seat_height)
		mount.hold_reins(bones)
		if not _takeoff.is_empty():
			_rise_to_saddle(dt)
		if dt > 0.:
			_seat_velocity = clampf((rig.position.y - previous_height) / dt, -6., 6.) if _seat_sampled else 0.
			_seat_sampled = true
	elif not _seat_pose.is_empty():
		_land_rider(dt)
	elif jumping:
		rig.position.y = bones.leap.lift
		if ground and dt > 0. and bones.leap.flight > 0. and bones.leap.flight < 1.:
			var floor_y: float = bones.leap.flight_floor(position, travel / dt, dt, ground)
			rig.position.y += (floor_y - position.y) * bones.leap.clearance_weight()
	if was_fallen or _loss > 0.:
		# Gather the cloak around the spine as the shoulder rolls under it.
		var mantle: int = bones._ids.Mantle
		var width: Vector3 = bones.get_bone_rest(mantle).basis.get_scale()
		width.x *= 1. - .52 * smoothstep(.44, .94, _loss)
		bones.set_bone_pose_scale(mantle, width)
		var up := (global_basis * normal).normalized()
		var plane := Vector4(up.x, up.y, up.z, -up.dot(global_position + Vector3.UP * deck_height))
		var settled := maxf(social.recovery_cloth, smoothstep(.64, 1., _loss))
		_drape.settle(plane, settled, _footprint_grade, deck_height)
		attire._hem.settle(plane, settled, _footprint_grade, deck_height)
	_drape.advance(dt, motion, bones.running())
	attire.draft = _drape.hem
	attire._hem.ride = 1. if mount else 0.
	if not _takeoff.is_empty():
		attire._hem.ride = smoothstep(.06, .8, _mount_time / .5)
	elif _step_mount:
		attire._hem.ride = 1. - smoothstep(.14, .55, _drop_time)
	elif not _seat_pose.is_empty():
		attire._hem.ride = _departing_hem * (1. - smoothstep(0., minf(.26, _drop_duration), _drop_time))
	attire._hem.jump = bones.leap if jumping else null
	# Stow the longbow before its lower tip sweeps below the bank.
	var stow := .22 if attire.relics.volley.active else .34
	if kind == "fenn" and attire.relics.volley.active:
		# The swimmer plants a hand lower than the walking rigs on recovery.
		stow = .11
	var releasing_reins: bool = not _seat_pose.is_empty() and attack <= 0. and not _charge and bones.support.phase >= 1.
	var rising := social.recovery_cloth > (.24 if attack > 0. and bones.has_melee_pose() else 0.)
	var hands_free := (
		social.posing() or rising or working or listening or mount != null or releasing_reins
		or _loss > stow or facade_stowed
	)
	var free_palm: bool = (
		hands_free and not working and not mount and _seat_pose.is_empty()
		and not bones.delivering and not gathering and not _charge and not down
		and attack <= 0. and _loss == 0. and social.action != "cheer"
	)
	attire.relics.animate(dt, phase, motion, hit, hands_free, bones.flourish, free_palm, social.action == "wave")
	if cargo:
		cargo.visible = bones.delivering and _seat_pose.is_empty()
		if cargo.visible:
			attire.relics.hand.hide()
			_hang_cargo()
	if bones.salute_pitch > 0. and attire.relics.hand.mesh:
		attire.relics.hand.rotation.x += bones.salute_pitch
	if bones.has_melee_pose() and not bones.sun_cast and hit > 0.:
		var aim_point := Vector3.INF
		if is_instance_valid(melee_recipient) and "anchor_height" in melee_recipient:
			aim_point = bones.to_local(melee_recipient.global_position + Vector3.UP * melee_recipient.anchor_height * .57)
			_strike_pitch = bones.strike_pitch(aim_point)
		bones.pitch_shoulder(_strike_pitch * hit)
		if hit > .5 and attire.relics.hand.mesh:
			if aim_point.is_finite():
				var weapon: Transform3D = bones.get_bone_global_pose(bones._ids.WristR) * attire.relics.hand.transform
				_strike_alignment = bones.weapon_alignment(weapon, attire.relics.striking_edge(), aim_point)
			bones.align_shoulder(_strike_alignment, smoothstep(.5, 1., hit))
		_clear_strike()
	attire.relics.harness.align_grip(attire.relics.hand)
	var casting: bool = bones.swing_clock > 0. and (attire.relics.caster or bones.sun_cast)
	if casting or (bones.support.mending() and casts("mend", "")):
		if not weave:
			weave = preload("res://field_weave.gd").new()
		weave.follow(bones, attire.relics.hand)
		if bones.support.released:
			mend_release.emit(weave.origin, weave.tone)
		if contact:
			var release: Vector3 = weave.origin
			if bones.volley.active and bones.volley.target.is_finite():
				var target: Vector3 = bones.volley.target
				var shot_line := (target - global_position).slide(Vector3.UP)
				if (target - release).dot(shot_line) <= 0.:
					release = target
			spell_recipient = null
			spell_release.emit(release, weave.tone)
	elif weave:
		weave.clear()
	if contact and bones.has_melee_pose() and not bones.sun_cast:
		# The attachment node will not receive this frame's pose until
		# skeleton_updated. Read the wrist directly for the impact flash.
		var hand: MeshInstance3D = attire.relics.hand
		var wrist: Transform3D = bones.get_bone_global_pose(bones.find_bone("WristR"))
		var tip: Vector3 = hand.transform * attire.relics.striking_edge()
		melee_recipient = null
		melee_contact.emit(bones.to_global(wrist * tip))
	if _loss > 0.:
		_landing.prepare(self, normal)
		if kind == "fenn":
			# The wrist fin supports the swimmer briefly on the way up.
			var hand: Transform3D = bones.get_bone_global_pose(bones._ids.WristR)
			var support := minf(_landing.support(hand, FIN_CONTACTS), _landing.shoulder(self))
			support = minf(support, _landing.glove(self, hand))
			rig.position.y = maxf(rig.position.y, deck_height - support)
			# Follow the chest as the twisting tail folds behind it. The
			# contact patch stays on the sampled bank throughout recovery.
			var tail: Vector3 = bones.get_bone_global_pose(bones._ids.Tail).origin
			var neck: Vector3 = bones.get_bone_global_pose(bones._ids.Cowl).origin
			var chest: Vector3 = rig.transform * tail.lerp(neck, .4)
			var mark: Vector3 = shadow.basis.x * chest.x + shadow.basis.z * chest.z
			shadow.position = Vector3.UP * deck + mark * smoothstep(.18, .63, _loss)
		else:
			rig.position.y = _landing.height(self, deck_height)

	_project_contacts()


func _clear_strike() -> void:
	if not bones.footing.is_valid() or not attire.relics.hand.mesh or not attire.relics.hand.visible:
		return
	var wrist: Transform3D = bones.get_bone_global_pose(bones._ids.WristR)
	var tip: Vector3 = wrist * (attire.relics.hand.transform * attire.relics.striking_edge())
	var end: Vector3 = bones.to_global(tip)
	var gap: float = end.y - position.y - bones.footing.call(end)
	if gap < .045:
		var arm: Vector3 = tip - bones.get_bone_global_pose(bones._ids.GloveR).origin
		var axis := arm.cross(Vector3.UP)
		if axis.length() > .25:
			var lift := minf(.32, (.045 - gap) / (axis.length() * rig.scale.y))
			bones.align_shoulder(Quaternion(axis.normalized(), lift), 1.)


func _project_contacts() -> void:
	var mat := shadow.material_override as ShaderMaterial
	mat.set_shader_parameter(&"standing", 1. - bones.fallen)
	var lift: float = bones.leap.lift if jumping and not mount else 0.
	if not _seat_pose.is_empty() or not _takeoff.is_empty():
		lift = maxf(0., rig.position.y)
	if lift != _shadow_lift:
		_shadow_lift = lift
		mat.set_shader_parameter(&"lift", lift)
	if bones.fallen >= 1.:
		return
	# Work in the sloped plane's coordinates so pitch, bank and nonuniform
	# body scale also apply to the shadow. Never move the selection ring.
	var plane := shadow.transform.affine_inverse() * rig.transform
	if kind == "fenn":
		var tail: Transform3D = plane * bones.get_bone_global_pose(bones._ids.Tail)
		var fin: Transform3D = plane * bones.get_bone_global_pose(bones._ids.Fluke)
		for i in 2:
			var side := -1. if i == 0 else 1.
			var spur := tail * Vector3(.244 * side, -.681, -.224)
			var tip := fin * Vector3(.318 * side, .186, -.297)
			_patch(mat, i, spur, tip, .139)
		return
	for i in bones._legs.size():
		var leg: Dictionary = bones._legs[i]
		var foot: Transform3D = plane * bones.get_bone_global_pose(leg.foot)
		var heel := foot * Vector3(0., -.112, -.089 * leg.size)
		var toe := foot * Vector3(0., -.112, .198 * leg.size)
		_patch(mat, i, heel, toe, .104 * leg.size * foot.basis.x.length())


func _patch(mat: ShaderMaterial, i: int, heel: Vector3, toe: Vector3, width: float) -> void:
	# The plane is raised for depth clearance, not part of the animation.
	mat.set_shader_parameter(
		&"heel_l" if i == 0 else &"heel_r", Vector4(heel.x, heel.z, heel.y + PATCH_HEIGHT, width)
	)
	mat.set_shader_parameter(
		&"toe_l" if i == 0 else &"toe_r", Vector4(toe.x, toe.z, toe.y + PATCH_HEIGHT, width)
	)


# The 23 m visibility flag also controls hits and selection. Leave it alone.
# Only ordinary patrols qualify. Keep a margin for wings and cast shadows.
func _outside_view() -> bool:
	if (
		not _patrol or badge.visible or _marked or attack > 0. or recoil > 0.
		or (warning and warning.visible) or not is_inside_tree()
	):
		return false
	var view := get_viewport().get_camera_3d()
	if not view:
		return false
	var center := global_position + Vector3.UP
	for plane in view.get_frustum():
		if plane.distance_to(center) > 3.5:
			return true
	return false


func _warning_position(x: float, z: float, clearance: float, radius: float) -> Vector3:
	var at := Vector3(x, clearance, z)
	if ground and ground.has_method("cast_lift"):
		at.y += ground.cast_lift(at, radius)
	return at


func _preview_pulse(info: Dictionary) -> void:
	var radius := float(info.get("pulse_radius", 0.))
	if radius <= 0.:
		if _pulse_preview:
			_pulse_preview.hide()
		return
	if not _pulse_preview:
		_pulse_preview = MeshInstance3D.new()
		warning.add_child(_pulse_preview)
		_pulse_preview.top_level = true
		var band := PlaneMesh.new()
		band.subdivide_width = 127
		band.subdivide_depth = 1
		_pulse_preview.mesh = band
		_pulse_preview.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		var paint := ShaderMaterial.new()
		paint.shader = preload("res://vent_preview.gdshader")
		paint.render_priority = -1
		_pulse_preview.material_override = paint
	_pulse_preview.global_position = _warning_position(info.x, info.z, .083, radius)
	_pulse_preview.scale = Vector3(radius, 1., radius)
	var material: ShaderMaterial = _pulse_preview.material_override
	material.set_shader_parameter("first_ring", Vector3(info.aoe_x, info.aoe_z, info.radius))
	if ground:
		var bank: RefCounted = ground.grade(_pulse_preview.global_position)
		material.set_shader_parameter("shelf", bank.parameters() if bank else Vector4.ZERO)
	_pulse_preview.show()


func update_ground_warning(age: float) -> void:
	if not warning or not warning.visible:
		return
	var progress := clampf(1. - (_ring_remaining - age) / _ring_duration, 0., 1.)
	warning.material_override.set_shader_parameter("charge", progress)
	if _surge and _surge.visible:
		_surge.material_override.set_shader_parameter("charge", progress)
		_cast_light.light_energy = .46 + 1.24 * progress


func telegraph(info: Dictionary) -> void:
	if not visible or info.get("radius", 0.0) <= 0:
		if warning:
			warning.hide()
		if _cast_light:
			_cast_light.hide()
		return
	if not warning:
		warning = MeshInstance3D.new()
		add_child(warning)
		warning.top_level = true
		var plane := PlaneMesh.new()
		plane.subdivide_width = 15
		plane.subdivide_depth = 15
		warning.mesh = plane
		warning.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		var paint := ShaderMaterial.new()
		paint.shader = preload("res://danger.gdshader")
		warning.material_override = paint
	# Both the light and ring follow the server clock, even on a mid-cast join.
	_ring_duration = maxf(.001, info.get("duration", 0.))
	_ring_remaining = info.get("remaining", 0.)
	var cue: String = info.get("windup_cue", "")
	if cue.is_empty():
		cue = DEFAULT_CUES.get(kind, "")
	var pattern := int(WARNING_PATTERNS.get(cue, 0))
	warning.material_override.set_shader_parameter("pattern", pattern)
	var spill_origin: float = info.get("spill_origin_radius", 0.)
	warning.material_override.set_shader_parameter("spill_origin", spill_origin / info.radius)
	warning.material_override.set_shader_parameter("follow_up", info.get("follow_up", false))
	warning.material_override.set_shader_parameter("rebound", info.has("rebound_target"))
	var native_cast := (kind == "reef_mantis" and pattern == 3) or (kind == "kiln_newt" and pattern == 4)
	if _surge:
		_surge.visible = native_cast
		_cast_light.visible = native_cast
	if native_cast:
		if not _surge:
			_surge = MeshInstance3D.new()
			warning.add_child(_surge)
			var curl := CylinderMesh.new()
			curl.top_radius = 1.
			curl.bottom_radius = 1.
			curl.cap_top = false
			curl.cap_bottom = false
			curl.radial_segments = 96
			curl.rings = 5
			_surge.mesh = curl
			_surge.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
			var surf := ShaderMaterial.new()
			surf.shader = preload("res://surge.gdshader")
			_surge.material_override = surf
		_surge.material_override.set_shader_parameter("undertow", kind == "reef_mantis")
		if not _cast_light:
			_cast_light = OmniLight3D.new()
			add_child(_cast_light)
			_cast_light.position = Vector3(.28, .94, 1.34)
			_cast_light.omni_range = 2.45
			_cast_light.light_color = Color("ffb16b" if kind == "kiln_newt" else "72e6ff")
			_cast_light.shadow_enabled = false
		_cast_light.show()
	warning.show()
	update_ground_warning(0.)
	warning.global_position = _warning_position(info.aoe_x, info.aoe_z, .086, info.radius)
	warning.scale = Vector3(info.radius, 1, info.radius)
	_preview_pulse(info)

	if ground:
		if ground.has_method("cast_bounds"):
			warning.material_override.set_shader_parameter(
				"bounds", ground.cast_bounds(warning.global_position)
			)
		var bank: RefCounted = ground.grade(warning.global_position)
		warning.material_override.set_shader_parameter(
			"shelf", bank.parameters() if bank else Vector4.ZERO
		)
		if _surge:
			_surge.material_override.set_shader_parameter(
				"shelf", bank.parameters() if bank else Vector4.ZERO
			)


func _position(info: Dictionary) -> Vector3:
	var p := Vector3(info.x, 0, info.z)
	if ground:
		p.y = _surface_height(p)
	return p


func _surface_height(at: Vector3) -> float:
	# Heroes solve individual shoes against the deck. Lift each enemy
	# and its shadow together over a raised deck, including falls.
	return ground.height(at) + (ground.sample(at) if hostile else 0.)


func shoe(at: Vector3) -> float:
	if not ground:
		return 0.
	if motion < .001:
		return ground.resident_height(at) - position.y
	return ground.sample(at) + ground.height(at) - position.y


func _slope() -> void:
	if position.x >= -150. and _footprint_grade == Vector4.ZERO:
		return
	var bank: RefCounted = ground.grade(position) if ground else null
	var grade: Vector4 = bank.parameters() if bank else Vector4.ZERO
	if grade != _footprint_grade:
		_footprint_grade = grade
		for patch in [shadow, ring]:
			var plane := patch.mesh as PlaneMesh
			plane.subdivide_width = ceili(plane.size.x / .32) - 1 if bank else 0
			plane.subdivide_depth = ceili(plane.size.y / .32) - 1 if bank else 0
			patch.material_override.set_shader_parameter(&"footprint_grade", grade)
	var t := _surface_axes(position, bank)
	shadow.basis = t
	ring.basis = t


func _surface_axes(at: Vector3, bank: RefCounted) -> Basis:
	var t := Basis.IDENTITY
	if bank:
		var p := Vector2(at.x, at.z)
		var axis := Vector2(basis.x.x, basis.x.z) * .53
		t.x.y = (bank.height(p + axis) - bank.height(p - axis)) / 1.06
		axis = Vector2(basis.z.x, basis.z.z) * .53
		t.z.y = (bank.height(p + axis) - bank.height(p - axis)) / 1.06
	return t


func _riding_normal(at: Vector3) -> Vector3:
	var bank: RefCounted = ground.grade(at) if ground else null
	if not bank:
		return Vector3.UP
	var point := Vector2(at.x, at.z)
	var axis: Vector2 = bank.gradient.normalized()
	var span := axis * 1.35
	var slope: float = (bank.height(point + span) - bank.height(point - span)) / 2.7
	return Vector3(-axis.x * slope, 1., -axis.y * slope).normalized()


func _mount_up(travel: Vector3, dt: float) -> Vector3:
	var leap = bones.leap
	if not ground or not leap or leap.flight <= 0. or leap.flight >= 1. or dt <= 0.:
		_flight_up = _riding_normal(position)
		return basis.transposed() * _flight_up
	var remaining: float = (1. - leap.flight) * leap.airtime
	var landing := _riding_normal(position + travel * (remaining / dt))
	var before := smoothstep(0., 1., leap.flight - dt / leap.airtime)
	var after := smoothstep(0., 1., leap.flight)
	var weight := (after - before) / maxf(.000001, 1. - before)
	_flight_up = _flight_up.slerp(landing, weight).normalized()
	return basis.transposed() * _flight_up
