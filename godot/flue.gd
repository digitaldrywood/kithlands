extends "res://job_props.gd"

const IRON := "37303d"
const BRASS := "efb75a"
const COPPER := "bf633e"
const TERRA := "8d3b2a"
const SALT := "fce3ba"
const FIRE := "ff8c37"
const BRICKS := {"flue_north":1, "flue_arch":2, "flue_south":4}
const BEDS := {"flue_ash":0, "flue_sand":1, "flue_coal":2}
const OUTLETS := {"flue_bath":1, "flue_market":2}
var slabs := {}
var rack: Array[MeshInstance3D] = []
var beds := {}
var pointers := {}
var outlets := {}
var benches := {}
var cradle: MeshInstance3D
var lever: MeshInstance3D
var nursery: MeshInstance3D


func _init() -> void:
	visible = false


static func cue(v: Dictionary) -> String:
	if v.get("pulse",0.)>0 and int(v.get("bricks",0))!=7:
		return "Heat pulse in %.1f s" % v.pulse
	var gauges: Array = v.get("gauges",[])
	if v.get("carrying",false) and gauges.size()==3:
		return "Heat %d · Ash %d · Sand %d · Coal %d" % [v.heat,gauges[0],gauges[1],gauges[2]]
	if v.get("open",false) and not v.get("rested",false):
		return "Check the nursery"
	return ""


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	if id == "flue_mason":
		return
	var prop := _site(site)
	var c := Carving.new(id)
	if id in BRICKS:
		_bricks(c,prop,mat,BRICKS[id])
	elif id in BEDS:
		_bed(c,prop,mat,BEDS[id])
	elif id in OUTLETS:
		_outlet(c,prop,mat,OUTLETS[id])
	elif id == "flue_rack":
		for x in [-.96,.96]:
			c.beam(Vector3(x,0,0),Vector3(x,1.55,0),.075,IRON)
		for i in 6:
			var level := .47+.64*floorf(float(i)/3.)
			if i%3==0:
				c.slab(Vector3.UP*level,Vector3(2.,.074,.61),TERRA)
			var shell := _basket(prop,mat)
			shell.position = Vector3((i%3-1)*.621,level+.04,0)
			rack.append(shell)
	elif id == "flue_board":
		c.slab(Vector3.UP*.42,Vector3(1.32,.84,.79),IRON)
		c.slab(Vector3.UP*.86,Vector3(1.46,.076,.91),COPPER)
		c.slab(Vector3.UP*.91,Vector3(.98,.026,.64),SALT)
		for i in 3:
			c.slab(Vector3(0,.93,(i-1)*.161),Vector3(.716,.018,.034),TERRA)
		var bowl := Carving.new(id)
		bowl.beam(Vector3.ZERO,Vector3.UP*.34,.23,IRON,.49,10)
		bowl.beam(Vector3.UP*.34,Vector3.UP*.39,.5,BRASS,.5,10)
		for i in 10:
			bowl.slab(Vector3(sin(i*TAU/10.)*.37,.205,cos(i*TAU/10.)*.37),Vector3(.119,.119,.053),FIRE,i*TAU/10.,PI*.25)
		cradle = _part(prop,bowl,mat)
		cradle.position.y = .946
	elif id == "flue_valve":
		c.beam(Vector3.ZERO,Vector3.UP*1.1,.32,IRON,.24,10)
		c.beam(Vector3(-1.,.56,0),Vector3(1.,.56,0),.18,COPPER)
		for x in [-.94,-.48,.48,.94]:
			c.beam(Vector3(x-.04,.56,0),Vector3(x+.04,.56,0),.201,BRASS)
		c.beam(Vector3(0,1.,0),Vector3(0,1.,.27),.172,BRASS)
		for x in [-.85,.85]:
			var hub := Vector3(x,.88,.08)
			c.beam(hub+Vector3.DOWN*.33,hub,.063,IRON)
			c.arch(hub,.24,.045,.065,[BRASS],16,TAU)
			for i in 3:
				var spoke := Vector3(cos(i*PI/3),sin(i*PI/3),0)*.255
				c.beam(hub-spoke,hub+spoke,.026,BRASS)
		for x in [-.92,-.78]:
			c.slab(Vector3(x,.995,.185),Vector3(.126,.31,.065),"965634")
			c.slab(Vector3(x,.94,.226),Vector3(.078,.126,.053),"815030",0.,.27)
		c.beam(Vector3(.85,1.15,.151),Vector3(.85,.83,.151),.022,SALT)
		c.beam(Vector3(.85,.8,.151),Vector3(.85,.8,.19),.08,SALT,.069,10)
		var handle := Carving.new(id)
		handle.beam(Vector3.ZERO,Vector3.UP*.72,.054,IRON)
		handle.beam(Vector3.UP*.64,Vector3.UP*.85,.107,FIRE)
		lever = _part(prop,handle,mat)
		lever.position = Vector3(0,1.,.27)
	elif id == "flue_check":
		c.beam(Vector3.ZERO,Vector3.UP*.72,.29,IRON,.22,9)
		c.beam(Vector3.UP*.73,Vector3.UP*.84,.364,COPPER,.34,10)
		var shell := Carving.new(id)
		shell.beam(Vector3.ZERO,Vector3.UP*.29,.18,"e67d34",.255,10)
		shell.beam(Vector3.UP*.29,Vector3.UP*.52,.255,BRASS,.045,10)
		nursery = _part(prop,shell,mat)
		nursery.position.y = .84
	else:
		prop.queue_free()
		return
	_commit(prop,c,mat)


func _bricks(c: Carving, prop: Node3D, mat: Material, bit: int) -> void:
	for row in 3:
		for i in 3:
			if row==1 and i==1:
				continue
			c.slab(Vector3((i-1)*.81,.164+row*.322,0),Vector3(.79,.302,.41),TERRA if (row+i)%2 else "6b3237")
	c.slab(Vector3(0,.483,-.173),Vector3(.82,.34,.08),IRON)
	c.beam(Vector3(-1.25,.998,0),Vector3(1.25,.998,0),.094,COPPER)
	var brick := Carving.new("salt")
	brick.slab(Vector3(0,.483,.077),Vector3(.768,.299,.432),SALT)
	var center := Vector3(0,.483,.304)
	if bit==1:
		brick.beam(center,center+Vector3.BACK*.02,.123,IRON,.123,14)
		brick.beam(center+Vector3(.047,.025,.021),center+Vector3(.047,.025,.033),.101,SALT,.101,14)
	elif bit==2:
		brick.slab(center+Vector3.DOWN*.081,Vector3(.301,.063,.029),IRON)
		for i in 3:
			brick.slab(center+Vector3((i-1)*.105,.029,0),Vector3(.085,.152,.029),IRON,0.,(1-i)*.31)
	else:
		brick.beam(center,center+Vector3.BACK*.02,.069,TERRA,.069,10)
		for i in 8:
			var direction := Vector3(cos(i*PI*.25),sin(i*PI*.25),0)
			brick.beam(center+direction*.08,center+direction*.137,.023,TERRA,.008)
	slabs[bit] = _part(prop,brick,mat)


func _basket(prop: Node3D, mat: Material) -> MeshInstance3D:
	var c := Carving.new("basket")
	c.beam(Vector3.ZERO,Vector3.UP*.212,.21,"915831",.27,10)
	c.beam(Vector3.UP*.182,Vector3.UP*.225,.28,BRASS,.28,10)
	c.beam(Vector3.UP*.225,Vector3.UP*.385,.202,COPPER,.119,9)
	c.beam(Vector3.UP*.385,Vector3.UP*.421,.119,FIRE,.03,9)
	c.arch(Vector3.UP*.206,.25,.026,.024,[IRON],9)
	return _part(prop,c,mat)


func _bed(c: Carving, prop: Node3D, mat: Material, index: int) -> void:
	c.slab(Vector3.UP*.31,Vector3(1.5,.62,.74),IRON)
	c.slab(Vector3.UP*.68,Vector3(1.56,.12,.81),["938490","d7a758","512627"][index])
	var pair: Array[MeshInstance3D] = []
	for x in [-.36,.36]:
		var shell := _basket(prop,mat)
		shell.position = Vector3(x,.742,0)
		pair.append(shell)
	beds[index] = pair
	c.slab(Vector3(0,1.25,-.34),Vector3(.093,1.09,.093),COPPER)
	c.slab(Vector3(0,1.657,-.34),Vector3(1.46,.4,.122),IRON)
	for i in 12:
		var target := i==6 or i==7
		var mark := Vector3((i-5.5)*.119,1.68,-.34)
		c.slab(mark,Vector3(.104 if target else .051,.232 if target else .108,.146),"8ddca9" if target else BRASS)
	var needle := Carving.new("needle")
	needle.beam(Vector3.DOWN*.23,Vector3.UP*.1,.064,SALT,.005)
	needle.beam(Vector3(0,-.23,-.268),Vector3(0,.1,-.268),.064,SALT,.005)
	pointers[index] = _part(prop,needle,mat)
	pointers[index].position = Vector3(0,1.68,-.206)


func _outlet(c: Carving, prop: Node3D, mat: Material, route: int) -> void:
	var feature := Carving.new("warmth")
	if route == 1:
		c.beam(Vector3.ZERO,Vector3.UP*.58,.89,IRON,1.12,20)
		c.beam(Vector3.UP*.58,Vector3.UP*.66,1.15,COPPER,1.15,20)
		feature.beam(Vector3.UP*.66,Vector3.UP*.68,1.05,"64c4c2",1.05,20)
		for i in 4:
			var foot := Vector3(.48*cos(i*PI*.5),.68,.48*sin(i*PI*.5))
			feature.beam(foot,foot+Vector3.UP*.064,.082,"c7efdc",.035)
	else:
		c.slab(Vector3.UP*.45,Vector3(1.86,.9,.84),TERRA)
		for x in [-.86,.86]:
			c.beam(Vector3(x,0,0),Vector3(x,2.24,0),.087,IRON)
			feature.beam(Vector3(x,1.41,.35),Vector3(x,1.77,.35),.119,BRASS,.149,8)
			feature.beam(Vector3(x,1.77,.35),Vector3(x,1.99,.35),.159,COPPER,.01,8)
		for i in 7:
			c.slab(Vector3(.31*(i-3),2.21,0),Vector3(.31,.097,1.43),COPPER if i%2 else TERRA)
			feature.beam(Vector3(.223*(i-3),.91,0),Vector3(.223*(i-3),1.134,0),.1,FIRE,.079)
	outlets[route] = _part(prop,feature,mat)
	var seat := Carving.new("bench")
	for x in [-.65,.65]:
		seat.slab(Vector3(x,.26,0),Vector3(.22,.52,.51),IRON)
	seat.slab(Vector3.UP*.542,Vector3(1.81,.109,.608),COPPER)
	benches[route] = _part(prop,seat,mat)
	benches[route].position.z = 1.85


func refresh(v: Dictionary, still: bool) -> void:
	visible = not v.is_empty()
	if not visible:
		return
	for bit in slabs:
		slabs[bit].visible = not bool(int(v.get("bricks",0)) & bit)
	var carrying: bool = v.get("carrying",false)
	var taken := int(v.get("placed",0)) + int(carrying)
	for i in rack.size():
		rack[i].visible = i>=taken
	var gauges: Array = v.get("gauges",[])
	var counts: Array = v.get("counts",[])
	for i in beds:
		var amount := int(counts[i]) if i<counts.size() else 0
		for j in beds[i].size():
			beds[i][j].visible = j<amount
		pointers[i].visible = carrying and i<gauges.size()
		if pointers[i].visible:
			pointers[i].position.x = (clampi(int(gauges[i]),0,11)-5.5)*.119
	var route := int(v.get("route",0))
	for key in outlets:
		outlets[key].visible = route==key and v.get("open",false)
		benches[key].visible = route==key and v.get("rested",false)
	if lever:
		lever.rotation.z = .96 if route==1 else -.96 if route==2 else 0.
	if cradle:
		cradle.visible = v.get("cradle",false)
	if nursery:
		var awake: bool = v.get("open",false)
		nursery.rotation.z = .07*sin(Time.get_ticks_msec()*.008) if awake and not still else 0.
