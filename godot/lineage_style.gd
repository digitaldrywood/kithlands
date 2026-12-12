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
			or mat.resource_name.ends_with("Shadow leaf")
			or mat.resource_name.ends_with("kest1")
			or mat.resource_name.ends_with("Fan coral")
		)
		var verts: PackedVector3Array = surface[Mesh.ARRAY_VERTEX]
		var colors: PackedColorArray = surface[Mesh.ARRAY_COLOR]
		for j in verts.size():
			var p := verts[j]
			var height := p.y - fit.x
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
	if style != 3 and gem == 0:
		return
	details.begin(Mesh.PRIMITIVE_TRIANGLES)
	for sign_x in [-1., 1.]:
		var x: float = fit.y * sign_x
		if style == 3:
			var hue := Color(HAIR[dye]) if dye else Color("673d2a")
			for i in 13:
				var t := i / 12.
				var p := Vector3(
					x * (.68 + .41 * sin(t * PI * .8)), fit.x + .078 - t * .31, .05 + t * .053
				)
				var r := .036 - t * .017
				for strand in [-1., 1.]:
					var offset: Vector3 = Vector3(cos(i * 1.85), 0, sin(i * 1.85)) * strand * r * .4
					_bead(
						p + offset,
						Vector3(r * .78, r, r * .74),
						hue.lightened(.06) if strand > 0 else hue
					)
			_bead(Vector3(x * .92, fit.x - .234, .105), Vector3(.021, .016, .022), Color("deb570"))
		if gem:
			var tint := Color(["", "ebc372", "ff892e", "47e3b0"][gem])
			for j in gem:
				_bead(
					Vector3(x * .95, fit.x - .03 - j * .023, fit.z * .66),
					Vector3(.011, .016, .012),
					tint
				)
	var trim := MeshInstance3D.new()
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
