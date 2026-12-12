// Trace a water-to-bed segment using an estimated local bottom plane.
// The same world coordinates span tile boundaries. No screen copy or
// second camera is required, so a foreground actor cannot smear into a pool.
vec3 bed_light(sampler2D gravel, vec2 surface, vec3 incident, vec3 normal,
		float depth, float glint, vec3 water, float clarity) {
	vec3 ray = refract(incident, normal, 1.0 / 1.333);
	vec2 bottom = surface + ray.xz * depth / max(.38, -ray.y);
	vec4 stones = texture(gravel, bottom * .53);
	vec3 facet = normalize(vec3(stones.r - .5, .42, stones.g - .5));
	float sun = max(.0, dot(facet, vec3(.42,.8,-.42)));
	float shadow = clamp(1.0 - 3.1 * (1.0 - stones.b), .12, 1.0);
	vec3 sand = mix(vec3(.118,.144,.103), vec3(.31,.253,.156), stones.a);
	vec3 floor_light = sand * (.24 + .91 * sun) * shadow * (.76 + .48 * glint);
	vec3 transmission = exp(-vec3(2.9, 1.68, 1.43) * depth);
	return mix(water, floor_light, transmission * clarity);
}
