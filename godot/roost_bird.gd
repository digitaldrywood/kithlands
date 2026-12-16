extends Node3D

static var _species := {}
var _body: MeshInstance3D
var _head: MeshInstance3D
var _feet: MeshInstance3D
var _arms: Array[MeshInstance3D] = []
var _hands: Array[MeshInstance3D] = []
var _coastal := false


func build(coastal: bool) -> void:
	if _body:
		return
	_coastal = coastal
	if not _species.has(coastal):
		var parts := {}
		var coat := StandardMaterial3D.new()
		coat.vertex_color_use_as_albedo = true
		coat.cull_mode = BaseMaterial3D.CULL_DISABLED
		coat.roughness = .78
		for part in ["body", "head", "feet", "arm", "hand"]:
			var form := Plumage.new(part)
			form.call(part, coastal)
			var mesh := form.finish()
			mesh.surface_set_material(0, coat)
			parts[part] = mesh
		_species[coastal] = parts
	_body = _part(self, "body")
	_head = _part(_body, "head")
	_head.position = Vector3(0., .255, -.197)
	_feet = _part(_body, "feet")
	_feet.position = Vector3(0., -.092, 0.)
	for side: float in [-1., 1.]:
		var shoulder := Node3D.new()
		_body.add_child(shoulder)
		shoulder.position = Vector3(.121 * side, .102, -.14)
		shoulder.scale.x = side
		var arm := _part(shoulder, "arm")
		_arms.append(arm)
		var hand := _part(arm, "hand")
		hand.position = Vector3(.41, .005, -.014)
		_hands.append(hand)
	pose(0., 0., true)


func _part(parent: Node3D, part: String) -> MeshInstance3D:
	var model := MeshInstance3D.new()
	model.mesh = _species[_coastal][part]
	parent.add_child(model)
	return model


func pose(seconds: float, flight: float, still: bool) -> void:
	if not _body:
		return
	var t := 0. if still else seconds
	var fly := clampf(flight, 0., 1.)
	var spread := smoothstep(.035, .84, fly)
	var tuck := smoothstep(.27, .97, fly)
	var phase := t * (14.7 if _coastal else 12.8)
	var beat := 0. if still else sin(phase)
	var pitch := -.48 * fly
	_body.position.y = .38 + .026 * beat * fly
	_body.rotation.x = pitch
	_head.rotation = Vector3(-pitch + .061 * sin(t * 3.4), (1. - fly) * .58 * tanh(2.6 * sin(1.64 * t)), 0.)
	_feet.rotation.x = -1.16 * tuck
	var lift := (.14 + .72 * beat) * spread
	var bend := .07 if still else .28 * sin(phase - 1.12)
	var fold := 1. - spread
	var sweep := Basis(Vector3.UP, -1.58 * fold)
	var roll := Basis(Vector3.RIGHT, 1.54 * fold - pitch * spread)
	var arm := Basis(Vector3.BACK, lift) * sweep * Basis(Vector3.BACK, -.27 * fold) * roll
	var wrist := Vector3(0., -.08 - .07 * spread, lerpf(.08, bend, spread))
	for i in 2:
		_arms[i].basis = arm
		_hands[i].rotation = wrist
		_hands[i].scale = Vector3(1. - .37 * fold, 1., 1. - .43 * fold)


class Plumage extends "res://wild_carving.gd":
	func shape(center: Vector3, profile: Array, back: String, breast: String, sides := 12) -> void:
		var last := PackedVector3Array()
		for ring: Vector4 in profile:
			var row := PackedVector3Array()
			for i in sides:
				var a := TAU * i / sides
				row.append(center + Vector3(cos(a) * ring.z, ring.y + sin(a) * ring.w, ring.x))
			if last:
				for i in sides:
					var color := back if sin(TAU * (i - .5) / sides) > -.24 else breast
					quad(last[i - 1], row[i - 1], row[i], last[i], color)
			last = row


	func feather(start: Vector3, end: Vector3, width: float, color: String, tip: String) -> void:
		var across := (end - start).cross(Y).normalized() * width
		var mid := start.lerp(end, .69) + Y * .014
		var left := mid - across - Y * .012
		var right := mid + across - Y * .009
		var point := end.lerp(mid, .12) - Y * .002
		quad(start - across * .68, left, mid, start, color)
		quad(start, mid, right, start + across * .68, color)
		quad(left, point - across * .57, end, mid, tip)
		quad(mid, end, point + across * .57, right, tip)


	func body(sea: bool) -> void:
		var back := "a4b3be" if sea else "85472a"
		var breast := "fff9ed" if sea else "ecb971"
		shape(Vector3.ZERO, [
			Vector4(-.305,.079,.012,.013), Vector4(-.27,.059,.096,.116),
			Vector4(-.165,.032,.158,.194), Vector4(-.025,0,.185,.181),
			Vector4(.138,-.013,.156,.142), Vector4(.263,-.045,.103,.086),
			Vector4(.372,-.086,.036,.035)
		], back, breast)
		shape(Vector3.ZERO, [
			Vector4(-.29,.163,.021,.024), Vector4(-.228,.176,.108,.124),
			Vector4(-.15,.142,.131,.148), Vector4(-.05,.126,.105,.089),
			Vector4(.033,.109,.022,.026)
		], breast if sea else "af6233", breast)
		for i in range(-5, 6):
			var a := i * .2
			var start := Vector3(.062 * a, -.03, .218)
			var end := Vector3((.127 if sea else .183) * a, -.165, .645 - .07 * a * a)
			feather(start, end, .026, "ece4cd" if sea else "b6622e", "ffffff" if sea else "472b24")


	func head(sea: bool) -> void:
		var crown := "fffef6" if sea else "ac5526"
		var jaw := "f7efe7" if sea else "f1bd76"
		shape(Vector3.ZERO, [
			Vector4(-.132,-.008,.035,.049), Vector4(-.089,.006,.097,.096),
			Vector4(-.017,.005,.127,.117), Vector4(.062,-.002,.111,.107),
			Vector4(.117,-.011,.074,.079), Vector4(.14,-.033,.012,.022)
		], crown, jaw)
		var tip := -.317 if sea else -.241
		shape(Vector3.ZERO, [
			Vector4(tip,-.055,.004,.006), Vector4(tip+.024,-.034,.015,.024),
			Vector4(-.171,-.014,.036,.036), Vector4(-.104,-.017,.054,.048)
		], "ffc042" if sea else "493934", "da7622" if sea else "24212b", 8)
		for side: float in [-1., 1.]:
			var eye := Vector3(.106 * side, .017, -.061)
			var out := Vector3(side, 0., -.34)
			for i in 10:
				var a := TAU * i / 10.
				var b := TAU * (i + 1) / 10.
				var u := Y * cos(a) + out.cross(Y) * sin(a)
				var v := Y * cos(b) + out.cross(Y) * sin(b)
				quad(eye + u * .033, eye + v * .033, eye + v * .02 + out * .008, eye + u * .02 + out * .008, "e59022")
				var pupil := eye + out * .012
				quad(pupil, eye + u * .02 + out * .008, eye + v * .02 + out * .008, pupil, "171521")
			if not sea:
				beam(eye + Z * .06 + Y * .039, eye - Z * .06 + Y * .015 - X * side * .036, .023, "5b3424", .015, 5)
				beam(Vector3(.027 * side,-.005,-.102), Vector3(.021 * side,.001,-.165), .027, "e79522", .021, 5)


	func feet(sea: bool) -> void:
		var leg := "e58c45" if sea else "d68a29"
		for side: float in [-1.,1.]:
			var hip := X * side * .079
			var heel := hip + Vector3(0.,-.136,.045)
			var ankle := hip + Vector3(0.,-.265,-.016)
			beam(hip, heel, .066, "ede3d7" if sea else "b5612c", .027)
			beam(heel, ankle, .021, leg, .013, 6)
			var last := ankle
			for i in range(-1,2):
				var toe := ankle + Vector3(i * .064,-.011,-.092 + .022 * abs(i))
				beam(ankle, toe, .013, leg, .009, 4)
				if sea and i > -1:
					quad(ankle, last, toe, ankle, leg)
				if not sea:
					beam(toe, toe - .022 * Z - .012 * Y, .009, "47372b", .001, 4)
				last = toe
			beam(ankle, ankle + Vector3(0.,-.019,.069), .015, leg, .004, 4)


	func arm(sea: bool) -> void:
		var mantle := "94a9c3" if sea else "874528"
		var edge := "f6f8fc" if sea else "d69657"
		beam(Vector3.ZERO, Vector3(.423,.004,-.012), .054, mantle, .029, 8)
		for i in 6:
			var left := X * (.069 * i)
			var right := left + X * .069
			var lift := Y * (.057 - .004 * i)
			quad(left + lift, right + lift, right + Z * .124, left + Z * .124, mantle)
		for i in 10:
			var root := X * (.043 * i) - Z * .012
			var end := root + Vector3(.065,-.036,.313 - .007 * i)
			feather(root, end, .033, "829ab7" if sea else "56312b", edge)
			feather(root + .037 * Y, root.lerp(end, .66) + .017 * Y, .036, mantle, "cfdae3" if sea else "ac6033")


	func hand(sea: bool) -> void:
		beam(-X * .033, X * .174 - Z * .004, .039, "a4b3be" if sea else "8a412c", .02, 7)
		for i in 9:
			var a := i / 8.
			var end := Vector3(.62 - (.515 if sea else .46) * a * a, -.09 + .09 * a, -.054 + .36 * a)
			if not sea:
				end.x -= maxf(0., .145 - .041 * i)
				end.z -= .078 * (1. - a)
			var start := Vector3(.025 * (1. - a), .002, .109 * a)
			feather(start, end, .031 + .027 * a, "7388a4" if sea else "834629", "233144" if sea else "35262a")
			feather(start + .024 * Y, start.lerp(end, .57) + .027 * Y, .045, "a4b3be" if sea else "a35429", "ccd5dc" if sea else "cd7935")
