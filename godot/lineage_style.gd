extends RefCounted
## Deform a private head mesh, shading each ancestry's skin and crest surfaces.
## Never mutate shared GLB resources (portraits, residents and allies reuse them).
const FIT := preload("res://headwear.gd").FIT
const HAIR := ["", "231f29", "b65231", "d79c50", "ccd8e2", "306356"]
const SKIN := [
	Color.WHITE,
	Color(1.38, 1.29, 1.15),
	Color(1.08, .76, .59),
	Color(.48, .4, .38),
	Color(.88, 1.03, 1.37)
]
const BUILDS := [
	Vector3.ONE, Vector3(.88, 1.055, .94), Vector3(1.16, 1.02, 1.12), Vector3(1.12, .92, 1.12)
]
var details := SurfaceTool.new()


func sculpt(rig: Node3D, kind: String, code: String) -> void:
	if code.length() != 6 or code == "000000":
		return
	rig.scale *= BUILDS[int(code[0])]
	var head := rig.find_child("Cowl", true, false) as MeshInstance3D
	var fit: Vector3 = FIT[kind]
	var origin := head.mesh
	var result := ArrayMesh.new()
	var dye := int(code[4])
	var face := int(code[1])
	var style := int(code[3])
	var tone := int(code[2])
	var gem := int(code[5])
	for i in origin.get_surface_count():
		var mat := origin.surface_get_material(i)
		var surface := origin.surface_get_arrays(i)
		var skin := mat.resource_name.ends_with("skin") or mat.resource_name.ends_with("Obsidian")
		var crest := (
			mat.resource_name.ends_with("cloth")
			or mat.resource_name.ends_with("locks")
			or mat.resource_name.ends_with("Shadow leaf")
			or mat.resource_name.ends_with("kest1")
			or mat.resource_name.ends_with("Fan coral")
		)
		var verts: PackedVector3Array = surface[Mesh.ARRAY_VERTEX]
		var colors: PackedColorArray = surface[Mesh.ARRAY_COLOR]
		for j in verts.size():
			var p := verts[j]
			var height := p.y - fit.x
			p = _contour(p, height, face)
			var locks := crest and (height > .004 or p.z < 0 or absf(p.x) > fit.y * .75)
			if locks and style == 1:
				p.z -= .092 * smoothstep(.006, .097, height)
			if locks and style == 2:
				p.y += .068 * smoothstep(0, .098, height)
			verts[j] = p
			if j >= colors.size():
				continue
			if skin:
				colors[j] *= SKIN[tone]
			elif locks and dye > 0:
				var value := clampf(.5 + colors[j].get_luminance(), .4, 1.35)
				colors[j] = Color(HAIR[dye]).srgb_to_linear() * value
				colors[j].a = 1
		surface[Mesh.ARRAY_VERTEX] = verts
		surface[Mesh.ARRAY_COLOR] = colors
		result.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, surface)
		result.surface_set_material(i, mat)
	head.mesh = result
	var eyes := head.get_node_or_null("Expression") as MeshInstance3D
	if eyes and face:
		_scale_eyes(eyes, fit.x, face)
	if style != 3 and gem == 0:
		return
	details.begin(Mesh.PRIMITIVE_TRIANGLES)
	details.set_uv(Vector2.ZERO)
	for sign_x in [-1., 1.]:
		var x: float = fit.y * sign_x
		if style == 3:
			var hue := Color(HAIR[dye]) if dye else Color("673d2a")
			_plait(fit, x, hue)
		# Markings are painted on the face; only free strands and hanging
		# ornaments move. All three can be present in this one surface.
		details.set_uv(Vector2.ZERO)
		if gem >= 4:
			preload("res://lineage_marks.gd").new().draw(details, kind, fit, sign_x, gem == 5)
		elif gem:
			var tint := Color(["", "ebc372", "ff892e", "47e3b0"][gem])
			for j in gem:
				details.set_uv(Vector2((j + 1) / 3., 2.))
				_bead(
					Vector3(x * .95, fit.x - .03 - j * .023, fit.z * .66),
					Vector3(.011, .016, .012),
					tint
				)
	var trim := MeshInstance3D.new()
	if style == 3 or gem in [1, 2, 3]:
		trim.name = "Tresses"
	trim.mesh = details.commit()
	var finish := StandardMaterial3D.new()
	finish.vertex_color_use_as_albedo = true
	finish.cull_mode = BaseMaterial3D.CULL_DISABLED
	trim.material_override = finish
	head.add_child(trim)


func _bead(center: Vector3, size: Vector3, col: Color) -> void:
	details.set_color(col.srgb_to_linear())
	for j in 8:
		var a := j * TAU / 8.
		var b := (j + 1) * TAU / 8.
		for sign_y in [-1., 1.]:
			for n in [Vector3(sin(a), 0, cos(a)), Vector3(sin(b), 0, cos(b)), Vector3.UP * sign_y]:
				details.set_normal(n)
				details.add_vertex(center + size * n)


func _contour(p: Vector3, height: float, face: int) -> Vector3:
	var jaw := smoothstep(.01, .105, -height)
	var cheek := 1.0 - smoothstep(0, .06, absf(height + .04))
	if face == 1:
		p.x *= 1 + .18 * cheek
		p.z += .013 * cheek * smoothstep(.025, .07, absf(p.x))
	elif face == 2:
		p.x *= 1 + .26 * jaw
		p.z += .016 * jaw
	elif face == 3:
		p.x *= 1 - .14 * jaw
		p.y -= .016 * jaw
	return p


# Morph keys are normalized (absolute) vertex positions. Run the same contour
# on all three states so that blinking still meets the customized orbital rim.
func _scale_eyes(eyes: MeshInstance3D, height: float, face: int) -> void:
	var origin := eyes.mesh as ArrayMesh
	var shaped := ArrayMesh.new()
	shaped.blend_shape_mode = origin.blend_shape_mode
	for j in origin.get_blend_shape_count():
		shaped.add_blend_shape(origin.get_blend_shape_name(j))
	for i in origin.get_surface_count():
		var surface := origin.surface_get_arrays(i)
		var shapes := origin.surface_get_blend_shape_arrays(i)
		_contour_surface(surface, height, face)
		for shape in shapes:
			_contour_surface(shape, height, face)
		shaped.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, surface, shapes)
		shaped.surface_set_material(i, origin.surface_get_material(i))
	eyes.mesh = shaped


func _contour_surface(surface: Array, height: float, face: int) -> void:
	var points: PackedVector3Array = surface[Mesh.ARRAY_VERTEX]
	for i in points.size():
		points[i] = _contour(points[i], points[i].y - height, face)
	surface[Mesh.ARRAY_VERTEX] = points


func _plait(fit: Vector3, x: float, hue: Color) -> void:
	# Three interlocking ropes. Alternate over and under the neighboring lock
	# and tighten progressively from the temples down to the gold tie.
	var tip := Vector3.ZERO

	for strand in 3:
		var path := PackedVector3Array()
		for i in 49:
			var t := i / 48.
			var phase := t * TAU * 3.3 + strand * TAU / 3.
			var reach := x * (.64 + .43 * sin(t * PI * .8))
			tip = Vector3(reach, fit.x + .095 - .341 * t, fit.z * (.56 + .26 * t))
			path.append(tip + Vector3(cos(phase), 0, sin(phase * 2.) * .52) * (.027 - .017 * t))
		var previous := PackedVector3Array()
		var along := Vector3.RIGHT
		for i in path.size():
			var axis := (path[mini(i + 1, 48)] - path[maxi(0, i - 1)]).normalized()
			var normal := axis.cross(along).normalized()
			along = normal.cross(axis)
			var ring := PackedVector3Array()
			for j in 6:
				var angle := j * TAU / 6.
				ring.append(
					(along * cos(angle) + normal * sin(angle)) * (.027 - .017 * i / 48.) * .65
				)
			if i > 0:
				for j in 6:
					for corner: int in [0, 1, 2, 2, 1, 3]:
						var k := (j + corner % 2) % 6
						var dir := previous[k] if corner < 2 else ring[k]
						var shade := .73 + .14 * cos(k * TAU / 6.) + .09 * strand
						details.set_color(hue.srgb_to_linear() * Color(shade, shade, shade))
						details.set_normal(dir.normalized())
						details.set_uv(Vector2((i - 1 if corner < 2 else i) / 48., 0.))
						details.add_vertex(path[i - 1 if corner < 2 else i] + dir)
			previous = ring
	details.set_uv(Vector2(1., 1.))
	_bead(tip, Vector3(.022, .017, .022), Color("deb570"))
