extends MeshInstance3D
## One reaction per recipient. A same-frame damage bonus shares the primary
## impact, but a bounce onto another enemy gets its own independent clock.
const ImpactMesh := preload("res://impact_mesh.gd")
const PAINT := preload("res://cast_impact.gdshader")
const STYLES := {"Ember Mage": 0, "Frostblade": 1, "Pine Hunter": 2, "Skald": 2}
const LIFE := .58
static var shared: ArrayMesh
var elapsed := 0.
var paint := ShaderMaterial.new()


static func land(target: Node3D, hit: Dictionary, party: Array, quiet: bool) -> void:
	if hit.kind not in ["spark", "link"] or hit.amount <= 0 or not target.hostile:
		return
	for member in party:
		if member.id != hit.actor:
			continue
		var style: int = STYLES.get(member.get("class_name", ""), -1)
		if style < 0:
			return
		var impact = target.get_node_or_null("CastImpact")
		if not impact:
			impact = new()
			impact.name = "CastImpact"
			target.add_child(impact)
		elif impact.visible and (hit.kind == "link" or impact.elapsed < .12):
			return
		impact.position.y = target.anchor_height * .55
		impact.start(style, quiet)
		return


func _ready() -> void:
	if not shared:
		shared = ImpactMesh.make(9, 12, 16)
	mesh = shared
	cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	custom_aabb = AABB(Vector3.ONE * -1.6, Vector3.ONE * 3.2)
	paint.shader = PAINT
	material_override = paint


func start(style: int, quiet: bool) -> void:
	elapsed = 0.
	paint.set_shader_parameter("style", style)
	paint.set_shader_parameter("still", quiet)
	paint.set_shader_parameter("age", 0.)
	show()
	set_process(true)


func _process(delta: float) -> void:
	elapsed += delta
	if elapsed >= LIFE:
		hide()
		set_process(false)
	else:
		paint.set_shader_parameter("age", elapsed / LIFE)
