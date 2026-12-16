const maxCover = 250;
export const coverGap = 20;

/**
 * Columns and number of covers for a grid `width` px wide. Every grid uses the largest covers up to 250 px wide that
 * fit the width, whatever the number of covers. `all` shows every cover; otherwise only full rows show, up to the one
 * that reaches `target`. Less than one row always shows as is.
 */
export function coverLayout(width: number, available: number, { target = available, all = false } = {}): { cols: number; shown: number } {
	const cols = Math.max(2, Math.ceil((width + coverGap) / (maxCover + coverGap)));
	if (all || available < cols) return { cols, shown: available };
	return { cols, shown: Math.min(Math.floor(available / cols), Math.ceil(Math.min(target, available) / cols)) * cols };
}
