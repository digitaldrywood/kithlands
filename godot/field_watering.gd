extends MultiMeshInstance3D
## The spout moves with both hands. Once emitted, drops keep their own
## velocity in world space even as the gardener tips the can back.
const MOUTH := Vector3(0., .068, .616)
const GRIP := Vector3(0., .138, .195)
const STEP := 1. / 96.
const FIRST := .293
const LAST := .742
const COUNT := 44
var origins := PackedVector3Array()
var speeds := PackedVector3Array()
var emitted := 0
var previous := Vector3.ZERO
var prior_time := 0.


static func can() -> ArrayMesh:
	var body := preload("res://wild_carving.gd").new("watering")
	var y := Vector3.UP
	var z := Vector3.BACK
	var c := z * .211 - y * .068
	var brass := "efb961"
	var copper := "bc5e36"
	var patina := "317774"
	body.beam(c - y * .143, c + y * .104, .149, patina, .139, 20)
	for h in [-.143, -.115, .076, .102]:
		var r := .155 if h < 0. else .146
		body.beam(c + y * h, c + y * (h + .013), r, brass, r, 20)
	body.beam(c + y * .116, c + y * .119, .118, "282b32", .118, 20)
	# Rear wooden grip at the right palm and a bail over the open top.
	body.beam(-y * .078, y * .065, .019, "784423")
	for side: float in [-1., 1.]:
		body.beam(y * (.064 * side), c + y * (.089 * side), .014, copper)
		body.beam(GRIP, GRIP + z * (.092 * side), .016, brass)
		body.beam(GRIP + z * (.092 * side), c + z * (.127 * side) + y * .084, .012, copper)
	var heel := c + z * .111 - y * .075
	var neck := MOUTH - z * .059 - y * .016
	body.beam(heel, neck, .056, copper, .022, 12)
	body.beam(neck, MOUTH, .023, brass, .063, 14)
	body.beam(MOUTH, MOUTH + z * .008, .063, "583527", .062, 14)
	for i in 10:
		var at := MOUTH + z * .009 + y.rotated(z, TAU * i / 10.) * .042
		body.beam(at, at + z * .007, .006, brass, .002, 4)
	var mesh := body.finish()
	var finish := StandardMaterial3D.new()
	finish.vertex_color_use_as_albedo = true
	finish.roughness = .38
	finish.metallic = .32
	mesh.surface_set_material(0, finish)
	return mesh


func _init() -> void:
	top_level = true
	cast_shadow = GeometryInstance3D.SHADOW_CASTING_SETTING_OFF
	var drop := SphereMesh.new()
	drop.radius = .012
	drop.height = .042
	drop.radial_segments = 6
	drop.rings = 2
	var wet := StandardMaterial3D.new()
	wet.albedo_color = Color("8cdcf2")
	wet.emission_enabled = true
	wet.emission = Color("47839c")
	drop.material = wet
	multimesh = MultiMesh.new()
	multimesh.transform_format = MultiMesh.TRANSFORM_3D
	multimesh.mesh = drop
	multimesh.instance_count = COUNT
	origins.resize(COUNT)
	speeds.resize(COUNT)
	reset()


func reset() -> void:
	hide()
	emitted = 0
	prior_time = 0.
	multimesh.visible_instance_count = 0


func pour(tool: Node3D, soil: Vector3, time: float) -> void:
	var mouth := tool.to_global(MOUTH)
	if prior_time == 0.:
		previous = mouth
	while emitted < COUNT and FIRST + STEP * emitted <= minf(time, LAST):
		var birth := FIRST + STEP * emitted
		var ratio := clampf((birth - prior_time) / maxf(.0001, time - prior_time), 0., 1.)
		var spray := Vector3.RIGHT.rotated(Vector3.UP, emitted * 2.4)
		var origin := previous.lerp(mouth, ratio) + spray * .022
		origins[emitted] = origin
		var toward := soil - origin
		var flight := sqrt(maxf(.001, -2. * toward.y / 9.81))
		toward.y = 0.
		speeds[emitted] = (toward / flight).limit_length(2.6) + spray * .32
		emitted += 1
	previous = mouth
	prior_time = time
	var active := 0
	for i in emitted:
		var age := time - FIRST - i * STEP
		var location := origins[i] + speeds[i] * age + Vector3.DOWN * (4.905 * age * age)
		if location.y <= soil.y:
			continue
		var axis := (speeds[i] + Vector3.DOWN * (9.81 * age)).normalized()
		var spin := Basis(Quaternion(Vector3.UP, axis))
		multimesh.set_instance_transform(active, Transform3D(spin, location))
		active += 1
	multimesh.visible_instance_count = active
	visible = active > 0
