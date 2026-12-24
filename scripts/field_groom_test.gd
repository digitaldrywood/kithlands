extends SceneTree
## godot --headless --path godot --script "$PWD/scripts/field_groom_test.gd"
## Measure the live Blender locks, including the beard bed, and their Godot ribbons.
const FINISH := preload("res://field_finish.gd")
const ACTOR := preload("res://field_actor.gd")
const STYLE := preload("res://lineage_style.gd")
const HEADS := preload("res://cameo.gd").HEADS
var failed := false


func _initialize() -> void:
	call_deferred("_run")


func _check(ok: bool, issue: String) -> void:
	if not ok:
		push_error(issue)
		failed = true


func _studs(kind: String, face: int) -> void:
	var rig: Node3D = load("res://assets/" + kind + ".glb").instantiate()
	STYLE.new().sculpt(rig, kind, "0%d0002" % face)
	var head := rig.find_child("Cowl", true, false) as MeshInstance3D
	var surface := TriangleMesh.new()
	surface.create_from_faces(head.mesh.get_faces())
	var data: Array = head.get_node("Tresses").mesh.surface_get_arrays(0)
	for side in [-1., 1.]:
		var inner := Vector3.INF
		var outer := Vector3.ZERO
		for i in data[0].size():
			var point: Vector3 = data[0][i]
			if point.x * side <= 0. or data[4][i] != Vector2.ZERO:
				continue
			if absf(point.x) < absf(inner.x):
				inner = point
			if absf(point.x) > absf(outer.x):
				outer = point
		var supported := inner.is_finite() and not surface.intersect_segment(outer, inner).is_empty()
		_check(supported, "%s face %d side %d unsupported stud" % [kind, face, side])
	rig.free()


func _plait_faces(kind: String) -> void:
	var rig: Node3D = load("res://assets/" + kind + ".glb").instantiate()
	STYLE.new().sculpt(rig, kind, "000302")
	var strand := rig.find_child("Tresses", true, false) as MeshInstance3D
	var data := strand.mesh.surface_get_arrays(0)
	var points: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
	var normals: PackedVector3Array = data[Mesh.ARRAY_NORMAL]
	var inverted := 0
	for i in range(0, points.size(), 3):
		var face := (points[i + 2] - points[i]).cross(points[i + 1] - points[i])
		if face.dot(normals[i] + normals[i + 1] + normals[i + 2]) <= 0.:
			inverted += 1
	_check(inverted == 0, "%s has %d inward braid and bead faces" % [kind, inverted])
	rig.free()


func _fin_fans() -> void:
	for grand in [false, true]:
		var fans := []
		for side in [-1., 1.]:
			var tool := SurfaceTool.new()
			tool.begin(Mesh.PRIMITIVE_TRIANGLES)
			preload("res://lineage_marks.gd").new().draw(tool, "fenn", STYLE.FIT.fenn, side, grand)
			var points: PackedVector3Array = tool.commit_to_arrays()[Mesh.ARRAY_VERTEX]
			fans.append(points)
			var bounds := AABB(points[0], Vector3.ZERO)
			for i in range(0, points.size(), 3):
				var a := points[i + 1] - points[i]
				var b := points[i + 2] - points[i]
				_check(a.cross(b).length_squared() > 1.e-16, "collapsed fin face")
			for point in points:
				bounds = bounds.expand(point)
			_check(bounds.size.z > .11 and bounds.size.x < .175, "fin depth or width")
			_check(points.size() < 2000, "fin triangle budget")
		_check(fans[0].size() == fans[1].size(), "uneven fin pair")


func _run() -> void:
	_fin_fans()
	for kind in STYLE.FIT:
		_plait_faces(kind)
		for face in 4:
			_studs(kind, face)
	await _check_clasp()
	for id in HEADS:
		var natural := _sample(id, "000000")
		if natural.is_empty():
			continue
		# Cover all five dyes and the four crown shapes.
		for code in ["000010", "000120", "000230", "000240", "000350"]:
			_sample(id, code, natural)
		# Check the shared resource after the private actor meshes were freed.
		var restored := _sample(id, "")
		_check(restored == natural, id + " leaked a draft into the default groom")
	quit(int(failed))


func _sample(id: String, code: String, natural := PackedColorArray()) -> PackedColorArray:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.spawn({"hero_id": id, "id": "0", "x": 0., "z": 0., "appearance": code}, false)
	var head := actor.rig.find_child("Cowl", true, false) as MeshInstance3D
	var tint := PackedColorArray()
	var label := id + "/" + code
	for i in head.mesh.get_surface_count():
		if not head.mesh.surface_get_material(i).resource_name.ends_with("locks"):
			continue
		var original := head.mesh.surface_get_material(i) as StandardMaterial3D
		var hair := id in ["alden", "brin", "mira", "sol", "vara"]
		var resident := MeshInstance3D.new()
		resident.mesh = head.mesh
		FINISH.cover(resident, actor.kind)
		var finish := resident.get_active_material(i) as StandardMaterial3D
		_check((finish != original) == hair, label + " incorrect resident hair finish")
		if hair:
			_check(finish.normal_texture == FINISH.STRANDS and finish.ao_texture == FINISH.STRANDS
				and finish.roughness_texture == FINISH.STRANDS, label + " lost resident strand channels")
			_check(finish.albedo_texture == original.albedo_texture, label + " changed resident albedo")
		resident.free()
		_check(FINISH.shared(original) == original and original.normal_texture != FINISH.STRANDS,
			label + " modified shared lock material")
		var source := head.mesh.surface_get_arrays(i)
		_check(tint.is_empty(), label + " extra lock surface would miss the wind shader")
		tint = source[Mesh.ARRAY_COLOR]
		_measure(source, label)
		if not natural.is_empty():
			_dye(natural, tint, int(code[4]), label)
		var tuft := head.get_node_or_null("Wisps") as MeshInstance3D
		# Oren’s crest has growth UVs but no flyaway hair.
		_check((tuft == null) == (id == "oren"), label + " unexpected wisp coverage")
		if tuft:
			var material := head.get_active_material(i) as ShaderMaterial
			_check(material != null and tuft.get_active_material(0) == material, label + " wind mismatch")
			_check(material.get_shader_parameter("bound_front") == (id in ["brin", "mira", "vara"]), label + " tie mismatch")
			_check((material.get_shader_parameter("strands") == FINISH.STRANDS) == hair,
				label + " incorrect animated strand map")
			_check((material.get_shader_parameter("has_strands") == true) == hair,
				label + " incorrect animated strand lighting")
			_check(material.get_shader_parameter("fibers") == original.albedo_texture,
				label + " changed hero albedo")
			var ribbons := tuft.mesh.surface_get_arrays(0)
			var indices: PackedInt32Array = ribbons[Mesh.ARRAY_INDEX] if ribbons[Mesh.ARRAY_INDEX] != null else PackedInt32Array()
			_check(indices.size() > ribbons[Mesh.ARRAY_VERTEX].size() * 2, label + " duplicated ribbon edges")
			if code == "000000":
				var lines: PackedVector2Array = ribbons[Mesh.ARRAY_TEX_UV]
				var five := false
				var seven := false
				for line in lines:
					five = five or absf(line.x - .4) < .002
					seven = seven or absf(line.x - 3. / 7.) < .002
				if id in ["mira", "vara", "brin"]:
					_check(five, label + " missing second ribbon on five-sided locks")
				if id == "brin":
					_check(seven, label + " missing second ribbon on seven-sided locks")
			_measure(ribbons, label + " wisps")
			var offset := _attachment(source, ribbons, label)
			if code == "000000":
				print("%s: %d lock vertices, %d ribbon vertices, max gap %.2f mm" % [
					id, tint.size(), ribbons[Mesh.ARRAY_VERTEX].size(), offset * 1000.
				])
	_check(tint.is_empty() == (id in ["rook", "kest"]), label + " unexpected locks coverage")
	actor.free()
	return tint


func _measure(data: Array, label: String) -> void:
	var points: PackedVector3Array = data[Mesh.ARRAY_VERTEX]
	var uv: PackedVector2Array = data[Mesh.ARRAY_TEX_UV]
	_check(uv.size() == points.size() and not points.is_empty(), label + " incomplete UVs")
	_check(data[Mesh.ARRAY_COLOR].size() == points.size(), label + " missing pigment")
	# The beard wraps horizontally. V starts at 1 and drops below zero on long hair.
	var tangents: PackedFloat32Array = data[Mesh.ARRAY_TANGENT]
	_check(tangents.size() == points.size() * 4, label + " missing hair tangents")
	for offset in range(0, tangents.size(), 4):
		var t := Vector3(tangents[offset], tangents[offset + 1], tangents[offset + 2])
		if not t.is_finite() or absf(t.length_squared() - 1.) > .005 or absf(tangents[offset + 3]) != 1.:
			_check(false, label + " invalid tangent at " + str(offset / 4))
			return
	var top := -INF
	var bottom := INF
	for i in uv.size():
		if not uv[i].is_finite() or not points[i].is_finite():
			_check(false, label + " invalid geometry at " + str(i))
			return
		top = maxf(top, uv[i].y)
		bottom = minf(bottom, uv[i].y)
	_check(absf(top - 1.) < .002 and bottom < .5, label + " missing roots or tips")


func _dye(natural: PackedColorArray, tint: PackedColorArray, dye: int, label: String) -> void:
	_check(natural.size() == tint.size(), label + " changed topology")
	var pigment := Color(STYLE.HAIR[dye]).srgb_to_linear()
	var errors := 0
	for i in mini(natural.size(), tint.size()):
		var wanted := pigment * clampf(.5 + natural[i].get_luminance(), .4, 1.35)
		var diff := wanted - tint[i]
		# ArrayMesh stores 8-bit vertex color, including the shaded beard.
		if maxf(absf(diff.r), maxf(absf(diff.g), absf(diff.b))) > .004:
			errors += 1
	_check(errors == 0, "%s has %d incorrectly dyed vertices" % [label, errors])


func _attachment(source: Array, ribbons: Array, label: String) -> float:
	var anchors := {}
	var base: PackedVector3Array = source[Mesh.ARRAY_VERTEX]
	var guide: PackedVector2Array = source[Mesh.ARRAY_TEX_UV]
	var tones: PackedColorArray = source[Mesh.ARRAY_COLOR]
	for i in guide.size():
		if not anchors.has(guide[i]):
			anchors[guide[i]] = []
		anchors[guide[i]].append(i)
	var pts: PackedVector3Array = ribbons[Mesh.ARRAY_VERTEX]
	var uv: PackedVector2Array = ribbons[Mesh.ARRAY_TEX_UV]
	var colors: PackedColorArray = ribbons[Mesh.ARRAY_COLOR]
	# The same UV can occur on many curls. Compare only against a nearby
	# source vertex with matching dye so a loose tip cannot borrow another hue.
	var farthest := 0.
	for i in pts.size():
		var distance := INF
		for j in anchors.get(uv[i], []):
			if tones[j] == colors[i]:
				distance = minf(distance, pts[i].distance_squared_to(base[j]))
		farthest = maxf(farthest, distance)
	_check(farthest < .020 * .020, label + " detached ribbon or lost its UV or pigment")
	return sqrt(farthest)


# Reproduce the front portrait where a brass triangle pierced the centre
# plait. The ray is in Cowl space, through the raised breastplate clasp.
func _check_clasp() -> void:
	var actor := ACTOR.new()
	root.add_child(actor)
	actor.spawn({"hero_id": "brin", "id": "actor", "x": 0., "z": 0.}, false)
	actor.set_process(false)
	var head := actor.rig.find_child("Cowl", true, false) as MeshInstance3D
	actor.bones._blink_due = 3.
	actor.bones._time = 1.21
	for frame in 27:
		actor.bones.animate(.016, 0., 0., false, false, true)
	await process_frame
	actor.bones._apply()
	var body := actor.rig.find_child("Traveler", true, false) as MeshInstance3D
	var origin := Vector3(-.00677, -.10296, .20017)
	var look := Vector3(.223, .025, 1.).normalized()
	var outer := _first_hit(head, origin + look, -look)
	var local := body.global_transform.affine_inverse() * head.global_transform
	var plate := _first_hit(body, local * (origin + look), local.basis * -look)
	actor.free()
	_check(is_finite(outer) and is_finite(plate), "Clasp ray missed the mesh")
	print("Centre braid clearance in head space %.2f mm" % ((plate - outer) * 1000.))
	_check(plate - outer > .005, "Insufficient clearance over Brin’s breastplate")


func _first_hit(part: MeshInstance3D, origin: Vector3, ray: Vector3) -> float:
	var pts := part.mesh.get_faces()
	var best := INF
	for i in range(0, pts.size(), 3):
		var hit = Geometry3D.ray_intersects_triangle(
			origin * 1000., ray, pts[i] * 1000., pts[i+1] * 1000., pts[i+2] * 1000.
		)
		if hit != null:
			best = minf(best, origin.distance_to(hit / 1000.) / ray.length())
	return best
