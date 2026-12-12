extends RefCounted
## Cultural architecture follows the authoritative door and road footprints.
## All meshes are already in the active homeland's streamed pack.

const GATES := {
	"alden": "Ropewalk",
	"rook": "BlastPortal",
	"mira": "RainPorch",
	"brin": "Lodge",
	"kest": "WingGate",
	"fenn": "ConchPortal",
	"vara": "Scriptorium",
	"oren": "RootPortal",
	"sol": "Vespers"
}
const SPANS := {
	"alden": "TowSpan",
	"rook": "KilnSpan",
	"mira": "GardenRun",
	"brin": "CopperRail",
	"kest": "ScoutTrail",
	"fenn": "NacreSpan",
	"vara": "RuneRoad",
	"oren": "RootSpan",
	"sol": "PilgrimSpan"
}
const BANKS := {
	"alden": "Pollard",
	"mira": "ChalkBeds",
	"brin": "CopperSeam",
	"kest": "Windfall",
	"vara": "IceFloe",
	"sol": "SunkArch"
}
const EDGES := {
	"alden": "Reeds",
	"rook": "Embers",
	"mira": "Daisy",
	"brin": "Pebbles",
	"kest": "Fern",
	"fenn": "Kelp",
	"vara": "Pebbles",
	"oren": "Reeds",
	"sol": "Reeds"
}


static func furnish(region: Node3D, id: String, houses: Array) -> void:
	# Roof visibility owns the relief too, including during the threshold transition.
	for house in houses:
		if not is_instance_valid(house) or not house.roof:
			continue
		var arch := MeshInstance3D.new()
		house.roof.add_child(arch)
		arch.mesh = region.library[GATES[id]]
		arch.material_override = house.roof.material_override
		arch.transform = house.roof.transform.affine_inverse()


static func byway(region: Node3D, id: String, rect: Rect2, rooms: Array) -> void:
	var along := Vector2.RIGHT if rect.size.x > rect.size.y else Vector2.DOWN
	var cross := along.orthogonal()
	var yaw := PI / 2 if along == Vector2.RIGHT else 0.0
	var mid := rect.get_center()
	var length := maxf(rect.size.x, rect.size.y)
	# Roads overlap each square by seven metres. Terminate railings at the junction.
	var count := maxi(1, ceili((length - 14.0) / 3.0))
	for i in count:
		var p := mid + along * (i + 0.5 - count * 0.5) * 3.0
		region.place(SPANS[id], p.x, p.y, 1, yaw)
	region.lamp(mid.x + cross.x * 2.6, mid.y + cross.y * 2.6, Color(region.BIOMES[id][2]), 2.3)
	for i in ceili((length - 11) * 1.54):
		for side in [-1, 1]:
			var p: Vector2 = (
				mid
				+ along * ((i * 0.65) - (length - 11) * 0.5)
				+ cross * float(side) * region.rng.randf_range(2.94, 3.34)
			)
			if region.distance_to_floor(p, rooms) < 0.24:
				continue
			region.place(
				"Slate" if id in ["brin", "sol", "vara"] else "Stone",
				p.x,
				p.y,
				region.rng.randf_range(0.41, 0.88),
				region.rng.randf() * TAU,
				-0.27
			)
			if i % 3 == 0:
				region.place(EDGES[id], p.x, p.y, 0.71, region.rng.randf() * TAU)
