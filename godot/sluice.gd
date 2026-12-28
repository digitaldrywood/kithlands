extends "res://job_props.gd"

const OAK := "78482d"
const IRON := "455467"
const BRASS := "dc9d43"
const BLUE := "2c7595"
const FLOUR := "fff2ca"
const STONE := "65737a"
const LINE := "ad7944"
const WEST := "utility_sluice_west"
const EAST := "utility_sluice_east"
const SILL := "utility_sluice_sill"
const REED := "utility_sluice_reed"

var stations := {}
var floats := {}
var churn: MeshInstance3D
var shutters: MeshInstance3D
var cage: MeshInstance3D


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	if id not in [SILL, REED, WEST, EAST]:
		return
	var prop := _site(site)
	stations[id] = prop
	var c := Carving.new(id)
	match id:
		SILL:
			for i in 3:
				c.slab(Vector3(0,.1+i*.115,.25-i*.29),Vector3(1.18,.2+i*.23,.3),STONE)
			_rule(c,prop,mat,0.)
		REED:
			for i in 11:
				var foot := Vector3(c.rng.randf_range(-.47,.47),0,c.rng.randf_range(-.21,.21))
				var top := foot + Vector3(.18,c.rng.randf_range(.69,1.19),.12)
				c.beam(foot,top,.027,"708043",.011,5)
				c.beam(top,top+Vector3(.04,.22,.03),.051,"bd8642",.038)
			c.slab(Vector3(0,.37,.21),Vector3(.69,.1,.08),BLUE,.25,.21)
			for side in [-1.,1.]:
				c.beam(Vector3(side*.52,0,.29),Vector3(side*.52,.67,.29),.069,OAK)
			c.rope(Vector3(-.52,.61,.29),Vector3(.52,.61,.29),.12,.027,LINE)
		WEST, EAST:
			_drum(c)
			if id == WEST:
				_rule(c,prop,mat,.12)
				_wheel(c,Vector3(-.48,.97,.38),BRASS)
				_wheel(c,Vector3(.48,.97,.38),IRON)
			else:
				_shutter(prop,mat)
	_commit(prop,c,mat)
	prop.visible = false
	if WEST in stations and EAST in stations and not cage:
		_line(mat)


func _rule(c: Carving, prop: MeshInstance3D, mat: Material, depth: float) -> void:
	c.slab(Vector3(0,.82,depth),Vector3(.22,1.64,.17),IRON)
	for notch in 11:
		c.slab(Vector3(.025,.46+.105*notch,depth+.09),Vector3(.13 if notch%5 else .22,.016,.03),FLOUR)
	var mark := Carving.new("float")
	mark.slab(Vector3(0,.46,depth+.134),Vector3(.265,.073,.045),BRASS)
	floats[String(prop.name)] = _part(prop,mark,mat)


func _wheel(c: Carving, hub: Vector3, color: String) -> void:
	c.arch(hub,.267,.061,.085,[color],18,TAU)
	c.beam(hub-Vector3.BACK*.41,hub+Vector3.BACK*.11,.087,color)
	for i in 6:
		var spoke := Vector3.RIGHT.rotated(Vector3.BACK,i*TAU/6.)
		c.beam(hub,hub+spoke*.366,.028,color)


func _drum(c: Carving) -> void:
	for side in [-1.,1.]:
		var foot := Vector3(side*.81,0,0)
		c.crag(foot,Vector3(.29,.35,.31),[STONE,"7e888d"])
		c.beam(foot,foot+Vector3.UP*2.19,.125,OAK,.097,9)
		for y in [.38,1.85]:
			c.beam(foot+Vector3.UP*y,foot+Vector3.UP*(y+.08),.137,IRON)
	c.slab(Vector3.UP*2.04,Vector3(2.07,.2,.23),OAK)
	c.beam(Vector3(-.8,1.7,0),Vector3(.8,1.7,0),.137,IRON)
	for i in 9:
		var x := (i-4)*.064
		c.beam(Vector3(x,1.7,0),Vector3(x+.058,1.7,0),.169,LINE)


func _shutter(prop: MeshInstance3D, mat: Material) -> void:
	var gate := Carving.new("blue shutters")
	for i in 6:
		gate.slab(Vector3((i-2.5)*.23,.78,0),Vector3(.22,1.37,.1),BLUE)
	for y in [.3,1.27]:
		gate.slab(Vector3(0,y,.07),Vector3(1.49,.12,.09),IRON)
	shutters = _part(prop,gate,mat)
	var crock := Carving.new("churn")
	crock.beam(Vector3(0,.12,.33),Vector3(.23,.8,.33),.22,OAK,.19,12)
	crock.beam(Vector3(.23,.8,.33),Vector3(.36,1.17,.33),.046,LINE)
	for y in [.22,.66]:
		var p := Vector3(y*.34-.04,y,.33)
		crock.beam(p,p+Vector3(.017,.05,0),.228,IRON)
	churn = _part(prop,crock,mat)


func _line(mat: Material) -> void:
	var west: Vector3 = stations[WEST].position+Vector3.UP*2.04
	var east: Vector3 = stations[EAST].position+Vector3.UP*2.04
	var mid := west.lerp(east,.5)-Vector3.UP*.33
	var c := Carving.new("keeper cage")
	c.rope(west,east,.33,.046,LINE)
	for i in 6:
		c.slab(mid+Vector3(0,-1.32,(i-2.5)*.17),Vector3(1.46,.106,.16),OAK)
	for side in [-1.,1.]:
		for z in [-.46,.46]:
			var rise := mid+Vector3(.68*side,-1.32,z)
			c.beam(rise,mid+Vector3.RIGHT*(side*.27),.034,IRON)
		c.slab(mid+Vector3(0,-.74,.39*side),Vector3(1.15,.1,.1),BLUE)
	cage = _part(self,c,mat)
	cage.visible = false


func sync(values: Dictionary) -> void:
	for id in stations:
		stations[id].visible = id in values
		if id in floats:
			floats[id].position.y = clampi(int(values.get(id,0)),0,10)*.105
	var restored := int(values.get(EAST,-1)) == 11
	if shutters:
		shutters.position.y = .49 if restored else 0.
		churn.visible = not restored
	if cage:
		cage.visible = restored
