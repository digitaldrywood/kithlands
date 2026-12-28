extends RefCounted


static func place(land, site: Dictionary) -> void:
	var at := Vector3(site.x, 0., site.z)
	at.y = land.footing.height(at)
	var shape := MeshInstance3D.new()
	shape.mesh = carve(site.id)
	shape.position = at
	shape.material_override = land.materials.Craft
	shape.visibility_range_end = 42.
	land._scenery(shape)


static func carve(id: String) -> ArrayMesh:
	var c := preload("res://wild_carving.gd").new(id)
	var key := id.trim_prefix("toll_pier_rush_")
	var oak := "67432c"
	var bronze := "bc8951"
	var cloth := "3b7167"
	var straw := "c3964e"
	match key:
		"tower":
			for side in [-1., 1.]:
				c.beam(Vector3(.63*side,0,0),Vector3(.46*side,1.95,0),.135,oak)
				c.beam(Vector3(.48*side,1.74,0),Vector3(.47*side,1.84,0),.16,bronze)
				c.slab(Vector3(.34*side,2.04,0),Vector3(.88,.13,1.1),"695441",0,-.43*side)
				c.beam(Vector3(.63*side,.06,-.64),Vector3(.57*side,.81,0),.083,oak)
			c.slab(Vector3(0,1.69,0),Vector3(1.42,.15,.23),oak)
			c.rope(Vector3(-.31,1.69,.17),Vector3(.14,1.69,.17),.31,.047,bronze)
			c.slab(Vector3(-.74,1.02,.21),Vector3(.88,.33,.08),cloth,0,.1)
			c.slab(Vector3(-1.16,1.,.26),Vector3(.3,.3,.08),straw,0,.78)
		"mill":
			var hub := Vector3(0,1.,0)
			for z in [-.48,.48]:
				c.beam(Vector3(0,0,z),Vector3(0,1.2,z),.12,oak)
			c.beam(hub-.68*Vector3.BACK,hub+.68*Vector3.BACK,.17,bronze)
			for i in 12:
				var angle := TAU*i/12.
				var rim := hub+Vector3.RIGHT.rotated(Vector3.BACK,angle)*.82
				c.beam(hub,rim,.052,oak)
				c.slab(rim,Vector3(.17,.39,.73),oak if i%2 else "906940",0,angle)
				c.slab(rim+Vector3.BACK*.36,Vector3(.1,.47,.04),bronze,0,angle)
			c.rope(hub+Vector3.BACK*.61,Vector3(.98,.05,.28),.19,.039,straw)
		"blind":
			for i in 23:
				var x := i*.104-1.13
				var height := c.rng.randf_range(.86,1.28)
				c.beam(Vector3(x,0,0),Vector3(x,height,0),.059,straw if i%3 else "9d7840",.042,5)
			for y in [.31,.73]:
				c.slab(Vector3(0,y,.08),Vector3(2.51,.09,.1),oak)
			for side in [-1.,1.]:
				c.beam(Vector3(1.23*side,0,-.14),Vector3(1.23*side,1.72,-.14),.1,oak)
				c.slab(Vector3(.61*side,1.67,-.22),Vector3(1.47,.1,.93),cloth,0,-.16*side)
		"loom":
			for side in [-1.,1.]:
				c.beam(Vector3(.83*side,0,0),Vector3(.83*side,1.67,0),.083,oak)
				c.slab(Vector3(.83*side,.08,0),Vector3(.25,.16,1.),oak)
			for y in [.48,1.48]:
				c.beam(Vector3(-1.,y,0),Vector3(1.,y,0),.084,bronze)
			for i in 13:
				var x := -.72+i*.12
				c.beam(Vector3(x,.46,0),Vector3(x,1.51,0),.018,straw,.018,4)
			for i in 7:
				c.slab(Vector3(0,.53+i*.081,.018),Vector3(1.49,.064,.04),cloth if i%3 else straw)
		"horn":
			for x in [-.48,.48]:
				c.beam(Vector3(x,0,0),Vector3(x,1.09,0),.1,oak)
			var last := Vector3(-1.,1.43,0)
			for i in 10:
				var t := (i+1.)*.1
				var tip := Vector3(2.*t-1.,.97+pow(2.*t-1.,2)*.46,0)
				c.beam(last,tip,.063+.32*pow(t-.1,3),bronze if i in [2,7,9] else "e7d1a0",.063+.32*pow(t,3),9)
				last=tip
			c.slab(Vector3(-.05,.68,0),Vector3(.62,.69,.04),cloth)
			c.slab(Vector3(-.05,.53,.04),Vector3(.27,.27,.04),straw,0,.78)
	return c.finish()
