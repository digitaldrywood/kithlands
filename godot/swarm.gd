extends "res://job_props.gd"

const FIR := "503428"
const AMBER := "edb24a"
const LINEN := "f7eac7"
const MOSS := "678742"
const BLUE := "4bb1db"
const TAR := "251923"
const TILE := "a14c31"
const STONE := "81796c"
const SLOTS := {"left":-1, "center":0, "right":1}
const PATHS := {1:["swarm_arch","swarm_shade"], 2:["swarm_roof","swarm_rail"]}
var pollinators := preload("res://pollinators.gd").new()
var bees := Node3D.new()
var perches := {}
var ribbons := {}
var shutters: MeshInstance3D
var bricks: MeshInstance3D
var roof_mesh: MeshInstance3D
var screen: MeshInstance3D
var thread: MeshInstance3D
var dust: MeshInstance3D
var honey: MeshInstance3D
var pattern: MeshInstance3D
var herb := {}
var flower := {}


func _init() -> void:
	hide()
	add_child(bees)
	pollinators.mount(bees, Color("fff4b0"))


static func cue(v: Dictionary) -> String:
	if v.get("gust",0.)>0:
		return "Pollen test · %.1f s" % v.gust
	return ""


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	if id=="swarm_mason":
		return
	var prop := _site(site)
	var c := Carving.new(id)
	if id == "swarm_meadow":
		prop.position.z -= 1.36
		if ground:
			prop.position.y = ground.height(prop.position)
	perches[id] = prop.position
	if id in ["swarm_ribbon","swarm_eaves","swarm_shutters"]:
		_trace(c,prop,mat,id)
	elif id=="swarm_screen":
		_apparatus(c,prop,mat)
	elif id=="swarm_board" or id=="swarm_stall":
		_table(c,prop,mat,id)
	elif id=="swarm_fork":
		c.beam(Vector3.ZERO,Vector3.UP*1.35,.073,FIR)
		for i in [-1,1]:
			var joint := Vector3(.43*i,1.32+.18*i,0)
			c.slab(joint,Vector3(.94,.258,.11),MOSS if i==-1 else TILE)
			c.slab(joint+Vector3(.46*i,0,0),Vector3(.202,.202,.109),LINEN,0,PI*.25)
			_sprig(c,joint+Vector3(0,.12,0),i==1)
	elif id=="swarm_arch":
		c.arch(Vector3.UP*1.22,.97,.36,.49,[STONE,"917d61","726b61"])
		for x in [-1.146,1.146]:
			for i in 4:
				c.slab(Vector3(x,.155+i*.31,0),Vector3(.37,.301,.49),STONE)
		var fill := Carving.new(id)
		for row in 7:
			var count := 5 if row<5 else 4 if row==5 else 2
			for j in count:
				fill.slab(Vector3(.386*(j-(count-1)*.5),.152+row*.302,0),Vector3(.377,.292,.354),TILE if (j+row)%2 else "944630")
		bricks = _part(prop,fill,mat)
	elif id=="swarm_roof":
		for i in 5:
			c.slab(Vector3(0,.122*(i+1),.93-.37*i),Vector3(1.53,.244*(i+1),.37),STONE)
		c.slab(Vector3(0,1.42,-.64),Vector3(1.53,.54,.118),FIR)
		c.slab(Vector3(0,1.42,-.566),Vector3(.69,.42,.063),TAR)
		_tiles(c,1.8,-.64)
		var meshwork := Carving.new(id)
		_net(meshwork,Vector3(0,1.42,-.52),.66,.391)
		roof_mesh = _part(prop,meshwork,mat)
	elif id in ["swarm_shade","swarm_rail","swarm_meadow"]:
		_garden(c,prop,mat,id)
	else:
		prop.queue_free()
		return
	_commit(prop,c,mat)


func _tiles(c: Carving, y: float, z: float) -> void:
	for i in 7:
		c.slab(Vector3((i-3)*.289,y,z),Vector3(.281,.104,1.12),TILE if i%2 else "bd6648")


func _trace(c: Carving, prop: Node3D, mat: Material, id: String) -> void:
	c.beam(Vector3.ZERO,Vector3.UP*1.66,.084,FIR)
	if id!="swarm_ribbon":
		c.slab(Vector3.UP*1.75,Vector3(1.79,.21,.23),FIR)
		_tiles(c,1.92,0.)
	if id=="swarm_eaves":
		c.slab(Vector3(.262,1.645,.117),Vector3(.5,.107,.09),TAR)
	elif id=="swarm_shutters":
		var slats := Carving.new(id)
		for i in 9:
			slats.slab(Vector3((i-4)*.186,1.,0),Vector3(.179,1.315,.116),TAR if i%2 else "382834")
		for y in [.52,1.52]:
			slats.slab(Vector3(0,y,.105),Vector3(1.721,.11,.091),FIR)
		shutters = _part(prop,slats,mat)
	else:
		c.beam(Vector3(0,1.56,0),Vector3(.53,1.65,0),.066,BLUE)
		c.beam(Vector3(.53,1.65,0),Vector3(.88,1.52,0),.066,BLUE,.009)
	var knot := Carving.new(id)
	knot.slab(Vector3(0,1.25,.191),Vector3(.21,.21,.069),BLUE,0.,PI*.25)
	for x in [-1,1]:
		knot.slab(Vector3(.081*x,1.016,.184),Vector3(.081,.43,.04),BLUE,0.,x*.216)
	ribbons[["swarm_ribbon","swarm_eaves","swarm_shutters"].find(id)] = _part(prop,knot,mat)


func _net(c: Carving, pos: Vector3, width: float, height: float) -> void:
	for i in 7:
		c.slab(pos+Vector3((i-3)*width/6.,0,0),Vector3(.019,height,.023),LINEN)
		c.slab(pos+Vector3(0,(i-3)*height/6.,.013),Vector3(width,.019,.023),LINEN)


func _apparatus(c: Carving, prop: Node3D, mat: Material) -> void:
	c.slab(Vector3.UP*.343,Vector3(2.36,.686,.825),FIR)
	for x in [-1.124,1.124]:
		c.beam(Vector3(x,.684,0),Vector3(x,2.28,0),.063,FIR)
	c.slab(Vector3.UP*2.28,Vector3(2.36,.118,.144),FIR)
	for i in [-1,0,1]:
		var x: float = .71*i
		c.beam(Vector3(x,.68,0),Vector3(x,.891,0),.274,TILE,.173,9)
		c.beam(Vector3(x,.89,0),Vector3(x,.98,0),.173,AMBER,.085,9)
		c.beam(Vector3(x,2.26,0),Vector3(x,1.82,0),.014,LINEN)
	var panel := Carving.new("catch")
	_net(panel,Vector3.UP*1.4,.63,.713)
	screen = _part(prop,panel,mat)
	var cord := Carving.new("thread")
	cord.beam(Vector3.ZERO,Vector3.DOWN*.495,.028,BLUE)
	cord.slab(Vector3.DOWN*.506,Vector3(.128,.128,.039),AMBER,0.,PI*.25)
	thread = _part(prop,cord,mat)
	var yellow := Carving.new("pollen")
	for i in 16:
		yellow.slab(Vector3(.237*sin(i*5.1),.32*cos(i*.787),.094*sin(i)),Vector3.ONE*.052,AMBER,0.,i*.517)
	dust = _part(prop,yellow,mat)


func _table(c: Carving, prop: Node3D, mat: Material, id: String) -> void:
	for x in [-.61,.61]:
		c.slab(Vector3(x,.412,0),Vector3(.13,.824,.76),FIR)
	c.slab(Vector3.UP*.862,Vector3(1.66,.076,.864),FIR)
	var goods := Carving.new(id)
	if id=="swarm_board":
		for i in [-1,1]:
			c.slab(Vector3(.281*i,.977,0),Vector3(.54,.13,.69),LINEN,0.,i*.065)
			for j in 4:
				c.slab(Vector3(.281*i,1.051,(j-1.5)*.116),Vector3(.374,.021,.026),FIR,0.,i*.065)
		_net(goods,Vector3(.451,1.43,-.301),.51,.684)
		pattern = _part(prop,goods,mat)
	else:
		for x in [-.779,.779]:
			c.beam(Vector3(x,.9,-.28),Vector3(x,2.18,-.28),.057,FIR)
		for i in 7:
			c.slab(Vector3((i-3)*.278,2.18,0),Vector3(.278,.114,1.31),AMBER if i%2 else LINEN)
		for i in 5:
			var base := Vector3(.304*(i-2),.9,.15*cos(i*PI))
			goods.beam(base,base+Vector3.UP*.316,.12,AMBER if i%2 else "d37b34",.14,9)
			goods.beam(base+Vector3.UP*.316,base+Vector3.UP*.427,.157,LINEN,.119,9)
		honey = _part(prop,goods,mat)


func _sprig(c: Carving, base: Vector3, sage: bool) -> void:
	c.beam(base,base+Vector3.UP*.439,.022,MOSS)
	for j in 4:
		var side := 1 if j%2 else -1
		var leaf := base+Vector3.UP*(.061+j*.078)
		c.beam(leaf,leaf+Vector3(.156*side,.071,.042),.064,"73916d" if sage else "569244",.013,5)
	if sage:
		c.beam(base+Vector3.UP*.396,base+Vector3.UP*.59,.07,"ab7dc5",.025,6)


func _garden(c: Carving, prop: Node3D, mat: Material, id: String) -> void:
	var height := .214 if id=="swarm_meadow" else .442 if id=="swarm_shade" else .936
	c.slab(Vector3.UP*height*.5,Vector3(2.62,height,.76),STONE if id=="swarm_rail" else FIR)
	var growth := Carving.new(id)
	for i in 9:
		var base := Vector3((i-4)*.277,height,.13*cos(i*PI))
		if id=="swarm_meadow":
			var head := base+Vector3(.059,.524+.141*sin(i),.07)
			c.beam(base,head,.021,MOSS)
			for j in 5:
				var angle := j*TAU/5
				c.beam(head,head+Vector3(.133*sin(angle),.073,.133*cos(angle)),.037,LINEN,.067,5)
			c.beam(head,head+Vector3.UP*.084,.054,AMBER,.038,6)
		else:
			_sprig(growth,base,id=="swarm_rail")
	if id!="swarm_meadow":
		var route := 1 if id=="swarm_shade" else 2
		herb[route] = _part(prop,growth,mat)
		var blossom := Carving.new(id)
		blossom.beam(Vector3.UP*(height+.48),Vector3.UP*(height+.71),.137,AMBER,.04,8)
		flower[route] = _part(prop,blossom,mat)


func refresh(v: Dictionary, still: bool) -> void:
	visible = not v.is_empty()
	if not visible:
		return
	var t := 0. if still else Time.get_ticks_msec()*.001
	var route := int(v.get("route",0))
	var guided := int(v.get("guided",0))
	var ready: bool = v.get("workshop",false)
	for i in ribbons:
		ribbons[i].visible = i<int(v.get("traced",0))
	if shutters:
		shutters.visible = not ready
	if pattern:
		pattern.visible = ready
	if screen:
		var wind: String = v.get("wind","")
		var side: String = v.get("side","")
		screen.visible = side in SLOTS
		thread.visible = wind in SLOTS and v.get("consent",false)
		thread.position = Vector3(.71*SLOTS.get(wind,0),2.246,.097)
		thread.rotation.z = .116*sin(t*12.)
		screen.position.x = .71*SLOTS.get(side,0)
		dust.visible = screen.visible
		var drifting: bool = v.get("gust",0.)>0.
		dust.position = Vector3(thread.position.x,1.36+.16*sin(t*8.) if drifting else 1.36,.182 if drifting or wind!=side else -.091)
	if bricks:
		bricks.visible = route!=1 or guided<1
	if roof_mesh:
		roof_mesh.visible = route==2 and guided>=1
	if honey:
		honey.visible = v.get("open",false)
	for key in herb:
		herb[key].visible = route==key and guided>=2
		flower[key].visible = route==key and v.get("bloom",false)
	var perch := "swarm_fork"
	if route in PATHS:
		perch = "swarm_meadow" if guided>=2 else PATHS[route][guided]
	bees.visible = ready and perch in perches
	if bees.visible:
		bees.position = perches[perch]+Vector3(0,.189 if guided>=3 else .78,-.7)
		pollinators.pollinate(t)
