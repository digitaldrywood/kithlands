extends MeshInstance3D
## A knitted insert under the starter sleeve. Its upper edge stays with
## the arm. Its lower edge follows the cuff after the final work/aim solve.
## The hand mesh, release morph and equipment sockets are untouched.

const FINISH := preload("res://field_finish.gd")
const TURN := """
vec3 turn(vec3 p, vec4 q) {
	return p + 2.0 * cross(q.xyz, cross(q.xyz,p) + q.w*p);
}
"""
const WEAVE := """
shader_type spatial;
uniform sampler2D relief : repeat_enable, filter_linear_mipmap;
uniform vec4 flex = vec4(0.,0.,0.,1.);
uniform vec3 tint;
uniform vec3 bias_offset;
""" + TURN + """
void vertex(){
	// Interpolate the shortest rotation about the common elbow pivot.
	// Blending positions directly would collapse the tube on a tight bend.
	vec4 q = normalize(mix(vec4(0.,0.,0.,1.), flex, UV2.x));
	VERTEX = turn(VERTEX, q) + bias_offset * (1.0 - UV2.x);
	NORMAL = turn(NORMAL, q);
	TANGENT = turn(TANGENT, q);
	BINORMAL = turn(BINORMAL, q);
}
void fragment(){
	vec4 weave = texture(relief, UV);
	vec3 dye = tint * COLOR.rgb;
	if (UV2.y > .5) {
		float pick = smoothstep(.04,.12,abs(fract(UV.x * 11.) - .5));
		float row = 1. - smoothstep(.002,.012,abs(UV.y+.327));
		dye = mix(vec3(.13, .053, .022), vec3(.37, .214, .092), pick * row);
	}
	ALBEDO = dye * (.57 + .50 * weave.b);
	if (OUTPUT_IS_SRGB) {
		vec3 c = max(ALBEDO, vec3(0.));
		ALBEDO = mix(c*12.92, 1.055*pow(c,vec3(1./2.4))-.055, step(vec3(.0031308),c));
	}
	NORMAL_MAP = vec3(weave.rg, 1.);
	NORMAL_MAP_DEPTH = .78;
	AO = weave.b;
	ROUGHNESS = clamp(weave.a,.48,.96);
	SPECULAR = .21;
}
"""
static var _shared: Shader
static var _panels := {}
static var _tucked := {}
var _wrist: MeshInstance3D
var _sleeve: MeshInstance3D
var _axis: Quaternion
var _fabric := ShaderMaterial.new()
var _fitted: ShaderMaterial


func fit(sleeve: MeshInstance3D, rig: Skeleton3D, right: bool) -> void:
	_sleeve = sleeve
	var arm := sleeve.get_parent()
	var sign_x := 1. if right else -1.
	_wrist = arm.get_node("WristR" if right else "WristL")
	name = "Elbow"
	arm.add_child(self)
	position = _wrist.position
	_axis = Quaternion(Vector3.DOWN, Vector3(.071 * sign_x, -1., .409).normalized())
	if not _shared:
		_shared = Shader.new()
		_shared.code = WEAVE
	_fabric.shader = _shared
	var offset := Vector3(sign_x * .047 * sleeve.scale.x - position.x, .0, -position.z)
	_fabric.set_shader_parameter("bias_offset", offset)
	material_override = _fabric
	# field_skeleton connects first and resolves work contacts before
	# this signal reaches the sleeve. Sample in arm space to avoid rig scale.
	rig.skeleton_updated.connect(_bend)
	extra_cull_margin = .18


func dress(armor: String, fitted: bool) -> void:
	# Tailored shoulders contain their own cuff and replace the whole sleeve.
	visible = not fitted and armor in ["Leather", "Mail", "Plate"]
	_fitted = null
	if fitted:
		var pin := get_parent().get_node("FittedShoulders") as MeshInstance3D
		_fitted = pin.material_override
		_fitted.set_shader_parameter("elbow_pivot", _wrist.position)
		_bend()
	if not visible:
		return
	if not _sleeve.mesh:
		hide()
		return
	_sleeve.mesh = _tuck(_sleeve.mesh, signf(_wrist.position.x))
	var mail := armor == "Mail"
	var width := _sleeve.scale.x
	var radius := (.091 if mail else .086) * width
	if not _panels.has(radius):
		_panels[radius] = _tailor(radius)
	mesh = _panels[radius]
	# Both backends consume a linear dye. Convert the result once in WEAVE.
	var dye := (Color("29333c") if mail else Color("3f342e")).srgb_to_linear()
	_fabric.set_shader_parameter("tint", Vector3(dye.r, dye.g, dye.b))
	_fabric.set_shader_parameter("relief", FINISH.TWILL)
	_bend()


func _bend() -> void:
	if not _fitted and not is_visible_in_tree():
		return
	var q := _wrist.quaternion * _axis
	if q.w < 0.:
		q = -q
	var rotation := Vector4(q.x, q.y, q.z, q.w)
	if _fitted:
		_fitted.set_shader_parameter("elbow_flex", rotation)
	else:
		_fabric.set_shader_parameter("flex", rotation)


static func _tailor(radius: float) -> ArrayMesh:
	var tool := SurfaceTool.new()
	tool.begin(Mesh.PRIMITIVE_TRIANGLES)
	const LAYERS := [
		[-.105, .89], [-.101, 1.085], [-.096, 1.118], [-.079, 1.11],
		[-.076, 1.04], [-.065, 1.09], [-.047, 1.025], [-.024, 1.10],
		[-.005, 1.03], [.015, 1.10], [.03, 1.10], [.046, 1.068], [.054, .75],
	]
	const SEGMENTS := 20
	for i in LAYERS.size():
		var t: float = LAYERS[i][0]
		var r: float = radius * LAYERS[i][1]
		for j in SEGMENTS + 1:
			var u := float(j) / SEGMENTS
			var a := TAU * u
			var offset := .003 * sin(a * 3 + t * 24.)
			var shade: float = .53 if i % 2 == 0 else 1.
			var dye := Color(shade, shade, shade)
			if i in [1, 2, 3, 10, 11]:
				dye = Color(.86, .51, .24)
			elif i in [4, 9]:
				dye = Color(.22, .14, .11)
			tool.set_color(dye)
			tool.set_uv(Vector2(u * 2., t * 3.6))
			tool.set_uv2(Vector2(smoothstep(-.07, .054, t), float(i in [1, 2, 3, 10, 11])))
			tool.add_vertex(Vector3(r * sin(a), -t + offset, r * cos(a)))
			if i and j:
				var k := i * (SEGMENTS + 1) + j
				var p := k - SEGMENTS - 1
				for index in [p - 1, p, k, k, k - 1, p - 1]:
					tool.add_index(index)
	tool.generate_normals()
	tool.generate_tangents()
	return tool.commit()


# Turn the last few centimetres of sleeve inside the sewn upper edge.
static func _tuck(source: ArrayMesh, side: float) -> ArrayMesh:
	if _tucked.has(source):
		return _tucked[source]
	var tucked := ArrayMesh.new()
	for i in source.get_surface_count():
		var surface := source.surface_get_arrays(i)
		var points: PackedVector3Array = surface[Mesh.ARRAY_VERTEX]
		for j in points.size():
			var length := -points[j].y
			var fit := smoothstep(.216, .316, length)
			points[j].x = lerpf(points[j].x, .054 * side, fit * .56)
			points[j].z *= 1. - fit * .56
			points[j].y += fit * .045
		surface[Mesh.ARRAY_VERTEX] = points
		tucked.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, surface)
		tucked.surface_set_material(i, source.surface_get_material(i))
	_tucked[source] = tucked
	_tucked[tucked] = tucked
	return tucked
