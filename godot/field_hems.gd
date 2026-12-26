extends RefCounted
## Skirts respond to the legs inside them. Leave the chest, belt and sleeve
## meshes rigid and stretch only cloth below the hip along the lifted knee.
const FINISH := preload("res://field_finish.gd")
const JUMP := preload("res://field_jump.gd")
const HEM_DROP := "min(max(0.0, gap - 0.23) * gather, max(0.0, gap - 0.002))"
const HEM_LIFT := "max(0.0, 0.002 - gap) * hem_contact"
const LIFT := """
uniform float flexible;
uniform float length_scale;
uniform vec4 knee;
uniform vec4 ankle;
uniform vec2 boot_lift;
uniform vec2 armor_fold = vec2(0.);
uniform vec2 robe_lift = vec2(0.);
uniform vec3 hem_wake;
uniform vec4 hem_plane;
uniform float hem_contact = 0.;
uniform float hem_settled = 0.;
void drape(inout vec3 point, inout vec3 normal, mat4 model) {
	vec3 base = point;
	float drop = max(0., .979 - point.y);
	if(drop>0.0001) {
		float train = (1.-smoothstep(-.18,.0,base.z))*smoothstep(.32,.74,drop);
		float span = .099+.119*train;
		float side = smoothstep(-span,span,point.x);
		float shin = smoothstep(.38-.12*train,.81-.09*train,drop);
		vec4 delta = mix(knee, ankle, shin);
		float dir = sign(point.z);
		float push = max(0., dir*mix(delta.y,delta.w,side));
		float middle = 1.0 - smoothstep(.0,.105+.095*train,abs(point.x));
		push = mix(push, max(push,max(dir*delta.y,dir*delta.w)), 0.72*middle);
		float trail = mix(max(0.,-delta.y),max(0.,-delta.w),side);
		push = mix(push,trail,train*.86);
		float front = smoothstep(.04,.16,base.z)*smoothstep(.09,.26,drop);
		float left = delta.y*(1.-smoothstep(-.078,.168,base.x));
		float right = delta.w*smoothstep(-.168,.078,base.x);
		push = mix(push,max(0.,max(left,right)),front);
		float gain = smoothstep(.0, length_scale, drop)*flexible;
		float edge = smoothstep(.003,.116,abs(point.z));
		push = min(.38, push);
		point.z += dir * push * gain * (.18+.82*edge);
		point.x += mix(delta.x, delta.z, side)*gain*.78;
		point.x += smoothstep(.0,.085,abs(base.x))*sign(base.x)*gain*push*.091;
		// A bent thigh broadens the side panel just under the belt.
		// The outside hip needs a little room even at the side seam,
		// where longitudinal drape would otherwise vanish.
		float side_load = abs(mix(knee.y,knee.w,side));
		float spread = smoothstep(.025,.15,drop)*(1.-smoothstep(.25,.44,drop));
		point.x += sign(point.x)*spread*smoothstep(.07,.19,abs(base.x))
			* (.016+.042*smoothstep(.04,.27,side_load));
		point.y += min(.092,push*push*.67)*gain*edge;
		// Spread the robe behind the supporting leg. Both the inset apron
		// and lining use identical coordinates so trim never separates.
		// Lift only the side above the rising shoe. Apply the same shape
		// to its embroidery so trim does not disappear into the lining.
		float step_up = mix(boot_lift.x,boot_lift.y,side);
		float lift = smoothstep(.43,.80,drop)*step_up;
		point.y += lift*(.18+.39*edge);
		point.z += lift*dir*edge*.23;
		float gather_side = smoothstep(-.18,.18,base.x);
		float raised = mix(robe_lift.x,robe_lift.y,gather_side)
			* smoothstep(.21,.84,drop)*smoothstep(-.20,.035,base.z);
		point.y += raised;
		point.z -= raised*.28*smoothstep(.04,.21,base.z);
		float loose = smoothstep(.35,.91,drop)*(1.-hem_settled);
		float back = 1.-smoothstep(-.18,.03,point.z);
		float wave = sin(TIME*4.1+point.x*8.-drop*5.);
		float stride = smoothstep(.035,.34,abs(ankle.y-ankle.w));
		float heel = smoothstep(.02,.25,-mix(ankle.y,ankle.w,side));
		float sweep = train*stride*clamp(hem_wake.z,0.,1.);
		point.y += sweep*(.041+.026*heel);
		point.z -= loose*back*(.093*hem_wake.z+.019*wave);
		// Weight the air pressure to the side free of the supporting shin.
		// Rotate the shading through the same fold as the skirt and inset.
		float clear = smoothstep(-.34,.06,sign(hem_wake.x)*point.x);
		float roll = loose*clear*abs(hem_wake.x);
		point.x += loose*(.107*clear*hem_wake.x+.046*point.x*hem_wake.z);
		point.z += dir*.023*roll*edge;
		point.y += roll*(.031+.015*wave);
		float billow = smoothstep(.03,.26,abs(mix(delta.y,delta.w,side)));
		point.y += loose*(.014*abs(hem_wake.x)+(.056+.091*billow)*hem_wake.z+.009*wave);
		if (max(armor_fold.x,armor_fold.y) > .001 && base.z > -.07) {
			float across = smoothstep(-.10,.10,base.x);
			float swing = mix(armor_fold.x,armor_fold.y,across);
			float fold = mix(swing,max(armor_fold.x,armor_fold.y),1.-smoothstep(.096,.218,abs(base.x)));
			float wrap = smoothstep(-.07,.065,base.z);
			float c = cos(fold);
			float s = sin(fold);
			mat2 turn = mat2(vec2(c,-s),vec2(s,c));
			vec2 pivot = vec2(.979,.136);
			float dome = smoothstep(.005,.14,drop)*smoothstep(-.04,.11,base.z);
			vec2 lifted = pivot + turn * (base.yz-pivot+vec2(0.,.065*dome));
			float overhang = max(0.,drop-.35);
			lifted -= vec2(overhang*.67,overhang*.36)*smoothstep(.75,1.47,fold);
			float load = smoothstep(.22,.75,fold)*wrap;
			float outer = smoothstep(.105,.205,abs(base.x))*smoothstep(.025,.18,drop);
			point.x += sign(base.x)*.032*outer*load;
			point.yz = mix(point.yz,lifted,load);
			normal.yz = mix(normal.yz,turn * normal.yz,load);
		}
		if (hem_contact > 0.) {
			vec4 bank = fabric_plane(hem_plane, model, point);
			vec3 up = normalize(bank.xyz);
			float gap = dot(bank, vec4(point, 1.));
			float weight = smoothstep(.21,.80,drop)*hem_settled;
			float gather = weight*(.54+.04*cos(24.*base.z+5.*drop));
			float sink = """ + HEM_DROP + """;
			float clearance = """ + HEM_LIFT + """;
			point += up * (clearance - sink) / max(.0001,length(bank.xyz));
			vec3 across = cross(up,vec3(0.,1.,0.));
			float width = dot(across,base);
			point += across*width*.17*weight*smoothstep(.015,.14,gap);
			normal += up*dot(up,normal)*gather*smoothstep(.18,.29,gap);
		}
		normal.y += dot(normal,point-base)*1.34;
		normal = normalize(normal);
	}
}
"""
const DRAPE := (
	"""
shader_type spatial;
render_mode cull_disabled;
uniform sampler2D pattern : source_color, repeat_enable, filter_linear_mipmap;
uniform sampler2D relief : repeat_enable, filter_linear_mipmap;
uniform vec3 tint : source_color;
uniform float gloss;
uniform float metal;
uniform float specular;
uniform float strength;
uniform bool linked;
uniform bool wool;
"""
	+ preload("res://field_drape.gd").BANK
	+ LIFT
	+ """
void vertex() { drape(VERTEX, NORMAL, MODEL_MATRIX); }
void fragment() {
	ALBEDO = COLOR.rgb * tint * texture(pattern,UV).rgb;
	METALLIC = metal;
	vec4 tile = texture(relief,UV);
	SPECULAR=specular;
	ROUGHNESS = clamp(gloss*tile.a,.22,.95);
	AO = tile.b;
	AO_LIGHT_AFFECT = .38;
	ALBEDO *= mix(1.,tile.b,.27);
	NORMAL_MAP = vec3(tile.rg,1.);
	NORMAL_MAP_DEPTH = strength;
	if (wool) {
		// Diffuse fibre sheen catches only the silhouette of the folds.
		RIM = .23;
		RIM_TINT = .88;
	} else if (linked) {
		// The knit darkens in the valleys. Polished crowns reflect the
		// strip lights independently of the blackened metal beneath.
		ALBEDO *= mix(.76,1.62,tile.b);
		ROUGHNESS = max(.26,ROUGHNESS - .09*tile.b);
	}
}
"""
)
static var shader: Shader
var _surfaces: Array[ShaderMaterial] = []
var _coat: MeshInstance3D
var _skeleton: Skeleton3D
var _trunk := -1
var _left := -1
var _right := -1
var _foot_l := -1
var _foot_r := -1
var _flex := 1.
var _cloth := false
var articulated := false
var ride := 0.
var jump: JUMP


func bind(body: Node3D, coat: MeshInstance3D, armor: String) -> void:
	_surfaces.clear()
	_cloth = armor == "Cloth"
	articulated = armor in ["Mail", "Leather", "Plate"] and not body.has_node("Tail")
	_coat = coat
	if body.has_node("Tail") or not coat.mesh:
		return
	_skeleton = null
	for child in body.get_parent().get_children():
		if child is Skeleton3D:
			_skeleton = child
			break
	if not _skeleton:
		return
	_trunk = _skeleton.find_bone("Traveler")
	_left = _skeleton.find_bone("BootL")
	_right = _skeleton.find_bone("BootR")
	_foot_l = _skeleton.find_bone("SoleL")
	_foot_r = _skeleton.find_bone("SoleR")
	if not shader:
		shader = Shader.new()
		shader.code = DRAPE
	_flex = {"Plate": .68, "Cloth": 1., "Mail": 1.08}.get(armor, 1.)
	var reach: float = .36 if armor == "Cloth" else .325
	# The independent leg-slot apron must bend with its parent robe,
	# including the edge trim and gems. Its own paint leaves armor rigid.
	if armor == "Cloth":
		var apron := body.get_node_or_null("FittedLegs") as MeshInstance3D
		if apron:
			var overlay := apron.material_override as ShaderMaterial
			overlay.set_shader_parameter("length_scale", reach)
			overlay.set_shader_parameter("flexible", _flex)
			_surfaces.append(overlay)
	for i in coat.mesh.get_surface_count():
		var original := coat.get_active_material(i) as StandardMaterial3D
		if not original:
			continue
		var mat := ShaderMaterial.new()
		mat.shader = shader
		mat.set_shader_parameter("pattern", original.albedo_texture)
		mat.set_shader_parameter("specular", original.metallic_specular)
		mat.set_shader_parameter("relief", original.normal_texture)
		mat.set_shader_parameter("metal", original.metallic)
		mat.set_shader_parameter("strength", original.normal_scale)
		mat.set_shader_parameter("linked", original.normal_texture == FINISH.LINKS)
		mat.set_shader_parameter("wool", original.normal_texture == FINISH.TWILL)
		mat.set_shader_parameter("gloss", original.roughness)
		mat.set_shader_parameter("tint", original.albedo_color)
		mat.set_shader_parameter("flexible", _flex)
		mat.set_shader_parameter("length_scale", reach)
		coat.set_surface_override_material(i, mat)
		_surfaces.append(mat)


func settle(plane: Vector4, weight: float, grade: Vector4, deck: float) -> void:
	var contact := smoothstep(0., .5, weight)
	for mat in _surfaces:
		mat.set_shader_parameter("hem_plane", plane)
		mat.set_shader_parameter("fabric_grade", grade)
		mat.set_shader_parameter("fabric_deck", deck)
		mat.set_shader_parameter("hem_contact", contact)
		if _cloth:
			mat.set_shader_parameter("hem_settled", weight)


func _gather() -> Vector2:
	if ride > 0.:
		var gather := .245
		if jump and jump.mounted:
			var landing := jump._launch + jump.airtime
			var load_up := smoothstep(.08, jump._launch, jump._elapsed) * (1. - smoothstep(.0, .32, jump.flight))
			var fall := smoothstep(.19, .96, jump.flight)
			var settle := smoothstep(landing, landing + jump._absorb, jump._elapsed)
			var release := smoothstep(landing + jump._absorb, jump._duration, jump._elapsed)
			gather += jump._amount * (.068 * fall * (1. - settle) - .016 * (load_up + settle - release))
		return Vector2.ONE * (gather * ride)
	if jump and jump.mounted:
		return Vector2.ZERO
	if not jump:
		return Vector2.ZERO
	var phase: float = jump._elapsed / jump._duration
	var weight: float = jump._amount * smoothstep(.015, .41, phase) * (1. - smoothstep(.66, 1., phase))
	var high: float = .13 + .14 * jump._reach
	var low: float = .085 + .10 * jump._fold
	return (Vector2(high, low) if jump._side < 0. else Vector2(low, high)) * weight


func update(wake := Vector3.ZERO) -> void:
	if _surfaces.is_empty() or not _coat.is_visible_in_tree():
		return
	# Use the same frame's IK solution. Node attachments can still refer
	# to last frame and the ankle-to-knee distance varies with anatomy.
	var trunk := _skeleton.get_bone_global_pose(_trunk)
	var inverse := (trunk * _coat.transform).affine_inverse()
	var l := inverse * _skeleton.get_bone_global_pose(_left)
	var r := inverse * _skeleton.get_bone_global_pose(_right)
	var knee := Vector4(l.origin.x + .112, l.origin.z - .013, r.origin.x - .112, r.origin.z - .013)
	var a := inverse * (_skeleton.get_bone_global_pose(_foot_l) * Vector3(0., 0., .064))
	var b := inverse * (_skeleton.get_bone_global_pose(_foot_r) * Vector3(0., 0., .064))
	var lift := Vector2(clampf(a.y - .17, 0., .21), clampf(b.y - .17, 0., .21))
	var ankle := Vector4(a.x + .112, a.z - .045, b.x - .112, b.z - .045)
	var gathered := _gather() if _cloth else Vector2.ZERO
	var fold := Vector2.ZERO
	if articulated and ride < 1.:
		fold.x = clampf(atan2(l.origin.z - .013, .979 - l.origin.y), 0., 1.58)
		fold.y = clampf(atan2(r.origin.z - .013, .979 - r.origin.y), 0., 1.58)
		fold *= 1. - ride
	for mat in _surfaces:
		if _cloth:
			mat.set_shader_parameter("robe_lift", gathered)
		if articulated:
			mat.set_shader_parameter("armor_fold", fold)
		mat.set_shader_parameter("knee", knee)
		mat.set_shader_parameter("ankle", ankle)
		mat.set_shader_parameter("boot_lift", lift)
		mat.set_shader_parameter("hem_wake", wake)
