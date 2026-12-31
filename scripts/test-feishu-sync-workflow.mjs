import { spawnSync } from 'node:child_process';
import { randomUUID } from 'node:crypto';
import {
  existsSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from 'node:fs';
import os from 'node:os';
import path from 'node:path';

const root = path.resolve(process.argv[2] || '.');
const read = (file) => readFileSync(path.join(root, file), 'utf8');
const workflow = read('.github/workflows/feishu-sync.yml');

let passed = 0;
const check = (ok, message) => {
  if (!ok) throw new Error(`Check failed: ${message}`);
  passed++;
};

const runBlock = () => {
  const lines = workflow.split('\n');
  let start = -1;
  for (let i = 0; i < lines.length; i++)
    if (/^\s+run: \|\s*$/.test(lines[i])) start = i;
  check(start >= 0, 'run block exists');
  const indent = lines[start].match(/^(\s+)/)[1];
  const block = [];
  for (let i = start + 1; i < lines.length; i++) {
    const line = lines[i];
    if (line.trim() === '') {
      block.push('');
      continue;
    }
    if (!line.startsWith(indent)) break;
    block.push(line.slice(indent.length));
  }
  return block.join('\n').trimEnd();
};

for (const [fragment, message] of [
  ['workflow_dispatch: {}', 'manual dispatch kept'],
  ["cron: '17 */6 * * *'", 'six-hour schedule kept'],
  ['\npermissions: {}\n', 'minimal permissions kept'],
  ['timeout-minutes: 10', 'timeout kept'],
  ['CRON_SECRET: ${{ secrets.CRON_SECRET }}', 'secret source'],
  ['SYNC_URL: ${{ vars.SYNC_URL }}', 'URL variable'],
])
  check(workflow.includes(fragment), message);
check(!workflow.includes('blog.blackishgreen.dpdns.org'), 'no fixed domain');
check(!/\$\{\{\s*vars\.SYNC_URL\s*\|\|/.test(workflow), 'no URL default');
check(!workflow.includes('set -x'), 'no shell tracing');

const script = runBlock();
check(!script.includes('--fail-with-body'), 'no failure body option');

for (const file of ['README.md', 'README.zh-CN.md', 'README.en.md']) {
  const doc = read(file);
  check(
    doc.includes('vars.SYNC_URL') &&
      doc.includes('CRON_SECRET') &&
      doc.includes('workflow_dispatch') &&
      /fork/i.test(doc) &&
      doc.includes('.github/workflows/feishu-sync.yml'),
    `${file}: deployment docs`,
  );
}

let temp;
try {
  temp = mkdtempSync(path.join(os.tmpdir(), 'feishu-sync-workflow-'));
  const scriptPath = path.join(temp, 'step.sh');
  const runnerPath = path.join(temp, 'runner.sh');
  const logPath = path.join(temp, 'curl.log');
  writeFileSync(scriptPath, script);
  writeFileSync(
    runnerPath,
    `#!/bin/bash
curl() {
  : "\${CURL_LOG:?}"
  {
    printf 'CALL\\n'
    for arg in "$@"; do printf 'ARG:%s\\n' "$arg"; done
  } >> "$CURL_LOG"
  sink=0
  window=""
  url=""
  format=""
  for arg in "$@"; do
    if [ "$window" = "--output" ] || [ "$window" = "-o" ]; then
      if [ "$arg" = "/dev/null" ]; then sink=1; fi
    fi
    if [ "$window" = "--write-out" ] || [ "$window" = "-w" ]; then
      format="$arg"
    fi
    if [ "$window" = "--url" ]; then url="$arg"; fi
    case "$arg" in https://*) url="$arg" ;; esac
    if [ "$arg" = "--fail-with-body" ]; then
      printf 'THIRD-PARTY-RESPONSE\\n' >&2
    fi
    window="$arg"
  done
  [ "$sink" = 1 ] || printf 'THIRD-PARTY-RESPONSE\\n'
  status=200
  case "$url" in
    *redirect.example.test*) status=302 ;;
    *fail.example.test*) exit 22 ;;
    *unreachable.example.test*) exit 7 ;;
  esac
  if [ -n "$format" ]; then printf '%s' "$status"; fi
}
. "$STEP_SCRIPT"
`,
  );
  const syntax = spawnSync('/bin/bash', ['-n', scriptPath], {
    encoding: 'utf8',
  });
  check(!syntax.error && syntax.status === 0, 'shell syntax');

  const readCalls = () => {
    if (!existsSync(logPath)) return [];
    const text = readFileSync(logPath, 'utf8');
    if (!text) return [];
    return text
      .split('CALL\n')
      .filter(Boolean)
      .map((call) =>
        call
          .split('\n')
          .filter((line) => line.startsWith('ARG:'))
          .map((line) => line.slice(4)),
      );
  };
  const runCase = (url, secret) => {
    writeFileSync(logPath, '');
    const result = spawnSync('/bin/bash', ['-e', runnerPath], {
      encoding: 'utf8',
      timeout: 30_000,
      env: {
        LC_ALL: 'C',
        PATH: process.env.PATH,
        CURL_LOG: logPath,
        STEP_SCRIPT: scriptPath,
        SYNC_URL: url,
        CRON_SECRET: secret,
      },
    });
    return {
      status: result.status,
      output: `${result.stdout || ''}${result.stderr || ''}`,
      calls: readCalls(),
    };
  };

  const one = 'https://one.test/api/cron/feishu-sync';
  const two = 'https://two.test:8443/api/cron/feishu-sync';
  const encoded = 'https://one.test/api/cron/feishu-sync%25';
  const okSecret = `one-${randomUUID()}`;
  const twoSecret = `two-${randomUUID()}`;
  const threeSecret = `three-${randomUUID()}`;
  const fourSecret = `four-${randomUUID()}`;
  const valid = [
    [one, one, okSecret],
    ['https://Two.Test:8443/api/cron/feishu-sync', two, twoSecret],
    ['https://ONE.test:443/api/cron/feishu-sync', one, threeSecret],
    [encoded, encoded, fourSecret],
  ];
  const sent = [];
  for (const [input, target, secret] of valid) {
    const result = runCase(input, secret);
    check(result.status === 0, `valid succeeds: ${input}`);
    check(result.calls.length === 1, `one request: ${input}`);
    check(result.output.includes('200'), `status recorded: ${input}`);
    check(
      !result.output.includes(secret) &&
        !result.output.includes('THIRD-PARTY-RESPONSE'),
      `clean valid log: ${input}`,
    );
    const args = result.calls[0];
    sent.push(args);
    const value = (flag) => args[args.indexOf(flag) + 1];
    check(
      args[0] === '-q' &&
        value('--url') === target &&
        value('--proto') === '=https' &&
        value('--max-redirs') === '0' &&
        value('--retry') === '2' &&
        value('--retry-max-time') === '300' &&
        value('--max-time') === '300' &&
        value('--output') === '/dev/null' &&
        ['%{http_code}', '%{response_code}'].includes(value('--write-out')),
      `curl options: ${input}`,
    );
    check(
      args.filter((arg) => /^https?:\/\//.test(arg)).length === 1 &&
        args.includes(`Authorization: Bearer ${secret}`) &&
        [
          '--fail',
          '--silent',
          '--show-error',
          '--globoff',
          '--retry-all-errors',
        ].every((flag) => args.includes(flag)) &&
        !args.some((arg) =>
          ['--location', '--location-trusted', '-L'].includes(arg),
        ),
      `curl protections: ${input}`,
    );
  }
  check(
    !sent[0].some((arg) => arg.includes('two.test')) &&
      !sent[1].some((arg) => arg.includes('one.test')) &&
      !sent[2].some((arg) => arg.includes('two.test')) &&
      !sent[3].some((arg) => arg.includes('two.test')),
    'endpoint isolation',
  );

  const denied = [
    ['fresh fork', '', ''],
    ['missing URL', '', okSecret],
    ['blank URL', '   ', okSecret],
    ['missing secret', one, ''],
    ['blank secret', one, '   '],
    ['secret whitespace', one, 'fake secret'],
    ['secret control', one, 'fake\nEvil: 1'],
    ['secret NBSP', one, '\u00a0\u00a0'],
    ['secret ideographic space', one, '\u3000\u3000'],
    ['invalid URL', 'nope', okSecret],
    ['non-HTTPS', 'http://one.test/api/cron/feishu-sync', okSecret],
    ['upper scheme', 'HTTPS://one.test/api/cron/feishu-sync', okSecret],
    ['ftp scheme', 'ftp://one.test/api/cron/feishu-sync', okSecret],
    ['missing host', 'https:///api/cron/feishu-sync', okSecret],
    ['missing path', 'https://one.test', okSecret],
    ['root path', 'https://one.test/', okSecret],
    ['user info', 'https://user:pw@one.test/api/cron/feishu-sync', okSecret],
    ['empty fragment', 'https://one.test/api/cron/feishu-sync#', okSecret],
    ['fragment', 'https://one.test/api/cron/feishu-sync#x', okSecret],
    ['URL whitespace', 'https://one.test/api/cron/feishu-sync extra', okSecret],
    ['URL control', 'https://one.test/api/cron/feishu-sync\necho', okSecret],
    ['invalid percent hex', 'https://one.test/api/%zz', okSecret],
    ['trailing percent', 'https://one.test/api/%', okSecret],
    ['incomplete percent', 'https://one.test/api/%2', okSecret],
    ['backslash', 'https://one.test\\@two.test/api/cron/feishu-sync', okSecret],
    ['zero pad port', 'https://one.test:0443/api/cron/feishu-sync', okSecret],
    ['empty port', 'https://one.test:/api/cron/feishu-sync', okSecret],
    ['glob braces', 'https://one.test/api/{one,two}', okSecret],
    ['glob brackets', 'https://one.test/api/[a]', okSecret],
    ['dot segment', 'https://one.test/a/../api/cron/feishu-sync', okSecret],
    ['underscore host', 'https://bad_host.test/api/cron/feishu-sync', okSecret],
    ['hyphen host', 'https://-bad.test/api/cron/feishu-sync', okSecret],
    ['double dot host', 'https://bad..test/api/cron/feishu-sync', okSecret],
    ['zero port', 'https://one.test:0/api/cron/feishu-sync', okSecret],
    ['large port', 'https://one.test:99999/api/cron/feishu-sync', okSecret],
    ['nonnumeric port', 'https://one.test:ab/api/cron/feishu-sync', okSecret],
    ['shell injection', 'https://one.test/$(touch${IFS}pwn)', okSecret],
  ];
  for (const [name, url, secret] of denied) {
    const result = runCase(url, secret);
    check(
      result.status === 1 && result.calls.length === 0,
      `${name}: zero requests`,
    );
    check(
      !result.output.includes('THIRD-PARTY-RESPONSE') &&
        (!secret || !result.output.includes(secret)),
      `${name}: clean log`,
    );
  }

  const redirect = runCase(
    'https://redirect.example.test/api/cron/feishu-sync',
    okSecret,
  );
  check(
    redirect.status === 1 &&
      redirect.calls.length === 1 &&
      redirect.output.includes('302') &&
      !redirect.output.includes('THIRD-PARTY-RESPONSE') &&
      !redirect.output.includes(okSecret),
    '3xx fails without following and records status',
  );

  for (const [name, url] of [
    ['HTTP failure', 'https://fail.example.test/api/cron/feishu-sync'],
    [
      'transport failure',
      'https://unreachable.example.test/api/cron/feishu-sync',
    ],
  ]) {
    const result = runCase(url, okSecret);
    check(
      result.status === 1 &&
        result.calls.length === 1 &&
        !result.output.includes('THIRD-PARTY-RESPONSE') &&
        !result.output.includes(okSecret),
      `${name}: fails after one request with clean log`,
    );
  }

  process.stdout.write(
    `Feishu sync workflow offline checks passed: ${String(passed)} checks.\n`,
  );
} catch (error) {
  process.stderr.write(
    `${error instanceof Error ? error.message : 'Unknown test error'}\n`,
  );
  process.exitCode = 1;
} finally {
  if (temp && existsSync(temp)) rmSync(temp, { recursive: true, force: true });
}
