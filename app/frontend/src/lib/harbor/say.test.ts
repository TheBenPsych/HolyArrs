import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { finishSaying, holdSaying, say, SAY_MS, saying, undoSaying } from './say.svelte.ts';

describe('say', () => {
	beforeEach(() => void vi.useFakeTimers());
	afterEach(() => {
		undoSaying();
		vi.useRealTimers();
	});

	it('sends the choice once, when the time runs out', () => {
		const commit = vi.fn();
		say({ text: 'Approved Dune', commit });
		vi.advanceTimersByTime(SAY_MS - 1);
		expect(commit).not.toHaveBeenCalled();
		vi.advanceTimersByTime(1);
		expect(commit).toHaveBeenCalledTimes(1);
		finishSaying();
		expect(commit).toHaveBeenCalledTimes(1);
	});

	it('undo puts it back and sends nothing', () => {
		const commit = vi.fn();
		const undo = vi.fn();
		say({ text: 'Turned down Dune', commit, undo });
		undoSaying();
		vi.advanceTimersByTime(SAY_MS * 2);
		expect(undo).toHaveBeenCalledTimes(1);
		expect(commit).not.toHaveBeenCalled();
	});

	it('a new choice sends the one before it', () => {
		const first = vi.fn();
		say({ text: 'one', commit: first });
		say({ text: 'two' });
		expect(first).toHaveBeenCalledTimes(1);
		expect(saying.now?.text).toBe('two');
	});

	it('waits while it is held, and carries the reason', () => {
		const commit = vi.fn();
		say({ text: 'Turned down Dune', commit, why: true });
		holdSaying(true);
		vi.advanceTimersByTime(SAY_MS * 3);
		expect(commit).not.toHaveBeenCalled();
		finishSaying('We have it already');
		expect(commit).toHaveBeenCalledWith('We have it already');
	});
});
