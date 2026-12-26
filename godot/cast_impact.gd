extends MeshInstance3D
## One reaction per recipient. A same-frame damage bonus shares the primary
## impact, but a bounce onto another enemy gets its own independent clock.
const ImpactMesh := preload("res://impact_mesh.gd")
const PAINT := preload("res://cast_impact.gdshader")
const CHORD := 5
const STYLES := {"Ember Mage": 0, "Frostblade": 1, "Pine Hunter": 2, "Skald": CHORD}
const CUT := 6
const SLAMS := {"Mill Warden": CUT, "Stonebreaker": 7, "Dusk Knight": 8, "Ironbound": 9}
const Feedback := preload("res://feedback.gd")
const LIFE := .58
const CHIP := 3
const SPLASH := 4
const CONTACT := 10
const ARROW := 11
const PRISM := 12
const WARD := 13
const BREAK_CAST := 14
const BASIC := [CHIP, SPLASH, CONTACT, ARROW]
static var shared: ArrayMesh
var elapsed := 0.
var duration := LIFE
var paint := ShaderMaterial.new()


static func land(
	target: Node3D, hit: Dictionary, party: Array, quiet: bool, incoming := Vector3.ZERO, contact_point := Vector3.INF
) -> void:
	if hit.get("passive", false) or hit.amount < 0:
		return
	var style := -1
	var tint := Color.WHITE
	if hit.kind == "hit" and not target.hostile and hit.get("absorbed", 0) > 0:
		style = WARD
	elif target.hostile and hit.get("stopped_cast"):
		style = BREAK_CAST
	elif hit.amount == 0:
		return
	elif (
		target.hostile and hit.kind == "spark" and hit.get("projectile") == "arrow"
		and not hit.get("branches") and not hit.get("bounce_from")
	):
		style = ARROW
		tint = Feedback.SHOTS["arrow"][0]
	elif hit.kind in ["spark", "link", "slash"] and target.hostile:
		var styles := SLAMS if hit.kind == "slash" else STYLES
		for member in party:
			if member.id == hit.actor:
				var career: String = member.get("class_name", "")
				style = PRISM if hit.kind == "link" and career == "Field Alchemist" else styles.get(career, -1)
				break
	elif (hit.kind == "attack" and target.hostile) or (hit.kind == "hit" and not target.hostile):
		var shot: String = hit.get("projectile", "")
		if Feedback.SHOTS.has(shot):
			style = ARROW if shot == "arrow" else CHIP if shot == "stone" else SPLASH
			tint = Feedback.SHOTS[shot][0]
		elif shot.is_empty() and not incoming.is_zero_approx():
			style = CONTACT
			tint = Color("ffb444") if target.hostile else Color("ff592b")
	if style < 0:
		return
	var impact = target.get_node_or_null("CastImpact")
	if not impact:
		impact = new()
		impact.name = "CastImpact"
		target.add_child(impact)
	elif impact.visible:
		# A basic attack should never erase a stronger spell's reaction.
		var active: int = impact.paint.get_shader_parameter("style")
		if active == BREAK_CAST and style != BREAK_CAST:
			return
		if style in BASIC and active not in BASIC:
			return
		if hit.kind == "slash" and (active < CUT or active == PRISM) and active not in BASIC and impact.elapsed < .22:
			return
		if (hit.kind == "link" and (style != PRISM or active not in BASIC)) or (impact.elapsed < .12 and active == style):
			return
	impact.position = target.to_local(contact_point) if contact_point.is_finite() and style != BREAK_CAST else Vector3.UP * target.anchor_height * .55
	if style == BREAK_CAST:
		impact.paint.set_shader_parameter("break_size", clampf(target.anchor_height / 1.94, .85, 1.55))
	impact.start(style, quiet, tint, incoming)


func _ready() -> void:
	if not shared:
		shared = ImpactMesh.make(9, 12, 16)
	mesh = shared
	cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	custom_aabb = AABB(Vector3.ONE * -1.6, Vector3.ONE * 3.2)
	paint.shader = PAINT
	material_override = paint


func start(style: int, quiet: bool, tint: Color, incoming: Vector3) -> void:
	duration = .24 if style == CONTACT else .29 if style in [CHIP, ARROW] else .37 if style == SPLASH else .46 if style >= CUT else LIFE
	paint.set_shader_parameter("contact_color", tint)
	paint.set_shader_parameter("incoming", incoming)
	elapsed = 0.
	paint.set_shader_parameter("style", style)
	paint.set_shader_parameter("still", quiet)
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
