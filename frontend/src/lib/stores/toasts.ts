import { writable } from 'svelte/store';

export type ToastKind = 'info' | 'success' | 'warning' | 'error';

export type ToastItem = {
	id: string;
	kind: ToastKind;
	message: string;
	createdAt: number;
	durationMs: number;
};

export const toasts = writable<ToastItem[]>([]);

export function toast(
	kind: ToastKind,
	message: string,
	options: { durationMs?: number } = {}
) {
	const id = crypto.randomUUID();
	const item: ToastItem = {
		id,
		kind,
		message,
		createdAt: Date.now(),
		durationMs: options.durationMs ?? 4200
	};
	toasts.update((items) => [...items, item]);
	window.setTimeout(() => dismissToast(id), item.durationMs);
	return id;
}

export function dismissToast(id: string) {
	toasts.update((items) => items.filter((item) => item.id !== id));
}

export const notify = {
	info: (message: string, options?: { durationMs?: number }) => toast('info', message, options),
	success: (message: string, options?: { durationMs?: number }) => toast('success', message, options),
	warning: (message: string, options?: { durationMs?: number }) => toast('warning', message, options),
	error: (message: string, options?: { durationMs?: number }) => toast('error', message, options)
};
