import { execFileSync } from 'node:child_process';
import { existsSync, mkdirSync, readFileSync, readdirSync, statSync, writeFileSync } from 'node:fs';
import { basename, dirname, join, resolve } from 'node:path';

const frontendRoot = resolve(dirname(new URL(import.meta.url).pathname), '..');
const repoRoot = resolve(frontendRoot, '..');
const backendRoot = join(repoRoot, 'backend');
const outputDir = join(frontendRoot, 'static', 'licenses');
const jsonOutput = join(outputDir, 'third-party-licenses.json');
const textOutput = join(outputDir, 'third-party-licenses.txt');

const noticeFileNames = new Set([
  'license',
  'license.md',
  'license.txt',
  'licence',
  'licence.md',
  'licence.txt',
  'copying',
  'copying.md',
  'copying.txt',
  'notice',
  'notice.md',
  'notice.txt'
]);

mkdirSync(outputDir, { recursive: true });

const rootPackage = JSON.parse(readFileSync(join(frontendRoot, 'package.json'), 'utf8'));
const packageLock = JSON.parse(readFileSync(join(frontendRoot, 'package-lock.json'), 'utf8'));
const directFrontendDeps = new Set([
  ...Object.keys(rootPackage.dependencies ?? {}),
  ...Object.keys(rootPackage.devDependencies ?? {})
]);

const frontend = Object.entries(packageLock.packages ?? {})
  .filter(([packagePath, metadata]) => packagePath.startsWith('node_modules/') && metadata.version)
  .map(([packagePath, metadata]) => {
    const name = packagePath.replace(/^node_modules\//, '');
    const packageDir = join(frontendRoot, packagePath);
    const noticeFiles = findNoticeFiles(packageDir);
    return {
      name,
      version: metadata.version,
      license: metadata.license ?? 'UNKNOWN',
      direct: directFrontendDeps.has(name),
      noticeFiles: noticeFiles.map((file) => relativeFromRepo(file)),
      noticeFilePaths: noticeFiles
    };
  })
  .sort(compareItems);

const backend = loadGoModules().sort(compareItems);

const bundle = {
  schemaVersion: 1,
  notice:
    'This file is bundled with the application for license notice display. See third-party-licenses.txt for bundled license texts and copyright notices collected from installed packages and Go module cache where available.',
  licenseTextPath: '/licenses/third-party-licenses.txt',
  sources: ['frontend/package-lock.json', 'backend/go.mod'],
  frontend: frontend.map(publicItem),
  backend: backend.map(publicItem)
};

writeFileSync(jsonOutput, `${JSON.stringify(bundle, null, 2)}\n`);
writeFileSync(textOutput, buildTextNotice(frontend, backend));

function loadGoModules() {
  const modules = loadGoListModules();
  if (modules.length > 0) {
    return modules
      .filter((module) => !module.Main)
      .map((module) => {
        const noticeFiles = module.Dir ? findNoticeFiles(module.Dir) : [];
        return {
          name: module.Path,
          version: module.Version ?? '',
          license: 'See bundled notice',
          direct: !module.Indirect,
          noticeFiles: noticeFiles.map((file) => `${module.Path}@${module.Version}/${basename(file)}`),
          noticeFilePaths: noticeFiles
        };
      });
  }

  return parseGoMod().map((module) => ({
    ...module,
    license: 'See module license',
    noticeFiles: [],
    noticeFilePaths: []
  }));
}

function loadGoListModules() {
  try {
    const output = execFileSync('go', ['list', '-m', '-json', 'all'], {
      cwd: backendRoot,
      encoding: 'utf8',
      stdio: ['ignore', 'pipe', 'ignore']
    });
    return parseConcatenatedJSON(output);
  } catch {
    return [];
  }
}

function parseGoMod() {
  const modules = [];
  const lines = readFileSync(join(backendRoot, 'go.mod'), 'utf8').split(/\r?\n/);
  let inRequireBlock = false;
  for (const rawLine of lines) {
    const line = rawLine.trim();
    if (line === 'require (') {
      inRequireBlock = true;
      continue;
    }
    if (inRequireBlock && line === ')') {
      inRequireBlock = false;
      continue;
    }
    if (line.startsWith('require ')) {
      const [name, version] = line.replace(/^require\s+/, '').split(/\s+/);
      modules.push({ name, version, direct: true });
      continue;
    }
    if (inRequireBlock && line && !line.startsWith('//')) {
      const [name, version] = line.split(/\s+/);
      modules.push({ name, version, direct: !line.includes('// indirect') });
    }
  }
  return modules;
}

function parseConcatenatedJSON(value) {
  const modules = [];
  let depth = 0;
  let start = -1;
  let inString = false;
  let escaped = false;

  for (let index = 0; index < value.length; index += 1) {
    const char = value[index];
    if (inString) {
      if (escaped) {
        escaped = false;
      } else if (char === '\\') {
        escaped = true;
      } else if (char === '"') {
        inString = false;
      }
      continue;
    }
    if (char === '"') {
      inString = true;
      continue;
    }
    if (char === '{') {
      if (depth === 0) {
        start = index;
      }
      depth += 1;
      continue;
    }
    if (char === '}') {
      depth -= 1;
      if (depth === 0 && start !== -1) {
        modules.push(JSON.parse(value.slice(start, index + 1)));
        start = -1;
      }
    }
  }
  return modules;
}

function findNoticeFiles(packageDir) {
  if (!existsSync(packageDir)) {
    return [];
  }

  return readdirSync(packageDir)
    .map((entry) => join(packageDir, entry))
    .filter((file) => {
      if (!statSync(file).isFile()) {
        return false;
      }
      return noticeFileNames.has(basename(file).toLowerCase());
    })
    .sort((a, b) => basename(a).localeCompare(basename(b)));
}

function buildTextNotice(frontendItems, backendItems) {
  const allItems = [
    ...frontendItems.map((item) => ({ ...item, source: 'frontend' })),
    ...backendItems.map((item) => ({ ...item, source: 'backend' }))
  ];
  const noticeGroups = collectNoticeGroups(allItems);
  const missingNoticeItems = allItems.filter((item) => !item.noticeFilePaths.length);
  const lines = [
    'Multi DB Manager Third-Party License Notices',
    '================================================',
    '',
    'This file is bundled with the application image and static frontend assets.',
    'It contains license and notice text collected from installed frontend packages',
    'and Go module cache entries available when the file was generated.',
    'Identical license or notice texts are grouped and printed once.',
    '',
    `Generated from: ${bundle.sources.join(', ')}`,
    ''
  ];

  appendNoticeGroups(lines, noticeGroups);
  appendMissingNoticeSummary(lines, missingNoticeItems);
  return `${lines.join('\n')}\n`;
}

function collectNoticeGroups(items) {
  const groups = new Map();

  for (const item of items) {
    for (const noticeFile of item.noticeFilePaths) {
      const text = readFileSync(noticeFile, 'utf8').trim();
      if (!text) {
        continue;
      }
      const key = normalizeNoticeText(text);
      const ref = `${item.name}@${item.version}`;
      const group = groups.get(key) ?? {
        text,
        licenses: new Set(),
        sources: new Set(),
        packages: new Set()
      };
      group.licenses.add(item.license);
      group.sources.add(item.source);
      group.packages.add(ref);
      groups.set(key, group);
    }
  }

  return [...groups.values()].sort((left, right) => {
    const leftName = [...left.packages][0] ?? '';
    const rightName = [...right.packages][0] ?? '';
    return leftName.localeCompare(rightName);
  });
}

function appendNoticeGroups(lines, groups) {
  lines.push('');
  lines.push('Bundled license and notice texts');
  lines.push('---------------------------------');
  lines.push('');

  groups.forEach((group, index) => {
    const packages = [...group.packages].sort();
    const licenses = [...group.licenses].sort().join(', ');
    const sources = [...group.sources].sort().join(', ');

    lines.push(`Notice group ${index + 1}`);
    lines.push(`License: ${licenses}`);
    lines.push(`Source: ${sources}`);
    lines.push('Used by:');
    for (const packageRef of packages) {
      lines.push(`- ${packageRef}`);
    }
    lines.push('');
    lines.push(group.text);
    lines.push('');
  });
}

function appendMissingNoticeSummary(lines, items) {
  if (!items.length) {
    return;
  }

  lines.push('');
  lines.push('Dependencies without local license text');
  lines.push('---------------------------------------');
  lines.push('');
  for (const item of items) {
    lines.push(`- ${item.name}@${item.version} | ${item.license} | source: ${item.source}`);
  }
}

function normalizeNoticeText(value) {
  return value.replace(/\r\n/g, '\n').replace(/[ \t]+$/gm, '').trim();
}

function relativeFromRepo(file) {
  return file.replace(`${repoRoot}/`, '');
}

function publicItem(item) {
  return {
    name: item.name,
    version: item.version,
    license: item.license,
    direct: item.direct
  };
}

function compareItems(left, right) {
  return left.name.localeCompare(right.name);
}
