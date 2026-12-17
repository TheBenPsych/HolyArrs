// Harbor: a repeating timer that rests while the tab is hidden (gap check
// round 2, Ben 2026-12-17). A hidden tab asks Tower for nothing; when the
// tab comes back, it runs once if a turn was missed. Returns the stop call.
export function everyWhileVisible(ms: number, run: () => void): () => void {
	let missed = false;
	const tick = setInterval(() => {
		if (document.visibilityState === 'visible') run();
		else missed = true;
	}, ms);
	const back = () => {
		if (document.visibilityState !== 'visible' || !missed) return;
		missed = false;
		run();
	};
	document.addEventListener('visibilitychange', back);
	return () => {
		clearInterval(tick);
		document.removeEventListener('visibilitychange', back);
	};
}
