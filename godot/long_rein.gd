extends RefCounted

const Carving := preload("res://wild_carving.gd")
const OAK := "643624"
const BRASS := "efbb60"
const CLOTH := "188284"

var _gate: MeshInstance3D
var _label: Label3D
var _last := {}


func station(world, site: Dictionary) -> void:
	var c := Carving.new(site.id)
	for x in [-.91, .91]:
		c.beam(Vector3(x, -.15, 0), Vector3(x, 1.55, 0), .115, OAK)
		c.beam(Vector3(x, 1.45, 0), Vector3(x, 1.63, 0), .126, BRASS, .045)
		c.rope(Vector3(x, 1.25, .1), Vector3(x * .4, 1.16, .1), .32, .023, "d7bb84")
	c.slab(Vector3(0, 1.15, 0), Vector3(2.22, .18, .16), "9b5a31")
	for x in [-.36, .36]:
		c.slab(Vector3(x, .9, 0), Vector3(.62, .78, .62), "713821")
		c.slab(Vector3(x, 1.16, 0), Vector3(.65, .32, .68), "af6135")
		for side in [-1., 1.]:
			c.slab(Vector3(x, .96, .35 * side), Vector3(.105, .68, .04), "4d2c21")
			c.slab(Vector3(x, .98, .38 * side), Vector3(.17, .12, .04), BRASS)
	c.beam(Vector3(-.91, 1.55, 0), Vector3(-.91, 2.6, 0), .034, OAK)
	c.slab(Vector3(-.57, 2.29, 0), Vector3(.66, .52, .04), CLOTH)
	c.slab(Vector3(-.56, 2.29, 0), Vector3(.12, .54, .055), BRASS)
	var frame := MeshInstance3D.new()
	frame.mesh = c.finish()
	frame.material_override = world.materials.Craft
	frame.position = Vector3(site.x, 0, site.z + .82)
	frame.position.y = world.footing.height(frame.position)
	frame.visibility_range_end = 48.
	world._scenery(frame)


func refresh(world, data: Dictionary) -> void:
	if data == _last:
		return
	_last = data
	if data.is_empty():
		if is_instance_valid(_gate):
			_gate.hide()
		return
	if not is_instance_valid(_gate):
		_gate = MeshInstance3D.new()
		_gate.material_override = world.materials.Craft
		world.add_child(_gate)
		_label = Label3D.new()
		_label.billboard = BaseMaterial3D.BILLBOARD_ENABLED
		_label.position.y = 3.05
		_label.pixel_size = .003
		_label.font_size = 40
		_label.outline_size = 12
		_label.modulate = Color("ffe5a0")
		_gate.add_child(_label)
		_gate.mesh = _arch(data.radius)
	_gate.position = Vector3(data.x, 0, data.z)
	_gate.position.y = world.footing.height(_gate.position)
	_gate.rotation.y = PI if data.direction < 0 else 0.
	var heading := "West" if data.direction < 0 else "East"
	_label.text = "%d/%d · %s" % [data.index, data.total, heading if data.riding else "Mount up"]
	_gate.show()


func _arch(radius: float) -> ArrayMesh:
	var c := Carving.new("rein")
	for side in [-1., 1.]:
		var base := Vector3(0, 0, side * radius)
		c.beam(base - Vector3.UP * .12, base + Vector3.UP * 2.54, .11, OAK, .065)
		for h in [.48, 1.16, 1.84, 2.52]:
			c.beam(base + Vector3.UP * (h - .25), base + Vector3.UP * h, .122, BRASS)
		c.slab(base + Vector3(.29, 2.24, 0), Vector3(.62, .47, .058), CLOTH)
		c.slab(base + Vector3(.52, 2.24, 0), Vector3(.09, .47, .065), BRASS)
		c.beam(Vector3(.15, .14, side * .47), Vector3(.95, .14, 0), .075, "ffd365")
	c.beam(Vector3(-.84, .14, 0), Vector3(.94, .14, 0), .078, "ffd365")
	return c.finish()
