extends Node3D
## Interpolate the authoritative pose. No movement, hits or casts are decided here.
const Pose = preload("res://pose.gd")
const HEIGHTS = {
	"archivist": 3.36, "wolf": 1.63, "bat": 1.91, "boss": 2.65, "slime": 1.13, "goblin": 1.94
}
var rig: Node3D
var body: Node3D
var kind: String
var actor_id: String
var hostile: bool
var goal: Vector3
var attack := 0.0
var recoil := 0.0
var phase := 0.0
var down := false
var motion := 0.0
var badge := Label3D.new()
var ring := MeshInstance3D.new()
var rim := StandardMaterial3D.new()
var aim: Vector3
var facing_target := false
var anchor_height := 2.36
var gathering := false
var bones
var attire: Node3D
var warning: MeshInstance3D
var _livery := ""
var _identity := ""
var _battle_stage := 1
var _stride := 0.0
var _channel := ""
var _work_origin := Vector3.ZERO
var _work_menu: CanvasLayer
var _charge := false
var _wind := 0.
var _rest_scale := Vector3.ONE
var _loss := 0.
var _drape


static func model(info: Dictionary) -> String:
	if info.has("kind"):
		return info.get("model", info.kind)
	var id: String = info.hero_id
	return "hero" if id == "alden" else id


func spawn(info: Dictionary, enemy: bool) -> void:
	hostile = enemy
	kind = model(info)
	actor_id = info.id
	anchor_height = HEIGHTS.get(kind, 2.36)
	rig = load("res://assets/%s.glb" % kind).instantiate()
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
		if info.has("model"):
			rig.scale *= 1.52
			anchor_height *= 1.52
		_coat(info.get("livery", ""), info.kind)
		_show_phase(info.get("phase", 1))
	else:
		bones = preload("res://field_skeleton.gd").new()
		rig.add_child(bones)
		bones.setup(rig)
		attire = preload("res://field_attire.gd").new()
		rig.add_child(attire)
		attire.setup(rig)
		preload("res://lineage_style.gd").new().sculpt(rig, kind, info.get("appearance", ""))
		_drape = preload("res://field_drape.gd").new()
		_drape.bind(rig, kind, attire._paint)
		set_headwear(info.get("headwear", ""))
	_rest_scale = rig.scale
	body = rig.find_child("Beast", true, false)
	phase = float(hash(actor_id) % 777)
	goal = Vector3(info.x, 0, info.z)
	position = goal
	rotation.y = -PI / 2 if enemy else PI / 2
	var shadow := MeshInstance3D.new()
	add_child(shadow)
	shadow.mesh = PlaneMesh.new()
	shadow.mesh.size = Vector2(1.35, 1.68)
	shadow.position.y = 0.038
	shadow.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	var dark := ShaderMaterial.new()
	dark.shader = preload("res://contact.gdshader")
	shadow.material_override = dark
	add_child(ring)
	var disk := TorusMesh.new()
	disk.inner_radius = 0.68 if enemy else 0.46
	disk.outer_radius = disk.inner_radius + (0.075 if enemy else 0.035)
	disk.rings = 48
	disk.ring_segments = 5
	ring.mesh = disk
	ring.position.y = 0.07
	ring.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	rim.shading_mode = BaseMaterial3D.SHADING_MODE_UNSHADED
	rim.albedo_color = Color("ff623e") if enemy else Color("83e8ed")
	ring.material_override = rim
	add_child(badge)
	badge.pixel_size = 0.006
	badge.font_size = 33
	badge.outline_size = 8
	badge.billboard = BaseMaterial3D.BILLBOARD_ENABLED
	badge.no_depth_test = true
	badge.position.y = anchor_height


func set_headwear(style: String) -> void:
	preload("res://headwear.gd").new().wear(rig, kind, style)


func _coat(livery: String, identity := "") -> void:
	_livery = livery
	_identity = identity
	_battle_stage = 1
	preload("res://field_hide.gd").apply(rig, kind, _livery, identity)
	if hostile:
		anchor_height = HEIGHTS[kind] * rig.scale.y
		# Keep cast labels above added antlers, pipes and forge chimneys.
		var extra: float = (
			{
				"rowan_boss": .64,
				"warden_hound": .25,
				"wake_singer": .47,
				"wake_forger": .15,
				"wake_lord": .43,
				"clinker_boss": .19
			}
			. get(identity, 0.)
		)
		anchor_height += extra * rig.scale.y
		badge.position.y = anchor_height


# A boss can disengage and return to the first phase. Never infer the
# current phase from HP or keep an old mantle after the server resets it.
func _show_phase(stage: int) -> void:
	if stage == _battle_stage:
		return
	_battle_stage = stage
	for piece in rig.find_children("*__Phase*", "MeshInstance3D", true, false):
		piece.visible = piece.get_meta("stage", 1) == stage


func update(info: Dictionary, selected: bool, dist: float, focus: Variant) -> void:
	goal = Vector3(info.x, 0, info.z)
	down = info.hp <= 0
	if not visible or goal.distance_to(position) > 4.8:
		position = goal
	visible = dist < 23 and not (hostile and down)
	if hostile:
		if _livery != info.get("livery", "") or _identity != info.kind:
			_coat(info.get("livery", ""), info.kind)
		_show_phase(info.get("phase", 1))
		telegraph(info)
	if not visible:
		return
	facing_target = focus != null
	if facing_target:
		aim = focus
	ring.visible = selected
	if hostile:
		badge.visible = selected or dist < 7.8 or not info.cast.is_empty()
		badge.modulate = Color("ffce89") if selected else Color("ff9280")
		badge.text = ("%s  ·  %d" % [info.name, info.level]) if info.cast.is_empty() else info.cast
	else:
		badge.visible = down or not info.status.is_empty()
		badge.modulate = Color("80e5da")
		badge.text = "Fallen" if down else info.status


func _site_position(site: Dictionary) -> Vector3:
	return Vector3(site.x, 0, site.z) if site else position


func channel(id: String, site: Dictionary, casting: bool) -> void:
	_charge = casting
	if id and id != _channel:
		_work_origin = goal
		bones.job.begin(site.get("kind", "gather"), _site_position(site))
	_channel = id
	gathering = not id.is_empty()


func collect(site: Dictionary) -> void:
	_work_origin = goal
	bones.job.finish(site.get("kind", "gather"), _site_position(site))


func handcraft(site: Dictionary, panel: CanvasLayer) -> void:
	_work_origin = goal
	_work_menu = panel
	bones.job.begin(site.get("kind", "craft"), _site_position(site), 1.22, panel.visible)


func _process(dt: float) -> void:
	if not visible:
		return
	var delta := goal - position
	var speed := delta.length()
	position = position.lerp(goal, 1.0 - exp(-dt * 14.0))
	motion = move_toward(motion, clampf(speed * 4.4, 0, 1), dt * 8.5)
	var working := false
	var direction := aim - position if facing_target else delta
	if not hostile:
		var covered := is_instance_valid(_work_menu) and _work_menu.visible
		# Arrival interpolation can lag behind a completed gather event.
		# Only actual departure from the server-side endpoint interrupts it.
		var moved := goal.distance_squared_to(_work_origin) > .04
		working = bones.job.advance(dt, gathering, covered, down or attack > 0. or moved)
		if working and not down:
			direction = bones.job.focus - position
		_wind = lerpf(_wind, float(_charge and not down), 1. - exp(-dt * 8.5))
		bones.charge = _wind
	if direction.length_squared() > 0.0009 and not down:
		rotation.y = lerp_angle(rotation.y, atan2(direction.x, direction.z), 1.0 - exp(-dt * 17))
	phase += dt * (1.0 + 0.33 * motion)
	var rate: float = 2.7 if hostile else 2.38 * bones.tempo()
	attack = move_toward(attack, 0, dt * rate)
	# Accelerate into the action, ease back through recovery. Damage timing
	# and hit results are already settled by the server.
	var hit := smoothstep(0.0, 0.69, attack) * (1.0 - smoothstep(0.69, 1.0, attack))
	recoil = move_toward(recoil, 0.0, dt * 3.9)
	var flinch := sin(PI * recoil) * recoil
	_stride = fposmod(_stride + minf(0.74, dt * (5.8 + motion * 7.6)), TAU)
	if hostile:
		rig.position.z = hit * (0.63 if kind == "boss" else 0.38) - flinch * 0.27
		rig.rotation.x = -flinch * 0.22
	else:
		_loss = move_toward(_loss, float(down), dt * 1.65)
		bones.fallen = smoothstep(.04, .87, _loss)
		bones.career = attire._title
		bones.robed = attire._armor == "Cloth"
		bones.animate(dt, motion, hit, working, attire.casting, attire.relics.hand.mesh != null)
		_drape.advance(dt, motion)
		attire.relics.animate(dt, phase, motion, hit, working or _loss > .34)
	rig.rotation.z = -1.56 * smoothstep(.29, 1., _loss)
	if not hostile:
		rig.position.y = .31 * smoothstep(.57, 1., _loss)
		rig.rotation.x = .46 * sin(_loss * PI)
	if down or not hostile:
		return
	if kind == "bat":
		Pose.pose(rig, phase, motion > 0.17, hit, hostile)
		return
	var gait := sin(_stride) * motion
	match kind:
		"slime":
			# Conserve volume and any elite scale through takeoff and compression.
			var bounce := smoothstep(.08, .91, absf(gait))
			rig.position.y = bounce * .37
			var stretch := 1. + sin(phase * 4.) * .077 + hit * .37 + bounce * .21 - motion * .17
			var width := 1. / sqrt(stretch)
			rig.scale = _rest_scale * Vector3(width, stretch, width)
			rig.rotation.x += 0.085 * gait
		"archivist":
			rig.position.y = 0.18 + 0.13 * sin(phase * 2) - hit * 0.17
			body.rotation.x = .08 * hit + .033 * sin(phase * 1.47)
			body.rotation.z = .045 * cos(phase * 1.47)
			body.get_node("Orbit").rotation.y = phase * 0.85 + hit
			for i in 8:
				var angle := TAU * (i + 0.5) / 8
				var lift := (
					.29 * sin(phase * 3. + angle * 2.)
					+ .12 * cos(phase * 4. + angle)
					+ (.62 + .17 * sin(angle)) * hit
				)
				body.get_node("Arm%d" % i).rotation = Vector3(-sin(angle), 0, cos(angle)) * lift
		"boss":
			rig.position.y = 0.19 * sin(phase * 2.8) - 0.2 * hit
			body.rotation.x = .12 * hit + .028 * sin(phase * 2.8)
			var sweep := sin(phase * 8) * .72 + .15 * sin(phase * 16. + .5) - .25 * hit
			var lift := cos(phase * 8) * .16 + .32 * hit
			body.get_node("WingL").rotation = Vector3(0, sweep, -lift)
			body.get_node("WingR").rotation = Vector3(0, -sweep, lift)
		"wolf", "goblin":
			rig.position.y = absf(gait) * 0.052 + 0.012 * sin(phase * 3.1)
			body.rotation.y = 0.063 * gait - 0.16 * hit
			body.get_node("ForeL").rotation.x = 0.54 * gait
			body.get_node("ForeR").rotation.x = -0.54 * gait
			if kind == "wolf":
				var hind := sin(_stride - .46) * motion
				body.rotation.x = .067 * motion * sin(_stride * 2. + .4) - .11 * hit
				body.get_node("Brush").rotation.x = .15 * cos(phase * 3.7) + .17 * hind + .18 * hit
				body.get_node("Snout").rotation.y = (
					.18 * sin(phase * 1.9) * (1. - motion) - .11 * gait
				)
				body.get_node("HindL").rotation.x = -0.49 * hind
				body.get_node("HindR").rotation.x = 0.49 * hind
				body.get_node("Brush").rotation.y = 0.24 * sin(phase * 3.7) - hind * 0.21
				body.get_node("Snout").rotation.x = 0.08 * sin(phase * 3) + 0.45 * hit
			else:
				body.rotation.x = .091 * motion + .21 * hit - .13 * flinch
				body.rotation.z = .11 * gait + .073 * sin(phase * 2.3) + .13 * hit
				body.get_node("HandL").rotation.z = -.17 - .24 * hit
				body.get_node("HandR").rotation.z = .17 + .32 * hit
				body.get_node("HandL").rotation.x = -0.5 * gait - hit
				body.get_node("HandR").rotation.x = 0.5 * gait - hit * 1.5


func telegraph(info: Dictionary) -> void:
	if not visible or info.get("radius", 0.0) <= 0:
		if warning:
			warning.hide()
		return
	if not warning:
		warning = MeshInstance3D.new()
		add_child(warning)
		warning.top_level = true
		warning.mesh = PlaneMesh.new()
		warning.cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
		var paint := ShaderMaterial.new()
		paint.shader = preload("res://danger.gdshader")
		warning.material_override = paint
	warning.show()
	warning.global_position = Vector3(info.aoe_x, 0.086, info.aoe_z)
	warning.scale = Vector3(info.radius, 1, info.radius)
