import type { DataSourceFormValue } from '$lib/components/DataSourceForm.svelte';

const basePath = '/api/data-sources';
const settingsPath = '/api/settings';

type DataSourcePayload = Omit<DataSourceFormValue, 'id'>;

export type AppSettings = {
	language: 'ja' | 'en';
	theme: 'light' | 'dark';
};

export async function getAppSettings(): Promise<AppSettings> {
	const response = await fetch(settingsPath);
	return parseResponse<AppSettings>(response);
}

export async function updateAppSettings(settings: AppSettings): Promise<AppSettings> {
	const response = await fetch(settingsPath, {
		method: 'PUT',
		headers: {
			'content-type': 'application/json'
		},
		body: JSON.stringify(settings)
	});
	return parseResponse<AppSettings>(response);
}

export async function listDataSources(): Promise<DataSourceFormValue[]> {
	const response = await fetch(basePath);
	return parseResponse<DataSourceFormValue[]>(response);
}

export async function createDataSource(value: DataSourceFormValue): Promise<DataSourceFormValue> {
	const response = await fetch(basePath, {
		method: 'POST',
		headers: {
			'content-type': 'application/json'
		},
		body: JSON.stringify(toPayload(value))
	});
	return parseResponse<DataSourceFormValue>(response);
}

export async function updateDataSource(value: DataSourceFormValue): Promise<DataSourceFormValue> {
	const response = await fetch(`${basePath}/${encodeURIComponent(value.id)}`, {
		method: 'PUT',
		headers: {
			'content-type': 'application/json'
		},
		body: JSON.stringify(toPayload(value))
	});
	return parseResponse<DataSourceFormValue>(response);
}

export async function deleteDataSource(id: string): Promise<void> {
	const response = await fetch(`${basePath}/${encodeURIComponent(id)}`, {
		method: 'DELETE'
	});
	if (!response.ok) {
		throw new Error(await readErrorMessage(response));
	}
}

export type TestConnectionResult = {
	ok: boolean;
	message: string;
};

export type QueryResultColumn = {
	name: string;
	databaseType: string;
};

export type QueryResult = {
	columns: QueryResultColumn[];
	rows: Record<string, unknown>[];
	affectedRows: number;
	durationMs: number;
};

export type SavedQuery = {
	id: string;
	dataSourceId: string;
	name: string;
	sql: string;
	createdAt: string;
	updatedAt: string;
};

export type DataSourceSummaryItem = {
	label: string;
	value: string;
	description: string;
};

export type DataSourceSummarySection = {
	title: string;
	items: DataSourceSummaryItem[];
};

export type DataSourceSummary = {
	kind: string;
	driver: string;
	name: string;
	database: string;
	currentUser: string;
	serverVersion: string;
	serverTime: string;
	sections: DataSourceSummarySection[];
};

export type ObjectKind =
	| 'table'
	| 'view'
	| 'collection'
	| 'document'
	| 'key'
	| 'hash'
	| 'bucket'
	| 'keyspace'
	| 'index';

export type DataObject = {
	namespace: string;
	schema: string;
	name: string;
	kind: ObjectKind;
	type: ObjectKind;
	displayName: string;
	labels: Record<string, string>;
};

export type DatabaseObject = DataObject;

export type ObjectField = {
	path: string;
	name: string;
	displayName: string;
	dataType: string;
	databaseType: string;
	isIndexed: boolean;
	isKey: boolean;
	isPrimary: boolean;
	isSingleColumnIndex: boolean;
	isUniqueCursorKey: boolean;
};

export type ObjectDataColumn = ObjectField;

export type ObjectStructureField = {
	path: string;
	name: string;
	displayName: string;
	dataType: string;
	databaseType: string;
	nullable: boolean;
	defaultValue: string;
	position: number;
};

export type ObjectStructureColumn = ObjectStructureField;

export type ObjectStructureIndex = {
	name: string;
	columns: string[];
	unique: boolean;
	primary: boolean;
};

export type ObjectStructureKey = {
	name: string;
	type: string;
	columns: string[];
	referencedSchema: string;
	referencedObject: string;
	referencedColumns: string[];
};

export type ObjectStructure = {
	object: DataObject;
	fields: ObjectStructureField[];
	columns: ObjectStructureField[];
	indexes: ObjectStructureIndex[];
	keys: ObjectStructureKey[];
	capabilities: ObjectCapabilities;
};

export type ObjectCapabilities = {
	dataShapes: DataShape[];
	supportsFields: boolean;
	supportsIndexes: boolean;
	supportsKeys: boolean;
	supportsSchemaInference: boolean;
	supportsCursorPaging: boolean;
	supportsOffsetPaging: boolean;
};

export type DataShape = 'tabular' | 'document' | 'keyValue' | 'stream' | 'graph' | 'timeSeries';

export type RedisKeySearchMode = 'exact' | 'prefix' | 'contains' | 'suffix' | 'pattern';

export type RedisKeySearchRequest = {
	mode: RedisKeySearchMode;
	query: string;
	cursor: string;
	pageSize: 100 | 500 | 1000;
	timeoutMs: number;
};

export type RedisKeyRow = {
	key: string;
	type: string;
	ttlSeconds: number;
	memoryBytes: number;
};

export type RedisKeySearchResult = {
	rows: RedisKeyRow[];
	cursor: string;
	canGoNext: boolean;
	timedOut: boolean;
	scannedHint: number;
	warnings: string[];
};

export type RedisKeyDetail = {
	key: string;
	type: string;
	ttlSeconds: number;
	memoryBytes: number;
	value: unknown;
	truncated: boolean;
	warnings: string[];
};

export type ObjectDataResultRequest = DataObject & {
	pageSize: number;
	offset?: number;
	sortColumn?: string;
	sortDirection?: 'asc' | 'desc' | '';
	cursor?: string;
	direction?: 'next' | 'previous' | '';
};

export type ObjectDataResult = {
	shape: DataShape;
	fields: ObjectField[];
	columns: ObjectField[];
	rows: Record<string, unknown>[];
	pageSize: number;
	offset: number;
	pagingStrategy: 'offset' | 'cursor';
	sortColumn: string;
	sortDirection: 'asc' | 'desc' | '';
	canGoNext: boolean;
	canGoPrevious: boolean;
	nextCursor: string;
	previousCursor: string;
};

export async function testDataSourceConnection(
	value: DataSourceFormValue
): Promise<TestConnectionResult> {
	const response = await fetch(`${basePath}/test-connection`, {
		method: 'POST',
		headers: {
			'content-type': 'application/json'
		},
		body: JSON.stringify(toPayload(value))
	});
	return parseResponse<TestConnectionResult>(response);
}

export async function executeDataSourceQuery(id: string, sql: string): Promise<QueryResult> {
	const response = await fetch(`${basePath}/${encodeURIComponent(id)}/query`, {
		method: 'POST',
		headers: {
			'content-type': 'application/json'
		},
		body: JSON.stringify({ sql })
	});
	return parseResponse<QueryResult>(response);
}

export async function getDataSourceSummary(id: string): Promise<DataSourceSummary> {
	const response = await fetch(`${basePath}/${encodeURIComponent(id)}/summary`);
	return parseResponse<DataSourceSummary>(response);
}

export async function listDataObjects(id: string): Promise<DataObject[]> {
	const response = await fetch(`${basePath}/${encodeURIComponent(id)}/data-objects`);
	return parseResponse<DataObject[]>(response);
}

export async function listDatabaseObjects(id: string): Promise<DatabaseObject[]> {
	return listDataObjects(id);
}

export async function getObjectStructure(
	id: string,
	object: DataObject
): Promise<ObjectStructure> {
	const params = new URLSearchParams({
		namespace: object.namespace,
		schema: object.schema,
		name: object.name,
		kind: object.kind,
		type: object.type
	});
	const response = await fetch(
		`${basePath}/${encodeURIComponent(id)}/data-object-structure?${params.toString()}`
	);
	return parseResponse<ObjectStructure>(response);
}

export async function getDataObjectRecordsResult(
	id: string,
	request: ObjectDataResultRequest
): Promise<ObjectDataResult> {
	const response = await fetch(`${basePath}/${encodeURIComponent(id)}/data-object-records`, {
		method: 'POST',
		headers: {
			'content-type': 'application/json'
		},
		body: JSON.stringify(request)
	});
	return parseResponse<ObjectDataResult>(response);
}

export async function getObjectDataResult(
	id: string,
	request: ObjectDataResultRequest
): Promise<ObjectDataResult> {
	return getDataObjectRecordsResult(id, request);
}

export async function searchRedisKeys(
	id: string,
	request: RedisKeySearchRequest
): Promise<RedisKeySearchResult> {
	const response = await fetch(`${basePath}/${encodeURIComponent(id)}/redis/keys`, {
		method: 'POST',
		headers: {
			'content-type': 'application/json'
		},
		body: JSON.stringify(request)
	});
	return parseResponse<RedisKeySearchResult>(response);
}

export async function getRedisKeyDetail(
	id: string,
	key: string,
	timeoutMs: number
): Promise<RedisKeyDetail> {
	const params = new URLSearchParams({
		key,
		timeoutMs: String(timeoutMs)
	});
	const response = await fetch(`${basePath}/${encodeURIComponent(id)}/redis/key?${params.toString()}`);
	return parseResponse<RedisKeyDetail>(response);
}

export async function listSavedQueries(id: string): Promise<SavedQuery[]> {
	const response = await fetch(`${basePath}/${encodeURIComponent(id)}/saved-queries`);
	return parseResponse<SavedQuery[]>(response);
}

export async function saveQuery(id: string, name: string, sql: string): Promise<SavedQuery> {
	const response = await fetch(`${basePath}/${encodeURIComponent(id)}/saved-queries`, {
		method: 'POST',
		headers: {
			'content-type': 'application/json'
		},
		body: JSON.stringify({ name, sql })
	});
	return parseResponse<SavedQuery>(response);
}

function toPayload(value: DataSourceFormValue): DataSourcePayload {
	return {
		name: value.name,
		driver: value.driver,
		host: value.host,
		port: value.port,
		database: value.database,
		username: value.username,
		password: value.password
	};
}

async function parseResponse<T>(response: Response): Promise<T> {
	if (!response.ok) {
		throw new Error(await readErrorMessage(response));
	}
	return response.json() as Promise<T>;
}

async function readErrorMessage(response: Response): Promise<string> {
	try {
		const body = (await response.json()) as { message?: string };
		return body.message ?? `HTTP ${response.status}`;
	} catch {
		return `HTTP ${response.status}`;
	}
}
