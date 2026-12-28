extends RefCounted

const Carving := preload("res://wild_carving.gd")
const BRASS := "d89038"
const EDGE := "ffce76"
const IRON := "342d3c"
const STEEL := "5d5962"
static var parts := {}
var hull: Node3D
var gear: Node3D
var wheels: Array[Node3D] = []
var fallen := 0.


static func cog(c: Carving, p: Vector3, r: float) -> void:
	c.beam(p-Vector3.BACK*.064,p+Vector3.BACK*.056,r,BRASS,r,16)
	c.beam(p+Vector3.BACK*.05,p+Vector3.BACK*.063,r*.83,IRON,r*.81,16)
	c.beam(p+Vector3.BACK*.06,p+Vector3.BACK*.11,r*.22,EDGE)
	for i in 12:
		var axis := Vector3.RIGHT.rotated(Vector3.BACK,TAU*i/12.)
		c.beam(p+axis*r*.94,p+axis*r*1.13,r*.124,EDGE,r*.113,5)
		if i%2 == 0:
			c.beam(p+Vector3.BACK*.072,p+axis*r*.83+Vector3.BACK*.072,.023,BRASS)


func fit(rig: Node3D) -> void:
	if parts.is_empty():
		var metal := StandardMaterial3D.new()
		metal.vertex_color_use_as_albedo = true
		metal.metallic = .47
		metal.roughness = .43
		for id in ["Beast","Fronds","PalpL","PalpR","Axle"]:
			var c := Carving.new(id)
			if id == "Beast":
				c.slab(Vector3.UP*.45,Vector3(.71,.55,.83),IRON)
				c.beam(Vector3(0,.54,-.24),Vector3(0,.54,.43),.374,BRASS,.338,10)
				c.slab(Vector3(0,.55,.445),Vector3(.57,.176,.064),IRON)
				for x in [-1.,1.]:
					c.slab(Vector3(.15*x,.55,.484),Vector3(.194,.061,.023),"ff6f28")
				c.beam(Vector3(0,.56,-.12),Vector3(0,.977,-.075),.116,IRON,.053)
			elif id == "Axle":
				for side in [-1.,1.]:
					c.beam(Vector3(.286*side,0,0),Vector3(.464*side,0,0),.216,STEEL,.216,12)
					c.beam(Vector3(.464*side,0,0),Vector3(.485*side,0,0),.164,BRASS,.16,10)
					c.beam(Vector3(.484*side,0,0),Vector3(.498*side,0,0),.074,IRON)
					for i in 5:
						var p := Vector3(.489*side,0,0)
						c.beam(p,p+Vector3.UP.rotated(Vector3.RIGHT,i*TAU/5.)*.153,.013,EDGE)
			elif id == "Fronds":
				cog(c,Vector3.ZERO,.289)
			else:
				var sign_x := -1. if id=="PalpL" else 1.
				c.beam(Vector3.ZERO,Vector3(sign_x*.163,0,.29),.09,EDGE,.057)
				c.slab(Vector3(sign_x*.108,0,.31),Vector3(.392,.213,.16),BRASS)
				for i in 4:
					var p := Vector3(sign_x*(i*.096-.044),0,.37)
					c.beam(p,p+Vector3.BACK*.104,.042,STEEL,.009)
			var mesh := c.finish()
			mesh.surface_set_material(0,metal)
			parts[id] = mesh
	hull = rig.find_child("Beast",true,false)
	gear = hull.get_node("Fronds")
	gear.position = Vector3(0,.981,.053)
	for key in ["Beast","Fronds","PalpL","PalpR"]:
		var part := rig.find_child(key,true,false) as MeshInstance3D
		part.mesh = parts[key]
	for z in [-.21,.21]:
		var wheel := MeshInstance3D.new()
		wheel.mesh = parts.Axle
		hull.add_child(wheel)
		wheel.position = Vector3(0,.239,z)
		wheels.append(wheel)


func advance(travel: Vector3, dt: float, hit: float, flinch: float) -> void:
	fallen = 0.
	hull.rotation = Vector3(hit*.075-flinch*.19,0,0)
	hull.position = Vector3(0,0.,.11*hit-.06*flinch)
	gear.rotation.z += .61*dt-travel.z*2.3
	for wheel in wheels:
		wheel.rotation.x += travel.z/.216


func fall(actor: Node3D, dt: float) -> bool:
	var holding: bool = actor.loot_id!=""
	fallen = minf(.75 if holding else 1.,fallen+dt)
	var tip := smoothstep(.08,.53,fallen)
	var bounce := .14*sin(PI*smoothstep(.53,.74,fallen))
	hull.rotation = Vector3(0.,0.,tip*1.571-bounce)
	hull.position.y = .49*tip
	gear.rotation.z += dt*(1.-tip)
	actor.loot_lift = .87
	return fallen>=1.
