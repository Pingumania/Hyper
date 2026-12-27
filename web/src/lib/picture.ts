const side = 320;

/** Cuts the centred square out of an image file and returns it as a base64 JPEG. */
export async function pictureJpeg(file: File): Promise<string> {
	const img = await createImageBitmap(file).catch(() => {
		throw new Error('This file is not an image your browser can read.');
	});
	const canvas = document.createElement('canvas');
	canvas.width = canvas.height = side;
	const ctx = canvas.getContext('2d')!;
	// JPEG has no transparency, so see-through parts take the panel colour.
	ctx.fillStyle = '#171a20';
	ctx.fillRect(0, 0, side, side);
	ctx.imageSmoothingQuality = 'high';
	const cut = Math.min(img.width, img.height);
	ctx.drawImage(img, (img.width - cut) / 2, (img.height - cut) / 2, cut, cut, 0, 0, side, side);
	img.close();
	return canvas.toDataURL('image/jpeg', 0.9).split(',')[1];
}
