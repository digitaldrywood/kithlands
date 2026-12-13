extends MeshInstance3D
## A curved surface around the actual body keeps the back of each band
## behind the actor. One shared strip, even when both ally buffs overlap.
const PROGRAM := preload("res://signature_aura.gdshader")
static var _strip: CylinderMesh
var _paint := ShaderMaterial.new()
var _clock := 0.0


func _init() -> void:
	if not _strip:
		_strip = CylinderMesh.new()
		_strip.radial_segments = 32
		_strip.rings = 1
		_strip.cap_top = false
		_strip.cap_bottom = false
		_strip.top_radius = 1.
		_strip.bottom_radius = 1.
		_strip.height = 1.
	mesh = _strip
	_paint.shader = PROGRAM
	material_override = _paint
	cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	custom_aabb = AABB(Vector3(-1.5, -.1, -1.5), Vector3(3., 2., 3.))
	hide()
	set_process(false)


static func sync(actor, info: Dictionary, quiet: bool) -> void:
	var state := Vector3(
		info.get("intercede", 0.), info.get("quickstep", 0.), info.get("lockdown", 0.)
	)
	var active: bool = state != Vector3.ZERO and actor.visible and not actor.down
	if not active and not actor.signature:
		return
	if not actor.signature:
		actor.signature = new()
		actor.add_child(actor.signature)
	actor.signature.present(state, active, quiet, actor.anchor_height)


func present(state: Vector3, active: bool, quiet: bool, height: float) -> void:
	if not active:
		_clear()
		return
	if not visible:
		_clock = 0.
		show()
	_paint.set_shader_parameter("remaining", state)
	_paint.set_shader_parameter("size_hint", clampf(height / 2.25, .78, 1.47))
	_paint.set_shader_parameter("phase", 0. if quiet else _clock)
	set_process(not quiet)


func _clear() -> void:
	hide()
	set_process(false)


func _process(delta: float) -> void:
	_clock += delta
	_paint.set_shader_parameter("phase", _clock)
