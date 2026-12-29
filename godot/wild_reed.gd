extends RefCounted


var shelters := {}


func shelter(choice: int) -> void:
	for side in shelters:
		if is_instance_valid(shelters[side]):
			shelters[side].visible = choice == side


func place(land, site: Dictionary) -> void:
	var at := Vector3(site.x, 0., site.z)
	var key: String = site.id.trim_prefix("toll_pier_rush_")
	if key in ["clinic", "stove", "lintel"]:
		at.z -= 1.48
	at.y = land.footing.height(at)
	var shape := MeshInstance3D.new()
	shape.mesh = carve(site.id)
	shape.position = at
	shape.material_override = land.materials.Craft
	shape.visibility_range_end = 42.
	land._scenery(shape)
	if key in ["clinic", "stove"]:
		var side := 1 if key == "clinic" else 2
		var awning := MeshInstance3D.new()
		awning.mesh = carve("toll_pier_rush_awning")
		awning.material_override = land.materials.Craft
		awning.visibility_range_end = shape.visibility_range_end
		shape.add_child(awning)
		shelters[side] = awning
		shelter(int(land._progress.get("hospice_roof", 0)))


static func carve(id: String) -> ArrayMesh:
	var c := preload("res://wild_carving.gd").new(id)
	var key := id.trim_prefix("toll_pier_rush_")
	var oak := "67432c"
	var bronze := "bc8951"
	var cloth := "3b7167"
	var straw := "c3964e"
	match key:
		"awning":
			for side in [-1., 1.]:
				for i in 15:
					var z := -.98 + i * .14
					c.slab(Vector3(.695 * side, 2.52, z), Vector3(1.56, .134, .145), straw if i % 3 else "ac753b", 0., -.39 * side)
				c.slab(Vector3(0., 2.45, side), Vector3(1.01, .13, .08), cloth)
				c.slab(Vector3(1.38 * side, 2.17, 0.), Vector3(.13, .25, 2.09), cloth)
			c.beam(Vector3(0., 2.84, -1.15), Vector3(0., 2.84, 1.15), .09, bronze)
		"clinic", "stove", "lintel":
			for side in [-1., 1.]:
				c.beam(Vector3(side, -.14, 0.), Vector3(side, 2.23, 0.), .106, oak)
				c.beam(Vector3(side, 1.58, 0.), Vector3(.49 * side, 2.16, 0.), .072, oak)
				c.beam(Vector3(side, 2.2, -.85), Vector3(side, 2.2, .85), .08, oak)
			c.slab(Vector3.UP * 2.14, Vector3(2.47, .14, .16), oak)
			if key == "lintel":
				c.rope(Vector3(-1., 2.1, .08), Vector3(.44, 2.1, .08), .47, .033, straw)
				c.slab(Vector3(.39, 1.64, .11), Vector3(.77, .15, .1), bronze, 0., .88)
			else:
				c.slab(Vector3.UP * .84, Vector3(2.34, .14, .9), oak)
				for x in [-.83, .83]:
					c.slab(Vector3(x, .41, 0.), Vector3(.12, .82, .74), oak)
				if key == "clinic":
					for x in [-.57, -.19, .19]:
						c.beam(Vector3(x, 1.08, -.25), Vector3(x, 1.08, .26), .16, "ebe1bf", .16, 10)
						c.beam(Vector3(x, 1.08, .26), Vector3(x, 1.08, .28), .056, oak)
					c.beam(Vector3(.64, .91, 0.), Vector3(.64, 1.26, 0.), .16, cloth, .096)
					c.beam(Vector3(.64, 1.26, 0.), Vector3(.64, 1.34, 0.), .083, bronze)
				else:
					c.beam(Vector3.UP * .92, Vector3.UP * 1.19, .34, "363137", .44, 12)
					c.beam(Vector3.UP * 1.19, Vector3.UP * 1.34, .44, "363137", .39, 12)
					c.beam(Vector3.UP * 1.34, Vector3.UP * 1.36, .37, "c56328", .36, 12)
					c.arch(Vector3.UP * 1.31, .43, .038, .046, [bronze], 12)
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
