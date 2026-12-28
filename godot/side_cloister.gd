extends "res://job_props.gd"

const MOULDS := ["side_salt_bird","side_salt_leaf","side_salt_sun"]
const COPPER := "cb7643"
const OAK := "724328"
const IRON := "3c3539"
const GOLD := "f3c956"
const SALT := "f7ecdf"
var props := {}
var salt := {}
var leaks := {}
var samples := {}
var debris: MeshInstance3D
var step: MeshInstance3D
var ladle: MeshInstance3D
var extension: MeshInstance3D


func _stamp(c: Carving, i: int) -> void:
	c.slab(Vector3(0,.5,0),Vector3(.88,.94,.13),IRON)
	var p := Vector3(0,.5,.084)
	if i==0:
		c.beam(p+Vector3.DOWN*.22,p+Vector3.UP*.24,.057,GOLD,.031)
		for x in [-1.,1.]:
			c.beam(p,p+Vector3(.338*x,.246,0),.091,GOLD,.013)
			c.beam(p,p+Vector3(.119*x,-.34,0),.046,GOLD,.009)
	elif i==1:
		c.beam(p+Vector3.DOWN*.344,p+Vector3.UP*.34,.027,GOLD)
		for x in [-1.,1.]:
			for y in 3:
				var a := p+Vector3.UP*(y*.181-.27)
				c.beam(a,a+Vector3(x*.223,.196,0),.065,GOLD,.01)
	else:
		c.beam(p,p+Vector3.BACK*.061,.142,GOLD,.142,12)
		for j in 10:
			var d := Vector3.UP.rotated(Vector3.BACK,.2*PI*j)
			c.beam(p+d*.15,p+d*.36,.044,GOLD,.008)


func _frame(c: Carving,p: Node3D,mat: Material) -> void:
	for x in [-.59,.59]:
		c.beam(Vector3(x,0,0),Vector3(x,2.04,0),.087,OAK)
		for i in 3:
			c.beam(Vector3(x,.79+.55*i,0),Vector3(x,.79+.55*i,.144),.039,GOLD)
	var stair := Carving.new("step")
	for i in 2:
		stair.slab(Vector3(-.26,.117+i*.208,.79-i*.33),Vector3(.89,.211,.384),OAK)
		stair.slab(Vector3(-.26,.228+i*.208,.79-i*.33),Vector3(.96,.052,.39),COPPER)
	step = _part(p,stair,mat)
	var spoon := Carving.new("ladle")
	spoon.beam(Vector3(-.59,0,.14),Vector3(.59,0,.14),.042,IRON)
	spoon.beam(Vector3(0,0,.14),Vector3(0,-.43,.23),.036,COPPER)
	spoon.beam(Vector3(0,-.56,.31),Vector3(0,-.422,.31),.074,COPPER,.195,10)
	ladle = _part(p,spoon,mat)
	ladle.position.y = 1.34
	var handle := Carving.new("handle")
	handle.beam(Vector3(0,.79,.14),Vector3(.41,1.81,.14),.044,COPPER)
	handle.beam(Vector3(.41,1.81,.14),Vector3(.447,1.915,.14),.078,GOLD)
	extension = _part(p,handle,mat)


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	var p := _site(site)
	props[id] = p
	var c := Carving.new(id)
	if id in MOULDS:
		var i := MOULDS.find(id)
		_stamp(c,i)
		var coat := Carving.new("crust")
		for j in 8:
			coat.slab(Vector3((j%3-1)*.217,.22+j*.08,.164),Vector3(.16,.105,.046),SALT,0,.17*j)
		salt[i] = _part(p,coat,mat)
		var line := Carving.new("seam")
		line.beam(Vector3(-.35,.83,.164),Vector3(.28,.091,.164),.026,"80d4f0")
		leaks[i] = _part(p,line,mat)
	elif id=="side_salt_font":
		c.beam(Vector3.ZERO,Vector3.UP*.96,.55,"958575",.72,12)
		c.beam(Vector3.UP*.96,Vector3.UP*.988,.634,"78a6c2",.634,12)
		for i in 4:
			c.beam(Vector3.UP*(.18+.209*i),Vector3.UP*(.22+.209*i),.605+.037*i,IRON,.605+.037*i,12)
	elif id=="side_ladle_frame":
		_frame(c,p,mat)
	else:
		for x in [-.654,.654]:
			c.slab(Vector3(x,.38,0),Vector3(.18,.76,.58),OAK)
		c.slab(Vector3.UP*.79,Vector3(1.662,.121,.764),COPPER)
		if id=="side_salt_shelf":
			for i in 3:
				var sample := Carving.new("sample")
				_stamp(sample,i)
				samples[i] = _part(p,sample,mat)
				samples[i].position.y = .85
			var grit := Carving.new("grit")
			for j in 9:
				grit.crag(Vector3((j%3-1)*.224,.85,(j/3.-1.)*.164),Vector3(.169,.195,.134),[IRON,"615453"],5,.57)
			debris = _part(p,grit,mat)
		else:
			for j in 3:
				c.slab(Vector3(0,.898+j*.072,0),Vector3(1.11,.072,.32),OAK,.114*j)
	_commit(p,c,mat)


func refresh(v: Dictionary) -> void:
	for id: String in props:
		props[id].visible = v.has(id.rsplit("_",true,1)[0])
	var s: Dictionary = v.get("side_salt",{})
	for i in salt:
		salt[i].visible = (int(s.get("rinsed",0)) & (1<<i))==0
		leaks[i].visible = s.get("leak",0)==i+1
		if leaks[i].visible and s.get("display",0)>0:
			props[MOULDS[i]].visible = false
	for i in samples:
		samples[i].visible = s.get("display",0)==1 and s.get("leak",0)==i+1
	if debris:
		debris.visible = s.get("display",0)==2
	if ladle:
		var l: Dictionary = v.get("side_ladle",{})
		var peg := int(l.get("peg",0))
		ladle.position.y = .79+.55*(peg-1) if peg>0 else 1.34
		step.visible = l.get("fitting",0)==1
		extension.visible = l.get("fitting",0)==2 and peg==1
