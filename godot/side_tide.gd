extends "res://job_props.gd"

const GATES := ["side_pearl_first","side_pearl_middle","side_pearl_last","side_pearl_cage"]
const BRONZE := "b37741"
const SHELL := "efe6bb"
const VERDIGRIS := "387e7c"
var lamps: Array[MeshInstance3D] = []
var valves := {}
var stages := {}
var pipes := {}
var pearl: MeshInstance3D
var last_gate := -1
var roll: Tween


func place(site: Dictionary, mat: Material) -> void:
	var p := _site(site)
	var c := Carving.new(site.id)
	if site.id.begins_with("side_beat_"):
		stages[site.id] = p
		if site.id == "side_beat_drum":
			c.beam(Vector3.ZERO,Vector3.UP*.86,.32,VERDIGRIS,.51,14)
			c.beam(Vector3.UP*.86,Vector3.UP*.93,.52,BRONZE,.52,14)
			c.beam(Vector3.UP*.93,Vector3.UP*.96,.49,SHELL,.49,14)
			for i in 4:
				c.slab(Vector3((i-1.5)*.193,.969,0),Vector3(.072,.021,.34 if i in [0,3] else .087),VERDIGRIS)
		else:
			for x in [-.72,.72]:
				c.beam(Vector3(x,0,0),Vector3(x,1.84,0),.074,VERDIGRIS)
			c.slab(Vector3.UP*1.31,Vector3(1.56,.7,.19),BRONZE)
			for i in 4:
				var shutter := Carving.new("light")
				shutter.slab(Vector3.ZERO,Vector3(.199,.53,.231),"71fbd7")
				var lamp := _part(p,shutter,mat)
				lamp.position = Vector3((i-1.5)*.332,1.31,0)
				lamps.append(lamp)
	else:
		var i := GATES.find(site.id)
		pipes[i] = p
		c.beam(Vector3.ZERO,Vector3.UP*.71,.239,VERDIGRIS,.175)
		if i < 3:
			for z in [-.19,.19]:
				c.beam(Vector3(0,.7,z),Vector3(5.,.7,z),.04,BRONZE)
			c.beam(Vector3.UP*.69,Vector3.UP*1.27,.061,VERDIGRIS)
			var flap := Carving.new("sluice")
			flap.slab(Vector3.ZERO,Vector3(.84,.127,.25),SHELL)
			flap.beam(Vector3(.33,0,0),Vector3(.33,.19,0),.055,BRONZE)
			valves[i] = _part(p,flap,mat)
			valves[i].position.y = 1.249
			for j in 2 if i==1 else 1:
				c.slab(Vector3(.52+j*.113,.7,0),Vector3(.062,.099,.468),"68b5e6" if i==1 else SHELL)
		else:
			c.beam(Vector3.UP*.56,Vector3.UP*.68,.27,BRONZE,.43,14)
			for j in 12:
				var a := Vector3.RIGHT.rotated(Vector3.UP,j*PI/6)*.34
				c.beam(a+Vector3.UP*.65,a+Vector3.UP*1.07,.025,SHELL)
			var gem := Carving.new("pearl")
			gem.crag(Vector3.DOWN*.205,Vector3(.205,.41,.205),["ffabc4","ffe2e3"],12,.31)
			pearl = _part(self,gem,mat)
	_commit(p,c,mat)


func refresh(v: Dictionary, still: bool) -> void:
	var rhythm: Dictionary = v.get("side_beat",{})
	var sluice: Dictionary = v.get("side_pearl",{})
	for p in stages.values():
		p.visible = not rhythm.is_empty()
	for i in lamps.size():
		lamps[i].visible = i<int(rhythm.get("count",0))
		lamps[i].scale.y = 1. if int(rhythm.get("long",0)) & (1<<i) else .32
	for p in pipes.values():
		p.visible = not sluice.is_empty()
	for i in valves:
		valves[i].rotation.z = -.59 if int(sluice.get("gates",0)) & (1<<i) else .59
	if pearl:
		var at := int(sluice.get("flow",0))
		pearl.visible = not sluice.is_empty() and not sluice.get("collected",false) and at in pipes
		if not pearl.visible:
			last_gate = -1
			return
		if at == last_gate and not still:
			return
		if roll and roll.is_valid():
			roll.kill()
		var end: Vector3 = pipes[at].position + Vector3.UP*.938
		if still or last_gate < 0:
			pearl.position = end
		else:
			roll = create_tween().set_trans(Tween.TRANS_SINE)
			roll.tween_property(pearl,"position",end,.37*absi(at-last_gate))
		last_gate = at
