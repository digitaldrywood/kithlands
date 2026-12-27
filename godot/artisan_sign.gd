extends "res://wild_carving.gd"

const REEF_GLASS := """
shader_type spatial;
varying vec3 relief;
void vertex() {
	relief = VERTEX;
}
void fragment() {
	float inset = step(.082, relief.z);
	float liquid = inset * smoothstep(.12, .28, COLOR.g - COLOR.r);
	float shell = inset * smoothstep(.38, .75, COLOR.r);
	float rim = smoothstep(.35, .7, abs(relief.x) + abs(relief.y + .1));
	vec3 glow = vec3(.012,.48,.41) * liquid + vec3(.18,.26,.24) * shell;
	glow += vec3(.04,.086,.078) * rim * COLOR.r;
	ALBEDO = COLOR.rgb;
	EMISSION = OUTPUT_IS_SRGB ? sqrt(glow) * .76 : glow;
	METALLIC = .14 * (1. - liquid);
	ROUGHNESS = mix(.58,.24,liquid);
}
"""
const IRON := "403831"
const BRASS := "d59a50"
const IVORY := "fff1c1"
const HONEY := "ffc558"
const ENAMEL := {
	"alden": "513124", "rook": "612721", "mira": "432540",
	"brin": "243855", "kest": "193c2c", "fenn": "10414a",
	"vara": "39315b", "oren": "384521", "sol": "532330"
}
const BOARD := [
	-52.5, 20, -39, 34, 39, 34, 52.5, 20, 52.5, -15, 40, -31,
	17, -37, 0, -45, -17, -37, -40, -31, -52.5, -15
]


static func build(parent: Node3D, kind: String, region: String) -> Node3D:
	var carving := new(region)
	carving._mounting()
	carving._relief(BOARD, -.055, .03, "633b24")
	carving._relief(BOARD, .03, .049, BRASS, .965)
	carving._relief(BOARD, .049, .057, IRON, .9)
	carving._relief(BOARD, .057, .064, ENAMEL.get(region, "25373f"), .856)
	for side in [-1., 1.]:
		carving._stud(side * .407, -.1, .026)
	carving._stud(0, -.443, .024)
	match kind:
		"mail":
			carving._letter(Vector3(0, -.1, .064), 1.)
		"cook":
			carving._kettle()
		"forge":
			carving._anvil()
		"alchemy":
			carving._flask()
		"craft":
			carving._spool()
		_:
			push_warning("Missing workshop emblem for " + kind)
	return carving._attach(parent, "PostSign" if kind == "mail" else "TradeSign", region, kind)


static func mailbox(parent: Node3D, region: String) -> MeshInstance3D:
	var carving := new(region)
	carving.slab(Vector3.ZERO, Vector3(1., .52, .22), ENAMEL[region])
	for face: float in [-1., 1.]:
		carving.slab(Vector3(0, .25 * face, 0), Vector3(1.076, .05, .288), BRASS)
		carving.slab(Vector3(0, .174, .116 * face), Vector3(.71, .06, .02), "191319")
		carving._letter(Vector3(0, -.044, .11 * face), face)
	var box := carving._attach(parent, "Mailbox", region, "mail")
	box.scale = Vector3(.755, .82, 1.)
	box.position = Vector3(-.732, 2.709, -.24)
	return box


func _attach(parent: Node3D, label: String, region: String, kind: String) -> MeshInstance3D:
	var emblem := MeshInstance3D.new()
	emblem.name = label
	emblem.mesh = finish()
	if region == "fenn" and kind == "alchemy":
		var glass := ShaderMaterial.new()
		glass.shader = Shader.new()
		glass.shader.code = REEF_GLASS
		emblem.material_override = glass
	else:
		var finish_material := StandardMaterial3D.new()
		finish_material.vertex_color_use_as_albedo = true
		finish_material.roughness = .58
		finish_material.metallic = .14
		emblem.material_override = finish_material
	parent.add_child(emblem)
	return emblem


func _letter(origin: Vector3, face: float) -> void:
	slab(origin + Vector3(0, 0, .016 * face), Vector3(.68, .346, .036), IVORY)
	for side: float in [-1., 1.]:
		slab(origin + Vector3(.159 * side, .066, .041 * face), Vector3(.368, .039, .02), IRON, 0, side * .5)
	slab(origin + Vector3(0, -.028, .059 * face), Vector3(.129, .129, .04), "c32b1a", 0, PI / 4)


func _mounting() -> void:
	slab(Vector3(0, .35, -.91), Vector3(.16, .4, .08), IRON)
	slab(Vector3(0, .5, -.41), Vector3(.08, .08, 1.), IRON)
	beam(Vector3(0, .204, -.89), Vector3(0, .5, -.32), .036, IRON)
	slab(Vector3(0, .5, 0), Vector3(.79, .06, .06), IRON)
	slab(Vector3(0, .5, .09), Vector3(.1, .1, .08), BRASS)
	for side: float in [-1., 1.]:
		var x := side * .304
		slab(Vector3(x, .365, 0), Vector3(.038, .29, .035), IRON)
		slab(Vector3(x, .5, 0), Vector3(.065, .088, .082), BRASS)
		slab(Vector3(x, .255, 0), Vector3(.074, .075, .07), BRASS)


func _stud(x: float, y: float, radius: float) -> void:
	slab(Vector3(x, y, .074), Vector3(radius * 2, radius * 2, .034), BRASS, 0, PI / 4)


func _relief(outline: Array, back: float, front: float, color: String, scale := 1.) -> void:
	var polygon := PackedVector2Array()
	for i in range(0, outline.size(), 2):
		polygon.append(Vector2(outline[i], outline[i + 1]) * (.01 * scale) - Vector2(0, .1))
	if Geometry2D.is_polygon_clockwise(polygon):
		polygon.reverse()
	var points := PackedVector3Array()
	for p in polygon:
		points.append(Vector3(p.x, p.y, front))
	var depth := Z * (front - back)
	for i in points.size():
		var a := points[i - 1]
		var b := points[i]
		quad(a, b, b - depth, a - depth, "96522b" if color != IRON else IRON)
	var indices := Geometry2D.triangulate_polygon(polygon)
	for i in range(0, indices.size(), 3):
		var a := points[indices[i]]
		var b := points[indices[i + 1]]
		var c := points[indices[i + 2]]
		quad(a, c, b, a, color)
		if back < 0:
			quad(a - depth, b - depth, c - depth, a - depth, color)


func _kettle() -> void:
	_relief([
		-33, 4, 33, 4, 33, -2, 26, -2, 24, -13, 16, -21,
		-16, -21, -24, -13, -26, -2, -33, -2
	], .064, .092, HONEY)
	slab(Vector3(0, -.058, .095), Vector3(.65, .038, .023), IVORY)
	for x: float in [-.127, 0., .127]:
		var y := .138 if x == 0. else .097
		beam(Vector3(x, -.01, .083), Vector3(x - .03, y * .49, .083), .022, IVORY)
		beam(Vector3(x - .03, y * .49, .083), Vector3(x + .025, y, .083), .022, IVORY, .004)


func _anvil() -> void:
	_relief([
		-33, 1, 30, 1, 30, -7, 18, -7, 10, -13, 11, -17, 21, -20, 21, -24,
		-18, -24, -18, -20, -8, -17, -7, -11, -12, -8, -23, -7
	], .064, .095, IVORY)
	slab(Vector3(.079, .032, .084), Vector3(.414, .05, .04), HONEY, 0, .26)
	slab(Vector3(-.132, -.001, .096), Vector3(.14, .226, .052), HONEY, 0, .26)


func _flask() -> void:
	_relief([
		-11, 23, 11, 23, 11, 17, 7, 17, 7, 8, 22, -10, 23, -18,
		17, -24, -17, -24, -23, -18, -22, -10, -7, 8, -7, 17, -11, 17
	], .064, .089, IVORY)
	_relief([-10, -2, 10, 1, 18, -13, 15, -19, -15, -19, -18, -13], .089, .103, "29bfb7")
	_stud(.204, .022, .033)
	_stud(.286, -.058, .018)
	_stud(-.239, -.024, .022)


func _spool() -> void:
	slab(Vector3(-.061, -.11, .08), Vector3(.279, .35, .032), "e87c37")
	for y: float in [-.3, .08]:
		slab(Vector3(-.061, y, .088), Vector3(.398, .069, .05), IVORY)
	for i in 4:
		slab(Vector3(-.061, -.22 + .071 * i, .101), Vector3(.28, .036, .021), HONEY, 0, .18)
	_relief([15, -22, 21, 17, 24, 21, 29, 20, 31, 16, 29, 12], .064, .096, IVORY)
	slab(Vector3(.261, .055, .1), Vector3(.028, .055, .012), IRON, 0, -.28)
