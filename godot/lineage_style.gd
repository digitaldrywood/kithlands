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
# Match the midtones of the natural locks, basalt, bark or plumage.
const NATURAL = {
	"hero": "45251b",
	"rook": "4c3441",
	"brin": "a84622",
	"mira": "c48c49",
	"vara": "bfc9e4",
	"sol": "2e243a",
	"kest": "52572b",
	"fenn": "25819a",
	"oren": "80462a",
}
const BUILDS := [
	Vector3.ONE, Vector3(.88, 1.055, .94), Vector3(1.16, 1.02, 1.12), Vector3(1.12, .92, 1.12)
]
var details := SurfaceTool.new()
var _heads := {}
var _expressions := {}
var _blinks := {}


func _head_surface(origin: Mesh, index: int, kind: String, height: float, face: int, style: int) -> Array:
	if not _heads.has(origin):
		_heads[origin] = {}
	var surfaces: Dictionary = _heads[origin]
	var base := Vector3i(index, 0, 0)
	if not surfaces.has(base):
		surfaces[base] = origin.surface_get_arrays(index)
	var key := Vector3i(index, face, style)
	if not surfaces.has(key):
		var shaped: Array = _copy_channels(surfaces[base], [Mesh.ARRAY_VERTEX, Mesh.ARRAY_NORMAL, Mesh.ARRAY_TANGENT])
		_contour_surface(shaped, height, face, kind, style)
		surfaces[key] = shaped
	return _copy_channels(surfaces[key], [Mesh.ARRAY_VERTEX, Mesh.ARRAY_COLOR])


func _copy_channels(surface: Array, channels: Array) -> Array:
	var copy := surface.duplicate()
	for channel in channels:
		if surface[channel] != null:
			copy[channel] = surface[channel].duplicate()
	return copy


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
	var dye_color := Color(HAIR[dye]).srgb_to_linear() if dye else Color.WHITE
	var style := int(code[3])
	var sculpted := kind in ["rook", "fenn"] and style != 0
	var tone := int(code[2])
	var gem := int(code[5])
	for i in origin.get_surface_count():
		var mat := origin.surface_get_material(i)
		var surface := _head_surface(origin, i, kind, fit.x, face, style if sculpted else 0)
		var skin := mat.resource_name.ends_with("skin") or mat.resource_name.ends_with("Obsidian")
		# Strand UVs also mark the beard, moustache and flyaway hair below
		# the hairline. Only the upper locks are swept back by a hairstyle.
		var fibers := mat.resource_name.ends_with("locks")
		var crest := (
			mat.resource_name.ends_with("cloth")
			or fibers
			or mat.resource_name.ends_with("Shadow leaf")
			or mat.resource_name.ends_with("kest1")
			or mat.resource_name.ends_with("Fan coral")
		)
		if (not skin or not tone) and (not crest or (style not in [1, 2] and not dye)):
			result.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, surface)
			result.surface_set_material(i, mat)
			continue
		var verts: PackedVector3Array = surface[Mesh.ARRAY_VERTEX]
		var colors: PackedColorArray = surface[Mesh.ARRAY_COLOR]
		var sweep := not sculpted and style in [1, 2]
		for j in verts.size():
			if skin:
				if j < colors.size():
					colors[j] *= SKIN[tone]
				continue
			var p := verts[j]
			var height := p.y - fit.x
			var locks := crest and (height > .004 or p.z < 0 or absf(p.x) > fit.y * .75)
			# Hold the hairline against the brow. Moving the entire cap
			# backwards exposes the skull at the forehead and temples.
			if locks and sweep:
				var crown := smoothstep(.023, .168, height)
				var rear := 1. - smoothstep(-fit.z, .63 * fit.z, p.z)
				var lift := crown * (.43 + .57 * rear)
				if style == 1:
					p.z -= lift * .088
					p.x += lift * .028
					p.y += crown * .007
					p.x *= 1. - lift * .081
				else:
					p.y += crown * .056
					p.z += lift * .016
					p.x *= 1. - crown * .12
			verts[j] = p
			if j >= colors.size():
				continue
			if dye > 0 and (locks or fibers or (crest and kind == "brin" and height > -.026)):
				var value := clampf(.5 + colors[j].get_luminance(), .4, 1.35)
				colors[j] = dye_color * value
				colors[j].a = 1
		surface[Mesh.ARRAY_VERTEX] = verts
		surface[Mesh.ARRAY_COLOR] = colors
		result.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, surface)
		result.surface_set_material(i, mat)
	head.mesh = result
	var eyes := head.get_node_or_null("Expression") as MeshInstance3D
	if eyes and (face or tone):
		_scale_eyes(eyes, fit.x, face, tone)
	if style != 3 and gem == 0:
		return
	details.begin(Mesh.PRIMITIVE_TRIANGLES)
	details.set_uv(Vector2.ZERO)
	for sign_x in [-1., 1.]:
		var x: float = fit.y * sign_x
		if style == 3:
			var hue := Color(HAIR[dye]) if dye else Color(NATURAL[kind])
			_plait(fit, x, hue, kind)
		# Markings are painted on the face; only free strands and hanging
		# ornaments move. All three can be present in this one surface.
		details.set_uv(Vector2.ZERO)
		if gem >= 4:
			preload("res://lineage_marks.gd").new().draw(details, kind, fit, sign_x, gem == 5)
		elif gem:
			var tint := Color(["", "ebc372", "ff892e", "47e3b0"][gem])
			var stud := Vector3(x * .87, fit.x - .04, fit.z * .1)
			_bead(stud, Vector3(fit.y * .19, .008, .009), Color("d6ab68"))
			for j in gem:
				details.set_uv(Vector2((j + 1) / 3., 2.))
				_bead(
					Vector3(x, stud.y - .01 - j * .023, stud.z),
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
			var start := b if sign_y > 0. else a
			var end := a if sign_y > 0. else b
			for n in [Vector3(sin(start), 0, cos(start)), Vector3(sin(end), 0, cos(end)), Vector3.UP * sign_y]:
				details.set_normal(n)
				details.add_vertex(center + size * n)


func _contour(p: Vector3, height: float, face: int) -> Vector3:
	# Let the jaw taper into the throat without moving the collar attachment.
	return _contour_frame(p, height, face).origin


# Morph keys are normalized (absolute) vertex positions. Run the same contour
# on all states so that blinking still meets the customized orbital rim.
func _scale_eyes(eyes: MeshInstance3D, height: float, face: int, tone: int) -> void:
	var origin := eyes.mesh as ArrayMesh
	var variant := [origin, height, face, tone]
	if _expressions.has(variant):
		eyes.mesh = _expressions[variant]
		return
	var shaped := ArrayMesh.new()
	shaped.blend_shape_mode = origin.blend_shape_mode
	for j in origin.get_blend_shape_count():
		shaped.add_blend_shape(origin.get_blend_shape_name(j))
	for i in origin.get_surface_count():
		var surface := _head_surface(origin, i, "", height, face, 0)
		var key := [origin, height, i, face]
		if not _blinks.has(key):
			var states := origin.surface_get_blend_shape_arrays(i)
			if face:
				var frames: Dictionary[Vector3, Transform3D] = {}
				for shape in states:
					_contour_surface(shape, height, face, "", 0, frames)
			_blinks[key] = states
		if tone:
			# Moving skin uses the fourth repeat of the grain tile. Keep the
			# whites, iris, lashes and highlights independent of complexion.
			var uv: PackedVector2Array = surface[Mesh.ARRAY_TEX_UV]
			var colors: PackedColorArray = surface[Mesh.ARRAY_COLOR]
			for j in mini(uv.size(), colors.size()):
				if uv[j].x > 3.:
					colors[j] *= SKIN[tone]
			surface[Mesh.ARRAY_COLOR] = colors
		shaped.add_surface_from_arrays(Mesh.PRIMITIVE_TRIANGLES, surface, _blinks[key])
		shaped.surface_set_material(i, origin.surface_get_material(i))
	eyes.mesh = shaped
	_expressions[variant] = shaped


func _slope(low: float, high: float, value: float) -> float:
	var t := clampf((value - low) / (high - low), 0., 1.)
	return 6. * t * (1. - t) / (high - low)


func _contour_frame(p: Vector3, height: float, face: int) -> Transform3D:
	if face == 1:
		var y := height + .04
		var cheek := 1. - smoothstep(0., .06, absf(y))
		var change := -signf(y) * _slope(0., .06, absf(y))
		var width := 1. + .11 * cheek
		var x := p.x * width
		var ridge := smoothstep(.025, .07, absf(x))
		var reach := .008 * cheek * signf(x) * _slope(.025, .07, absf(x))
		var shear := p.x * .11 * change
		return Transform3D(
			Vector3(width, 0., width * reach),
			Vector3(shear, 1., .008 * change * ridge + shear * reach),
			Vector3.BACK,
			Vector3(x, p.y, p.z + .008 * cheek * ridge)
		)
	if face != 2 and face != 3:
		return Transform3D(Basis.IDENTITY, p)
	var jaw := smoothstep(.01, .105, -height) * (1. - smoothstep(.16, .23, -height))
	var change := _slope(.16, .23, -height) - _slope(.01, .105, -height)
	var spread := .16 if face == 2 else -.085
	var falloff := 1. / sqrt(1. + p.x * p.x / (.12 * .12))
	var delta := Vector3(spread * p.x * falloff, 0., 0.)
	if face == 2:
		delta.z = .009
	else:
		delta.y = -.009
	return Transform3D(
		Vector3.RIGHT * (1. + spread * falloff * falloff * falloff * jaw),
		Vector3.UP + delta * change,
		Vector3.BACK,
		p + delta * jaw
	)


func _crest_frame(p: Vector3, h: float, kind: String, style: int) -> Transform3D:
	var reef := kind == "fenn"
	var top := .12 if reef else .18
	var weight := smoothstep(.02, top, h)
	var gradient := _slope(.02, top, h)
	var cut: Vector3
	match style:
		1:
			cut = Vector3(-.19, -.032, -.085 if reef else -.14)
		2:
			cut = Vector3(.22 if reef else -.21, .069 if reef else .082, .031)
		_:
			cut = Vector3(.32, -.019, -.035)
	var offset := Vector3(p.x * cut.x, cut.y, cut.z)
	var depth := 1.
	if reef and style == 1:
		depth += weight * cut.z * _slope(-.26, -.01, p.z)
		offset.z *= smoothstep(-.26, -.01, p.z)
	return Transform3D(
		Vector3.RIGHT * (1. + weight * cut.x),
		Vector3.UP + offset * gradient,
		Vector3.BACK * depth,
		p + offset * weight
	)


func _contour_surface(surface: Array, height: float, face: int, kind := "", style := 0, frames: Dictionary[Vector3, Transform3D] = {}) -> void:
	var points: PackedVector3Array = surface[Mesh.ARRAY_VERTEX]
	var normals: PackedVector3Array = surface[Mesh.ARRAY_NORMAL] if surface[Mesh.ARRAY_NORMAL] != null else PackedVector3Array()
	var tangents: PackedFloat32Array = surface[Mesh.ARRAY_TANGENT] if surface[Mesh.ARRAY_TANGENT] != null else PackedFloat32Array()
	for i in points.size():
		var p := points[i]
		var h := p.y - height
		var pose: Transform3D
		if style and h > .02:
			pose = _crest_frame(p, h, kind, style)
		elif face and h > -.23 and h < .02 and (h > -.10 if face == 1 else h < -.01):
			if frames.has(p):
				pose = frames[p]
			else:
				pose = _contour_frame(p, h, face)
				frames[p] = pose
		else:
			continue
		points[i] = pose.origin
		if normals.is_empty():
			continue
		var frame := pose.basis
		var n: Vector3 = (frame.inverse().transposed() * normals[i]).normalized()
		normals[i] = n
		if not tangents.is_empty():
			var k := i * 4
			var t := Vector3(tangents[k], tangents[k + 1], tangents[k + 2])
			t = (frame * t).slide(n).normalized()
			tangents[k] = t.x
			tangents[k + 1] = t.y
			tangents[k + 2] = t.z
	surface[Mesh.ARRAY_VERTEX] = points
	if not normals.is_empty():
		surface[Mesh.ARRAY_NORMAL] = normals
	if not tangents.is_empty():
		surface[Mesh.ARRAY_TANGENT] = tangents


func _plait(fit: Vector3, x: float, hue: Color, kind: String) -> void:
	# Three interlocking ropes. Alternate over and under the neighboring lock
	# and tighten progressively from the temples down to the gold tie.
	var tip := Vector3.ZERO
	var temple := .67 if kind in ["hero", "mira", "vara"] else .76
	var length := .29 if kind in ["brin", "rook", "sol"] else .337
	var strand_width := .013 if kind in ["mira", "vara"] else .017
	var depth := .49 if kind in ["fenn", "kest"] else .31
	var side := signf(x)

	for strand in 3:
		var path := PackedVector3Array()
		for i in 49:
			var t := i / 48.
			var phase := t * TAU * 3.3 + strand * TAU / 3.
			var root := smoothstep(0., .38, t)
			var reach := x * (temple * (.78 + .56 * root) + .047 * sin(7. * t + side))
			var drop := fit.x + .054 - length * t + .008 * side * t
			var front := fit.z * (depth + .23 * root + .58 * t + .051 * sin(8. * t))
			# Turn the lower plait over the raised collar. Keep the temple and
			# earring anchors unchanged and carry the metal binding with the lock.
			if kind in ["hero", "mira", "vara"]:
				var curl := smoothstep(.58, 1., t)
				front += (.032 if kind == "hero" else .019) * curl
				drop += .016 * curl
			elif kind == "fenn":
				# The swimming stroke rotates the left tie onto a high lapel.
				drop += .036 * smoothstep(.56, 1., t)
			tip = Vector3(reach, drop, front)
			var width := strand_width * (.24 + .76 * root - .48 * t)
			path.append(tip + Vector3(cos(phase), 0, sin(phase * 2.) * .61) * width)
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
					(
						(along * cos(angle) + normal * sin(angle))
						* strand_width
						* (.45 + .33 * smoothstep(0., .36, i / 48.) - .40 * i / 48.)
					)
				)
			if i > 0:
				for j in 6:
					var next := (j + 1) % 6
					var delta := path[i] - path[i - 1]
					var diagonal := previous[next] - delta - ring[j]
					var upper := (previous[next] - previous[j]).cross(diagonal)
					var lower := (ring[next] - ring[j]).cross(diagonal)
					var first := [0, 2, 1] if upper.dot(previous[j] + previous[next] + ring[j]) < 0. else [0, 1, 2]
					var second := [2, 3, 1] if lower.dot(ring[j] + ring[next] + previous[next]) < 0. else [2, 1, 3]
					for corner: int in first + second:
						var k := (j + corner % 2) % 6
						var dir := previous[k] if corner < 2 else ring[k]
						var shade := .73 + .14 * cos(k * TAU / 6.) + .09 * strand
						details.set_color(hue.srgb_to_linear() * Color(shade, shade, shade))
						details.set_normal(dir.normalized())
						details.set_uv(
							Vector2((i - 1 if corner < 2 else i) / 48., (j + corner % 2) / 18.)
						)
						details.add_vertex(path[i - 1 if corner < 2 else i] + dir)
			previous = ring
	details.set_uv(Vector2(1., 1.))
	_bead(tip, Vector3(.015, .013, .015), Color("deb570"))
