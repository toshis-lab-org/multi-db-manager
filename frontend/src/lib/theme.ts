import { writable } from 'svelte/store';

export type Theme = 'light' | 'dark';

export const theme = writable<Theme>('light');

export function applyTheme(value: Theme) {
	document.documentElement.classList.toggle('dark', value === 'dark');
	document.documentElement.dataset.theme = value;
}
