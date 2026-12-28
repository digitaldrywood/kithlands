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


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	var p := _site(site)
	props[id] = p
	var c := Carving.new(id)
	if id=="side_alarm_mast" or id=="side_alarm_crew":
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
