extends "res://job_props.gd"

const FIR := "563627"
const BRONZE := "ca8547"
const GOLD := "f3be63"
const AQUA := "2b827b"
const CORD := "dfbe7f"
const PAGE := "f3e2bb"
const IRON := "423b40"
const BALLAST := {"lift_west":1,"lift_east":2}
var sacks := {}
var docks := {}
var pennants := []
var signs := {}
var delivery: MeshInstance3D
var pack: MeshInstance3D
var feather: MeshInstance3D
var brake: MeshInstance3D
var handle: MeshInstance3D
var cradle: MeshInstance3D
var travel := Vector3.ZERO
var travel_start := -1
var previous := -.1
var destination := -.1
var current := -.1


func _init() -> void:
	hide()


static func cue(v: Dictionary) -> String:
	var readings: Array = v.get("readings",[])
	if readings.size()!=2 or v.get("landed",false) or int(v.get("released",0))==3:
		return ""
	var marks := PackedStringArray()
	for i in 2:
		if int(readings[i])>0:
			marks.append("%s %d lb" % [["West","East"][i],readings[i]])
	return " · ".join(marks)


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	if id=="lift_pack":
		return
	var prop := _site(site)
	var c := Carving.new(id)
	if id in BALLAST:
		c.beam(Vector3.ZERO,Vector3.UP*2.148,.089,FIR)
		c.beam(Vector3(-.16,2.1,0),Vector3(.82,2.1,0),.084,FIR)
		c.beam(Vector3(0,1.59,0),Vector3(.4,2.1,0),.059,BRONZE)
		var bag := Carving.new(id)
		bag.beam(Vector3.ZERO,Vector3.UP*.45,.244,"ac8460",.337,10)
		bag.beam(Vector3.UP*.45,Vector3.UP*.842,.337,CORD,.092,10)
		bag.beam(Vector3.UP*.824,Vector3.UP*.953,.104,FIR,.142,9)
		bag.beam(Vector3.UP*.93,Vector3.UP*1.832,.033,CORD)
		sacks[BALLAST[id]] = _part(prop,bag,mat)
	elif id=="lift_board" or id=="lift_tally" or id=="lift_bill":
		_receipt(c,prop,mat,id)
	elif id=="lift_latch":
		c.beam(Vector3.ZERO,Vector3.UP*1.23,.162,FIR)
		c.beam(Vector3(0,1.,-.19),Vector3(0,1.,.24),.175,BRONZE)
		var bolt := Carving.new(id)
		bolt.slab(Vector3(.312,0,0),Vector3(.828,.119,.086),IRON)
		bolt.slab(Vector3(.73,-.09,0),Vector3(.106,.233,.085),GOLD)
		brake = _part(prop,bolt,mat)
		brake.position = Vector3(0,1.,.244)
	elif id=="lift_winch":
		for x in [-.58,.58]:
			c.beam(Vector3(x,0,0),Vector3(x,1.073,0),.096,FIR)
		c.beam(Vector3(-.777,.925,0),Vector3(.777,.925,0),.156,IRON)
		for i in 12:
			var x := (i-6)*.087
			c.beam(Vector3(x,.925,0),Vector3(x+.08,.925,0),.275,CORD,.275,11)
		var wheel := Carving.new(id)
		wheel.arch(Vector3.ZERO,.476,.076,.082,[BRONZE],17,TAU)
		for i in 4:
			var rim := Vector3(.497*cos(i*PI*.25),.497*sin(i*PI*.25),0)
			wheel.beam(-rim,rim,.04,FIR)
		wheel.beam(Vector3.UP*.497,Vector3(0,.497,.243),.071,GOLD)
		handle = _part(prop,wheel,mat)
		handle.position = Vector3(.794,.925,0)
		handle.rotation.y = PI*.5
	elif id in ["lift_lower","lift_upper"]:
		_dock(c,prop,mat,id)
	elif id=="lift_post":
		c.beam(Vector3.ZERO,Vector3.UP*2.11,.094,FIR)
		c.slab(Vector3.UP*1.67,Vector3(1.39,.833,.149),AQUA)
		var weight := Carving.new("weight")
		weight.arch(Vector3(0,1.817,.11),.114,.071,.078,[GOLD],10)
		weight.beam(Vector3(0,1.423,.126),Vector3(0,1.83,.126),.259,GOLD,.151,7)
		signs[1] = _part(prop,weight,mat)
		var basket := Carving.new("basket")
		basket.arch(Vector3(0,1.697,.118),.214,.041,.062,[PAGE],10)
		basket.beam(Vector3(0,1.427,.145),Vector3(0,1.72,.145),.171,PAGE,.292,9)
		signs[2] = _part(prop,basket,mat)
	else:
		prop.queue_free()
		return
	_commit(prop,c,mat)


func _receipt(c: Carving, prop: Node3D, mat: Material, id: String) -> void:
	for x in [-.61,.61]:
		c.slab(Vector3(x,.427,0),Vector3(.133,.854,.761),FIR)
	c.slab(Vector3.UP*.894,Vector3(1.611,.08,.91),FIR)
	c.slab(Vector3.UP*.981,Vector3(1.113,.082,.709),AQUA)
	c.slab(Vector3.UP*1.053,Vector3(1.058,.062,.663),PAGE)
	for i in 5:
		c.slab(Vector3(-.157,1.092,(i-2)*.112),Vector3(.567,.018,.028),IRON)
		c.slab(Vector3(.359,1.092,(i-2)*.112),Vector3(.153,.018,.027),BRONZE)
	if id=="lift_board":
		var pen := Carving.new(id)
		pen.beam(Vector3.ZERO,Vector3.UP*.24,.132,IRON,.098,9)
		pen.beam(Vector3.UP*.2,Vector3(.337,1.08,0),.029,GOLD,.012)
		for i in 9:
			var center := Vector3(.134+i*.021,.536+i*.058,0)
			var tip := .112*sin((i+1)*PI/10.)
			pen.beam(center-Vector3(tip,0,0),center+Vector3(tip,.084,0),.039,PAGE,.011)
		feather = _part(prop,pen,mat)
		feather.position = Vector3(.642,.946,-.219)


func _dock(c: Carving, prop: Node3D, mat: Material, id: String) -> void:
	for i in 8:
		c.slab(Vector3(0,.069,.243*(i-3.5)),Vector3(2.42,.138,.236),FIR if i%2 else "844e34")
	for x in [-1.029,1.029]:
		c.beam(Vector3(x,0,0),Vector3(x,3.48,0),.114,FIR)
		c.beam(Vector3(x,2.432,0),Vector3(x*.34,3.281,0),.082,BRONZE)
	c.beam(Vector3(-1.234,3.32,0),Vector3(1.234,3.32,0),.131,FIR)
	var flag := Carving.new(id)
	flag.slab(Vector3(.694,3.034,.167),Vector3(.441,.436,.047),AQUA)
	flag.slab(Vector3(.694,3.028,.197),Vector3(.149,.149,.028),GOLD,0.,PI*.25)
	pennants.append(_part(prop,flag,mat))
	docks[id] = prop.position
	if docks.size()==2:
		_cable(mat)


func _cable(mat: Material) -> void:
	var upper: Vector3 = docks.lift_upper
	var lower: Vector3 = docks.lift_lower
	travel = lower-upper
	var ropes := Carving.new("runner")
	for x in [-.38,.38]:
		var pulley := Vector3(x,3.24,0)
		ropes.rope(upper+pulley,lower+pulley,.296,.037,CORD)
		for end in [upper,lower]:
			ropes.arch(end+pulley,.123,.071,.159,[BRONZE],11,TAU)
	_part(self,ropes,mat)
	var cage := Carving.new("cradle")
	for x in [-.556,.556]:
		for z in [-.493,.493]:
			cage.beam(Vector3(x,0,z),Vector3(x,1.802,z),.052,BRONZE)
			cage.beam(Vector3(x,1.802,z),Vector3(x*.68,2.612,0),.039,CORD)
		for i in 4:
			cage.slab(Vector3(x,.154+.233*i,0),Vector3(.071,.186,1.045),FIR)
	cage.slab(Vector3.UP*.048,Vector3(1.254,.096,1.119),BRONZE)
	cage.slab(Vector3.UP*1.822,Vector3(1.254,.103,1.134),AQUA)
	cage.slab(Vector3.UP*2.601,Vector3(.913,.119,.135),IRON)
	cradle = _part(self,cage,mat)
	var baskets := Carving.new("trial")
	for side in [-1,1]:
		var base := Vector3(0,.109,side*.249)
		baskets.beam(base,base+Vector3.UP*.391,.164,CORD,.239,9)
		baskets.beam(base+Vector3.UP*.39,base+Vector3.UP*.421,.249,FIR,.249,9)
		baskets.arch(base+Vector3.UP*.4,.206,.028,.043,[BRONZE],9)
		baskets.beam(base+Vector3.UP*.424,base+Vector3.UP*.507,.161,AQUA if side<0 else PAGE,.119,9)
	delivery = _part(cradle,baskets,mat)
	var crate := Carving.new("crate")
	crate.slab(Vector3.UP*.449,Vector3(.846,.694,.676),"995736")
	for x in [-.308,.308]:
		crate.slab(Vector3(x,.456,0),Vector3(.077,.731,.726),CORD)
	crate.slab(Vector3(0,.493,.349),Vector3(.229,.171,.03),PAGE)
	pack = _part(cradle,crate,mat)


func refresh(v: Dictionary, still: bool) -> void:
	visible = not v.is_empty()
	if not visible:
		destination = -.1
		travel_start = -1
		return
	var landed: bool = v.get("landed",false)
	var released := int(v.get("released",0))
	for bit in sacks:
		sacks[bit].position = Vector3(.648,.063 if released&bit else .277,0)
	if feather:
		feather.visible = v.get("quill",false)
	if brake:
		brake.rotation.z = 0. if landed else -.713
	if handle:
		handle.rotation.x = (released+int(landed))*.418
	for flag in pennants:
		flag.visible = v.get("open",false)
	if pack:
		pack.visible = int(v.get("cleared",0))<2
	if delivery:
		delivery.visible = v.get("sent",false) and not v.get("delivered",false)
	for key in signs:
		signs[key].visible = key==int(v.get("tariff",0))
	if cradle:
		var now := Time.get_ticks_msec()
		var target := 0. if v.get("sent",false) or v.get("delivered",false) else 1. if landed else .5
		if still or destination<0:
			current = target
			travel_start = -1
		elif target!=destination:
			previous = current
			travel_start = now
		destination = target
		if travel_start>=0:
			var phase := smoothstep(0.,maxf(1.,2600.*absf(previous-target)),float(now-travel_start))
			current = lerpf(previous,target,phase)
			if phase>=1.:
				travel_start = -1
		cradle.rotation.z = .037*sin(now*.0021) if not landed and not still else 0.
		var hub: Vector3 = docks.lift_upper+travel*current+Vector3.UP*(3.24-1.184*current*(1.-current))
		cradle.position = hub-cradle.basis*Vector3.UP*2.601
