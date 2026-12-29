extends "res://job_props.gd"

const OAK := "834627"
const RAIL := "c98041"
const BRASS := "f6bf5d"
const IRON := "393238"
const ROPE := "dcc389"
var props := {}
var posts := {}
var banner: MeshInstance3D
var hook: MeshInstance3D
var vane: MeshInstance3D
var evidence := {}
var rulings := {}
var seal: MeshInstance3D


func _hook() -> Carving:
	var c := Carving.new("brass hook")
	c.beam(Vector3(0,.4,.15),Vector3(0,-.18,.15),.061,BRASS)
	for i in 8:
		var a := Vector3.LEFT.rotated(Vector3.BACK,PI*i/8.)
		var b := Vector3.LEFT.rotated(Vector3.BACK,PI*(i+1)/8.)
		var o := Vector3(.19,-.18,.15)
		c.beam(o+a*.19,o+b*.19,.06-i*.003,BRASS,.058-i*.004)
	c.beam(Vector3(.38,-.18,.15),Vector3(.28,.03,.15),.037,BRASS,.004)
	return c


func _vane() -> Carving:
	var c := Carving.new("vane")
	c.beam(Vector3.LEFT,Vector3.RIGHT,.037,BRASS)
	for z in [-1.,1.]:
		c.beam(Vector3.RIGHT,Vector3(.69,.21*z,0),.045,BRASS)
		c.slab(Vector3(-.67,.118*z,0),Vector3(.517,.17,.046),"72c8c3",0,-.22*z)
	return c


func _bell(c: Carving, x: float, scale: float) -> void:
	var top := Vector3(x,2.43,0)
	c.beam(top,top+Vector3.DOWN*.24,.049,IRON)
	var rim := top+Vector3.DOWN*(.24+.58*scale)
	c.beam(top+Vector3.DOWN*.24,rim,.19*scale,BRASS,.36*scale,12)
	c.beam(rim,rim+Vector3.DOWN*.08,.36*scale,RAIL,.43*scale,12)
	c.beam(rim,rim+Vector3.DOWN*.23,.069,IRON)


func _watch(p: Node3D, c: Carving, mat: Material, board: bool) -> void:
	for x in [-.94,.94]:
		c.beam(Vector3(x,0,0),Vector3(x,2.6,0),.112,OAK)
	c.slab(Vector3.UP*2.5,Vector3(2.36,.19,.24),RAIL)
	if board:
		for j in 5:
			c.slab(Vector3.UP*(.98+.29*j),Vector3(2.12,.28,.13),OAK)
		for z in [-1.,1.]:
			c.slab(Vector3(0,1.55,z*.081),Vector3(1.32,1.14,.042),ROPE)
			for j in 4:
				c.slab(Vector3(0,1.92-j*.17,z*.11),Vector3(1.-j*.098,.038,.022),IRON)
		var wax := Carving.new("signed testimony")
		wax.beam(Vector3(.37,1.23,-.14),Vector3(.37,1.23,.14),.146,"a42720")
		seal = _part(p,wax,mat)
		return
	_bell(c,-.38,1.)
	for x in [-.38,.46]:
		c.beam(Vector3(x,1.49,0),Vector3(x,.55,0),.033,ROPE)
	var strand := Carving.new("crossing cord")
	strand.beam(Vector3(-.38,1.18,0),Vector3(.46,1.18,0),.041,"e03323")
	for x in [-.38,.46]:
		strand.beam(Vector3(x,1.1,0),Vector3(x,1.26,0),.089,"e03323")
	evidence[1] = _part(p,strand,mat)
	var latch := Carving.new("stuck catch")
	latch.beam(Vector3(.93,1.25,0),Vector3(.39,1.48,0),.078,IRON)
	latch.beam(Vector3(.78,.98,0),Vector3(.18,.98,0),.078,RAIL)
	evidence[2] = _part(p,latch,mat)
	var ferry := Carving.new("ferry bell")
	_bell(ferry,.46,.62)
	rulings[1] = _part(p,ferry,mat)
	var flag := Carving.new("far bank signal")
	flag.slab(Vector3(.46,1.98,0),Vector3(.55,.84,.054),"b22724")
	for y in [1.81,2.1]:
		flag.slab(Vector3(.46,y,0),Vector3(.56,.12,.064),ROPE)
	rulings[2] = _part(p,flag,mat)


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	var anchor := site
	if id=="side_wake_eye":
		anchor = site.duplicate()
		anchor.z -= 1.4
	var p := _site(anchor)
	props[id] = p
	var c := Carving.new(id)
	if id.begins_with("side_wake_"):
		_watch(p,c,mat,id=="side_wake_code")
	elif id=="side_alarm_mast" or id=="side_alarm_crew":
		c.beam(Vector3.ZERO,Vector3.UP*3.7,.14,OAK,.072)
		c.beam(Vector3(-.9,3.1,0),Vector3(.9,3.1,0),.061,RAIL)
		for x in [-.68,.68]:
			c.rope(Vector3(x,3.1,0),Vector3(0,.78,0),.121,.024,ROPE)
		if id=="side_alarm_mast":
			vane = _part(p,_vane(),mat)
			vane.position.y = 3.65
		else:
			var flags := Carving.new("family flags")
			for x in [-.46,.46]:
				flags.slab(Vector3(x,2.61,.036),Vector3(.49,.85,.05),"c44435")
				flags.slab(Vector3(x,2.34,.066),Vector3(.49,.083,.027),BRASS)
			banner = _part(p,flags,mat)
			c.slab(Vector3(0,2.79,-.048),Vector3(1.6,.211,.056),"58a5cc")
	elif id=="side_alarm_wreck" or id=="side_alarm_reeds":
		c.beam(Vector3(-.87,.1,.12),Vector3(.81,.46,-.31),.114,OAK)
		for i in 4:
			c.beam(Vector3(.65,.38,-.274),Vector3(.975,.416+i*.071,-.33),.033,RAIL,.012)
		if id=="side_alarm_reeds":
			_part(p,_vane(),mat).position.y = .58
	elif id=="side_hook_west" or id=="side_hook_east":
		var idx := 1 if id=="side_hook_west" else 2
		c.beam(Vector3.ZERO,Vector3.UP*.23,.286,OAK)
		var stake := Carving.new("piling")
		stake.beam(Vector3.ZERO,Vector3.UP*1.43,.21,RAIL)
		for j in 3:
			stake.beam(Vector3.UP*(.94+j*.121),Vector3.UP*(1.034+j*.121),.247,ROPE)
		posts[idx] = _part(p,stake,mat)
		if idx==1:
			for j in 22:
				c.slab(Vector3(4,.015,(j-10.5)*.55),Vector3(14,.105,.529),RAIL if j%3==0 else OAK)
			for z in [-5.71,5.71]:
				c.beam(Vector3(-2.9,.17,z),Vector3(10.9,.17,z),.143,RAIL)
	elif id=="side_hook_plank":
		for x in [-.81,.81]:
			c.slab(Vector3(x,.48,0),Vector3(.104,.96,.18),OAK)
		c.slab(Vector3.UP*.91,Vector3(1.93,.41,.13),RAIL)
		for j in 4:
			c.slab(Vector3((j-1.5)*.21,.91,.075),Vector3(.052,.268,.039),IRON)
	elif id=="side_hook_chain":
		for j in 10:
			c.beam(Vector3((j-5)*.157,.17,.0),Vector3((j-4)*.157,.17,.0),.085,IRON)
		_part(p,_hook(),mat).position.y = .62
	else:
		c.beam(Vector3.ZERO,Vector3.UP*1.24,.09,OAK)
		c.slab(Vector3.UP*1.1,Vector3(1.18,.85,.121),RAIL)
		if id=="side_hook_mount":
			hook = _part(p,_hook(),mat)
			hook.position.y = 1.11
		else:
			_part(p,_vane(),mat).position = Vector3(0,1.11,.151)
	_commit(p,c,mat)


func refresh(v: Dictionary) -> void:
	for id: String in props:
		props[id].visible = v.has(id.rsplit("_",true,1)[0])
	var a: Dictionary = v.get("side_alarm",{})
	var h: Dictionary = v.get("side_hook",{})
	var w: Dictionary = v.get("side_wake",{})
	for i in evidence:
		evidence[i].visible = w.get("crew",0)==i and not w.get("done",false)
		rulings[i].visible = w.get("rule",0)==i and w.get("done",false)
	if seal:
		seal.visible = w.get("cleared",false) and w.get("done",false)
	for i in posts:
		posts[i].visible = h.get("last",0)!=i or h.get("defeated",false)
	if banner:
		banner.visible = a.get("crew",0)==1
	if vane:
		vane.visible = a.get("raised",false) or a.get("stage",0)>=5
	if hook:
		hook.visible = h.get("trophy",false)
	if "side_hook_chain" in props:
		props.side_hook_chain.visible = h.get("defeated",false) and not h.get("trophy",false)
