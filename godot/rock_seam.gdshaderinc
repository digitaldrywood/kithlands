float rock_seam(vec2 p) {
	p += .047 * sin(p.yx * 14. + .8 * sin(p * 24.));
	vec2 fold = abs(mat2(vec2(.81, .59), vec2(-.59, .81)) * (p - vec2(.056, -.091)));
	float seam = min(abs(fold.x - .39 * fold.y), abs(fold.y - .16 * fold.x));
	seam = min(seam, abs(p.x * .64 + p.y - .1));
	seam = min(seam, abs(p.x - p.y - .31) * .72);
	return seam;
}
