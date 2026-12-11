const minCover = 150;
const maxCover = 250;
export const coverGap = 20;

/**
 * Columns and number of covers for a grid `width` px wide. Covers may be 150 to 250 px wide; within that range the
 * size that fills whole rows best wins, smaller covers on a tie. `all` shows every cover; otherwise only full rows
 * show, up to the one that reaches `target`. Less than one row always shows as is.
 */
export function coverLayout(width: number, available: number, { target = available, all = false } = {}): { cols: number; shown: number } {
	const max = Math.max(2, Math.floor((width + coverGap) / (minCover + coverGap)));
	const min = Math.max(2, Math.ceil((width + coverGap) / (maxCover + coverGap)));
	const goal = Math.min(target, available);
	let best = { cols: max, shown: 0, score: Infinity };
	for (let cols = max; cols >= min; cols--) {
		const keepAll = all || available < cols;
		const shown = keepAll ? available : Math.min(Math.floor(available / cols), Math.ceil(goal / cols)) * cols;
		const gaps = Math.ceil(shown / cols) * cols - shown;
		const score = gaps + (all ? 0 : Math.abs(goal - shown));
		if (score < best.score) best = { cols, shown, score };
	}
	return { cols: best.cols, shown: best.shown };
}
