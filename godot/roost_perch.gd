extends Node3D

const BED := .82
static var models := {}
var perch := MeshInstance3D.new()


func build(coastal: bool) -> Vector3:
	if not models.has(coastal):
		var form := Roost.new("tideline" if coastal else "treeline")
		form.support(coastal)
		form.weave(coastal)
		var mesh := form.finish()
		var surface := StandardMaterial3D.new()
		surface.vertex_color_use_as_albedo = true
		surface.roughness = .92
		surface.cull_mode = BaseMaterial3D.CULL_DISABLED
		mesh.surface_set_material(0, surface)
		models[coastal] = mesh
	perch.mesh = models[coastal]
	if not perch.get_parent():
		add_child(perch)
	return Vector3(-.065, BED, .015)


class Roost extends "res://wild_carving.gd":
	func support(coastal: bool) -> void:
		var stone := ["4a4c50", "67686a", "717171", "98918a"] if coastal else ["4c4b42", "69655a", "676650", "888468"]
		var bark := ["716052", "99816c", "b89e7d", "d4bc93"] if coastal else ["38261e", "57402d", "7a5037", "a67248"]
		var heel := Vector3(-.27, -.23, .12) if coastal else Vector3(.14, -.23, -.06)
		var fork := Vector3(.09, .44, .03) if coastal else Vector3(-.06, .49, .02)
		crag(Vector3(.2, -.22, -.11), Vector3(.47, .76 if coastal else .43, .37), stone, 8)
		for i in 7:
			var radial := X.rotated(Y, i * TAU / 7.)
			var radius := rng.randf_range(.12, .28)
			crag(radial * .54 - Y * .15, Vector3(radius, radius * 1.4, radius), stone, 5)
			if not coastal:
				for j in 3:
					var moss := radial * .54 + Y * (radius * 1.4 - .16)
					moss += X.rotated(Y, TAU * j / 3.) * radius * .46
					crag(moss, Vector3(.083, .035, .064), ["495133", "59603a", "777b43"], 5)
			var knee := heel + radial * .32 + Y * rng.randf_range(.28, .46)
			beam(fork - Y * .1, knee, .118, bark[i % 3], .083, 5)
			beam(knee, radial * .76 - Y * .06, .086, bark[(i + 1) % 3], .022, 5)
		beam(heel, fork, .28, bark[0], .19, 10)
		for i in 12:
			var radial := X.rotated(Y, i * TAU / 12.)
			var toe := heel + radial * .28
			var tip := fork + radial.rotated(Y, .27) * .18
			var bend := toe.lerp(tip, .5) + radial * rng.randf_range(.01, .04)
			beam(toe, bend, .06, bark[i % 3], .04, 4)
			beam(bend, tip, .04, bark[i % 3], .02, 4)
		for i in 4:
			var radial := X.rotated(Y, i * TAU / 4. + .46)
			var knee := radial * .36 + Y * rng.randf_range(.48, .6)
			var end := radial * .56 + Y * rng.randf_range(.77, .9)
			beam(fork, knee, .185, bark[i % 3], .11, 7)
			beam(knee, end, .11, bark[1], .058, 6)
			beam(knee + radial * .06, end + radial * .22 - Y * .075, .062, bark[2], .014, 5)
			beam(knee + Y * .09, end + Y * .045, .032, bark[3], .011, 4)


	func weave(coastal: bool) -> void:
		var twig := ["65432a", "91613a", "ab814f", "765338", "966f47"]
		var straw := ["c69d57", "a07c3d", "dfbc73", "92815a"]
		var profile := [Vector2(0., .64), Vector2(.4, .7), Vector2(.557, .88), Vector2(.49, .95), Vector2(.3, BED), Vector2(0., BED)]
		var last := PackedVector3Array()
		for j in profile.size():
			var ring := PackedVector3Array()
			for i in 18:
				var p: Vector2 = profile[j]
				var warp := rng.randf_range(-.019, .019) if j in [2, 3] else 0.
				ring.append(X.rotated(Y, -TAU * i / 18.) * (p.x + warp) + Y * (p.y + warp))
			if j:
				for i in 18:
					var a := last[i - 1]
					var b := last[i]
					var c := ring[i]
					var d := ring[i - 1]
					var shade: String = ["", "49301d", "59402b", "85603e", "967144", "846237"][j]
					if j == 1:
						quad(a, c, d, a, shade)
					else:
						quad(a, b, c, d, shade)
			last = ring
		for i in 74:
			var out := X.rotated(Y, i * 2.4)
			var tangent := out.cross(Y)
			var h := rng.randf_range(.73, .96)
			var rim := out * (.45 + minf(.106, (h - .73) * .8)) + Y * h
			var span := tangent * rng.randf_range(.16, .29) + Y * rng.randf_range(-.078, .078)
			var tone: String = twig[i % twig.size()]
			beam(rim - span - out * .058, rim, .014, tone, .021, 4)
			beam(rim, rim + span - out * .054, .021, tone, .009, 4)
			if i % 4 == 0:
				beam(rim, rim + span * .77 + out * .09, .012, tone, .003, 3)
		for i in 165:
			var out := X.rotated(Y, i * 2.4)
			var r := rng.randf_range(.025, .5)
			var p := out * r + Y * (BED + rng.randf_range(.008, .029) + maxf(0., r - .28) * .72)
			var half := out.cross(Y) * rng.randf_range(.06, .16)
			var width := out * .008 + Y * .004
			var end := p + half + Y * rng.randf_range(.003, .03)
			quad(p - half, p + half * .16 - width, end, p - half * .16 + width, straw[i % 4])
		egg(Vector3(.235, .888, .073), coastal, .33)
		egg(Vector3(.183, .889, -.105), coastal, -.24)


	func egg(center: Vector3, coastal: bool, tilt: float) -> void:
		var shell := "b2c5af" if coastal else "e5d8b8"
		var last := PackedVector3Array()
		for j in 9:
			var row := PackedVector3Array()
			var lat := PI * j / 8.
			for i in 12:
				var radial := X.rotated(Y, TAU * i / 12.)
				var local := radial * (.073 * sin(lat) * (1. - .12 * cos(lat))) + Y * (.101 * cos(lat))
				row.append(center + local.rotated(Z, tilt))
			if j:
				for i in 12:
					var a := last[i - 1]
					var b := last[i]
					var c := row[i]
					var d := row[i - 1]
					if j == 1:
						quad(a, c, d, a, shell)
					else:
						quad(a, b, c, d, shell)
					if j in [2, 3, 4] and rng.randf() < .58:
						var p := (a + b + c + d) * .25
						p += center.direction_to(p) * .0015
						quad(p.lerp(a, .28), p.lerp(b, .2), p.lerp(c, .35), p.lerp(a, .28), "695443")
			last = row
