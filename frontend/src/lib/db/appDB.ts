import { browser } from '$app/environment';
import Dexie, { type Table } from 'dexie';

export type DataSourceTabRecord = {
	id: string;
	dataSourceId: string;
	innerTabId: string;
	queryText: string;
	order: number;
	createdAt: string;
	updatedAt: string;
};

export type AppStateRecord = {
	key: string;
	value: string;
	updatedAt: string;
};

class MultiDBManagerDB extends Dexie {
	dataSourceTabs!: Table<DataSourceTabRecord, string>;
	appState!: Table<AppStateRecord, string>;

	constructor() {
		super('multi-db-manager');
		this.version(1).stores({
			dataSourceTabs: 'id, dataSourceId, order, updatedAt',
			appState: 'key'
		});
	}
}

export const appDB = browser ? new MultiDBManagerDB() : null;

export function nowISO() {
	return new Date().toISOString();
}

