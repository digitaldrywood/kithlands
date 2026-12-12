extends MeshInstance3D
## A response to an already landed effect. One shared mesh and at most one
## instance of each shape per recipient, including overlapping party heals.
const PAINT := preload("res://support_bloom.gdshader")
static var shared: ArrayMesh
var elapsed := 0.0
var duration := 0.0
var paint := ShaderMaterial.new()


static func land(target: Node3D, hit: Dictionary, quiet: bool) -> void:
	var guard: bool = hit.kind == "guard"
	if not guard and (hit.kind != "mend" or hit.amount >= 0):
		return
	if target.hostile:
		return
	var key := "GuardResponse" if guard else "MendResponse"
	var bloom = target.get_node_or_null(key)
	var passive: bool = hit.get("passive", false)
	if not bloom:
		bloom = new()
		bloom.name = key
		target.add_child(bloom)
	elif passive and bloom.visible:
		# Small recovery ticks should never interrupt a full cast.
		return
	bloom.start(guard, quiet, passive)


func _ready() -> void:
	if not shared:
		var surface := SurfaceTool.new()
		surface.begin(Mesh.PRIMITIVE_TRIANGLES)
		for i in 6:
			_strip(surface, 0, float(i) / 6., 24)
		for i in 15:
			_strip(surface, 1, float(i) / 15., 1)
		shared = surface.commit()
	mesh = shared
	cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	custom_aabb = AABB(Vector3(-1.3, -.2, -1.3), Vector3(2.6, 2.9, 2.6))
	paint.shader = PAINT
	material_override = paint


# UV encodes the length and width of each strip. UV2 separates the main
# facets from the small sparks and gives each its own radial offset.
static func _strip(surface: SurfaceTool, layer: int, phase: float, segments: int) -> void:
	for i in segments:
		for offset in [0, 1, 2, 1, 3, 2]:
			var uv := Vector2(float(i + (offset >> 1)) / segments, offset & 1)
			surface.set_uv(uv)
			surface.set_uv2(Vector2(layer, phase))
			surface.add_vertex(Vector3(uv.x, uv.y, phase))


func start(guard: bool, quiet: bool, passive: bool) -> void:
	elapsed = 0.
	duration = .52 if passive else .94 if guard else .84
	paint.set_shader_parameter("guarded", guard)
	paint.set_shader_parameter("still", quiet)
	paint.set_shader_parameter("subtle", passive)
	paint.set_shader_parameter("age", 0.)
	show()
	set_process(true)


func _process(delta: float) -> void:
	elapsed += delta
	if elapsed >= duration:
		hide()
		set_process(false)
	else:
		paint.set_shader_parameter("age", elapsed / duration)
