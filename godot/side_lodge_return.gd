extends "res://job_props.gd"

const Brass := preload("res://brass_dissenter.gd")
const OAK := "894833"
const METAL := "493c3e"
const GOLD := "f6bd57"
const LIGHT := "f0d3ad"
var props := {}
var weights := {}
var wheel: MeshInstance3D
var wagon: MeshInstance3D
var box: MeshInstance3D
var hands: MeshInstance3D
var track: MeshInstance3D


func _freight(mat: Material) -> void:
	var a: Vector3 = props.side_freight_push.position
	var b: Vector3 = props.side_freight_brake.position
	var rail := Carving.new("Copperbell freight rail")
	var cart := Carving.new("Nim’s oven cart")
	for x in [-.44,.44]:
		var dx := Vector3(x,.106,0)
		rail.beam(a+dx,b+dx,.084,METAL)
		for z in [-.44,.44]:
			cart.beam(Vector3(x-.09,.34,z),Vector3(x+.09,.34,z),.181,METAL,.181,12)
			cart.beam(Vector3(x-.101,.34,z),Vector3(x+.101,.34,z),.109,GOLD,.109,10)
	for i in 16:
		rail.slab(a.lerp(b,i/15.),Vector3(1.353,.128,.175),OAK)
	track = _part(self,rail,mat)
	cart.slab(Vector3.UP*.567,Vector3(1.164,.238,1.47),OAK)
	cart.slab(Vector3.UP*.968,Vector3(.914,.571,1.18),"be8351")
	for x in [-.38,.38]:
		cart.slab(Vector3(x,.961,0),Vector3(.086,.693,1.215),METAL)
	wagon = _part(self,cart,mat)
	var lock := Carving.new("Closed roll")
	lock.slab(Vector3(0,.984,.636),Vector3(.36,.271,.092),METAL)
	lock.beam(Vector3(0,.969,.681),Vector3(0,.969,.717),.109,GOLD)
	box = _part(wagon,lock,mat)
	var tally := Carving.new("Eleven hands")
	for i in 11:
		var x := .052*(i-5)
		tally.slab(Vector3(x,.961,.604),Vector3(.029,.244 if i%5!=4 else .312,.02),GOLD)
	hands = _part(wagon,tally,mat)


func place(site: Dictionary, mat: Material) -> void:
	var id: String = site.id
	var p := _site(site)
	props[id] = p
	var c := Carving.new(id)
	match id:
		"side_freight_push","side_freight_brake","side_dissent_switch":
			var x := -.72 if id!="side_dissent_switch" else 0.
			c.beam(Vector3.RIGHT*x,Vector3(x,.88,0),.133,METAL)
			c.beam(Vector3(x,.69,0),Vector3(x,1.26,-.409),.046,GOLD)
			c.beam(Vector3(x-.179,1.26,-.409),Vector3(x+.179,1.26,-.409),.067,OAK)
			if not track and props.has("side_freight_push") and props.has("side_freight_brake"):
				_freight(mat)
		"side_dissent_west","side_dissent_east":
			var bit := 1 if id.ends_with("west") else 2
			for x in [-.727,.727]:
				c.beam(Vector3.RIGHT*x,Vector3(x,2.05,0),.091,OAK)
			c.slab(Vector3.UP*2.086,Vector3(1.73,.219,.194),GOLD)
			c.beam(Vector3.UP*.81,Vector3.UP*2.176,.041,METAL)
			var weight := Carving.new("Hanging tally")
			weight.beam(Vector3.ZERO,Vector3.UP*.774,.323,METAL,.237,8)
			weight.beam(Vector3.UP*.12,Vector3.UP*.291,.335,GOLD,.319,8)
			weights[bit] = _part(p,weight,mat)
		"side_dissent_window":
			c.slab(Vector3.UP*.472,Vector3(1.366,.951,.482),OAK)
			var cog := Carving.new("Counting teeth")
			Brass.cog(cog,Vector3.ZERO,.512)
			wheel = _part(p,cog,mat)
			wheel.position = Vector3(0,1.073,.281)
		_:
			c.slab(Vector3.UP*.39,Vector3(.732,.78,.432),OAK)
			c.slab(Vector3.UP*.792,Vector3(1.169,.122,.647),METAL)
			if id in ["side_freight_race","side_freight_ring","side_freight_roll"]:
				Brass.cog(c,Vector3(0,1.144,0),.317)
			elif id=="side_freight_gauge":
				for i in 8:
					c.slab(Vector3((i-3.5)*.129,.868,0),Vector3(.042,.059,.32),GOLD)
			else:
				c.slab(Vector3.UP*.867,Vector3(.544,.041,.411),LIGHT)
				c.beam(Vector3(.137,.891,.049),Vector3(.137,.942,.049),.101,"a53729")
	_commit(p,c,mat)


func refresh(v: Dictionary, still: bool) -> void:
	for id: String in props:
		props[id].visible = v.has(id.rsplit("_",true,1)[0])
	var a: Dictionary = v.get("side_freight",{})
	if track:
		track.visible = not a.is_empty()
		wagon.visible = track.visible and a.get("step",0)>=5
		box.visible = a.get("step",0)>=6 and a.get("rule",0)==2
		hands.visible = a.get("step",0)>=6 and not box.visible
		wagon.position = props.side_freight_push.position.lerp(props.side_freight_brake.position,a.get("crossing",0.))
	var d: Dictionary = v.get("side_dissent",{})
	for bit in weights:
		var down: bool = d.get("defeated",false) or d.get("open",0.)>0 or (int(d.get("last",0))&bit)!=0
		weights[bit].position.y = .045 if down else .995
	if wheel:
		wheel.visible = d.get("trophy",false)
		wheel.rotation.z = 0. if still else Time.get_ticks_msec()*.00037
	if props.has("side_dissent_count"):
		props.side_dissent_count.visible = d.get("defeated",false) and not d.get("trophy",false)
