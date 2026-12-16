extends Node3D

const Carving := preload("res://wild_carving.gd")
const SLATE := ["30565c", "446b71", "486573", "597b7c", "375059"]
var swarm := preload("res://pollinators.gd").new()


func build(wood: Material) -> void:
	var frame := Carving.new("Honeyhill")
	for side in [-1., 1.]:
		_eave(frame, side)
		_flowers(frame, side)
	for i in 5:
		frame.slab(Vector3(0, .48, -2.32 + i * .24), Vector3(2.76, .12, .23), "a36a3c")
	frame.slab(Vector3(0, 1.76, -1.26), Vector3(2.94, .19, .17), "75432b")
	frame.slab(Vector3(0, 2.6, -1.86), Vector3(.16, .14, 1.96), "c98b46")
	for row in 3:
		frame.slab(Vector3(0, 1.92 + row * .21, -1.26), Vector3(2.15 - row * .71, .2, .09), "98552e")
	for i in 7:
		var p := Vector3(0, 2.02, -1.17)
		if i:
			p += Vector3.UP.rotated(Vector3.BACK, i * TAU / 6.) * .15
		frame.beam(p, p + Vector3.BACK * .045, .098, "efaf42", .092, 6)
		frame.beam(p, p + Vector3.BACK * .05, .077, "a24d11", .077, 6)
	for i in 3:
		for j in 7:
			var start := Vector3((i - 1) * .79, .54 + .091 * j, -1.77)
			var width := .34 - pow(j / 7., 3.) * .26
			frame.beam(start, start + Vector3.UP * .096, width, "cd944a" if j % 2 else "edbb68", maxf(.09, .34 - pow((j + 1) / 7., 3.) * .26), 12)
		frame.slab(Vector3((i - 1) * .79, .65, -1.44), Vector3(.12, .13, .05), "372219")
	for i in 5:
		var offset := (i - 2) * .208
		frame.slab(Vector3(offset, .017, 0), Vector3(.2, .042, 1.05 - absf(offset)), "85562f" if i % 2 else "996a41")
	for i in 14:
		var p := Vector3.RIGHT.rotated(Vector3.UP, TAU * i / 14.) * .59
		frame.slab(p, Vector3(.085, .12, .27), "78462d", TAU * i / 14.)
	var shelter := MeshInstance3D.new()
	shelter.mesh = frame.finish()
	shelter.material_override = wood
	shelter.visibility_range_end = 42.
	add_child(shelter)
	preload("res://harvest_contact.gd").attach(shelter)
	swarm.mount(self, Color("fff3bc"))


func _eave(frame: Carving, side: float) -> void:
	for z in [-2.38, -1.26]:
		var foot := Vector3(side * 1.23, -.15, z)
		frame.slab(foot + Vector3.UP * .96, Vector3(.16, 1.92, .16), "845232")
		frame.crag(foot, Vector3(.24, .44, .23), ["665955", "655a48"])
		frame.beam(foot + Vector3.UP * 1.43, Vector3(side * .74, 1.76, z), .082, "b07743")
	var slope := -side * .48
	for row in 5:
		var p := Vector3(side * (.18 + row * .32), 2.55 - row * .174, -2.62)
		for tile in 6:
			var at := p + Vector3.BACK * (.31 * tile + frame.rng.randf_range(-.014, .014))
			frame.slab(at, Vector3(.41, .083, .303), SLATE[frame.rng.randi() % SLATE.size()], 0., slope)
		frame.slab(p + Vector3.BACK * 1.75, Vector3(.39, .14, .1), "cb8746", 0., slope)


func _flowers(frame: Carving, side: float) -> void:
	for i in 25:
		var p := Vector3(side * frame.rng.randf_range(.89, 1.93), -.04, frame.rng.randf_range(-1., .66))
		var tip := p + Vector3(.08 * side, frame.rng.randf_range(.23, .58), .04)
		frame.beam(p, tip, .022, "566628", .012, 4)
		for lean in [-1., 1.]:
			frame.beam(p, p.lerp(tip, .64) + Vector3(.14 * lean, 0, .08), .063, "809436", .004, 4)
		frame.beam(tip, tip + Vector3.UP * .064, .025, "ffc340" if i % 3 else "c89adc", .081, 6)
