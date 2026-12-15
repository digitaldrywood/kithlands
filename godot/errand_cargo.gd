extends Node3D

static var models := {}
var parcel := MeshInstance3D.new()


func build(id: String) -> void:
	if not parcel.get_parent():
		add_child(parcel)
	if id not in ["alden", "oren"]:
		parcel.mesh = null
		return
	if not models.has(id):
		var maker := Carrier.new(id)
		if id == "alden":
			maker.basket()
		else:
			maker.cup()
		var mesh := maker.finish()
		var finish := StandardMaterial3D.new()
		finish.vertex_color_use_as_albedo = true
		finish.cull_mode = BaseMaterial3D.CULL_DISABLED
		finish.roughness = .78
		mesh.surface_set_material(0, finish)
		models[id] = mesh
	parcel.mesh = models[id]


class Carrier extends "res://wild_carving.gd":
	func rim(y: float, rx: float, rz: float, strands: int) -> void:
		for j in strands:
			var last := Vector3.ZERO
			for i in 33:
				var a := TAU * i / 32.
				var twist := sin(8. * a + PI * j) * .004
				var p := Vector3((rx + twist) * sin(a), y + .004 * cos(8. * a + PI * j), (rz + twist) * cos(a))
				if i:
					beam(last, p, .006, "c3833f" if j == 0 else "f3bd6f", .006, 4)
				last = p


	func handle(radius: float, bottom: float, top: float, color: String) -> void:
		var last := X * radius + Y * bottom
		for i in range(1, 25):
			var a := PI * i / 24.
			var p := X * radius * cos(a) + Y * lerpf(bottom, top, sin(a))
			beam(last, p, .009, color, .009, 7)
			if i in [1, 2, 23, 24] or i in range(10, 16):
				beam(last, last.lerp(p, .68), .011, "c99855", .011, 7)
			last = p


	func reed(i: int, j: int, lift: float, spread: float) -> Vector3:
		var a := TAU * i / 40.
		var r := .82 + .18 * pow(j / 7., .62) + spread
		return Vector3(.209 * r * sin(a), .012 + .019 * j + lift, .134 * r * cos(a))


	func basket() -> void:
		for i in 40:
			var foot := reed(i, 0, -.012, 0.)
			var lip := reed(i, 7, .003, 0.)
			quad(Vector3.ZERO, foot, reed(i+1, 0, -.012, 0.), Vector3.ZERO, "73421e")
			quad(foot, lip, reed(i+1, 7, .003, 0.), reed(i+1, 0, -.012, 0.), "57361f")
			if i % 2 == 0:
				beam(foot + Y * .004, lip, .006, "ce9656", .006, 5)
			for j in 8:
				var tone: String = ["bc7a38","e5ac62","c18946","d3974c"][j % 4]
				var t := .05 if (i + j * 2) % 4 < 2 else .011
				var u := .05 if (i + 1 + j * 2) % 4 < 2 else .011
				quad(reed(i,j,-.008,t), reed(i,j,.008,t), reed(i+1,j,.008,u), reed(i+1,j,-.008,u), tone)
		rim(.151, .216, .139, 2)
		handle(.214, .131, .38, "a96b36")
		for i in 16:
			var color := "b72d2c" if i in [1, 3, 4, 11, 12, 14] else "ffedc7"
			for j in 7:
				quad(linen(i,j), linen(i,j+1), linen(i+1,j+1), linen(i+1,j), color)
		loaf(Vector3(-.032, .162, -.059), .156, .074, .09)
		loaf(Vector3(.033, .17, .06), .157, .069, -.085)


	func linen(i: int, j: int) -> Vector3:
		var x := -.126 + .014 * i
		var p: Vector2 = [Vector2(.148,-.119), Vector2(.155,.035), Vector2(.16,.115), Vector2(.177,.14), Vector2(.16,.16), Vector2(.112,.16), Vector2(.074,.157), Vector2(.052,.151)][j]
		var pleat := .007 * sin(i * 1.32)
		return Vector3(x, p.x + pleat - x * x * .45, p.y + pleat - x * x * 1.39)


	func loaf(center: Vector3, width: float, radius: float, pitch: float) -> void:
		var previous := PackedVector3Array()
		for j in 13:
			var a := PI * j / 12.
			var row := PackedVector3Array()
			for i in 16:
				var b := TAU * i / 16.
				var slice := Vector3(width * cos(a), radius * sin(a) * sin(b) * (.91 if j in [4,6,8] and i in [3,4,5] else 1.), radius * sin(a) * cos(b))
				row.append(center + slice.rotated(Z,pitch))
			if j:
				for i in 16:
					var color := "e89b3c" if i in [2,3,6,7] else "b96521"
					if i in [4,5]:
						color = "ffd17d" if j in [4,6,8] else "dc8639"
					if j == 1:
						quad(previous[i], row[i], row[i-1], previous[i], color)
					elif j == 12:
						quad(row[i], previous[i-1], previous[i], row[i], color)
					else:
						quad(previous[i], row[i], row[i-1], previous[i-1], color)
			previous = row
		for k in [-1,0,1]:
			var last := Vector3.ZERO
			for j in 7:
				var z := (j - 3) * .18
				var x: float = k * .35 + .28 * z
				var p := center + Vector3(width*x, radius*sqrt(1.-x*x-z*z)*.97, radius*z).rotated(Z,pitch)
				if j:
					beam(last, p, .005, "ffdc8e", .005, 5)
				last = p


	func bark(i: int, j: int) -> Vector3:
		var a := TAU * i / 32. + .14 * sin(.9 * j)
		var profile: Vector2 = [Vector2(.06,0.), Vector2(.055,.025), Vector2(.089,.078), Vector2(.103,.143), Vector2(.105,.169), Vector2(.094,.17), Vector2(.092,.154)][j]
		var r := profile.x + .003 * cos(10. * a) + (.004 if i % 2 else 0.)
		return Vector3(sin(a)*r, profile.y + minf(1.,j*.4)*.005*sin(a*4.), cos(a)*r*.9)


	func cup() -> void:
		for i in 32:
			var color: String = ["5c3623","ac6d39","73452a","92532e","523121"][i%5]
			for j in 6:
				var tint := color if j < 4 else ("e6b875" if j == 4 else "6f4931")
				quad(bark(i,j), bark(i,j+1), bark(i+1,j+1), bark(i+1,j), tint)
			quad(Vector3.ZERO, bark(i,0), bark(i+1,0), Vector3.ZERO, "583822")
			quad(Y*.146, bark(i,6), bark(i+1,6), Y*.146, "339ba5" if i%4 else "53bac1")
			if i%3 == 0:
				for k in range(1,4):
					beam(bark(i,k), bark(i,k+1), .002, "d9a560", .001, 4)
		handle(.106, .126, .29, "60432a")
		rim(.132, .111, .1, 1)
		for i in 24:
			var a := TAU * i / 24.
			var b := TAU * (i + 1) / 24.
			var u := Vector3(cos(a)*.051, .151, sin(a)*.047)
			var v := Vector3(cos(b)*.051, .151, sin(b)*.047)
			beam(u, v, .0018, "bffff8" if i % 6 < 3 else "67dcde", .0018, 3)
		for i in 4:
			var p := Vector3(.043*cos(i*2.), .15, .034*sin(i*2.))
			crag(p, Vector3(.006,.008,.006), ["bcfffa","62d5db","ecffff"], 6, .38)
		for side in [-1.,1.]:
			var base := Vector3(.082*side,.135,.064)
			var last := base
			var edge := base
			for j in range(1, 9):
				var t := j/8.
				var p := base + Vector3(.049*side*t, .068*sin(t*2.4), .075*t)
				var wing := Vector3(.025*side,-.02,-.011)*sin(t*PI)
				for sign_side in [-1.,1.]:
					var leaf_color := "9cce4f" if sign_side > 0 else "64a843"
					if j == 8:
						quad(last, p, last + (edge - last) * sign_side, last, leaf_color)
					else:
						quad(last, p, p + wing * sign_side, last + (edge - last) * sign_side, leaf_color)
				beam(last, p, .002, "d1df6b", .001, 4)
				edge = p + wing
				last = p
