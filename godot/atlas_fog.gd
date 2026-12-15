extends RefCounted

var revision := 0
var surveyed := {}
var clearings := {}
var texture: ImageTexture
var canvas: Image
var dirty := false
var visited_districts := {}
var districts_revision := -1
var bounds := Rect2i()
var grain := FastNoiseLite.new()


func _init() -> void:
	grain.seed = 724
	grain.frequency = .087
	grain.fractal_octaves = 4


func receive(frame: Dictionary) -> void:
	var total := int(frame.get("survey_rev", 0))
	var cells: Array = frame.get("surveyed", [])
	if cells.is_empty() and total == revision:
		return
	if cells.size() == total:
		clearings.clear()
		surveyed.clear()
		texture = null
		canvas = null
		districts_revision = -1
		revision = 0
	if revision + cells.size() != total:
		revision = 0
		return
	for pair in cells:
		var index := Vector2i(int(pair[0]), int(pair[1]))
		if not surveyed.has(index):
			surveyed[index] = true
			_reveal(index * 2 + Vector2i.ONE)
	revision = total


func _reveal(p: Vector2i) -> void:
	var below := p.x > 75 and p.x < 200
	var radius := 5 if below else 9
	var square := Rect2i(p - Vector2i.ONE * radius, Vector2i.ONE * radius * 2)
	for y in range(square.position.y, square.end.y):
		for x in range(square.position.x, square.end.x):
			var tile := Vector2i(x, y)
			if (Vector2(tile - p) + Vector2(.5, .5)).length_squared() > radius * radius:
				continue
			if below:
				if p.x > 155 and (p.y < -17) != (y < -17):
					continue
				if p.x <= 155 and p.y > -38 and (p.x >= 143) != (x >= 143):
					continue
			if clearings.has(tile):
				continue
			clearings[tile] = true
			if canvas and bounds.has_point(tile):
				canvas.set_pixelv(tile - bounds.position, Color(0., 0., 0., 0.))
				dirty = true


func known(at: Vector2) -> bool:
	return clearings.has(Vector2i((at * .5).floor()))


func scouted(at: Vector2) -> bool:
	var cell := Vector2i((at / 4.).floor())
	for y in range(cell.y - 2, cell.y + 3):
		for x in range(cell.x - 2, cell.x + 3):
			if surveyed.has(Vector2i(x, y)) and at.distance_squared_to(Vector2(x * 4 + 2, y * 4 + 2)) <= 100.:
				return true
	return false


func districts(chart) -> Dictionary:
	if districts_revision == revision:
		return visited_districts
	var wild: Dictionary = chart.world.wilderness
	var half := Vector2(wild.w, wild.d) * .5
	var box := Rect2(chart.world_point(wild) - half, half * 2.)
	var seen := {}
	for index: Vector2i in surveyed:
		var p := Vector2(index) * 4. + Vector2(2., 2.)
		if box.has_point(p):
			seen[chart._district_at(p.y).name] = true
	visited_districts = seen
	districts_revision = revision
	return seen


func _paint() -> ImageTexture:
	canvas = Image.create_empty(bounds.size.x, bounds.size.y, false, Image.FORMAT_RGBA8)
	var ink := Color("081621")
	var mist := Color("29414b")
	for y in bounds.size.y:
		for x in bounds.size.x:
			var tile := bounds.position + Vector2i(x, y)
			if clearings.has(tile):
				continue
			var n := grain.get_noise_2d(tile.x, tile.y)
			canvas.set_pixel(x, y, ink.lerp(mist, clampf(.36 + n * .64, 0., 1.)))
	dirty = false
	return ImageTexture.create_from_image(canvas)


func draw(chart) -> void:
	var corner: Vector2 = chart.unproject(chart.map.position) * .5
	var span: Vector2 = chart.map.size / (chart.factor * 2.)
	var rect := Rect2i(Vector2i(corner.floor()), Vector2i(span.ceil()) + Vector2i.ONE)
	if not texture or rect != bounds:
		bounds = rect
		texture = _paint()
	elif dirty:
		texture.update(canvas)
		dirty = false
	chart.draw_texture_rect_region(texture, chart.map, Rect2(corner - Vector2(bounds.position), span))
