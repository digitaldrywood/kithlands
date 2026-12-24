extends MeshInstance3D
## A response to an already landed effect. One shared mesh and at most one
## instance of each shape per recipient, including overlapping party heals.
const ImpactMesh := preload("res://impact_mesh.gd")
const PAINT := preload("res://support_bloom.gdshader")
const SCHOOLS := {"Oathkeeper": 1, "Field Alchemist": 2, "Fen Druid": 3}
const FINISHERS := {"recover": 4, "shelter": 5, "retort": 6, "bulwark": 7, "chorus": 8, "well": 9, "breach": 10, "echo": 11}
const PULSES := {"ripple": 12, "nectar": 13}
static var shared: ArrayMesh
var elapsed := 0.0
var duration := 0.0
var paint := ShaderMaterial.new()


static func distribute(actors: Dictionary, party: Array, hit: Dictionary, quiet: bool) -> void:
	var recipients := int(hit.recipients)
	for member in party:
		if not (recipients & (1 << int(member.id))):
			continue
		var actor: Node3D = actors.get(member.id)
		if is_instance_valid(actor) and actor.is_visible_in_tree() and not actor.down:
			land(actor, hit, quiet)


static func land(target: Node3D, hit: Dictionary, quiet: bool, party: Array = []) -> void:
	var guard: bool = hit.kind == "guard"
	var finisher: int = FINISHERS.get(hit.get("finisher", ""), 0) if hit.kind == "technique" else 0
	if not guard and not finisher and (hit.kind != "mend" or hit.amount >= 0):
		return
	if target.hostile:
		return
	var key := "TalentResponse" if finisher else "GuardResponse" if guard else "MendResponse"
	var pulse: int = PULSES.get(hit.get("pulse", ""), 0) if hit.kind == "mend" else 0
	if pulse:
		key = "PulseResponse"
	var bloom = target.get_node_or_null(key)
	var passive: bool = not pulse and hit.get("passive", false)
	if not bloom:
		bloom = new()
		bloom.name = key
		target.add_child(bloom)
	elif passive and bloom.visible:
		# Small recovery ticks should never interrupt a full cast.
		return
	var school := pulse if pulse else finisher
	if not school and not guard and not passive:
		for member in party:
			if member.id == hit.get("actor", ""):
				school = SCHOOLS.get(member.get("class_name", ""), 0)
				break
	bloom.start(guard, quiet, passive, school)


func _ready() -> void:
	if not shared:
		shared = ImpactMesh.make(6, 24, 15)
	mesh = shared
	cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	custom_aabb = AABB(Vector3(-1.3, -.2, -1.3), Vector3(2.6, 2.9, 2.6))
	paint.shader = PAINT
	material_override = paint


func start(guard: bool, quiet: bool, passive: bool, school: int) -> void:
	elapsed = 0.
	duration = .68 if school >= 4 else .52 if passive else .94 if guard else .84
	paint.set_shader_parameter("school", school)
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
