import { loadEnvConfig } from '@next/env';
import { spawnSync } from 'node:child_process';

loadEnvConfig(process.cwd());

const result = spawnSync(
  'go',
  ['run', './scripts/feishu-sync.go', ...process.argv.slice(2)],
  { stdio: 'inherit' },
);
if (result.error) throw result.error;
process.exitCode = result.status ?? 1;
