extends SceneTree

const Panels := preload("res://field_panels.gd")


func _initialize() -> void:
	var panels := Panels.new()
	var gold := Color("ffd486")
	var ink := Color("0c1018f2")
	var tile := panels.panel(gold, ink, 6)
	assert(tile == panels.panel(gold, ink, 6))
	assert(tile != panels.panel(gold, Color(ink, 1), 6))
	assert(tile != panels.panel(gold, ink, 3))
	var image := tile.texture.get_image()
	var center := image.get_width() / 2
	assert(image.get_pixel(0, 0).a == 0)
	assert(image.get_pixel(center, center).to_rgba32() == ink.to_rgba32())
	assert(image.get_pixel(center, Panels.PAD).r > .5)
	assert(image.get_pixel(center, Panels.PAD + 2).r > ink.r)
	assert(image.get_pixel(center, image.get_height() - Panels.PAD - 3).r < .1)
	for i in 150:
		panels.panel(Color.from_hsv(i / 150., 1, 1), ink, 4)
	assert(panels._tiles.size() == 96)
	print("Panel bevel, highlight, contrast variants and bounded reuse passed")
	quit()
