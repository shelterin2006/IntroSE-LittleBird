import { readFileSync } from 'node:fs';

const expectedNode = 'v24.22.2';
if (process.version !== expectedNode) {
  console.error(`Node ${expectedNode} required; found ${process.version}`);
  process.exit(1);
}

const manifest = JSON.parse(readFileSync('src/client/package.json', 'utf8'));
const lock = JSON.parse(readFileSync('src/client/package-lock.json', 'utf8'));
const expected = { typescript: '6.0.3', react: '19.3.1', 'react-dom': '19.3.1', vite: '8.3.7', phaser: '4.2.1' };
for (const [name, version] of Object.entries(expected)) {
  const declared = manifest.dependencies?.[name] ?? manifest.devDependencies?.[name];
  const locked = lock.packages?.[`node_modules/${name}`]?.version;
  if (declared !== version || locked !== version) {
    console.error(`${name} must be exactly ${version} in the manifest and lockfile`);
    process.exit(1);
  }
}
const tsconfig = JSON.parse(readFileSync('src/client/tsconfig.json', 'utf8'));
if (tsconfig.compilerOptions?.strict !== true) {
  console.error('TypeScript strict mode is required');
  process.exit(1);
}
console.log('Client runtime and locked dependency baseline verified');
