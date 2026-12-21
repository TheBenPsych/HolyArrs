import { redirect } from '@sveltejs/kit';
import { resolve } from '$app/paths';

// Harbor: the Board became part of Requests (redesign 4, batch 2); old links lead there.
export function load() {
	redirect(307, resolve('/requests'));
}
