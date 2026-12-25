// Carbon (Gemini / Antigravity): PreToolUse guard. Denies everything that is not
// on the read-only allowlist below, and any access to the other reviewer's file.
import { readFileSync } from 'node:fs';

const OTHER_REVIEWER_FILE = 'astra.md';

// Current names first, then the names used by older Antigravity versions.
const READ_TOOLS = new Set(['read_file', 'search_web', 'view_file', 'list_dir', 'find_by_name']);
const TALK_TOOLS = new Set(['ask_question']);

const GIT = 'git --no-optional-locks';
const EXCLUDE = '":(top,exclude)docs/reviews"';
const COMMANDS = [
  /^git --no-optional-locks (status|ls-files|log --oneline( -\d+)?)$/,
  /^git --no-optional-locks diff( --staged| \w[\w./~-]*)? -- ":\(top,exclude\)docs\/reviews"$/,
  // The pattern may not contain " $ ` % or end with \, so it cannot leave the quotes.
  /^git --no-optional-locks grep -n( -i)? --untracked -e "[\p{L}\p{N} _.,:;=+*?^()[\]{}|/\\<>@#'!&-]*[\p{L}\p{N} _.,:;=+*?^()[\]{}|/<>@#'!&-]" -- ":\(top,exclude\)docs\/reviews"$/u,
];

const HELP =
  'Read-only reviewer: this action is blocked. Allowed commands: ' +
  [
    `${GIT} status`,
    `${GIT} ls-files`,
    `${GIT} log --oneline -20`,
    `${GIT} diff HEAD -- ${EXCLUDE}`,
    `${GIT} grep -n --untracked -e "text" -- ${EXCLUDE}`,
  ].join(' ; ') +
  '. Report any needed change to the Admin as a recommendation.';

function isAllowed({ name, args = {} }) {
  if (TALK_TOOLS.has(name)) return true;
  if (JSON.stringify(args).toLowerCase().includes(OTHER_REVIEWER_FILE)) return false;
  if (READ_TOOLS.has(name)) return true;
  return name === 'run_command' && COMMANDS.some((re) => re.test(args.CommandLine));
}

let allowed = false;
try {
  allowed = isAllowed(JSON.parse(readFileSync(0, 'utf8')).toolCall);
} catch {
  // Unreadable input: stay denied. Antigravity lets the call through if a hook crashes.
}
console.log(JSON.stringify(allowed ? { decision: 'allow' } : { decision: 'deny', reason: HELP }));
