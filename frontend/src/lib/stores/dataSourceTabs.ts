import { get, writable } from 'svelte/store';
import type { DataSourceFormValue } from '$lib/components/DataSourceForm.svelte';
import { appDB, nowISO, type DataSourceTabRecord } from '$lib/db/appDB';
import { translate } from '$lib/i18n';

export type DataSourceTab = {
	id: string;
	dataSource: DataSourceFormValue;
	queryText: string;
};

const activeTabStateKey = 'activeDataSourceTabID';
const defaultInnerTabID = 'summary';
const validInnerTabIDs = new Set(['summary', 'console', 'data', 'structure', 'er']);

export const dataSourceTabs = writable<DataSourceTab[]>([]);
export const activeDataSourceTabID = writable<string | null>(null);
export const activeDataSourceInnerTabs = writable<Record<string, string>>({});

export async function openDataSourceTab(dataSource: DataSourceFormValue) {
	const existingTab = get(dataSourceTabs).find((tab) => tab.dataSource.id === dataSource.id);
	if (existingTab) {
		dataSourceTabs.update((tabs) =>
			tabs.map((tab) => (tab.id === existingTab.id ? { ...tab, dataSource } : tab))
		);
		await selectDataSourceTab(existingTab.id);
		return;
	}

	const id = newULID();
	const now = nowISO();
	const nextOrder = get(dataSourceTabs).length;
	const record: DataSourceTabRecord = {
		id,
		dataSourceId: dataSource.id,
		innerTabId: defaultInnerTabID,
		queryText: '',
		order: nextOrder,
		createdAt: now,
		updatedAt: now
	};

	await appDB?.dataSourceTabs.put(record);
	dataSourceTabs.update((tabs) => [...tabs, { id, dataSource, queryText: '' }]);
	activeDataSourceInnerTabs.update((tabs) => ({ ...tabs, [id]: defaultInnerTabID }));
	await selectDataSourceTab(id);
}

export async function selectDataSourceTab(id: string) {
	activeDataSourceTabID.set(id);
	await appDB?.appState.put({ key: activeTabStateKey, value: id, updatedAt: nowISO() });
}

export async function selectDataSourceInnerTab(tabID: string, innerTabID: string) {
	const normalizedInnerTabID = validInnerTabIDs.has(innerTabID) ? innerTabID : defaultInnerTabID;
	activeDataSourceInnerTabs.update((tabs) => ({ ...tabs, [tabID]: normalizedInnerTabID }));
	await appDB?.dataSourceTabs.update(tabID, {
		innerTabId: normalizedInnerTabID,
		updatedAt: nowISO()
	});
}

export async function saveDataSourceTabQuery(tabID: string, queryText: string) {
	dataSourceTabs.update((tabs) =>
		tabs.map((tab) => (tab.id === tabID ? { ...tab, queryText } : tab))
	);
	await appDB?.dataSourceTabs.update(tabID, {
		queryText,
		updatedAt: nowISO()
	});
}

export async function closeDataSourceTab(id: string) {
	const currentTabs = get(dataSourceTabs);
	const currentActiveID = get(activeDataSourceTabID);
	const relatedRecord = await appDB?.dataSourceTabs.get(id);

	if (relatedRecord) {
		const confirmed = window.confirm(translate('closeDataSourceTabConfirm'));
		if (!confirmed) {
			return;
		}
		await appDB?.dataSourceTabs.delete(id);
	}

	const nextTabs = currentTabs.filter((tab) => tab.id !== id);
	dataSourceTabs.set(nextTabs);
	activeDataSourceInnerTabs.update((tabs) => {
		const next = { ...tabs };
		delete next[id];
		return next;
	});
	await normalizeTabOrder(nextTabs);

	if (currentActiveID !== id) {
		return;
	}

	const closedIndex = currentTabs.findIndex((tab) => tab.id === id);
	const nextActive = nextTabs[Math.max(0, closedIndex - 1)] ?? nextTabs[0] ?? null;
	await selectDataSourceTab(nextActive?.id ?? '');
	if (!nextActive) {
		activeDataSourceTabID.set(null);
		await appDB?.appState.delete(activeTabStateKey);
	}
}

export async function restoreDataSourceTabs(dataSources: DataSourceFormValue[]) {
	if (!appDB) {
		return;
	}

	const records = await appDB.dataSourceTabs.orderBy('order').toArray();
	const dataSourceByID = new Map(dataSources.map((dataSource) => [dataSource.id, dataSource]));
	const validRecords = records.filter((record) => dataSourceByID.has(record.dataSourceId));
	const validRecordIDs = new Set(validRecords.map((record) => record.id));
	const invalidRecords = records.filter((record) => !validRecordIDs.has(record.id));

	if (invalidRecords.length > 0) {
		await appDB.dataSourceTabs.bulkDelete(invalidRecords.map((record) => record.id));
	}

	const tabs = validRecords.map((record) => ({
		id: record.id,
		dataSource: dataSourceByID.get(record.dataSourceId) as DataSourceFormValue,
		queryText: record.queryText
	}));
	const innerTabs = Object.fromEntries(
		validRecords.map((record) => [
			record.id,
			validInnerTabIDs.has(record.innerTabId) ? record.innerTabId : defaultInnerTabID
		])
	);
	const activeState = await appDB.appState.get(activeTabStateKey);
	const activeID =
		activeState?.value && validRecordIDs.has(activeState.value)
			? activeState.value
			: (tabs[0]?.id ?? null);

	dataSourceTabs.set(tabs);
	activeDataSourceInnerTabs.set(innerTabs);
	activeDataSourceTabID.set(activeID);
	if (activeID) {
		await appDB.appState.put({ key: activeTabStateKey, value: activeID, updatedAt: nowISO() });
	} else {
		await appDB.appState.delete(activeTabStateKey);
	}
	await normalizeTabOrder(tabs);
}

async function normalizeTabOrder(tabs: DataSourceTab[]) {
	if (!appDB) {
		return;
	}
	const db = appDB;
	await db.transaction('rw', db.dataSourceTabs, async () => {
		await Promise.all(
			tabs.map((tab, order) =>
				db.dataSourceTabs.update(tab.id, {
					order,
					updatedAt: nowISO()
				})
			)
		);
	});
}

function newULID() {
	const encoding = '0123456789ABCDEFGHJKMNPQRSTVWXYZ';
	const time = Date.now();
	const timeChars = Array.from({ length: 10 }, (_, index) => {
		const shift = (9 - index) * 5;
		return encoding[Math.floor(time / 2 ** shift) % 32];
	}).join('');
	const randomValues = crypto.getRandomValues(new Uint8Array(16));
	let randomChars = '';
	for (let index = 0; index < 16; index += 1) {
		randomChars += encoding[randomValues[index] % 32];
	}
	return `${timeChars}${randomChars}`;
}
