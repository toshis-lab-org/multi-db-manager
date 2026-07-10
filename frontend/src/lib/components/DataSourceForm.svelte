<script lang="ts" context="module">
  export type DataSourceFormValue = {
    id: string;
    name: string;
    driver: 'mysql' | 'postgresql' | 'mongodb' | 'sqlite' | 'redis';
    host: string;
    port: string;
    database: string;
    username: string;
    password: string;
  };

  export type DataSourceFormLabels = {
    name: string;
    driver: string;
    host: string;
    port: string;
    database: string;
    databaseFile: string;
    dbNumber: string;
    username: string;
    password: string;
    testConnection: string;
    cancel: string;
  };
</script>

<script lang="ts">
  import Button from '$lib/components/ui/Button.svelte';
  import Input from '$lib/components/ui/Input.svelte';
  import Label from '$lib/components/ui/Label.svelte';
  import Select from '$lib/components/ui/Select.svelte';

  export let value: Partial<DataSourceFormValue> = {};
  export let labels: DataSourceFormLabels;
  export let submitLabel = 'Save';
  export let onSubmit: (value: DataSourceFormValue) => void = () => {};
  export let onTestConnection: (value: DataSourceFormValue) => void = () => {};
  export let onCancel: () => void = () => {};

  let name = value.name ?? '';
  let driver: DataSourceFormValue['driver'] = value.driver ?? 'mysql';
  let host = value.host ?? defaultHost(driver);
  let port = value.port ?? defaultPort(driver);
  let database = value.database ?? '';
  let username = value.username ?? '';
  let password = value.password ?? '';
  let previousDriver = driver;

  $: if (driver !== previousDriver) {
    const previousHost = defaultHost(previousDriver);
    const previousPort = defaultPort(previousDriver);

    if (!value.host && (host === '' || host === previousHost)) {
      host = defaultHost(driver);
    }

    if (!value.port && (port === '' || port === previousPort)) {
      port = defaultPort(driver);
    }

    if (!value.database && database === defaultDatabase(previousDriver)) {
      database = defaultDatabase(driver);
    }

    previousDriver = driver;
  }

  function handleSubmit() {
    onSubmit(currentValue());
  }

  function handleTestConnection() {
    onTestConnection(currentValue());
  }

  function currentValue(): DataSourceFormValue {
    return {
      id: value.id ?? crypto.randomUUID(),
      name: name.trim(),
      driver,
      host: host.trim(),
      port: port.trim(),
      database: database.trim(),
      username: username.trim(),
      password
    };
  }

  function defaultHost(driverName: DataSourceFormValue['driver']) {
    if (driverName === 'postgresql') {
      return 'postgres';
    }
    if (driverName === 'mongodb') {
      return 'mongodb';
    }
    if (driverName === 'sqlite') {
      return '';
    }
    if (driverName === 'redis') {
      return 'redis';
    }
    return 'mysql';
  }

  function defaultPort(driverName: DataSourceFormValue['driver']) {
    if (driverName === 'postgresql') {
      return '5432';
    }
    if (driverName === 'mongodb') {
      return '27017';
    }
    if (driverName === 'sqlite') {
      return '';
    }
    if (driverName === 'redis') {
      return '6379';
    }
    return '3306';
  }

  function defaultDatabase(driverName: DataSourceFormValue['driver']) {
    if (driverName === 'redis') {
      return '0';
    }
    return '';
  }
</script>

<form class="form" on:submit|preventDefault={handleSubmit}>
  <Label>
    <span>{labels.name}</span>
    <Input bind:value={name} autocomplete="off" required />
  </Label>

  <Label>
    <span>{labels.driver}</span>
    <Select bind:value={driver}>
      <option value="mysql">MySQL</option>
      <option value="postgresql">PostgreSQL</option>
      <option value="mongodb">MongoDB</option>
      <option value="sqlite">SQLite</option>
      <option value="redis">Redis</option>
    </Select>
  </Label>

  <div class="grid">
    <Label>
      <span>{labels.host}</span>
      <Input bind:value={host} autocomplete="off" required={driver !== 'sqlite'} />
    </Label>

    <Label>
      <span>{labels.port}</span>
      <Input bind:value={port} autocomplete="off" inputmode="numeric" required={driver !== 'sqlite'} />
    </Label>
  </div>

  <Label>
    <span>{driver === 'sqlite' ? labels.databaseFile : driver === 'redis' ? labels.dbNumber : labels.database}</span>
    <Input bind:value={database} autocomplete="off" placeholder={driver === 'redis' ? '0' : ''} required={driver === 'sqlite'} />
  </Label>

  <div class="grid">
    <Label>
      <span>{labels.username}</span>
      <Input bind:value={username} autocomplete="username" />
    </Label>

    <Label>
      <span>{labels.password}</span>
      <Input bind:value={password} autocomplete="current-password" type="password" />
    </Label>
  </div>

  <footer>
    <button class="test-link" type="button" on:click={handleTestConnection}>
      {labels.testConnection}
    </button>
    <div class="actions">
      <Button variant="outline" type="button" on:click={onCancel}>{labels.cancel}</Button>
      <Button type="submit">{submitLabel}</Button>
    </div>
  </footer>
</form>

<style>
  .form {
    display: grid;
    gap: 14px;
  }

  .grid {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 128px;
    gap: 12px;
  }

  footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding-top: 4px;
  }

  .actions {
    display: flex;
    justify-content: flex-end;
    gap: 8px;
  }

  .test-link {
    border: 0;
    background: transparent;
    color: var(--primary);
    cursor: pointer;
    font: inherit;
    font-size: 12px;
    font-weight: 700;
    padding: 0;
  }

  .test-link:hover {
    text-decoration: underline;
  }
</style>
