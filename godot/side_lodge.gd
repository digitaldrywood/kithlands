extends "res://job_props.gd"

const RISERS := ["side_ramp_heel","side_ramp_seam","side_ramp_sill"]
const METAL := "474556"
const BRASS := "f0b54a"
const WOOD := "91502f"
var press := {}
var ramp := {}
var cuts := {}
var disc: MeshInstance3D
var stop: MeshInstance3D
var bread: MeshInstance3D
var cart: MeshInstance3D


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	var p := _site(site)
	var c := Carving.new(id)
	if id.begins_with("side_ramp_"):
		ramp[id] = p
	else:
		press[id] = p
	if id == "side_tin_lever":
		for x in [-.59, .59]:
			c.slab(Vector3(x,.86,0),Vector3(.21,1.72,.24),WOOD)
		c.slab(Vector3.UP*1.66,Vector3(1.51,.27,.36),METAL)
		c.slab(Vector3(0,1.74,.25),Vector3(.156,.13,.25),BRASS)
		var wheel := Carving.new("flywheel")
		for i in 16:
			var a := Vector3.DOWN.rotated(Vector3.BACK,-TAU*i/16.)*.58
			var b := Vector3.DOWN.rotated(Vector3.BACK,-TAU*(i+1)/16.)*.58
			wheel.beam(a,b,.054,METAL)
			if i%4==0:
				wheel.beam(Vector3.ZERO,a,.045,WOOD)
		wheel.slab(Vector3(0,-.49,.063),Vector3(.105,.33,.057),"fff7db")
		disc = _part(p,wheel,mat)
		disc.position = Vector3(0,.98,.24)
		var brake := Carving.new("brake")
		brake.beam(Vector3(.028,1.66,.35),Vector3(.028,1.412,.35),.055,BRASS)
		stop = _part(p,brake,mat)
	elif id == "side_tin_drawer":
		c.slab(Vector3.UP*.39,Vector3(1.28,.78,.89),METAL)
		var loaf := Carving.new("loaf")
		loaf.slab(Vector3.UP*.86,Vector3(.92,.19,.58),"ac6c44")
		loaf.crag(Vector3.UP*.93,Vector3(.41,.238,.268),["f8bd59","dfa453"],12,.68)
		bread = _part(p,loaf,mat)
	elif id in RISERS:
		var i := RISERS.find(id)
		var bed := [.08,.06,.1]
		var length := 1.79
		c.slab(Vector3.UP*bed[i]*.5,Vector3(1.59,bed[i],length),METAL)
		var stone := Carving.new("stone")
		stone.slab(Vector3.UP*.01,Vector3(1.55,.02,length),"b9b2a6")
		for j in 5:
			stone.slab(Vector3(0,.02,(j-2)*.31),Vector3(1.39,.002,.019),"817971")
		cuts[i] = _part(p,stone,mat)
		cuts[i].position.y = bed[i]
	else:
		c.slab(Vector3.UP*.07,Vector3(1.44,.14,.81),METAL)
		var barrow := Carving.new("barrow")
		barrow.slab(Vector3.UP*.62,Vector3(.82,.22,.96),WOOD)
		for x in [-.32,.32]:
			barrow.beam(Vector3(x,.56,-.47),Vector3(x,.85,1.03),.05,WOOD)
		barrow.beam(Vector3(-.089,.41,-.44),Vector3(.089,.41,-.44),.284,METAL)
		cart = _part(p,barrow,mat)
	_commit(p,c,mat)


func refresh(v: Dictionary) -> void:
	var tin: Dictionary = v.get("side_tin",{})
	var work: Dictionary = v.get("side_ramp",{})
	for p in press.values():
		p.visible = not tin.is_empty()
	for p in ramp.values():
		p.visible = not work.is_empty()
	if disc:
		disc.rotation.z = -int(tin.get("stroke",0))*PI*.5
		stop.visible = tin.get("braked",false)
	if bread:
		bread.visible = not tin.get("removed",false)
	if cart:
		cart.visible = not work.get("paved",false)
	var wedges: Array = work.get("wedges",[])
	for i in cuts:
		cuts[i].visible = i<wedges.size() and wedges[i]>0
		if cuts[i].visible:
			cuts[i].scale.y = wedges[i]
