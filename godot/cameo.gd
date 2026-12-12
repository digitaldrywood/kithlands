extends Node
## One portrait per distinct appearance. Discard both render targets after capture.
signal draft_changed
const HEADS := {
	"alden": [1.758, .435, "385b80"],
	"rook": [1.74, .56, "9f4426"],
	"brin": [1.685, .52, "783b26"],
	"mira": [1.692, .46, "527b51"],
	"kest": [1.69, .51, "375749"],
	"fenn": [1.68, .53, "296386"],
	"vara": [1.69, .45, "554880"],
	"oren": [1.731, .67, "43604c"],
	"sol": [1.719, .585, "904935"]
}
static var gallery := {}
static var current := {}
var work := {}
var rendering := false
# A separate studio belongs to the creator. Its disposable portraits
# never replace a saved hero in the HUD or populate the permanent cache.
var drafts_only := false
var drafts := {}
var _wanted := {}


func _ready() -> void:
	if not drafts_only:
		current.clear()
	set_process(false)


func preview(hero: String, code: String, hat: String) -> void:
	assert(drafts_only)
	var key := hero + "/" + code + "/" + hat
	if _wanted.get(hero) == key:
		return
	_wanted[hero] = key
	drafts.erase(hero)
	if hat.is_empty() and code == "000000":
		draft_changed.emit()
		return
	work[key] = []
	set_process(true)


func remember(member: Dictionary, button: Button = null) -> void:
	var hero: String = member.get("hero_id", member.get("hero", ""))
	var code: String = member.get("appearance", "")
	var hat: String = member.get("headwear", "")
	if not HEADS.has(hero):
		return
	if hat.is_empty() and code in ["", "000000"]:
		if button:
			button.set_meta("cameo", "")
		else:
			current.erase(hero)
		return
	var key := hero + "/" + code + "/" + hat
	if button:
		button.set_meta("cameo", key)
		if gallery.has(key):
			button.icon = gallery[key]
			return
	else:
		current[hero] = key
		if gallery.has(key):
			return
	if not work.has(key):
		work[key] = []
	if button and not button in work[key]:
		work[key].append(button)
	set_process(true)


func _process(_delta: float) -> void:
	if work.is_empty():
		set_process(false)
		return
	if rendering:
		return
	var key: String = work.keys()[0]
	var parts := key.split("/")
	var hero := parts[0]
	if drafts_only and _wanted.get(hero) != key:
		work.erase(key)
		return
	var packs = get_tree().get_first_node_in_group("hero_packs")
	if packs and not packs.ensure(hero, _portrait_ready.bind(key)):
		set_process(false)
		return
	rendering = true
	var info: Array = HEADS[hero]
	var stage := SubViewport.new()
	stage.own_world_3d = true
	stage.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	stage.transparent_bg = true
	stage.size = Vector2i(256, 256)
	add_child(stage)
	var camera := Camera3D.new()
	stage.add_child(camera)
	camera.projection = Camera3D.PROJECTION_ORTHOGONAL
	camera.environment = Environment.new()
	camera.environment.ambient_light_source = Environment.AMBIENT_SOURCE_COLOR
	camera.environment.ambient_light_color = Color("c8ddff")
	camera.environment.ambient_light_energy = .62
	for i in 3:
		var light := DirectionalLight3D.new()
		stage.add_child(light)
		light.light_color = [Color("ffe6c5"), Color("90dfff"), Color("ffa460")][i]
		light.light_energy = [1.78, 1.33, .48][i]
		light.rotation_degrees = [Vector3(-37, -31, 0), Vector3(-22, 142, 0), Vector3(-18, 61, 0)][i]
	var kind: String = "hero" if hero == "alden" else hero
	var rig: Node3D = load("res://assets/%s.glb" % kind).instantiate()
	stage.add_child(rig)
	preload("res://lineage_style.gd").new().sculpt(rig, kind, parts[1])
	preload("res://headwear.gd").new().wear(rig, kind, parts[2])
	rig.rotation.y = -.31 if hero != "kest" else -.55
	camera.position = Vector3(0, info[0] * rig.scale.y, 4)
	camera.size = info[1] * maxf(rig.scale.x, rig.scale.y) * 1.13
	var frame := SubViewport.new()
	frame.size = Vector2i(144, 144)
	frame.transparent_bg = true
	frame.render_target_update_mode = SubViewport.UPDATE_ALWAYS
	add_child(frame)
	var subject := TextureRect.new()
	frame.add_child(subject)
	subject.expand_mode = TextureRect.EXPAND_IGNORE_SIZE
	subject.size = frame.size
	subject.texture = stage.get_texture()
	var paint := ShaderMaterial.new()
	paint.shader = preload("res://cameo.gdshader")
	paint.set_shader_parameter("hue", Color(info[2]))
	subject.material = paint
	for n in 3:
		await RenderingServer.frame_post_draw
	var portrait := ImageTexture.create_from_image(frame.get_texture().get_image())
	if drafts_only:
		if _wanted.get(hero) == key:
			drafts[hero] = portrait
			draft_changed.emit()
	else:
		gallery[key] = portrait
	for button in work[key]:
		if is_instance_valid(button) and button.get_meta("cameo", "") == key:
			button.icon = portrait
	work.erase(key)
	frame.queue_free()
	stage.queue_free()
	rendering = false


func _portrait_ready(_id: String, success: bool, key: String) -> void:
	# Keep the original portrait on network failure. Reopening the
	# company shelf can request the customized portrait again.
	if not success:
		work.erase(key)
	set_process(not work.is_empty())
